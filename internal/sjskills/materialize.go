package sjskills

// This file contains the boundary between the pure sjskills resolver and the
// third-party Skills CLI.  The adapter deliberately stops at a verified,
// temporary snapshot.  Placement, ownership, quarantine, and rollback belong
// to the reconciliation layer that consumes the snapshot.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf16"
)

const (
	// SkillsCLIVersion is intentionally a source-code constant.  Changing the
	// version changes the materialization process and therefore requires a
	// reviewed implementation change.
	SkillsCLIVersion = "1.5.23"
	SkillsCLICommand = "bunx"

	defaultMaterializeTimeout = 120 * time.Second
	defaultMaxStdoutBytes     = 16 * 1024 * 1024
	defaultMaxStderrBytes     = 4 * 1024 * 1024
	defaultMaxTreeBytes       = 128 * 1024 * 1024
	defaultMaxTreeEntries     = 100_000
	defaultMaxTreeDepth       = 64
	defaultMaxDiagnostic      = 8 * 1024
)

// ProcessResult is the bounded result returned by a SkillsCLI runner.  ExitCode
// is zero for a successful process.  A runner may return both a result and an
// error when the process exited unsuccessfully; the materializer includes the
// bounded output in its sanitized diagnostic.
type ProcessResult struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

// Runner bounds Skills CLI and authenticated Git processes. The Git process
// owns its credential-helper descendants. env is complete: Skills CLI uses
// isolated home/config paths; private Git also restricts authentication policy.
type Runner interface {
	Run(context.Context, string, []string, []string) (ProcessResult, error)
}

// TempRootFactory supplies a candidate directory for one plan. The adapter
// takes ownership only after verifying that it is a fresh, empty real
// directory. The default factory uses os.MkdirTemp; tests can inject a
// fixture directory without ever consulting a real user home.
type TempRootFactory func() (string, error)

// LookPathFunc is injected so preflight tests can model bunx availability
// without depending on the host installation.
type LookPathFunc func(string) (string, error)

// MaterializerLimits are hard bounds for one materialization plan.  Zero
// values are replaced by safe defaults by NewMaterializer.
type MaterializerLimits struct {
	CommandTimeout     time.Duration
	MaxStdoutBytes     int64
	MaxStderrBytes     int64
	MaxTreeBytes       int64
	MaxTreeEntries     int
	MaxTreeDepth       int
	MaxDiagnosticBytes int
}

// MaterializerConfig contains only process, environment, staging, and bound
// dependencies.  It intentionally has no inventory/apply/rollout knobs.
type MaterializerConfig struct {
	// UseCache enables verified revision reuse and concurrent source batches.
	// A custom Runner must then be safe to call from multiple goroutines.
	UseCache bool

	// HelperExecutable overrides the current sjskills executable only for
	// controlled process tests embedding this adapter in another executable.
	HelperExecutable string
	Runner           Runner

	// TempRootFactory supplies a candidate directory. It is removed after the
	// session only once it passes the fresh-empty ownership check. Tests inject
	// a fixture here; production uses MkdirTemp.
	TempRootFactory TempRootFactory

	// BaseEnvironment is the inherited environment to preserve while replacing
	// the home, configuration, and common write-cache signals used by the CLI.
	// Empty means the current process environment.
	BaseEnvironment []string

	// LookPath is used for the explicit bunx availability preflight.  With a
	// custom Runner and no LookPath, the runner itself is the availability
	// oracle; production's default runner uses exec.LookPath.
	LookPath LookPathFunc

	// Platform is normally runtime.GOOS.  Tests may use "windows" to exercise
	// Windows HOME signal isolation on any host.
	Platform string
	Limits   MaterializerLimits
}

// Materializer invokes the pinned Skills CLI and returns verified staged
// snapshots.  A Materializer may be reused for multiple independent plans;
// each has its own verified snapshots, even on a cache hit.
type Materializer struct {
	useCache         bool
	syncRevisions    *sync.Map // revisionKey -> *revisionProbe, one sync invocation
	helperExecutable string
	runner           Runner
	tempRoot         TempRootFactory
	baseEnv          []string
	lookPath         LookPathFunc
	platform         string
	limits           MaterializerLimits
}

// NewSyncMaterializer shares successful source revisions across concurrent
// plans in one sync invocation. Each plan owns its staging and cleanup. Create
// a fresh instance per invocation so authenticated access is rechecked.
func NewSyncMaterializer(config MaterializerConfig) *Materializer {
	m := NewMaterializer(config)
	m.syncRevisions = new(sync.Map)
	return m
}

// NewMaterializer constructs an isolated Skills CLI adapter.  No process,
// network, home, or filesystem operation occurs until a plan is materialized
// (apart from copying the inherited environment when no explicit environment
// was supplied).
func NewMaterializer(config MaterializerConfig) *Materializer {
	limits := config.Limits
	if limits.CommandTimeout <= 0 {
		limits.CommandTimeout = defaultMaterializeTimeout
	}
	if limits.MaxStdoutBytes <= 0 {
		limits.MaxStdoutBytes = defaultMaxStdoutBytes
	}
	if limits.MaxStderrBytes <= 0 {
		limits.MaxStderrBytes = defaultMaxStderrBytes
	}
	if limits.MaxTreeBytes <= 0 {
		limits.MaxTreeBytes = defaultMaxTreeBytes
	}
	if limits.MaxTreeEntries <= 0 {
		limits.MaxTreeEntries = defaultMaxTreeEntries
	}
	if limits.MaxTreeDepth <= 0 {
		limits.MaxTreeDepth = defaultMaxTreeDepth
	}
	if limits.MaxDiagnosticBytes <= 0 {
		limits.MaxDiagnosticBytes = defaultMaxDiagnostic
	}

	baseEnv := config.BaseEnvironment
	if baseEnv == nil {
		baseEnv = os.Environ()
	}
	baseEnv = append([]string(nil), baseEnv...)

	runner := config.Runner
	if runner == nil {
		runner = boundedExecRunner{limits: limits}
	}
	lookPath := config.LookPath
	if lookPath == nil {
		if config.Runner != nil {
			// A fake runner is intentionally self-contained.  The real runner
			// performs exec.LookPath before every command, so custom tests do
			// not need bunx installed just to exercise argv and env contracts.
			lookPath = func(name string) (string, error) { return name, nil }
		} else {
			lookPath = exec.LookPath
		}
	}

	tempRoot := config.TempRootFactory
	if tempRoot == nil {
		tempRoot = func() (string, error) {
			return os.MkdirTemp("", "sjskills-materialize-")
		}
	}

	platform := config.Platform
	if platform == "" {
		platform = runtime.GOOS
	}

	return &Materializer{
		useCache:         config.UseCache,
		helperExecutable: config.HelperExecutable,
		runner:           runner,
		tempRoot:         tempRoot,
		baseEnv:          baseEnv,
		lookPath:         lookPath,
		platform:         platform,
		limits:           limits,
	}
}

// Preflight verifies bunx and the exact pinned Skills CLI version without
// contacting a source.  It uses and cleans its own temporary root so callers
// can perform the check before deciding whether to build a plan.
func (m *Materializer) Preflight(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	root, err := m.newStagingRoot()
	if err != nil {
		return err
	}
	err = m.preflightIn(ctx, root)
	if !errors.Is(err, errProcessTreeActive) {
		_ = os.RemoveAll(root)
	}
	return err
}

func (m *Materializer) preflightIn(ctx context.Context, root string) error {
	if err := m.checkSkillsCLI(ctx, root); err != nil {
		return err
	}
	return m.checkGit(ctx, root)
}

func (m *Materializer) checkSkillsCLI(ctx context.Context, root string) error {
	if _, err := m.lookPath(SkillsCLICommand); err != nil {
		return m.errorAt(root, "preflight", "bunx is unavailable", err)
	}

	// Keep the two checks separate.  `bunx --version` proves the pinned
	// launcher exists, while the second command proves that bunx resolved the
	// exact package version this adapter is built to use.  In particular, do
	// not collapse this into a package install invocation: callers rely on the
	// preflight being completed before any remote source is materialized.
	checks := []struct {
		args     []string
		name     string
		expected []byte
	}{
		{args: []string{"--version"}, name: "bunx"},
		{args: []string{"skills@" + SkillsCLIVersion, "--version"}, name: "Skills CLI", expected: []byte(SkillsCLIVersion + "\n")},
	}
	for _, check := range checks {
		result, err := m.run(ctx, root, check.args)
		if err != nil {
			return m.diagnosticErrorAt(root, "preflight", check.name+" version check failed", err, result)
		}
		if result.ExitCode != 0 {
			return m.diagnosticErrorAt(root, "preflight", fmt.Sprintf("%s version check exited with status %d", check.name, result.ExitCode), nil, result)
		}
		if len(check.expected) > 0 && !bytes.Equal(result.Stdout, check.expected) {
			return m.diagnosticErrorAt(root, "preflight", fmt.Sprintf("Skills CLI version output was not exactly %q", check.expected), nil, result)
		}
	}

	return nil
}

func (m *Materializer) checkGit(ctx context.Context, root string) error {
	// Every remote source is checked out by Git, through sjskills or Skills
	// CLI. Older Git ignores GIT_CONFIG_COUNT, and a fetch would then succeed
	// with host-dependent bytes, so refuse it before any fetch.
	git, err := m.lookPath("git")
	if err != nil {
		return m.errorAt(root, "preflight", "git is unavailable; remote skills are fetched with Git", err)
	}
	result, err := m.runCommand(ctx, git, []string{"version"}, isolatedEnvironment(m.baseEnv, root, m.platform))
	if err != nil {
		return m.diagnosticErrorAt(root, "preflight", "Git version check failed", err, result)
	}
	if result.ExitCode != 0 {
		return m.diagnosticErrorAt(root, "preflight", fmt.Sprintf("Git version check exited with status %d", result.ExitCode), nil, result)
	}
	if err := requireCanonicalCheckoutGit(result.Stdout); err != nil {
		return m.errorAt(root, "preflight", err.Error(), nil)
	}
	return nil
}

var gitVersionOutput = regexp.MustCompile(`^git version (\d+)\.(\d+)`)

// requireCanonicalCheckoutGit accepts `git version` output for Git 2.31 or
// later, the first release that reads GIT_CONFIG_COUNT. Unrecognized output
// fails closed rather than risking an unpinned checkout.
func requireCanonicalCheckoutGit(output []byte) error {
	match := gitVersionOutput.FindSubmatch(output)
	if match == nil {
		return errors.New("cannot determine the Git version; sjskills requires Git 2.31 or later")
	}
	major, majorErr := strconv.Atoi(string(match[1]))
	minor, minorErr := strconv.Atoi(string(match[2]))
	if majorErr != nil || minorErr != nil {
		return errors.New("cannot determine the Git version; sjskills requires Git 2.31 or later")
	}
	if major < 2 || major == 2 && minor < 31 {
		return fmt.Errorf("Git %d.%d is too old; sjskills requires Git 2.31 or later to pin checkout configuration", major, minor)
	}
	return nil
}

// skillsCLIAddArgs builds the only install command this adapter permits.
// Explicit skill selection and --global/--copy/--yes are always present;
// --full-depth is emitted only when requested.  No caller can introduce
// --all, an alternate package runner, or a different agent through this API.
func skillsCLIAddArgs(skill DesiredSkill) ([]string, error) {
	if skill.Name == "" || !isPortableName(skill.Name) {
		return nil, materializationError("command", "skill name is not portable", nil)
	}
	if problem := SkillsCLIPathProblem(skill.Source); problem != "" {
		return nil, materializationError("command", "source is not installable by Skills CLI: "+problem, nil)
	}
	args := []string{
		"skills@" + SkillsCLIVersion,
		"add",
		skill.Source,
		"--skill",
		skill.Name,
		"--copy",
		"--global",
		"--agent",
		"codex",
		"--yes",
	}
	if skill.FullDepth {
		args = append(args, "--full-depth")
	}
	return args, nil
}

// Materialize runs one plan.  Installable skills are keyed by identity (name,
// source, and full-depth behavior). Skills sharing a source and discovery
// options share one fetch; every selected skill still needs its own verified
// snapshot. Local sources are copied into the same staging layout without
// Skills CLI, after any remote fetch so Skills CLI never sees them; it is
// preflighted only when a remote source is selected.
// Manual and workflow entries are returned as skipped and never reported as
// materialized successes.
func (m *Materializer) Materialize(ctx context.Context, skills []DesiredSkill) (*MaterializationPlan, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	installable, skipped, err := classifyMaterializationSkills(skills)
	if err != nil {
		return nil, m.sanitizeError(err, "")
	}
	plan := &MaterializationPlan{
		snapshots: make(map[string]*SkillSnapshot, len(installable)),
		skipped:   append([]DesiredSkill(nil), skipped...),
	}
	if len(installable) == 0 {
		return plan, nil
	}

	root, err := m.newStagingRoot()
	if err != nil {
		return nil, err
	}
	plan.root = root
	plan.cleanupRoot = root
	plan.limits = m.limits
	remote, local := make([]DesiredSkill, 0, len(installable)), make([]DesiredSkill, 0)
	for _, skill := range installable {
		if skill.LocalPath == "" {
			remote = append(remote, skill)
		} else {
			local = append(local, skill)
		}
	}
	// Report a broken local source before any tool or network dependency can
	// fail first and hide the deterministic configuration error.
	for _, skill := range local {
		if _, _, err := inspectLocalSkillSource(skill, m.limits); err != nil {
			_ = plan.Cleanup()
			return nil, err
		}
	}
	if err := m.stageRemote(ctx, plan, remote); err != nil {
		if !errors.Is(err, errProcessTreeActive) {
			_ = plan.Cleanup()
		}
		return nil, err
	}
	for _, skill := range local {
		if err := ensureContext(ctx); err != nil {
			_ = plan.Cleanup()
			return nil, err
		}
		path, digest, err := stageLocalSkill(root, skill, m.limits)
		if err != nil {
			_ = plan.Cleanup()
			var localErr *LocalSourceError
			if errors.As(err, &localErr) {
				return nil, localErr
			}
			return nil, m.sanitizeError(err, root)
		}
		plan.snapshots[skill.Name] = &SkillSnapshot{Skill: skill, Path: path, Hash: digest, plan: plan, stageRoot: root, limits: m.limits}
	}
	return plan, nil
}

// installBatch sends only an internally checked-out path or the original
// validated source to the CLI. The declared source remains the plan identity.
func (m *Materializer) installBatch(ctx context.Context, root string, batch []DesiredSkill, commit string) (string, error) {
	var checkout string
	skill := batch[0]
	args, err := skillsCLIAddArgs(skill)
	if err == nil && len(batch) > 1 {
		names := make([]string, 0, len(batch)-1)
		for _, member := range batch[1:] {
			names = append(names, member.Name)
		}
		args = append(args[:5:5], append(names, args[5:]...)...)
	}
	if err != nil {
		return "", m.errorAt(root, safeSkillName(skill.Name), "build Skills CLI command", err)
	}
	if skill.Access == AccessGitHubAuthenticated || pinnedPublicGitHubSource(skill) || commit != "" {
		fetch, operation := m.publicSource, "fetch pinned source"
		if skill.Access == AccessGitHubAuthenticated {
			fetch, operation = m.authenticatedSource, "fetch authenticated source"
		}
		source := skill.Source
		if commit != "" {
			source = pinnedSource(skill.Source, commit)
		}
		local, fetchErr := fetch(ctx, root, source)
		if fetchErr != nil {
			if errors.Is(fetchErr, errProcessTreeActive) {
				return "", errProcessTreeActive
			}
			return "", m.errorAt(root, safeSkillName(skill.Name), operation, fetchErr)
		}
		// Only this internally verified staging path may bypass remote input
		// validation; DesiredSkill and provenance retain the original URL.
		args[2] = local
		checkout = local
	}
	var result ProcessResult
	var runErr error
	if skill.Access == AccessGitHubAuthenticated {
		result, runErr = m.runCommand(ctx, SkillsCLICommand, args, credentialEnvironment(m.baseEnv, root, m.platform))
	} else {
		result, runErr = m.run(ctx, root, args)
	}
	if skill.Access == AccessGitHubAuthenticated && (runErr != nil || result.ExitCode != 0) {
		return "", privateProcessError("private skill discovery failed; verify the selected skill exists in the source", runErr)
	}
	if runErr != nil {
		return "", m.diagnosticErrorAt(root, safeSkillName(skill.Name), "Skills CLI command failed", runErr, result)
	}
	if result.ExitCode != 0 {
		return "", m.diagnosticErrorAt(root, safeSkillName(skill.Name), fmt.Sprintf("Skills CLI command exited with status %d", result.ExitCode), nil, result)
	}

	return checkout, nil
}

// Keep source text and full-depth discovery options exact. Canonical source
// aliases can have different subpaths or fetch semantics despite common origin.
func materializationBatches(skills []DesiredSkill) [][]DesiredSkill {
	skills = append([]DesiredSkill(nil), skills...)
	sort.Slice(skills, func(i, j int) bool { return skills[i].Name < skills[j].Name })
	type key struct {
		source    string
		fullDepth bool
		access    Access
	}
	positions := map[key]int{}
	batches := [][]DesiredSkill{}
	for _, skill := range skills {
		k := key{skill.Source, skill.FullDepth, skill.Access.Effective()}
		index, ok := positions[k]
		if !ok {
			index = len(batches)
			positions[k] = index
			batches = append(batches, nil)
		}
		batches[index] = append(batches[index], skill)
	}
	return batches
}

func classifyMaterializationSkills(skills []DesiredSkill) ([]DesiredSkill, []DesiredSkill, error) {
	installable := make([]DesiredSkill, 0, len(skills))
	skipped := make([]DesiredSkill, 0)
	seen := make(map[string]DesiredSkill, len(skills))
	for _, skill := range skills {
		skill.Access = skill.Access.Effective()
		if !skill.Access.valid() {
			return nil, nil, materializationError("classify", "invalid access policy", nil)
		}

		if skill.Name == "" || !isPortableName(skill.Name) {
			return nil, nil, materializationError("classify", "skill name is not portable", nil)
		}
		switch skill.Manager {
		case ManagerManual, ManagerWorkflow:
			if previous, ok := seen[skill.Name]; ok {
				if previous.Manager != skill.Manager {
					return nil, nil, materializationError("classify", "skill has contradictory managers", nil)
				}
				if !sameDesiredSkill(previous, skill) {
					return nil, nil, materializationError("classify", "skipped skill identity has contradictory source, workflow, or options", nil)
				}
				continue
			}
			if _, ok := seen[skill.Name]; !ok {
				seen[skill.Name] = skill
				skipped = append(skipped, skill)
			}
		case ManagerSkillsCLI:
			if skill.Access == AccessGitHubAuthenticated {
				if _, err := githubRepository(skill.Source); err != nil {
					return nil, nil, materializationError("classify", "invalid authenticated source", err)
				}
			}
			if skill.Mode != ModeCopy {
				return nil, nil, materializationError(safeSkillName(skill.Name), "skills-cli installation must use copy mode", nil)
			}
			if previous, ok := seen[skill.Name]; ok {
				if previous.Manager != ManagerSkillsCLI || previous.Source != skill.Source || previous.LocalPath != skill.LocalPath || previous.FullDepth != skill.FullDepth || previous.Access.Effective() != skill.Access.Effective() {
					return nil, nil, materializationError("classify", "skill identity has contradictory source or options", nil)
				}
				// The exact identity was already scheduled. Targets differ at
				// placement time, not at materialization time.
				continue
			}
			if skill.LocalPath != "" || IsLocalSource(skill.Source) {
				if problem := LocalSourceProblem(skill.Source); problem != "" || !filepath.IsAbs(skill.LocalPath) || skill.Access != AccessPublic || skill.FullDepth {
					return nil, nil, materializationError(safeSkillName(skill.Name), "local source requires a valid public path resolved against the project root", nil)
				}
			} else if problem := SkillsCLIPathProblem(skill.Source); problem != "" {
				return nil, nil, materializationError(safeSkillName(skill.Name), "source is not installable by Skills CLI: "+problem, nil)
			}
			seen[skill.Name] = skill
			installable = append(installable, skill)
		default:
			return nil, nil, materializationError(safeSkillName(skill.Name), "unsupported installation manager", nil)
		}
	}
	return installable, skipped, nil
}

func sameDesiredSkill(left, right DesiredSkill) bool {
	if left.Access.Effective() != right.Access.Effective() || left.Name != right.Name || left.SourceID != right.SourceID || left.Source != right.Source || left.LocalPath != right.LocalPath ||
		left.Scope != right.Scope || left.Origin != right.Origin || left.Manager != right.Manager ||
		left.Mode != right.Mode || left.Workflow != right.Workflow || left.FullDepth != right.FullDepth ||
		len(left.Targets) != len(right.Targets) || len(left.FormerSourceIdentities) != len(right.FormerSourceIdentities) {
		return false
	}
	for index := range left.Targets {
		if left.Targets[index] != right.Targets[index] {
			return false
		}
	}
	for index := range left.FormerSourceIdentities {
		if left.FormerSourceIdentities[index] != right.FormerSourceIdentities[index] {
			return false
		}
	}
	return true
}

func (m *Materializer) newStagingRoot() (string, error) {
	root, err := m.tempRoot()
	if err != nil {
		return "", m.error("staging", "create temporary staging root", err)
	}
	if err := validateStagingRoot(root); err != nil {
		// Ownership is transferred only after the candidate is proven to be a
		// fresh, empty directory. Invalid candidates are never removed: a caller
		// may have supplied a shared sentinel, a filesystem root, or a path it
		// still owns.
		return "", m.sanitizeError(err, "")
	}
	root = filepath.Clean(root)
	if err := prepareStagingRoot(root); err != nil {
		// The empty-directory check transferred ownership immediately before
		// preparation, so this cleanup is confined to the now-owned root.
		_ = os.RemoveAll(root)
		return "", m.errorAt(root, "staging", "prepare isolated staging directories", err)
	}
	return root, nil
}

func validateStagingRoot(root string) error {
	if root == "" || strings.ContainsRune(root, 0) || !filepath.IsAbs(root) {
		return materializationError("staging", "temporary staging root must be an absolute path", nil)
	}
	clean := filepath.Clean(root)
	if clean == filepath.Dir(clean) {
		return materializationError("staging", "temporary staging root must not be a filesystem root", nil)
	}
	info, err := os.Lstat(clean)
	if err != nil {
		return materializationError("staging", "temporary staging root is unavailable", err)
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return materializationError("staging", "temporary staging root must be a real directory", nil)
	}
	entries, err := os.ReadDir(clean)
	if err != nil {
		return materializationError("staging", "temporary staging root cannot be inspected", err)
	}
	if len(entries) != 0 {
		return materializationError("staging", "temporary staging root must be empty", nil)
	}
	return nil
}

func (m *Materializer) run(ctx context.Context, root string, args []string) (ProcessResult, error) {
	return m.runCommand(ctx, SkillsCLICommand, args, isolatedEnvironment(m.baseEnv, root, m.platform))
}

func (m *Materializer) runCommand(ctx context.Context, command string, args, env []string) (ProcessResult, error) {
	if err := ensureContext(ctx); err != nil {
		return ProcessResult{}, err
	}
	commandCtx, cancel := context.WithTimeout(ctx, m.limits.CommandTimeout)
	defer cancel()
	result, err := m.runner.Run(commandCtx, command, append([]string(nil), args...), env)
	stdoutExceeded := int64(len(result.Stdout)) > m.limits.MaxStdoutBytes
	stderrExceeded := int64(len(result.Stderr)) > m.limits.MaxStderrBytes
	if stdoutExceeded {
		// Do not carry an unbounded fake-runner result into diagnostics. The
		// production runner already retains only its configured bound, while a
		// test or alternate runner may return a larger slice.
		result.Stdout = nil
	}
	if stderrExceeded {
		result.Stderr = nil
	}
	if errors.Is(err, errProcessTreeActive) {
		return result, errProcessTreeActive
	}
	if stdoutExceeded {
		return result, errors.New("process: stdout exceeded its bound")
	}
	if stderrExceeded {
		return result, errors.New("process: stderr exceeded its bound")
	}
	if commandCtx.Err() != nil {
		return result, commandCtx.Err()
	}
	if err != nil {
		return result, err
	}
	return result, nil
}

func ensureContext(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

// Staged bytes must equal the source's committed blobs on every host, because
// projects commit their placements and a Windows host must stage what macOS
// and Linux stage. Host Git configuration and attribute files can rewrite
// checkout contents: Git for Windows' system config sets core.autocrlf=true
// and an LFS filter, a system or core.attributesFile attribute file can add
// eol conversions, and any configured filter.<name>.smudge driver runs for a
// source that names that filter. So no materialization process reads host
// configuration or attribute files: isolatedEnvironment sets
// GIT_CONFIG_NOSYSTEM and GIT_ATTR_NOSYSTEM, points the global config into
// the staging root (HOME and XDG_CONFIG_HOME already are), and drops inherited
// GIT_CONFIG*/GIT_ATTR_* variables. A fresh clone's repository config defines
// no filter drivers, so source-named filters pass blobs through unchanged.
// Network settings come from the environment (HTTPS_PROXY), as they already
// did for authenticated fetches.
//
// canonicalCheckoutConfig then pins the remaining built-in defaults that vary
// by platform. core.eol=lf replaces the "native" default for paths a source's
// .gitattributes marks as text, while an explicit eol attribute in that
// source still applies identically everywhere. core.symlinks=false replaces
// the value clone probes from the filesystem (true on macOS and Linux, false
// on Windows without symlink privilege), so a committed symlink checks out
// everywhere as a regular file holding its target. Otherwise macOS and Linux
// would stage a link that Skills CLI copies as the dereferenced content,
// while Windows stages the target text. Command-scope environment
// configuration is inherited by the Git processes Skills CLI spawns; it needs
// Git 2.31, which preflight enforces.
var canonicalCheckoutConfig = [][2]string{
	{"core.autocrlf", "false"},
	{"core.eol", "lf"},
	{"core.symlinks", "false"},
}

// inheritedGitConfiguration reports inherited variables that select Git
// configuration or attribute files, or carry command-scope configuration.
func inheritedGitConfiguration(key string) bool {
	upper := strings.ToUpper(key)
	return strings.HasPrefix(upper, "GIT_CONFIG") || strings.HasPrefix(upper, "GIT_ATTR_")
}

// isolatedEnvironment keeps ordinary inherited environment values (notably
// PATH and Git credential-helper variables) while replacing home/profile and
// common temp/cache/config signals that could make the CLI write outside the
// staging root. It also isolates every Git checkout that sjskills or its
// Skills CLI subprocess performs from host configuration (see
// canonicalCheckoutConfig).
func isolatedEnvironment(base []string, root, platform string) []string {
	values := make(map[string]string, len(base)+8)
	order := make([]string, 0, len(base)+8)
	for _, item := range base {
		key, value, ok := strings.Cut(item, "=")
		if !ok || key == "" || inheritedGitConfiguration(key) || strings.EqualFold(key, "SJSKILLS_CACHE_DIR") {
			continue
		}
		if _, exists := values[key]; !exists {
			order = append(order, key)
		}
		values[key] = value
	}
	windows := isWindowsPlatform(platform)
	redirects := isolatedPathValues(root)
	protected := make([]string, 0, len(redirects)+3)
	for key := range redirects {
		protected = append(protected, key)
	}
	protected = append(protected, "HOMEDRIVE", "HOMEPATH", "HOMESHARE")
	if windows {
		for key := range values {
			remove := false
			for _, candidate := range protected {
				if strings.EqualFold(key, candidate) {
					remove = true
					break
				}
			}
			if remove {
				delete(values, key)
			}
		}
		// Remove deleted spellings from the deterministic output order before
		// adding the canonical uppercase names below. Otherwise a Windows
		// environment containing `home` would receive duplicate HOME entries.
		order = order[:0]
		for key := range values {
			order = append(order, key)
		}
	}
	if !windows {
		// Unix environment names are case-sensitive, so only canonical names
		// need replacement. Windows-like environments were cleared above using
		// case-insensitive matching.
		for key := range redirects {
			delete(values, key)
		}
	}
	order = order[:0]
	for key := range values {
		order = append(order, key)
	}
	set := func(key, value string) {
		if _, exists := values[key]; !exists {
			order = append(order, key)
		}
		values[key] = value
	}
	for key, value := range redirects {
		set(key, value)
	}
	set("GIT_CONFIG_NOSYSTEM", "1")
	set("GIT_CONFIG_GLOBAL", filepath.Join(root, ".gitconfig"))
	set("GIT_ATTR_NOSYSTEM", "1")
	set("GIT_CONFIG_COUNT", strconv.Itoa(len(canonicalCheckoutConfig)))
	for index, entry := range canonicalCheckoutConfig {
		set(fmt.Sprintf("GIT_CONFIG_KEY_%d", index), entry[0])
		set(fmt.Sprintf("GIT_CONFIG_VALUE_%d", index), entry[1])
	}
	if windows {
		if drive, pathPart := windowsHomeParts(root); drive != "" {
			set("HOMEDRIVE", drive)
			set("HOMEPATH", pathPart)
		}
	}
	result := make([]string, 0, len(values))
	// Sorting makes fake-runner assertions deterministic while retaining all
	// ordinary inherited variables.
	sort.Strings(order)
	for _, key := range order {
		if value, ok := values[key]; ok {
			result = append(result, key+"="+value)
		}
	}
	return result
}

func isolatedPathValues(root string) map[string]string {
	return map[string]string{
		"HOME":                  root,
		"USERPROFILE":           root,
		"CODEX_HOME":            filepath.Join(root, ".agents"),
		"CLAUDE_CONFIG_DIR":     filepath.Join(root, ".claude"),
		"TMPDIR":                filepath.Join(root, ".tmp"),
		"TMP":                   filepath.Join(root, ".tmp"),
		"TEMP":                  filepath.Join(root, ".tmp"),
		"XDG_CACHE_HOME":        filepath.Join(root, ".cache"),
		"XDG_CONFIG_HOME":       filepath.Join(root, ".config"),
		"XDG_DATA_HOME":         filepath.Join(root, ".local", "share"),
		"NPM_CONFIG_CACHE":      filepath.Join(root, ".npm"),
		"BUN_INSTALL_CACHE_DIR": filepath.Join(root, ".bun", "install", "cache"),
	}
}

func prepareStagingRoot(root string) error {
	directories := []string{
		filepath.Join(root, ".agents", "skills"),
		filepath.Join(root, ".claude"),
		filepath.Join(root, ".tmp"),
		filepath.Join(root, ".cache"),
		filepath.Join(root, ".config"),
		filepath.Join(root, ".local", "share"),
		filepath.Join(root, ".npm"),
		filepath.Join(root, ".bun", "install", "cache"),
	}
	for _, directory := range directories {
		if !pathWithin(root, directory) {
			return materializationError("staging", "isolated directory escapes staging root", nil)
		}
		if err := os.MkdirAll(directory, 0o700); err != nil {
			return materializationError("staging", "isolated directory could not be created", err)
		}
		info, err := os.Lstat(directory)
		if err != nil {
			return materializationError("staging", "isolated directory is unavailable", err)
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return materializationError("staging", "isolated directory is not a real directory", nil)
		}
	}
	return nil
}

func isWindowsPlatform(platform string) bool {
	return strings.EqualFold(platform, "windows") || strings.EqualFold(platform, "win32")
}

func windowsHomeParts(root string) (string, string) {
	if len(root) >= 2 && ((root[0] >= 'A' && root[0] <= 'Z') || (root[0] >= 'a' && root[0] <= 'z')) && root[1] == ':' {
		return root[:2], root[2:]
	}
	return "", ""
}

// MaterializationPlan owns the temporary root and every snapshot derived from
// it.  Cleanup is safe to call repeatedly, including through an individual
// snapshot, and removes only the factory-owned staging root.
type MaterializationPlan struct {
	root        string
	cleanupRoot string
	limits      MaterializerLimits
	snapshots   map[string]*SkillSnapshot
	skipped     []DesiredSkill
	cleanupMu   sync.Mutex
	cleanedFlag atomic.Bool
	cleanupErr  error
}

// Root returns the temporary plan root.  It is useful only while the plan is
// alive; callers must not retain it after Cleanup.
func (p *MaterializationPlan) Root() string {
	if p == nil {
		return ""
	}
	return p.root
}

// SnapshotFor returns the verified snapshot for one materialized skill.
func (p *MaterializationPlan) SnapshotFor(name string) (*SkillSnapshot, bool) {
	if p == nil {
		return nil, false
	}
	snapshot, ok := p.snapshots[name]
	return snapshot, ok
}

// Snapshots returns snapshots in deterministic skill-name order.
func (p *MaterializationPlan) Snapshots() []*SkillSnapshot {
	if p == nil {
		return nil
	}
	names := make([]string, 0, len(p.snapshots))
	for name := range p.snapshots {
		names = append(names, name)
	}
	sort.Strings(names)
	result := make([]*SkillSnapshot, 0, len(names))
	for _, name := range names {
		result = append(result, p.snapshots[name])
	}
	return result
}

// Skipped returns manual/workflow entries that were deliberately left to their
// owning manager. The returned slice is detached from the plan.
func (p *MaterializationPlan) Skipped() []DesiredSkill {
	if p == nil {
		return nil
	}
	return append([]DesiredSkill(nil), p.skipped...)
}

// Verify detects any content, mode, path, or symlink-target change in every
// snapshot before a later placement operation consumes it.
func (p *MaterializationPlan) Verify() error {
	if p == nil {
		return materializationError("verify", "nil materialization plan", nil)
	}
	for _, snapshot := range p.Snapshots() {
		if err := snapshot.Verify(); err != nil {
			return sanitizeOwnedStageError(err, p.root, p.limits.MaxDiagnosticBytes)
		}
	}
	return nil
}

// Cleanup is idempotent.  A cleanup error is returned consistently on every
// subsequent call, and no second removal is attempted.
func (p *MaterializationPlan) Cleanup() error {
	if p == nil {
		return nil
	}
	p.cleanupMu.Lock()
	defer p.cleanupMu.Unlock()
	if p.cleanedFlag.Load() {
		return p.cleanupErr
	}
	// Publish the terminal lifecycle state before removal so Verify cannot
	// mistake a concurrently recreated path for the original snapshot.
	p.cleanedFlag.Store(true)
	if p.cleanupRoot != "" {
		p.cleanupErr = sanitizeOwnedStageError(os.RemoveAll(p.cleanupRoot), p.cleanupRoot, p.limits.MaxDiagnosticBytes)
	}
	return p.cleanupErr
}

// TreeHash is the reconciler-owned digest representation.  Algorithm is
// always tree-sha256-v3 for hashes computed now; tree-sha256-v2 appears only
// in provenance and evidence recorded by earlier releases.
type TreeHash struct {
	Algorithm string `json:"algorithm"`
	Digest    string `json:"digest"`
}

// SkillSnapshot is one verified staged tree.  Path remains inside the plan's
// isolated Codex target and is valid until the owning plan is cleaned up.
type SkillSnapshot struct {
	Skill DesiredSkill
	Path  string
	Hash  TreeHash

	plan      *MaterializationPlan
	stageRoot string
	limits    MaterializerLimits
}

// Verify rewalks the tree without following symlinks and compares its current
// digest and bounds to the captured digest.
func (s *SkillSnapshot) Verify() error {
	if s == nil {
		return materializationError("verify", "nil skill snapshot", nil)
	}
	if s.plan != nil && s.plan.cleaned() {
		return s.sanitizeError(materializationError(safeSkillName(s.Skill.Name), "snapshot has been cleaned up", nil))
	}
	if err := validateSnapshotPath(s.stageRoot, s.Path); err != nil {
		return s.sanitizeError(err)
	}
	expected := filepath.Join(s.stageRoot, ".agents", "skills", s.Skill.Name)
	if filepath.Clean(s.Path) != filepath.Clean(expected) {
		return s.sanitizeError(materializationError(safeSkillName(s.Skill.Name), "snapshot path is not the requested staged path", nil))
	}
	digest, err := hashSkillTree(s.Path, s.limits)
	if err != nil {
		return s.sanitizeError(fmt.Errorf("verify %s: %w", safeSkillName(s.Skill.Name), err))
	}
	if digest != s.Hash {
		return s.sanitizeError(materializationError(safeSkillName(s.Skill.Name), "staged snapshot content changed", nil))
	}
	return nil
}

func (s *SkillSnapshot) sanitizeError(err error) error {
	if s == nil {
		return err
	}
	return sanitizeOwnedStageError(err, s.stageRoot, s.limits.MaxDiagnosticBytes)
}

// Cleanup delegates to the owning plan so callers can use either lifecycle
// handle without accidentally removing only part of the shared staging tree.
func (s *SkillSnapshot) Cleanup() error {
	if s == nil || s.plan == nil {
		return nil
	}
	return s.plan.Cleanup()
}

func (p *MaterializationPlan) cleaned() bool {
	if p == nil {
		return true
	}
	return p.cleanedFlag.Load()
}

func validateSnapshotPath(stageRoot, skillPath string) error {
	if stageRoot == "" || skillPath == "" || !filepath.IsAbs(stageRoot) || !filepath.IsAbs(skillPath) {
		return materializationError("verify", "snapshot path is not absolute", nil)
	}
	if !pathWithin(stageRoot, skillPath) {
		return materializationError("verify", "snapshot path escapes staging root", nil)
	}
	if err := validateNoSymlinkPath(stageRoot, skillPath); err != nil {
		return err
	}
	info, err := os.Lstat(skillPath)
	if err != nil {
		return materializationError("verify", "snapshot path is missing", err)
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return materializationError("verify", "snapshot path is not a real directory", nil)
	}
	return nil
}

func locateStagedSkill(root, name string) (string, error) {
	if name == "" || !isPortableName(name) {
		return "", materializationError("staging", "skill name is not portable", nil)
	}
	codexRoot := filepath.Join(root, ".agents")
	skillsRoot := filepath.Join(codexRoot, "skills")
	if err := validateNoSymlinkPath(root, skillsRoot); err != nil {
		return "", err
	}
	for label, path := range map[string]string{"Codex home": codexRoot, "Codex skills root": skillsRoot} {
		info, err := os.Lstat(path)
		if err != nil {
			return "", materializationError("staging", label+" is missing", err)
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return "", materializationError("staging", label+" is malformed", nil)
		}
	}
	expected := filepath.Join(skillsRoot, name)
	if !pathWithin(root, expected) {
		return "", materializationError("staging", "skill path escapes staging root", nil)
	}

	info, err := os.Lstat(expected)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", materializationError("staging", "Skills CLI did not materialize the requested skill", nil)
		}
		return "", materializationError("staging", "staged skill disappeared", err)
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", materializationError("staging", "staged skill must be a real directory", nil)
	}
	return expected, nil
}

// HashSkillTree computes the current tree-sha256-v3 digest.  It rejects
// malformed trees and symlink escapes, and never follows a symlink while
// walking.
func HashSkillTree(root string) (TreeHash, error) {
	return hashSkillTree(root, MaterializerLimits{})
}

func hashSkillTree(root string, limits MaterializerLimits) (TreeHash, error) {
	digests, err := hashSkillTreeDigests(root, limits)
	return digests.current, err
}

// hashSkillTreeAs computes the digest a recorded hash was made with, so
// evidence written before tree-sha256-v3 (quarantine manifests, recovery
// journals) can still be proven against the tree it describes.
func hashSkillTreeAs(root, algorithm string) (TreeHash, error) {
	digests, err := hashSkillTreeDigests(root, MaterializerLimits{})
	if err != nil {
		return TreeHash{}, err
	}
	switch algorithm {
	case TreeHashAlgorithmSHA256V3:
		return digests.current, nil
	case TreeHashAlgorithmSHA256V2:
		return digests.legacy, nil
	default:
		return TreeHash{}, materializationError("tree", "tree hash algorithm is unsupported", nil)
	}
}

// treeDigests holds both digests of one walk, so a legacy match always pairs
// with the current digest of the very same bytes.
type treeDigests struct {
	current TreeHash
	legacy  TreeHash
}

// hashSkillTreeDigests walks the tree once and feeds two digests.
//
// tree-sha256-v3 (current) is a host-independent identity: directories, paths
// (as UTF-16-ordered slash paths), file bytes, and symlink targets. It omits
// the executable bit, which Windows cannot represent and Git for Windows does
// not check out, so a committed placement hashes the same on every host. Its
// first field names the algorithm, so no v3 digest can equal a v2 digest.
//
// tree-sha256-v2 (legacy) additionally records each file's executable bit. It
// is computed only to recognize provenance and evidence written by earlier
// releases; nothing new is recorded with it.
func hashSkillTreeDigests(root string, limits MaterializerLimits) (treeDigests, error) {
	limits = normalizedLimits(limits)
	if err := validateStagingTreeRoot(root); err != nil {
		return treeDigests{}, err
	}
	current, legacy := sha256.New(), sha256.New()
	updateHashField(current, TreeHashAlgorithmSHA256V3)
	stats := treeStats{}
	if err := hashPathInto(treeHashWriters{current: current, legacy: legacy}, root, ".", root, 0, limits, &stats); err != nil {
		return treeDigests{}, err
	}
	return treeDigests{
		current: TreeHash{Algorithm: TreeHashAlgorithmSHA256V3, Digest: hex.EncodeToString(current.Sum(nil))},
		legacy:  TreeHash{Algorithm: TreeHashAlgorithmSHA256V2, Digest: hex.EncodeToString(legacy.Sum(nil))},
	}, nil
}

type treeHashWriters struct {
	current io.Writer
	legacy  io.Writer
}

// field feeds a value both algorithms record.
func (w treeHashWriters) field(value any) {
	updateHashField(w.current, value)
	updateHashField(w.legacy, value)
}

type treeStats struct {
	bytes   int64
	entries int
}

func hashPathInto(hash treeHashWriters, path, relative, root string, depth int, limits MaterializerLimits, stats *treeStats) error {
	info, err := os.Lstat(path)
	if err != nil {
		return materializationError("tree", "staged entry is unreadable", err)
	}
	if depth > limits.MaxTreeDepth {
		return materializationError("tree", "staged path depth exceeded its bound", nil)
	}
	if relative != "." {
		stats.entries++
		if stats.entries > limits.MaxTreeEntries {
			return materializationError("tree", "staged entry count exceeded its bound", nil)
		}
	}
	portable := filepath.ToSlash(relative)
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(path)
		if err != nil {
			return materializationError("tree", "staged symlink target is unreadable", err)
		}
		if err := validateSymlinkTarget(path, target, root); err != nil {
			return err
		}
		hash.field("symlink")
		hash.field(portable)
		hash.field(target)
		return nil
	}
	if info.Mode().IsRegular() {
		hash.field("file")
		hash.field(portable)
		if info.Mode().Perm()&0o111 == 0 {
			updateHashField(hash.legacy, "non-executable")
		} else {
			updateHashField(hash.legacy, "executable")
		}
		content, err := readBoundedFile(path, limits.MaxTreeBytes-stats.bytes)
		if err != nil {
			return err
		}
		if err := addTreeBytes(stats, int64(len(content)), limits); err != nil {
			return err
		}
		hash.field(content)
		return nil
	}
	if !info.IsDir() {
		return materializationError("tree", "staged tree contains an unsupported entry type", nil)
	}
	hash.field("directory")
	hash.field(portable)
	entries, err := os.ReadDir(path)
	if err != nil {
		return materializationError("tree", "staged directory is unreadable", err)
	}
	sort.Slice(entries, func(i, j int) bool { return compareUTF16(entries[i].Name(), entries[j].Name()) < 0 })
	for _, entry := range entries {
		child := filepath.Join(path, entry.Name())
		if !pathWithin(root, child) {
			return materializationError("tree", "staged entry escapes the skill tree", nil)
		}
		if err := hashPathInto(hash, child, filepath.Join(relative, entry.Name()), root, depth+1, limits, stats); err != nil {
			return err
		}
	}
	return nil
}

func readBoundedFile(path string, remaining int64) ([]byte, error) {
	if remaining < 0 {
		return nil, materializationError("tree", "staged tree bytes exceeded their bound", nil)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, materializationError("tree", "staged file is unreadable", err)
	}
	defer file.Close()
	readLimit := remaining
	if remaining < int64(^uint64(0)>>1) {
		readLimit++
	}
	reader := io.LimitReader(file, readLimit)
	content, err := io.ReadAll(reader)
	if err != nil {
		return nil, materializationError("tree", "staged file could not be read", err)
	}
	if int64(len(content)) > remaining {
		return nil, materializationError("tree", "staged tree bytes exceeded their bound", nil)
	}
	return content, nil
}

func addTreeBytes(stats *treeStats, count int64, limits MaterializerLimits) error {
	if count < 0 || stats.bytes > limits.MaxTreeBytes-count {
		return materializationError("tree", "staged tree bytes exceeded their bound", nil)
	}
	stats.bytes += count
	return nil
}

func updateHashField(hash io.Writer, value any) {
	var data []byte
	switch typed := value.(type) {
	case string:
		data = []byte(typed)
	case []byte:
		data = typed
	default:
		data = []byte(fmt.Sprint(typed))
	}
	_, _ = io.WriteString(hash, strconv.Itoa(len(data)))
	_, _ = io.WriteString(hash, ":")
	_, _ = hash.Write(data)
}

func validateStagingTreeRoot(root string) error {
	if root == "" || !filepath.IsAbs(root) {
		return materializationError("tree", "skill tree root must be an absolute path", nil)
	}
	info, err := os.Lstat(root)
	if err != nil {
		return materializationError("tree", "skill tree root is missing", err)
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return materializationError("tree", "skill tree root must be a real directory", nil)
	}
	return nil
}

func validateSymlinkTarget(linkPath, target, root string) error {
	return validateSymlinkChain(linkPath, target, root, make(map[string]struct{}))
}

func validateSymlinkChain(linkPath, target, root string, seen map[string]struct{}) error {
	if target == "" {
		return materializationError("tree", "staged symlink target is empty", nil)
	}
	if isAnyAbsolutePath(target) {
		return materializationError("tree", "absolute staged symlink targets are not allowed", nil)
	}
	linkPath = filepath.Clean(linkPath)
	if _, ok := seen[linkPath]; ok {
		return materializationError("tree", "staged symlink cycle is not allowed", nil)
	}
	seen[linkPath] = struct{}{}
	resolved, err := resolveSymlinkTargetPath(linkPath, target, root)
	if err != nil {
		return err
	}
	// Every existing component before the final target must be a real
	// directory. The final entry may be a symlink, in which case inspect its
	// raw target recursively without following it for hashing.
	if err := validateSymlinkParents(root, resolved); err != nil {
		return fmt.Errorf("validate symlink %s: %w", filepath.Base(linkPath), err)
	}
	info, err := os.Lstat(resolved)
	if err != nil {
		return materializationError("tree", "staged symlink target is missing", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return nil
	}
	next, err := os.Readlink(resolved)
	if err != nil {
		return materializationError("tree", "staged symlink target is unreadable", err)
	}
	return validateSymlinkChain(resolved, next, root, seen)
}

func resolveSymlinkTargetPath(linkPath, target, root string) (string, error) {
	current := filepath.Dir(linkPath)
	if !pathWithin(root, current) {
		return "", materializationError("tree", "staged symlink escapes the skill tree", nil)
	}
	if filepath.Separator == '\\' {
		target = strings.ReplaceAll(target, "/", `\`)
	}
	parts := strings.Split(target, string(filepath.Separator))
	for index, component := range parts {
		if component == "" {
			continue
		}
		if component == "." {
			continue
		}
		if component == ".." {
			current = filepath.Dir(current)
			if !pathWithin(root, current) {
				return "", materializationError("tree", "staged symlink escapes the skill tree", nil)
			}
			continue
		}
		next := filepath.Join(current, component)
		if !pathWithin(root, next) {
			return "", materializationError("tree", "staged symlink escapes the skill tree", nil)
		}
		info, err := os.Lstat(next)
		if err != nil {
			return "", materializationError("tree", "staged symlink target is missing", err)
		}
		if hasSymlinkTargetComponentAfter(parts, index) {
			if info.Mode()&os.ModeSymlink != 0 {
				return "", materializationError("tree", "staged symlink target traverses a symlink", nil)
			}
			if !info.IsDir() {
				return "", materializationError("tree", "staged symlink target ancestor is not a directory", nil)
			}
		}
		current = next
	}
	return filepath.Clean(current), nil
}

func hasSymlinkTargetComponentAfter(parts []string, index int) bool {
	for _, component := range parts[index+1:] {
		if component != "" {
			return true
		}
	}
	return false
}

func validateSymlinkParents(boundary, candidate string) error {
	if !pathWithin(boundary, candidate) {
		return materializationError("path", "path escapes its boundary", nil)
	}
	relative, err := filepath.Rel(boundary, candidate)
	if err != nil {
		return materializationError("path", "path relationship is unavailable", err)
	}
	if err := checkRealDirectory(boundary); err != nil {
		return err
	}
	if relative == "." {
		return nil
	}
	current := boundary
	components := strings.Split(relative, string(filepath.Separator))
	for index, component := range components {
		current = filepath.Join(current, component)
		info, err := os.Lstat(current)
		if err != nil {
			return materializationError("tree", "staged symlink target is missing", err)
		}
		if index < len(components)-1 {
			if info.Mode()&os.ModeSymlink != 0 {
				return materializationError("tree", "staged symlink target traverses a symlink", nil)
			}
			if !info.IsDir() {
				return materializationError("tree", "staged symlink target ancestor is not a directory", nil)
			}
		}
	}
	return nil
}

func isAnyAbsolutePath(value string) bool {
	if filepath.IsAbs(value) || strings.HasPrefix(value, `\`) || strings.HasPrefix(value, `/`) {
		return true
	}
	return len(value) >= 2 && ((value[0] >= 'A' && value[0] <= 'Z') || (value[0] >= 'a' && value[0] <= 'z')) && value[1] == ':'
}

func validateNoSymlinkPath(boundary, candidate string) error {
	if !pathWithin(boundary, candidate) {
		return materializationError("path", "path escapes its boundary", nil)
	}
	relative, err := filepath.Rel(boundary, candidate)
	if err != nil {
		return materializationError("path", "path relationship is unavailable", err)
	}
	current := boundary
	if err := checkRealDirectory(current); err != nil {
		return err
	}
	if relative == "." {
		return nil
	}
	for _, component := range strings.Split(relative, string(filepath.Separator)) {
		current = filepath.Join(current, component)
		info, err := os.Lstat(current)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				// Missing ancestors are allowed while the CLI is about to
				// create them; callers that need existence check the final path.
				return nil
			}
			return materializationError("path", "path ancestor is unreadable", err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return materializationError("path", "path traverses a symlink", nil)
		}
		if component != filepath.Base(candidate) && !info.IsDir() {
			return materializationError("path", "path ancestor is not a directory", nil)
		}
	}
	return nil
}

func checkRealDirectory(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return materializationError("path", "path boundary is unreadable", err)
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return materializationError("path", "path boundary is not a real directory", nil)
	}
	return nil
}

func pathWithin(parent, candidate string) bool {
	if !filepath.IsAbs(parent) || !filepath.IsAbs(candidate) {
		return false
	}
	relative, err := filepath.Rel(filepath.Clean(parent), filepath.Clean(candidate))
	if err != nil {
		return false
	}
	return relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) && !filepath.IsAbs(relative))
}

func compareUTF16(left, right string) int {
	a, b := utf16.Encode([]rune(left)), utf16.Encode([]rune(right))
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}
	return 0
}

func normalizedLimits(limits MaterializerLimits) MaterializerLimits {
	if limits.CommandTimeout <= 0 {
		limits.CommandTimeout = defaultMaterializeTimeout
	}
	if limits.MaxStdoutBytes <= 0 {
		limits.MaxStdoutBytes = defaultMaxStdoutBytes
	}
	if limits.MaxStderrBytes <= 0 {
		limits.MaxStderrBytes = defaultMaxStderrBytes
	}
	if limits.MaxTreeBytes <= 0 {
		limits.MaxTreeBytes = defaultMaxTreeBytes
	}
	if limits.MaxTreeEntries <= 0 {
		limits.MaxTreeEntries = defaultMaxTreeEntries
	}
	if limits.MaxTreeDepth <= 0 {
		limits.MaxTreeDepth = defaultMaxTreeDepth
	}
	if limits.MaxDiagnosticBytes <= 0 {
		limits.MaxDiagnosticBytes = defaultMaxDiagnostic
	}
	return limits
}

type boundedExecRunner struct {
	limits MaterializerLimits
}

const boundedExecWaitDelay = 250 * time.Millisecond
const processTreeCleanupBudget = 2 * time.Second

var errProcessTreeActive = errors.New("process tree termination could not be verified; staging retained")

func (r boundedExecRunner) Run(ctx context.Context, command string, args []string, env []string) (ProcessResult, error) {
	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Env = env
	cmd.Stdin = nil
	// Pipe waiting and process-tree lifetime are independent bounds. Even on
	// successful parent exit, all contained descendants stop before Run returns.
	cmd.WaitDelay = boundedExecWaitDelay
	var stdout, stderr boundedBuffer
	stdout.limit = r.limits.MaxStdoutBytes
	stderr.limit = r.limits.MaxStderrBytes
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	tree, err := prepareProcessTree(cmd)
	if err != nil {
		return ProcessResult{}, err
	}
	defer tree.close()
	if err := cmd.Start(); err != nil {
		return ProcessResult{}, err
	}
	if err := tree.started(); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		if stopErr := tree.finish(); stopErr != nil {
			return ProcessResult{}, stopErr
		}
		return ProcessResult{}, err
	}
	waitErr := cmd.Wait()
	if err := tree.finish(); err != nil {
		return ProcessResult{}, err
	}
	result := ProcessResult{Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}
	if stdout.exceeded {
		return result, materializationError("process", "stdout exceeded its bound", nil)
	}
	if stderr.exceeded {
		return result, materializationError("process", "stderr exceeded its bound", nil)
	}
	if waitErr == nil {
		return result, nil
	}
	if exitError, ok := waitErr.(*exec.ExitError); ok {
		result.ExitCode = exitError.ExitCode()
	}
	return result, waitErr
}

type boundedBuffer struct {
	buffer   bytes.Buffer
	limit    int64
	exceeded bool
}

func (b *boundedBuffer) Write(data []byte) (int, error) {
	if b.limit < 0 {
		b.exceeded = true
		return len(data), nil
	}
	remaining := b.limit - int64(b.buffer.Len())
	if remaining <= 0 {
		b.exceeded = len(data) > 0
		return len(data), nil
	}
	if int64(len(data)) > remaining {
		_, _ = b.buffer.Write(data[:remaining])
		b.exceeded = true
		return len(data), nil
	}
	_, _ = b.buffer.Write(data)
	return len(data), nil
}

func (b *boundedBuffer) Bytes() []byte {
	return b.buffer.Bytes()
}

var (
	urlDiagnosticPattern    = regexp.MustCompile(`(?i)\b(https?|ssh|git)://[^\s<>"']+`)
	credentialPattern       = regexp.MustCompile(`(?i)\b(?:authorization|bearer|token|access[_-]?token|password|passwd|secret|api[_-]?key)\b(?:\s*[:=]\s*|\s+)(?:bearer\s+)?[^\s,;]+`)
	credentialPrefixPattern = regexp.MustCompile(`(?i)\b(?:ghp_|github_pat_|glpat-|xox[baprs]-|sk-)[A-Za-z0-9._~+/=-]+`)
)

func (m *Materializer) diagnosticErrorAt(root, scope, message string, processErr error, result ProcessResult) error {
	if errors.Is(processErr, errProcessTreeActive) {
		return errProcessTreeActive
	}
	parts := make([]string, 0, 2)
	if scope != "" {
		parts = append(parts, scope)
	}
	parts = append(parts, message)
	if processErr != nil {
		parts = append(parts, processErr.Error())
	}
	if output := diagnosticText(result); output != "" {
		parts = append(parts, output)
	}
	return errors.New(sanitizeOwnedStageDiagnostic(strings.Join(parts, ": "), root, m.limits.MaxDiagnosticBytes))
}

func diagnosticText(result ProcessResult) string {
	parts := make([]string, 0, 2)
	if len(result.Stderr) > 0 {
		parts = append(parts, string(result.Stderr))
	}
	if len(result.Stdout) > 0 {
		parts = append(parts, string(result.Stdout))
	}
	return strings.Join(parts, " ")
}

func redactDiagnostic(value string, limit int) string {
	value = urlDiagnosticPattern.ReplaceAllStringFunc(value, func(candidate string) string {
		parsed, err := parseDiagnosticURL(candidate)
		if err != nil {
			return "<redacted-url>"
		}
		return parsed
	})
	value = credentialPattern.ReplaceAllString(value, "<redacted-secret>")
	value = credentialPrefixPattern.ReplaceAllString(value, "<redacted-token>")
	return truncateDiagnostic(value, limit)
}

func parseDiagnosticURL(value string) (string, error) {
	colon := strings.IndexByte(value, ':')
	if colon <= 0 {
		return "", errors.New("not a URL")
	}
	scheme := value[:colon]
	rest := value[colon+1:]
	if !strings.HasPrefix(rest, "//") {
		return scheme + "://<redacted-url>", nil
	}
	rest = strings.TrimPrefix(rest, "//")
	end := len(rest)
	for index, character := range rest {
		if character == '/' || character == '?' || character == '#' {
			end = index
			break
		}
	}
	host := rest[:end]
	if at := strings.LastIndexByte(host, '@'); at >= 0 {
		host = host[at+1:]
	}
	path := ""
	if end < len(rest) && rest[end] == '/' {
		pathEnd := len(rest)
		if query := strings.IndexAny(rest[end:], "?#"); query >= 0 {
			pathEnd = end + query
		}
		path = rest[end:pathEnd]
	}
	return scheme + "://" + host + path, nil
}

func truncateDiagnostic(value string, limit int) string {
	if limit <= 0 {
		limit = defaultMaxDiagnostic
	}
	data := []byte(value)
	if len(data) <= limit {
		return value
	}
	if limit <= len("...[truncated]") {
		return string(data[:limit])
	}
	return string(data[:limit-len("...[truncated]")]) + "...[truncated]"
}

func materializationError(scope, message string, cause error) error {
	return materializationErrorLimit(scope, message, cause, defaultMaxDiagnostic)
}

func materializationErrorLimit(scope, message string, cause error, limit int) error {
	parts := make([]string, 0, 2)
	if scope != "" {
		parts = append(parts, scope)
	}
	parts = append(parts, message)
	if cause != nil {
		parts = append(parts, cause.Error())
	}
	return errors.New(redactDiagnostic(strings.Join(parts, ": "), limit))
}

func (m *Materializer) error(scope, message string, cause error) error {
	return materializationErrorForRoot(scope, message, cause, "", m.limits.MaxDiagnosticBytes)
}

func (m *Materializer) errorAt(root, scope, message string, cause error) error {
	return materializationErrorForRoot(scope, message, cause, root, m.limits.MaxDiagnosticBytes)
}

func (m *Materializer) sanitizeError(err error, root string) error {
	return sanitizeOwnedStageError(err, root, m.limits.MaxDiagnosticBytes)
}

func materializationErrorForRoot(scope, message string, cause error, root string, limit int) error {
	parts := make([]string, 0, 2)
	if scope != "" {
		parts = append(parts, scope)
	}
	parts = append(parts, message)
	if cause != nil {
		parts = append(parts, cause.Error())
	}
	return errors.New(sanitizeOwnedStageDiagnostic(strings.Join(parts, ": "), root, limit))
}

func sanitizeOwnedStageError(err error, root string, limit int) error {
	if err == nil {
		return nil
	}
	return errors.New(sanitizeOwnedStageDiagnostic(err.Error(), root, limit))
}

func sanitizeOwnedStageDiagnostic(value, root string, limit int) string {
	return redactDiagnostic(redactOwnedStagePaths(value, root), limit)
}

var stagingRootPathPattern = regexp.MustCompile(`(?i)sjskills-materialize-[A-Za-z0-9._-]*`)

func redactOwnedStagePaths(value, root string) string {
	for _, variant := range stageRootVariants(root) {
		pattern := regexp.MustCompile(`(?i)` + regexp.QuoteMeta(variant))
		value = pattern.ReplaceAllString(value, "<staging-root>")
	}
	return stagingRootPathPattern.ReplaceAllString(value, "<staging-root>")
}

func stageRootVariants(root string) []string {
	if root == "" {
		return nil
	}
	seen := make(map[string]struct{}, 10)
	add := func(value string) {
		if value != "" {
			seen[value] = struct{}{}
		}
	}
	add(root)
	add(filepath.Clean(root))
	add(filepath.ToSlash(root))
	add(filepath.FromSlash(root))
	add(strings.ReplaceAll(root, "/", `\`))
	add(strings.ReplaceAll(root, `\`, "/"))
	baseVariants := make([]string, 0, len(seen))
	for value := range seen {
		baseVariants = append(baseVariants, value)
	}
	for _, value := range baseVariants {
		add(strings.ReplaceAll(value, `\`, `\\`))
	}
	variants := make([]string, 0, len(seen))
	for value := range seen {
		variants = append(variants, value)
	}
	sort.Slice(variants, func(i, j int) bool {
		if len(variants[i]) != len(variants[j]) {
			return len(variants[i]) > len(variants[j])
		}
		return variants[i] < variants[j]
	})
	return variants
}

func safeSkillName(name string) string {
	if name == "" {
		return "skill"
	}
	if isPortableName(name) {
		return name
	}
	return "skill"
}
