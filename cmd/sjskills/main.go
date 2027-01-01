package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/alecthomas/kong"
	"github.com/sjunepark/agent-scripts/internal/sjskills"
)

type cli struct {
	NoStatusCheck bool `name:"no-status-check" help:"Skip CLI-version and skill-status inspection, refresh, and cache writes."`
	JSON          bool `name:"json" help:"Emit one JSON result document."`
	Version       bool `name:"version" help:"Print the sjskills version."`

	Sync     syncCommand     `cmd:"" help:"Reconcile all configured projects and global skills."`
	Status   statusCommand   `cmd:"" default:"1" help:"Report CLI version, project, and global skill status (default)."`
	Init     initCommand     `cmd:"" help:"Create a project manifest without overwriting one."`
	Profiles profilesCommand `cmd:"" help:"List profiles available for project or global selection."`
	Plan     planCommand     `cmd:"" help:"Resolve desired state and verified expected content without changing managed roots."`
	Apply    applyCommand    `cmd:"" help:"Apply verified changes with recoverable quarantine for displaced skills."`
	Restore  restoreCommand  `cmd:"" help:"Restore a committed project or global quarantine without overwriting managed placements."`
}

type initCommand struct {
	Profiles []string `arg:"" name:"profile" optional:"" help:"One or more project profiles."`
}

type profilesCommand struct{}
type statusCommand struct{}

func (c *statusCommand) Run(ctx *commandContext) error {
	ctx.application.envelope = ctx.application.status(ctx.context)
	return nil
}

type planCommand struct {
	Global   bool `name:"global" help:"Resolve the baseline plus profiles from ~/.config/sjskills/local.toml."`
	Override bool `help:"Also preview unowned direct copies and extra links. Central skills already take precedence."`
}

type applyCommand struct {
	Global             bool   `name:"global" help:"Apply the baseline plus profiles from ~/.config/sjskills/local.toml."`
	Override           bool   `help:"Also quarantine unowned direct copies and extra links. Central skills already take precedence."`
	Yes                bool   `name:"yes" help:"Apply without prompting for confirmation."`
	ApprovedPlan       string `name:"approved-plan" type:"path" help:"Reviewed JSON plan artifact required for global apply."`
	ApprovedPlanSHA256 string `name:"approved-plan-sha256" help:"Approved SHA-256 of the reviewed global plan artifact."`
}

type restoreCommand struct {
	ID     string `arg:"" name:"quarantine-id" help:"Manifest-backed quarantine identifier."`
	Global bool   `name:"global" help:"Restore a global quarantine."`
	Yes    bool   `name:"yes" help:"Restore without prompting for confirmation."`
}

type commandContext struct {
	application *application
	context     context.Context
}

func (c *initCommand) Run(ctx *commandContext) error {
	ctx.application.envelope = ctx.application.init(ctx.context, c.Profiles)
	return nil
}

func (c *profilesCommand) Run(ctx *commandContext) error {
	ctx.application.envelope = ctx.application.profiles(ctx.context)
	return nil
}

func (c *planCommand) Run(ctx *commandContext) error {
	ctx.application.override = c.Override
	ctx.application.envelope = ctx.application.plan(ctx.context, c.Global)
	return nil
}

func (c *applyCommand) Run(ctx *commandContext) error {
	ctx.application.override = c.Override
	ctx.application.envelope = ctx.application.applyApproved(ctx.context, c.Global, c.Yes, c.ApprovedPlan, c.ApprovedPlanSHA256)
	return nil
}

func (c *restoreCommand) Run(ctx *commandContext) error {
	ctx.application.envelope = ctx.application.restoreScoped(ctx.context, c.ID, c.Global, c.Yes)
	return nil
}

type application struct {
	registries          registryLoader
	registryLoaded      bool
	registryValue       sjskills.PublishedRegistry
	registryErr         error
	noStatusCheck       bool
	override            bool
	statusSnapshot      *commandStatusSnapshot
	cliStatusService    *sjskills.CLIStatusService
	statusService       *sjskills.StatusService
	directory           string
	syncRoot            string // Exact project requested by discovery, never an ancestor.
	homeDirectory       func() (string, error)
	envelope            sjskills.Envelope
	jsonMode            bool
	input               io.Reader
	promptOutput        io.Writer
	materialize         materializeFunc
	verifyMaterialized  materializationVerifyFunc
	cleanupMaterialized materializationCleanupFunc
	translateProject    projectTranslationFunc
	translateGlobal     globalTranslationFunc
	applyProject        projectApplyFunc
	applyGlobal         globalApplyFunc
	restoreProject      projectRestoreFunc
	restoreGlobal       globalRestoreFunc
}

// materializeFunc is the one process and temporary-state seam owned by the
// CLI. It deliberately mirrors Materializer.Materialize so the lifecycle can
// retain one verified snapshot session until planning has copied its hashes.
type materializeFunc func(context.Context, []sjskills.DesiredSkill) (*sjskills.MaterializationPlan, error)

type materializationVerifyFunc func(*sjskills.MaterializationPlan) error

type materializationCleanupFunc func(*sjskills.MaterializationPlan) error

// projectTranslationFunc keeps the pure project-to-plan boundary injectable
// for lifecycle tests without introducing a second plan model.
type projectTranslationFunc func(sjskills.Plan, sjskills.ProjectClassification) (sjskills.Plan, error)

type globalTranslationFunc func(sjskills.Plan, sjskills.GlobalClassification) (sjskills.Plan, error)

type projectApplyFunc func(context.Context, *sjskills.ProjectApplySession, sjskills.ApplyDeps) (sjskills.ApplyResult, error)

type globalApplyFunc func(context.Context, *sjskills.GlobalApplySession, sjskills.ApplyDeps) (sjskills.ApplyResult, error)

type projectRestoreFunc func(context.Context, sjskills.DerivedLayout, string, sjskills.ApplyDeps) (sjskills.RestoreResult, error)

type globalRestoreFunc func(context.Context, sjskills.GlobalLayout, string, sjskills.ApplyDeps) (sjskills.RestoreResult, error)

// productionMaterialize keeps primary plan/apply preparation lazy. Ancillary
// checks use the same materializer through StatusService.
func (a *application) productionMaterialize(ctx context.Context, skills []sjskills.DesiredSkill) (*sjskills.MaterializationPlan, error) {
	return sjskills.NewMaterializer(sjskills.MaterializerConfig{UseCache: !a.noStatusCheck}).Materialize(ctx, skills)
}

// registryLoader is implemented by sjskills.RegistrySource. Each command
// chooses its freshness policy; see the RegistrySource methods.
type registryLoader interface {
	Resolve(context.Context) (sjskills.PublishedRegistry, error)
	At(context.Context, string) (sjskills.PublishedRegistry, error)
	ForStatus(context.Context) (sjskills.PublishedRegistry, error)
	ForSelection(context.Context) (sjskills.PublishedRegistry, error)
}

// defaultRegistries serves applications constructed directly by tests.
// Production always injects a RegistrySource in executeWithInput.
var defaultRegistries registryLoader

// registry loads the registry at most once per invocation, so preparation,
// the status snapshot, and incidental notices all read the same desired state.
// The first caller's load policy wins.
func (a *application) registry(ctx context.Context, load func(registryLoader, context.Context) (sjskills.PublishedRegistry, error)) (sjskills.PublishedRegistry, error) {
	if !a.registryLoaded {
		registries := a.registries
		if registries == nil {
			registries = defaultRegistries
		}
		if registries == nil {
			a.registryErr = errors.New("skill registry source is not configured")
		} else {
			if ctx == nil {
				ctx = context.Background()
			}
			a.registryValue, a.registryErr = load(registries, ctx)
		}
		a.registryLoaded = true
	}
	return a.registryValue, a.registryErr
}

func registryAt(commit string) func(registryLoader, context.Context) (sjskills.PublishedRegistry, error) {
	return func(registries registryLoader, ctx context.Context) (sjskills.PublishedRegistry, error) {
		return registries.At(ctx, commit)
	}
}

// registryFailure keeps an invalid or unsupported published registry distinct
// from a registry that could not be reached.
func (a *application) registryFailure(operation sjskills.CommandOperation, err error) sjskills.Envelope {
	var issue *sjskills.Issue
	var validation *sjskills.ValidationErrors
	if errors.As(err, &issue) && issue.Code == sjskills.IssueReconciliationConflict {
		return a.conflict(operation, err)
	}
	if errors.As(err, &issue) || errors.As(err, &validation) {
		return a.invalid(operation, err)
	}
	return a.unavailable(operation, err)
}

// registryWarnings labels a cached registry used after a failed refresh.
func registryWarnings(published sjskills.PublishedRegistry, now time.Time) []sjskills.Warning {
	if !published.Stale {
		return nil
	}
	return []sjskills.Warning{{Code: "registry-stale", Message: fmt.Sprintf(
		"using cached skill registry at %s resolved %s ago; refresh failed: %s",
		published.Commit[:12], statusAge(now.Sub(published.ResolvedAt)), published.StaleReason)}}
}

func (a *application) base(operation sjskills.CommandOperation) sjskills.Envelope {
	return sjskills.Envelope{
		Operation: operation,
		Result:    sjskills.ResultSuccess,
		Warnings:  []sjskills.Warning{},
		Evidence:  []sjskills.Evidence{},
	}
}

func (a *application) invalid(operation sjskills.CommandOperation, err error) sjskills.Envelope {
	envelope := a.base(operation)
	envelope.Result = sjskills.ResultInvalid
	envelope.Error = issueFromError(err, sjskills.IssueMalformedInput)
	return envelope
}

func (a *application) unavailable(operation sjskills.CommandOperation, err error) sjskills.Envelope {
	envelope := a.base(operation)
	envelope.Result = sjskills.ResultUnavailable
	envelope.Error = issueFromError(err, sjskills.IssueUnavailable)
	return envelope
}

func (a *application) conflict(operation sjskills.CommandOperation, err error) sjskills.Envelope {
	envelope := a.base(operation)
	envelope.Result = sjskills.ResultConflict
	envelope.Error = issueFromError(err, sjskills.IssueAlreadyExists)
	return envelope
}

func (a *application) profiles(ctx context.Context) sjskills.Envelope {
	envelope := a.base(sjskills.CommandOperationProfiles)
	published, err := a.registry(ctx, registryLoader.ForSelection)
	if err != nil {
		return a.registryFailure(sjskills.CommandOperationProfiles, err)
	}
	registry := published.Registry
	profiles := make([]string, 0, len(registry.Profiles))
	for name := range registry.Profiles {
		profiles = append(profiles, name)
	}
	sort.Strings(profiles)
	for _, name := range profiles {
		envelope.Profiles = append(envelope.Profiles, sjskills.ProfileInfo{Name: name, Access: registry.Profiles[name].Access.Effective(), Count: len(registry.Profiles[name].Skills)})
	}
	envelope.Evidence = append(envelope.Evidence, published.Evidence())
	envelope.Warnings = append(envelope.Warnings, registryWarnings(published, time.Now())...)
	return envelope
}

func (a *application) init(ctx context.Context, profileNames []string) sjskills.Envelope {
	envelope := a.base(sjskills.CommandOperationInit)
	published, err := a.registry(ctx, registryLoader.ForSelection)
	if err != nil {
		return a.registryFailure(sjskills.CommandOperationInit, err)
	}
	registry := published.Registry
	if len(profileNames) == 0 {
		return a.invalid(sjskills.CommandOperationInit, &sjskills.Issue{Code: sjskills.IssueEmptySelection, Path: "init.profile", Message: "at least one profile is required"})
	}
	profileNames = append([]string(nil), profileNames...)
	sort.Strings(profileNames)
	for index := 1; index < len(profileNames); index++ {
		if profileNames[index] == profileNames[index-1] {
			return a.invalid(sjskills.CommandOperationInit, &sjskills.Issue{Code: sjskills.IssueDuplicate, Path: "init.profile", Message: fmt.Sprintf("duplicate profile %q", profileNames[index])})
		}
	}
	manifest := sjskills.Manifest{Version: sjskills.ManifestVersion, Profiles: profileNames}
	if err := sjskills.ValidateManifest(registry, manifest); err != nil {
		return a.invalid(sjskills.CommandOperationInit, err)
	}
	manifestPath := filepath.Join(a.directory, sjskills.ManifestFileName)
	content := renderManifest(manifest)
	file, err := os.OpenFile(manifestPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return a.conflict(sjskills.CommandOperationInit, &sjskills.Issue{Code: sjskills.IssueAlreadyExists, Path: manifestPath, Message: "manifest already exists; refusing to overwrite"})
		}
		return a.unavailable(sjskills.CommandOperationInit, fmt.Errorf("create manifest: %w", err))
	}
	cleanup := func(primary error) sjskills.Envelope {
		_ = file.Close()
		_ = os.Remove(manifestPath)
		return a.unavailable(sjskills.CommandOperationInit, primary)
	}
	if written, writeErr := file.WriteString(content); writeErr != nil || written != len(content) {
		if writeErr == nil {
			writeErr = io.ErrShortWrite
		}
		return cleanup(fmt.Errorf("write manifest: %w", writeErr))
	}
	if syncErr := file.Sync(); syncErr != nil {
		return cleanup(fmt.Errorf("sync manifest: %w", syncErr))
	}
	if closeErr := file.Close(); closeErr != nil {
		_ = os.Remove(manifestPath)
		return a.unavailable(sjskills.CommandOperationInit, fmt.Errorf("close manifest: %w", closeErr))
	}
	envelope.Path = manifestPath
	envelope.Evidence = append(envelope.Evidence, published.Evidence(), sjskills.Evidence{Kind: "manifest", Detail: fmt.Sprintf("created %s", manifestPath)})
	envelope.Warnings = append(envelope.Warnings, registryWarnings(published, time.Now())...)
	return envelope
}

type preparedPlan struct {
	registry     sjskills.Evidence
	observedAt   time.Time
	envelope     sjskills.Envelope
	plan         sjskills.Plan
	materialized *sjskills.MaterializationPlan
	snapshots    []*sjskills.SkillSnapshot
	expected     map[string]sjskills.TreeHash
	project      *sjskills.ProjectApplySession
	global       *sjskills.GlobalApplySession
	cleanup      materializationCleanupFunc
	cleaned      bool
	verified     bool
}

func (a *application) plan(ctx context.Context, global bool) sjskills.Envelope {
	prepared, envelope := a.prepare(ctx, global, sjskills.CommandOperationPlan, "")
	if prepared == nil {
		return envelope
	}
	return a.finishPrepared(prepared, envelope, "cleanup")
}

// prepare resolves the published registry afresh, or loads it at
// registryCommit when a reviewed plan recorded one.
func (a *application) prepare(ctx context.Context, global bool, operation sjskills.CommandOperation, registryCommit string) (*preparedPlan, sjskills.Envelope) {
	envelope := a.base(operation)
	load := registryLoader.Resolve
	if registryCommit != "" {
		load = registryAt(registryCommit)
	}
	published, err := a.registry(ctx, load)
	if err != nil {
		return nil, a.registryFailure(operation, err)
	}
	registry := published.Registry
	request := sjskills.ResolveRequest{Registry: registry, Global: global}
	var project *sjskills.ProjectRoot
	if !global {
		discovered, discoverErr := sjskills.DiscoverProjectRoot(a.directory)
		if discoverErr != nil {
			return nil, a.invalid(operation, discoverErr)
		}
		if a.syncRoot != "" && discovered.Root != a.syncRoot {
			return nil, a.invalid(operation, errors.New("discovered project root changed during sync"))
		}
		manifest, readErr := sjskills.ReadManifest(discovered.ManifestPath)
		if readErr != nil {
			if errors.Is(readErr, os.ErrNotExist) {
				return nil, a.invalid(operation, &sjskills.Issue{Code: sjskills.IssueManifestMissing, Path: discovered.ManifestPath, Message: "sjskills.toml was not found"})
			}
			return nil, a.invalid(operation, readErr)
		}
		request.Manifest = &manifest
		request.ProjectRoot = discovered.Root
		project = &discovered
		envelope.Path = discovered.ManifestPath
	}
	home, err := a.selectedGlobalHome()
	if err != nil {
		return nil, a.unavailable(operation, errors.New("global home is unavailable"))
	}
	request.GlobalProfiles, err = sjskills.ReadGlobalProfiles(home)
	if err != nil {
		return nil, a.invalid(operation, err)
	}
	// A manifest in the home directory would let a project apply quarantine
	// its own global replacements without a reviewed global plan.
	if project != nil && a.homeDirectory != nil {
		homeInfo, homeErr := os.Stat(home)
		projectInfo, projectErr := os.Stat(project.Root)
		if homeErr != nil || projectErr != nil || os.SameFile(homeInfo, projectInfo) {
			return nil, a.invalid(operation, errors.New("project root must be separate from the global home"))
		}
	}
	plan, err := sjskills.BuildPlan(request)
	if err != nil {
		return nil, a.invalid(operation, err)
	}
	if project != nil {
		plan.Warnings = append(plan.Warnings, project.Warnings()...)
	}
	if a.override {
		// Bind the flag to global approval even when no placement needs it.
		plan.Evidence = append(plan.Evidence, sjskills.Evidence{Kind: "override", Detail: "explicitly enabled"})
	}
	prepared := &preparedPlan{registry: published.Evidence(), envelope: envelope, plan: plan, expected: map[string]sjskills.TreeHash{}}
	prepared.syncPlan(plan)

	materialize := a.materialize
	if materialize == nil {
		materialize = a.productionMaterialize
	}
	if ctx == nil {
		ctx = context.Background()
	}
	materialized, materializeErr := materialize(ctx, plan.Desired.Skills)
	var localErr *sjskills.LocalSourceError
	if errors.As(materializeErr, &localErr) {
		// A missing or malformed local source is a manifest/working-tree
		// problem, not an outage: report it as invalid input so it is fixed
		// rather than retried.
		if materialized != nil {
			_ = a.materializationCleanup()(materialized)
		}
		envelope := prepared.envelope
		envelope.Result = sjskills.ResultInvalid
		envelope.Error = &sjskills.Issue{Code: sjskills.IssueInvalidSource, Path: "manifest.direct." + localErr.Skill + ".source", Message: localErr.Error()}
		return nil, envelope
	}
	if materializeErr != nil {
		if materialized != nil {
			prepared.materialized = materialized
			prepared.cleanup = a.materializationCleanup()
			envelope = unavailableWithPlan(prepared.envelope, materializeErr)
			return nil, prepared.finish(envelope, "materialize")
		}
		return nil, unavailableWithPlan(prepared.envelope, materializeErr)
	}
	if materialized == nil {
		return nil, unavailableWithPlan(prepared.envelope, errors.New("materialization returned no session"))
	}
	prepared.materialized = materialized
	prepared.cleanup = a.materializationCleanup()

	if verifyErr := a.materializationVerify()(materialized); verifyErr != nil {
		envelope = unavailableWithPlan(prepared.envelope, verifyErr)
		return nil, prepared.finish(envelope, "verify")
	}
	snapshots := materialized.Snapshots()
	prepared.snapshots = snapshots
	for _, snapshot := range snapshots {
		if snapshot == nil {
			envelope = unavailableWithPlan(prepared.envelope, errors.New("materialization returned a nil snapshot"))
			return nil, prepared.finish(envelope, "verify")
		}
		prepared.expected[snapshot.Skill.Name] = snapshot.Hash
	}
	prepared.verified = true
	prepared.observedAt = time.Now().UTC()
	prepared.syncPlan(plan)

	if global {
		layout, layoutErr := sjskills.LayoutForGlobal(home)
		if layoutErr != nil {
			envelope = unavailableWithPlan(prepared.envelope, layoutErr)
			return nil, prepared.finish(envelope, "layout")
		}
		inventory, inspectErr := sjskills.InspectGlobal(layout)
		if inspectErr != nil {
			envelope = unavailableWithPlan(prepared.envelope, inspectErr)
			return nil, prepared.finish(envelope, "inspect")
		}
		layout, layoutErr = sjskills.LayoutForGlobal(inventory.Home)
		if layoutErr != nil {
			envelope = unavailableWithPlan(prepared.envelope, layoutErr)
			return nil, prepared.finish(envelope, "layout")
		}
		classify := sjskills.ClassifyGlobal
		if a.override {
			classify = sjskills.ClassifyGlobalWithOverride
		}
		classification, classifyErr := classify(registry, plan.Desired, prepared.expected, inventory)
		if classifyErr != nil {
			envelope = unavailableWithPlan(prepared.envelope, classifyErr)
			return nil, prepared.finish(envelope, "classify")
		}
		translateGlobal := a.translateGlobal
		if translateGlobal == nil {
			translateGlobal = sjskills.TranslateGlobalClassification
		}
		translated, translateErr := translateGlobal(plan, classification)
		if translateErr != nil {
			envelope = unavailableWithPlan(prepared.envelope, translateErr)
			return nil, prepared.finish(envelope, "translate")
		}
		plan = translated
		prepared.syncPlan(plan)
		prepared.global = &sjskills.GlobalApplySession{
			Override: a.override,
			Layout:   layout, Registry: registry, Desired: plan.Desired, Plan: plan,
			Expected: copyExpected(prepared.expected), Materialized: materialized,
		}
	} else {
		layout, layoutErr := sjskills.LayoutForProject(project.Root)
		if layoutErr != nil {
			envelope = unavailableWithPlan(prepared.envelope, layoutErr)
			return nil, prepared.finish(envelope, "layout")
		}
		inventory, inspectErr := sjskills.InspectProject(layout)
		if inspectErr != nil {
			envelope = unavailableWithPlan(prepared.envelope, inspectErr)
			return nil, prepared.finish(envelope, "inspect")
		}
		classify := sjskills.ClassifyProject
		if a.override {
			classify = sjskills.ClassifyProjectWithOverride
		}
		classification, classifyErr := classify(plan.Desired, prepared.expected, inventory)
		if classifyErr != nil {
			envelope = unavailableWithPlan(prepared.envelope, classifyErr)
			return nil, prepared.finish(envelope, "classify")
		}
		translateProject := a.translateProject
		if translateProject == nil {
			translateProject = sjskills.TranslateProjectClassification
		}
		translated, translateErr := translateProject(plan, classification)
		if translateErr != nil {
			envelope = unavailableWithPlan(prepared.envelope, translateErr)
			return nil, prepared.finish(envelope, "translate")
		}
		plan = translated
		prepared.syncPlan(plan)
		prepared.project = &sjskills.ProjectApplySession{
			GlobalHome:   home,
			Override:     a.override,
			Layout:       layout,
			Desired:      plan.Desired,
			Plan:         plan,
			Expected:     copyExpected(prepared.expected),
			Materialized: materialized,
		}
	}
	return prepared, prepared.envelope
}

func (a *application) selectedGlobalHome() (string, error) {
	if a.homeDirectory != nil {
		return a.homeDirectory()
	}
	// Direct application construction is test-only. Defaulting that seam to
	// the supplied working directory keeps those tests inside their fixture;
	// production always injects os.UserHomeDir below.
	if a.directory == "" {
		return "", errors.New("global home is unavailable")
	}
	return filepath.Abs(a.directory)
}

func (a *application) apply(ctx context.Context, global, yes bool) sjskills.Envelope {
	return a.applyApproved(ctx, global, yes, "", "")
}

func (a *application) applyApproved(ctx context.Context, global, yes bool, approvedPlanPath, approvedPlanSHA256 string) sjskills.Envelope {
	return a.applyChecked(ctx, global, yes, approvedPlanPath, approvedPlanSHA256, nil)
}
func (a *application) applyChecked(ctx context.Context, global, yes bool, approvedPlanPath, approvedPlanSHA256 string, preview *sjskills.Plan) sjskills.Envelope {
	if a.jsonMode && !yes {
		return a.invalid(sjskills.CommandOperationApply, &sjskills.Issue{Code: sjskills.IssueMalformedInput, Path: "apply.yes", Message: "JSON apply requires --yes"})
	}
	if !global && (approvedPlanPath != "" || approvedPlanSHA256 != "") {
		return a.invalid(sjskills.CommandOperationApply, &sjskills.Issue{Code: sjskills.IssueMalformedInput, Path: "apply.approvedPlan", Message: "approved plan evidence is available only for global apply"})
	}
	var reviewed sjskills.ReviewedPlan
	registryCommit := ""
	if global {
		if approvedPlanPath == "" || approvedPlanSHA256 == "" {
			return a.invalid(sjskills.CommandOperationApply, &sjskills.Issue{Code: sjskills.IssueMalformedInput, Path: "apply.approvedPlan", Message: "global apply requires --approved-plan and --approved-plan-sha256"})
		}
		var approvalErr error
		reviewed, approvalErr = sjskills.LoadReviewedPlan(approvedPlanPath, approvedPlanSHA256)
		if approvalErr != nil {
			var issue *sjskills.Issue
			if errors.As(approvalErr, &issue) {
				envelope := a.base(sjskills.CommandOperationApply)
				envelope.Error = issue
				if issue.Code == sjskills.IssueReconciliationConflict {
					envelope.Result = sjskills.ResultConflict
				} else {
					envelope.Result = sjskills.ResultInvalid
				}
				return envelope
			}
			return a.unavailable(sjskills.CommandOperationApply, errors.New("approved plan artifact could not be read"))
		}
		// Apply the registry the operator reviewed, even if main moved since.
		var ok bool
		if registryCommit, ok = reviewed.RegistryCommit(); !ok {
			envelope := a.base(sjskills.CommandOperationApply)
			envelope.Result = sjskills.ResultConflict
			envelope.Error = &sjskills.Issue{Code: sjskills.IssueReconciliationConflict, Path: "apply.approvedPlan", Message: "approved plan does not record a published registry commit; review a new plan"}
			return envelope
		}
	}
	prepared, envelope := a.prepare(ctx, global, sjskills.CommandOperationApply, registryCommit)
	if prepared == nil {
		return envelope
	}
	// Apply output is an operator result, not a path-discovery response. Keep
	// the manifest path out of normal and recovery output alongside the other
	// path-free execution evidence.
	envelope.Path = ""
	prepared.envelope.Path = ""
	if global {
		if bindErr := prepared.global.BindReviewedPlan(reviewed, prepared.envelope); bindErr != nil {
			envelope.Result = sjskills.ResultConflict
			envelope.Error = issueFromError(bindErr, sjskills.IssueReconciliationConflict)
			envelope.Evidence = append(envelope.Evidence, unchangedExecutionEvidence(true))
			return prepared.finish(envelope, "approval")
		}
		appendApprovedPlanEvidence(&prepared.envelope, reviewed.SHA256())
		envelope = prepared.envelope
	}
	if preview != nil && !reflect.DeepEqual(*preview, prepared.plan) {
		envelope.Result = sjskills.ResultConflict
		envelope.Error = &sjskills.Issue{Code: sjskills.IssueReconciliationConflict, Path: "sync", Message: "plan changed since sync preview"}
		return prepared.finish(envelope, "preview")
	}
	if reason := unsupportedApplyActionForScope(prepared.plan, global); reason != "" {
		envelope.Result = sjskills.ResultConflict
		envelope.Error = &sjskills.Issue{Code: sjskills.IssueReconciliationConflict, Path: "apply", Message: reason}
		envelope.Evidence = append(envelope.Evidence, unchangedExecutionEvidence(global))
		return prepared.finish(envelope, "apply")
	}
	installCount := planActionCount(prepared.plan, sjskills.PlanActionInstall)
	updateCount := planActionCount(prepared.plan, sjskills.PlanActionUpdate)
	quarantineCount := planActionCount(prepared.plan, sjskills.PlanActionQuarantine)
	migrateProvenance := global && planHasEvidence(prepared.plan, "provenance-migration")
	sourceMigrationCount := planSourceMigrationCount(prepared.plan)
	if (installCount+updateCount+quarantineCount+sourceMigrationCount > 0 || migrateProvenance) && !yes {
		confirmed, confirmErr := confirmApply(a.input, a.promptOutput, global, installCount, updateCount, quarantineCount, sourceMigrationCount, migrateProvenance)
		if confirmErr != nil {
			envelope.Result = sjskills.ResultUnavailable
			envelope.Error = &sjskills.Issue{Code: sjskills.IssueUnavailable, Path: "apply", Message: "confirmation could not be read"}
		} else if !confirmed {
			envelope.Result = sjskills.ResultUnavailable
			scope := "project"
			if global {
				scope = "global"
			}
			envelope.Error = &sjskills.Issue{Code: sjskills.IssueUnavailable, Path: "apply", Message: scope + " apply was not confirmed"}
		}
		if envelope.Result != sjskills.ResultSuccess {
			envelope.Evidence = append(envelope.Evidence, unchangedExecutionEvidence(global))
			return prepared.finish(envelope, "apply")
		}
	}
	if !global {
		if err := a.verifyGlobalReplacements(ctx, prepared.plan); err != nil {
			envelope.Result = sjskills.ResultConflict
			envelope.Error = &sjskills.Issue{Code: sjskills.IssueReconciliationConflict, Path: "apply", Message: err.Error()}
			envelope.Evidence = append(envelope.Evidence, unchangedExecutionEvidence(false))
			return prepared.finish(envelope, "apply")
		}
	}
	var result sjskills.ApplyResult
	var applyErr error
	if global {
		applyGlobal := a.applyGlobal
		if applyGlobal == nil {
			applyGlobal = sjskills.ApplyGlobalChanges
		}
		result, applyErr = applyGlobal(ctx, prepared.global, sjskills.ApplyDeps{})
	} else {
		applyProject := a.applyProject
		if applyProject == nil {
			applyProject = sjskills.ApplyProjectChanges
		}
		result, applyErr = applyProject(ctx, prepared.project, sjskills.ApplyDeps{})
	}
	if result.Plan.Desired.Scope != "" {
		prepared.syncPlan(result.Plan)
	}
	if global {
		appendApprovedPlanEvidence(&prepared.envelope, reviewed.SHA256())
	}
	envelope = prepared.envelope
	envelope.Evidence = append(envelope.Evidence, applyExecutionEvidenceForScope(result, applyErr, global)...)
	if evidence, ok := projectQuarantineEvidence(result.Quarantine); ok {
		envelope.Evidence = append(envelope.Evidence, evidence)
		if result.Quarantine.Status == sjskills.ProjectQuarantineCommitted {
			envelope.Evidence = append(envelope.Evidence, restoreCommandEvidence(result.Quarantine.ID, global))
		}
	}
	if applyErr != nil {
		setApplyFailureForScope(&envelope, applyErr, global)
	}
	return a.finishPrepared(prepared, envelope, "apply")
}

// A project-only apply can retire a shadow, but cannot install the global
// replacement. Verify the corresponding host against the same registry first.
func (a *application) verifyGlobalReplacements(ctx context.Context, project sjskills.Plan) error {
	var baseline *sjskills.Plan
	for _, op := range project.Operations {
		if op.Action != sjskills.PlanActionQuarantine || !project.Desired.ShadowsGlobal(op.Target, op.Skill) {
			continue
		}
		if baseline == nil {
			result := a.plan(ctx, true)
			if result.Error != nil {
				return fmt.Errorf("cannot verify global replacement: %w", result.Error)
			}
			if result.Plan == nil {
				return errors.New("global plan unavailable")
			}
			baseline = result.Plan
		}
		verified := slices.ContainsFunc(baseline.Operations, func(match sjskills.PlanOperation) bool {
			return match.Target == op.Target && match.Skill == op.Skill && match.Action == sjskills.PlanActionUnchanged &&
				match.Reason == string(sjskills.ProjectStateReasonVerifiedExact)
		})
		if !verified {
			return fmt.Errorf("sync global %s/%s before retiring its project copy", op.Target, op.Skill)
		}
	}
	return nil
}

func approvedPlanEvidence(digest string) sjskills.Evidence {
	return sjskills.Evidence{Kind: "approval", Detail: "reviewed global plan sha256:" + digest}
}

func appendApprovedPlanEvidence(envelope *sjskills.Envelope, digest string) {
	evidence := approvedPlanEvidence(digest)
	for _, existing := range envelope.Evidence {
		if existing == evidence {
			return
		}
	}
	envelope.Evidence = append(envelope.Evidence, evidence)
}

func applyExecutionEvidence(result sjskills.ApplyResult, err error) []sjskills.Evidence {
	return applyExecutionEvidenceForScope(result, err, false)
}

func applyExecutionEvidenceForScope(result sjskills.ApplyResult, err error, global bool) []sjskills.Evidence {
	scope := "project"
	if global {
		scope = "global"
	}
	if err == nil {
		evidence := []sjskills.Evidence{
			{Kind: "execution", Detail: fmt.Sprintf("installed %d %s placements", len(result.Installed), scope)},
			{Kind: "execution", Detail: fmt.Sprintf("updated %d %s placements", len(result.Updated), scope)},
			{Kind: "execution", Detail: fmt.Sprintf("quarantined %d removed %s placements", len(result.Quarantined), scope)},
		}
		if result.Migrated {
			evidence = append(evidence, sjskills.Evidence{Kind: "migration", Detail: "trusted global provenance migrated to version 2"})
		}
		if len(result.SourceMigrated) > 0 {
			evidence = append(evidence, sjskills.Evidence{Kind: "migration", Detail: fmt.Sprintf("re-recorded %d unchanged %s placements under their source's current identity", len(result.SourceMigrated), scope)})
		}
		if result.TreeHashesUpgraded {
			evidence = append(evidence, sjskills.Evidence{Kind: "migration", Detail: fmt.Sprintf("trusted %s provenance tree hashes rewritten as tree-sha256-v3", scope)})
		}
		return evidence
	}
	if len(result.Installed)+len(result.Updated)+len(result.Quarantined)+len(result.SourceMigrated) > 0 || result.Migrated || result.TreeHashesUpgraded {
		evidence := []sjskills.Evidence{
			{Kind: "execution", Detail: fmt.Sprintf("reported %d committed installed %s placements before apply failure", len(result.Installed), scope)},
			{Kind: "execution", Detail: fmt.Sprintf("reported %d committed updated %s placements before apply failure", len(result.Updated), scope)},
			{Kind: "execution", Detail: fmt.Sprintf("reported %d committed quarantined removed %s placements before apply failure", len(result.Quarantined), scope)},
		}
		if result.Migrated {
			evidence = append(evidence, sjskills.Evidence{Kind: "migration", Detail: "trusted global provenance migration committed before apply failure"})
		}
		if len(result.SourceMigrated) > 0 {
			evidence = append(evidence, sjskills.Evidence{Kind: "migration", Detail: fmt.Sprintf("source identity migration of %d unchanged %s placements committed before apply failure", len(result.SourceMigrated), scope)})
		}
		if result.TreeHashesUpgraded {
			evidence = append(evidence, sjskills.Evidence{Kind: "migration", Detail: fmt.Sprintf("trusted %s provenance tree hash rewrite committed before apply failure", scope)})
		}
		return evidence
	}
	return []sjskills.Evidence{{Kind: "execution", Detail: fmt.Sprintf("no committed %s placements were reported before apply failure", scope)}}
}

func projectQuarantineEvidence(result *sjskills.ProjectQuarantineResult) (sjskills.Evidence, bool) {
	if result == nil || !validQuarantineID(result.ID) || !validQuarantineStatus(result.Status) {
		return sjskills.Evidence{}, false
	}
	return sjskills.Evidence{Kind: "quarantine", Detail: fmt.Sprintf("id=%s status=%s", result.ID, result.Status)}, true
}

func restoreCommandEvidence(id string, global bool) sjskills.Evidence {
	command := "sjskills restore " + id
	if global {
		command = "sjskills restore --global " + id
	}
	return sjskills.Evidence{Kind: "recovery-command", Detail: command}
}

func validQuarantineID(id string) bool {
	if len(id) != 32 {
		return false
	}
	for _, char := range id {
		if (char < '0' || char > '9') && (char < 'a' || char > 'f') {
			return false
		}
	}
	return true
}

func validQuarantineStatus(status sjskills.ProjectQuarantineStatus) bool {
	switch status {
	case sjskills.ProjectQuarantinePrepared, sjskills.ProjectQuarantineActive,
		sjskills.ProjectQuarantineCommitted, sjskills.ProjectQuarantineRestoring,
		sjskills.ProjectQuarantineRestored, sjskills.ProjectQuarantineRolledBack,
		sjskills.ProjectQuarantineRecoveryRequired:
		return true
	default:
		return false
	}
}

func (a *application) materializationVerify() materializationVerifyFunc {
	if a.verifyMaterialized != nil {
		return a.verifyMaterialized
	}
	return func(plan *sjskills.MaterializationPlan) error { return plan.Verify() }
}

func (a *application) materializationCleanup() materializationCleanupFunc {
	if a.cleanupMaterialized != nil {
		return a.cleanupMaterialized
	}
	return func(plan *sjskills.MaterializationPlan) error { return plan.Cleanup() }
}

func (p *preparedPlan) syncPlan(plan sjskills.Plan) {
	p.plan = plan
	p.envelope.Plan = &p.plan
	p.envelope.Warnings = append([]sjskills.Warning{}, plan.Warnings...)
	p.envelope.Evidence = append([]sjskills.Evidence{p.registry}, plan.Evidence...)
	for _, snapshot := range p.snapshots {
		p.envelope.Evidence = append(p.envelope.Evidence, sjskills.Evidence{
			Kind:   "expected-content",
			Detail: fmt.Sprintf("%s %s:%s", snapshot.Skill.Name, snapshot.Hash.Algorithm, snapshot.Hash.Digest),
		})
	}
}

func (p *preparedPlan) finish(envelope sjskills.Envelope, stage string) sjskills.Envelope {
	if !p.cleaned && p.materialized != nil {
		p.cleaned = true
		if cleanupErr := p.cleanup(p.materialized); cleanupErr != nil {
			envelope.Result = sjskills.ResultUnavailable
			if envelope.Error != nil {
				envelope.Error = &sjskills.Issue{Code: sjskills.IssueUnavailable, Message: fmt.Sprintf("materialization cleanup failed after %s failure", stage)}
				return envelope
			}
			envelope.Error = issueFromError(lifecycleError("cleanup", nil, cleanupErr), sjskills.IssueUnavailable)
			return envelope
		}
	}
	if p.verified {
		envelope.Evidence = append(envelope.Evidence, sjskills.Evidence{
			Kind:   "materialization",
			Detail: fmt.Sprintf("skills@%s verified %d snapshots; temporary cleanup successful", sjskills.SkillsCLIVersion, len(p.snapshots)),
		})
	}
	return envelope
}

func copyExpected(expected map[string]sjskills.TreeHash) map[string]sjskills.TreeHash {
	result := make(map[string]sjskills.TreeHash, len(expected))
	for name, hash := range expected {
		result[name] = hash
	}
	return result
}

func unsupportedApplyActionForScope(plan sjskills.Plan, global bool) string {
	scope := scopeName(global)
	for _, operation := range plan.Operations {
		switch operation.Action {
		case sjskills.PlanActionInstall, sjskills.PlanActionUpdate, sjskills.PlanActionQuarantine, sjskills.PlanActionUnchanged, sjskills.PlanActionManual, sjskills.PlanActionWorkflow:
			continue
		case sjskills.PlanActionBlocked:
			return fmt.Sprintf("reviewed plan contains a blocked %s placement", scope)
		default:
			return fmt.Sprintf("reviewed plan contains an unsupported %s action", scope)
		}
	}
	return ""
}

func planActionCount(plan sjskills.Plan, action sjskills.PlanAction) int {
	count := 0
	for _, operation := range plan.Operations {
		if operation.Action == action {
			count++
		}
	}
	return count
}

// planSourceMigrationCount counts unchanged placements whose provenance apply
// re-records from a registry-declared former source identity.
func planSourceMigrationCount(plan sjskills.Plan) int {
	count := 0
	for _, operation := range plan.Operations {
		if operation.Action == sjskills.PlanActionUnchanged && operation.Reason == string(sjskills.ProjectStateReasonFormerSourceIdentity) {
			count++
		}
	}
	return count
}

func planHasEvidence(plan sjskills.Plan, kind string) bool {
	for _, evidence := range plan.Evidence {
		if evidence.Kind == kind {
			return true
		}
	}
	return false
}

func confirmApply(input io.Reader, output io.Writer, global bool, installs, updates, removals, sourceMigrations int, migrateProvenance bool) (bool, error) {
	if input == nil {
		input = strings.NewReader("")
	}
	if output == nil {
		output = io.Discard
	}
	var prompt string
	scope := "project"
	if global {
		scope = "global"
	}
	count := installs + updates + removals
	switch {
	case migrateProvenance || sourceMigrations > 0:
		categories := make([]string, 0, 5)
		if installs > 0 {
			categories = append(categories, mutationCount(installs, "install"))
		}
		if updates > 0 {
			categories = append(categories, mutationCount(updates, "update"))
		}
		if removals > 0 {
			categories = append(categories, mutationCount(removals, "removal")+" to quarantine")
		}
		if sourceMigrations > 0 {
			categories = append(categories, mutationCount(sourceMigrations, "source identity migration"))
			count += sourceMigrations
		}
		if migrateProvenance {
			categories = append(categories, "provenance migration")
			count++
		}
		changeWord := "changes"
		if count == 1 {
			changeWord = "change"
		}
		prompt = fmt.Sprintf("Apply %d %s %s (%s)? [y/N] ", count, scope, changeWord, strings.Join(categories, ", "))
	case count == 0:
		return false, nil
	case updates == 0 && removals == 0:
		prompt = fmt.Sprintf("Apply %d %s skill installs? [y/N] ", installs, scope)
	case installs == 0 && removals == 0:
		prompt = fmt.Sprintf("Apply %d %s skill updates? [y/N] ", updates, scope)
	case installs == 0 && updates == 0:
		prompt = fmt.Sprintf("Apply %d %s skill removals to quarantine? [y/N] ", removals, scope)
	default:
		categories := make([]string, 0, 3)
		if installs > 0 {
			categories = append(categories, mutationCount(installs, "install"))
		}
		if updates > 0 {
			categories = append(categories, mutationCount(updates, "update"))
		}
		if removals > 0 {
			categories = append(categories, mutationCount(removals, "removal")+" to quarantine")
		}
		prompt = fmt.Sprintf("Apply %d %s skill changes (%s)? [y/N] ", count, scope, strings.Join(categories, ", "))
	}
	return confirmPrompt(input, output, prompt)
}

func confirmPrompt(input io.Reader, output io.Writer, prompt string) (bool, error) {
	if _, err := io.WriteString(output, prompt); err != nil {
		return false, err
	}
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 64), 64)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return false, err
		}
		return false, nil
	}
	answer := strings.ToLower(strings.TrimSpace(scanner.Text()))
	return answer == "y" || answer == "yes", nil
}

func confirmProjectApply(input io.Reader, output io.Writer, installs, updates, removals int) (bool, error) {
	return confirmApply(input, output, false, installs, updates, removals, 0, false)
}

func mutationCount(count int, singular string) string {
	if count == 1 {
		return fmt.Sprintf("%d %s", count, singular)
	}
	return fmt.Sprintf("%d %ss", count, singular)
}

func setApplyFailureForScope(envelope *sjskills.Envelope, err error, global bool) {
	message := scopedOperationError(err, "apply", global)
	var applyErr *sjskills.ApplyError
	if errors.As(err, &applyErr) && applyErr.Conflict() {
		envelope.Result = sjskills.ResultConflict
		envelope.Error = &sjskills.Issue{Code: sjskills.IssueReconciliationConflict, Path: "apply", Message: message}
		return
	}
	envelope.Result = sjskills.ResultUnavailable
	if errors.As(err, &applyErr) {
		envelope.Error = &sjskills.Issue{Code: sjskills.IssueUnavailable, Path: "apply", Message: message}
		return
	}
	envelope.Error = &sjskills.Issue{Code: sjskills.IssueUnavailable, Path: "apply", Message: scopeName(global) + " apply unavailable"}
}

func unavailableWithPlan(envelope sjskills.Envelope, err error) sjskills.Envelope {
	envelope.Result = sjskills.ResultUnavailable
	envelope.Error = issueFromError(err, sjskills.IssueUnavailable)
	return envelope
}

func lifecycleError(stage string, primary, cleanup error) error {
	if cleanup == nil {
		if primary != nil {
			// Materializer diagnostics are already bounded and redacted. Keep the
			// original error so the CLI does not re-expand sensitive details.
			return primary
		}
		return fmt.Errorf("materialization %s failed", stage)
	}
	if primary == nil {
		return fmt.Errorf("materialization %s failed", stage)
	}
	return fmt.Errorf("materialization %s failed and cleanup failed", stage)
}

func (a *application) restore(ctx context.Context, id string, yes bool) sjskills.Envelope {
	return a.restoreScoped(ctx, id, false, yes)
}

func (a *application) restoreScoped(ctx context.Context, id string, global, yes bool) sjskills.Envelope {
	const invalidIDMessage = "quarantine-id must be exactly 32 lowercase hexadecimal characters"
	if !validQuarantineID(id) {
		return a.invalid(sjskills.CommandOperationRestore, &sjskills.Issue{
			Code:    sjskills.IssueMalformedInput,
			Path:    "restore.quarantine-id",
			Message: invalidIDMessage,
		})
	}
	if a.jsonMode && !yes {
		return a.invalid(sjskills.CommandOperationRestore, &sjskills.Issue{
			Code:    sjskills.IssueMalformedInput,
			Path:    "restore.yes",
			Message: "JSON restore requires --yes",
		})
	}

	var projectLayout sjskills.DerivedLayout
	var globalLayout sjskills.GlobalLayout
	if global {
		home, homeErr := a.selectedGlobalHome()
		if homeErr != nil {
			return restoreErrorEnvelope(sjskills.ResultUnavailable, sjskills.IssueUnavailable, "global home is unavailable for restore")
		}
		layout, layoutErr := sjskills.LayoutForGlobal(home)
		if layoutErr != nil {
			return restoreErrorEnvelope(sjskills.ResultInvalid, sjskills.IssueInvalidRoot, "canonical global home is required for restore")
		}
		inventory, inspectErr := sjskills.InspectGlobal(layout)
		if inspectErr != nil {
			issue := issueFromError(inspectErr, sjskills.IssueInvalidRoot)
			if strings.HasPrefix(issue.Path, sjskills.LocalConfigRelativePath) {
				if issue.Code == sjskills.IssueUnavailable {
					return restoreErrorEnvelope(sjskills.ResultUnavailable, issue.Code, "cannot read sjskills local.toml for restore")
				}
				return restoreErrorEnvelope(sjskills.ResultInvalid, issue.Code, "check sjskills local.toml and its path before restore")
			}
			return restoreErrorEnvelope(sjskills.ResultInvalid, sjskills.IssueInvalidRoot, "canonical global home is required for restore")
		}
		globalLayout, layoutErr = sjskills.LayoutForGlobal(inventory.Home)
		if layoutErr != nil {
			return restoreErrorEnvelope(sjskills.ResultInvalid, sjskills.IssueInvalidRoot, "canonical global home is required for restore")
		}
	} else {
		discovered, discoverErr := sjskills.DiscoverProjectRoot(a.directory)
		if discoverErr != nil {
			return restoreErrorEnvelope(sjskills.ResultInvalid, sjskills.IssueInvalidRoot, "canonical project root is required for restore")
		}
		layout, layoutErr := sjskills.LayoutForProject(discovered.Root)
		if layoutErr != nil {
			return restoreErrorEnvelope(sjskills.ResultInvalid, sjskills.IssueInvalidRoot, "canonical project root is required for restore")
		}
		projectLayout = layout
	}

	if !yes {
		confirmed, confirmErr := confirmRestore(a.input, a.promptOutput, id, global)
		if confirmErr != nil {
			envelope := restoreErrorEnvelope(sjskills.ResultUnavailable, sjskills.IssueUnavailable, "confirmation could not be read")
			envelope.Evidence = append(envelope.Evidence, unchangedExecutionEvidence(global))
			return envelope
		}
		if !confirmed {
			envelope := restoreErrorEnvelope(sjskills.ResultUnavailable, sjskills.IssueUnavailable, scopeName(global)+" restore was not confirmed")
			envelope.Evidence = append(envelope.Evidence, unchangedExecutionEvidence(global))
			return envelope
		}
	}

	var result sjskills.RestoreResult
	var restoreErr error
	if global {
		globalRestore := a.restoreGlobal
		if globalRestore == nil {
			globalRestore = sjskills.RestoreGlobalQuarantine
		}
		result, restoreErr = globalRestore(ctx, globalLayout, id, sjskills.ApplyDeps{})
	} else {
		projectRestore := a.restoreProject
		if projectRestore == nil {
			projectRestore = sjskills.RestoreProjectQuarantine
		}
		result, restoreErr = projectRestore(ctx, projectLayout, id, sjskills.ApplyDeps{})
	}
	envelope := a.base(sjskills.CommandOperationRestore)
	// Restore output is an operator result. The canonical root and all derived
	// paths remain private implementation details, including on failures.
	envelope.Path = ""
	envelope.Evidence = append(envelope.Evidence, restoreExecutionEvidenceForScope(result, restoreErr, global)...)
	if result.ID != "" {
		if evidence, ok := projectQuarantineEvidence(&sjskills.ProjectQuarantineResult{ID: result.ID, Status: result.Status}); ok {
			envelope.Evidence = append(envelope.Evidence, evidence)
		}
	}
	if restoreErr != nil {
		setRestoreFailureForScope(&envelope, restoreErr, global)
	}
	return envelope
}

func restoreErrorEnvelope(result sjskills.Result, code sjskills.IssueCode, message string) sjskills.Envelope {
	return sjskills.Envelope{
		Operation: sjskills.CommandOperationRestore,
		Result:    result,
		Error:     &sjskills.Issue{Code: code, Path: "restore", Message: message},
		Warnings:  []sjskills.Warning{},
		Evidence:  []sjskills.Evidence{},
	}
}

func confirmProjectRestore(input io.Reader, output io.Writer, id string) (bool, error) {
	return confirmRestore(input, output, id, false)
}

func confirmRestore(input io.Reader, output io.Writer, id string, global bool) (bool, error) {
	if !validQuarantineID(id) {
		return false, errors.New("invalid quarantine identifier")
	}
	if input == nil {
		input = strings.NewReader("")
	}
	if output == nil {
		output = io.Discard
	}
	scope := "project"
	if global {
		scope = "global"
	}
	if _, err := fmt.Fprintf(output, "Quarantined %s placements for %s will be restored without overwrite? [y/N] ", scope, id); err != nil {
		return false, err
	}
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 64), 64)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return false, err
		}
		return false, nil
	}
	answer := strings.ToLower(strings.TrimSpace(scanner.Text()))
	return answer == "y" || answer == "yes", nil
}

func restoreExecutionEvidenceForScope(result sjskills.RestoreResult, err error, global bool) []sjskills.Evidence {
	scope := "project"
	if global {
		scope = "global"
	}
	if err == nil {
		return []sjskills.Evidence{{Kind: "execution", Detail: fmt.Sprintf("restored %d %s placements", len(result.Restored), scope)}}
	}
	if len(result.Restored) > 0 {
		return []sjskills.Evidence{{Kind: "execution", Detail: fmt.Sprintf("reported %d committed restored %s placements before restore failure", len(result.Restored), scope)}}
	}
	return []sjskills.Evidence{{Kind: "execution", Detail: fmt.Sprintf("no committed %s placements were reported before restore failure", scope)}}
}

func setRestoreFailureForScope(envelope *sjskills.Envelope, err error, global bool) {
	message := scopedOperationError(err, "restore", global)
	var restoreErr *sjskills.RestoreError
	if errors.As(err, &restoreErr) {
		if restoreErr.Conflict() {
			envelope.Result = sjskills.ResultConflict
			envelope.Error = &sjskills.Issue{Code: sjskills.IssueReconciliationConflict, Path: "restore", Message: message}
			return
		}
		envelope.Result = sjskills.ResultUnavailable
		envelope.Error = &sjskills.Issue{Code: sjskills.IssueUnavailable, Path: "restore", Message: message}
		return
	}
	envelope.Result = sjskills.ResultUnavailable
	envelope.Error = &sjskills.Issue{Code: sjskills.IssueUnavailable, Path: "restore", Message: scopeName(global) + " restore unavailable"}
}

func scopeName(global bool) string {
	if global {
		return "global"
	}
	return "project"
}

func unchangedExecutionEvidence(global bool) sjskills.Evidence {
	return sjskills.Evidence{Kind: "execution", Detail: scopeName(global) + " managed roots unchanged"}
}

func scopedOperationError(err error, operation string, global bool) string {
	if err == nil {
		return scopeName(global) + " " + operation + " unavailable"
	}
	message := err.Error()
	if global {
		message = strings.Replace(message, "project "+operation, "global "+operation, 1)
	}
	return message
}

func renderManifest(manifest sjskills.Manifest) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "version = %d\n", manifest.Version)
	fmt.Fprintf(&builder, "profiles = [%s]\n", quoteStrings(manifest.Profiles))
	for _, direct := range manifest.Direct {
		builder.WriteString("\n[[direct]]\n")
		fmt.Fprintf(&builder, "name = %q\nsource = %q\n", direct.Name, direct.Source)
		if direct.Access.Effective() == sjskills.AccessGitHubAuthenticated {
			fmt.Fprintf(&builder, "access = %q\n", direct.Access)
		}
		if direct.FullDepth {
			builder.WriteString("full_depth = true\n")
		}
	}
	return builder.String()
}

func quoteStrings[T ~string](values []T) string {
	quoted := make([]string, len(values))
	for index, value := range values {
		quoted[index] = fmt.Sprintf("%q", string(value))
	}
	return strings.Join(quoted, ", ")
}

func issueFromError(err error, fallback sjskills.IssueCode) *sjskills.Issue {
	if err == nil {
		return &sjskills.Issue{Code: fallback, Message: "unknown error"}
	}
	var issue *sjskills.Issue
	if errors.As(err, &issue) {
		return issue
	}
	var validation *sjskills.ValidationErrors
	if errors.As(err, &validation) && len(validation.Issues) > 0 {
		first := validation.Issues[0]
		return &first
	}
	return &sjskills.Issue{Code: fallback, Message: err.Error()}
}

func isJSONRequested(args []string) bool {
	for _, arg := range args {
		if arg == "--json" {
			return true
		}
	}
	return false
}

func emitEnvelope(stdout, stderr io.Writer, jsonMode bool, envelope sjskills.Envelope) int {
	if jsonMode {
		// Encoder.Encode is deliberately used so every JSON response is exactly
		// one newline-terminated document.
		if err := json.NewEncoder(stdout).Encode(envelope); err != nil {
			fmt.Fprintf(stderr, "sjskills: write JSON result: %v\n", err)
			return int(sjskills.ExitExecutionFailure)
		}
		return int(envelope.ExitStatus())
	}
	renderHuman(stdout, stderr, envelope)
	return int(envelope.ExitStatus())
}

func renderHuman(stdout, stderr io.Writer, envelope sjskills.Envelope) {
	if envelope.Error != nil {
		fmt.Fprintf(stderr, "sjskills: %s\n", envelope.Error.Error())
	}
	switch envelope.Operation {
	case sjskills.CommandOperationSync:
		renderSync(stdout, envelope)
	case sjskills.CommandOperationStatus:
		if envelope.Status != nil {
			renderCLIStatus(stdout, envelope.CLIAdvisory, true, time.Now())
			renderStatusReport(stdout, *envelope.Status, envelope.Advisories, time.Now())
		}
	case sjskills.CommandOperationProfiles:
		for _, profile := range envelope.Profiles {
			fmt.Fprintf(stdout, "%s (%d skills, %s)\n", profile.Name, profile.Count, profile.Access.Effective())
		}
	case sjskills.CommandOperationPlan, sjskills.CommandOperationApply:
		if envelope.Plan != nil {
			fmt.Fprintf(stdout, "%s: %s (%d skills)\n", envelope.Operation, envelope.Result, len(envelope.Plan.Desired.Skills))
			renderGlobalProfiles(stdout, envelope.Plan.Desired.GlobalProfiles)
			renderOperationCounts(stdout, envelope.Plan.Operations)
			renderPlanOperations(stdout, envelope.Plan.Operations)
		} else {
			fmt.Fprintf(stdout, "%s: %s\n", envelope.Operation, envelope.Result)
		}
	case sjskills.CommandOperationInit:
		fmt.Fprintf(stdout, "init: %s", envelope.Result)
		if envelope.Path != "" {
			fmt.Fprintf(stdout, " (%s)", envelope.Path)
		}
		fmt.Fprintln(stdout)
	case sjskills.CommandOperationRestore:
		fmt.Fprintf(stdout, "restore: %s\n", envelope.Result)
	}
	for _, warning := range envelope.Warnings {
		fmt.Fprintf(stderr, "sjskills warning: %s\n", warning.Message)
	}
	for _, evidence := range envelope.Evidence {
		if envelope.Operation == sjskills.CommandOperationRestore && evidence.Kind == "execution" {
			fmt.Fprintf(stdout, "execution: %s\n", evidence.Detail)
		}
		if evidence.Kind == "quarantine" {
			fmt.Fprintf(stdout, "quarantine: %s\n", evidence.Detail)
		}
		if evidence.Kind == "recovery-command" {
			fmt.Fprintf(stdout, "restore with: %s\n", evidence.Detail)
		}
		if evidence.Kind == "migration" {
			fmt.Fprintf(stdout, "migration: %s\n", evidence.Detail)
		}
	}
}

func renderOperationCounts(output io.Writer, operations []sjskills.PlanOperation) {
	counts := make(map[sjskills.PlanAction]int)
	for _, operation := range operations {
		counts[operation.Action]++
	}
	parts := make([]string, 0, len(counts))
	for _, action := range []sjskills.PlanAction{
		sjskills.PlanActionInstall,
		sjskills.PlanActionUpdate,
		sjskills.PlanActionQuarantine,
		sjskills.PlanActionUnchanged,
		sjskills.PlanActionManual,
		sjskills.PlanActionWorkflow,
		sjskills.PlanActionBlocked,
	} {
		if count := counts[action]; count > 0 {
			parts = append(parts, fmt.Sprintf("%s=%d", action, count))
		}
	}
	if len(parts) > 0 {
		fmt.Fprintf(output, "operations: %s\n", strings.Join(parts, ", "))
	}
}

func renderGlobalProfiles(output io.Writer, profiles []string) {
	if len(profiles) > 0 {
		fmt.Fprintln(output, "  Global profiles:", strings.Join(profiles, ", "))
	}
}

func renderPlanOperations(output io.Writer, operations []sjskills.PlanOperation) {
	for _, operation := range operations {
		// Unchanged placements stay quiet unless apply will still rewrite their
		// provenance from a former source identity.
		if (operation.Action == sjskills.PlanActionUnchanged && operation.Reason != string(sjskills.ProjectStateReasonFormerSourceIdentity)) || operation.Skill == "" {
			continue
		}
		placement := operation.Skill
		if operation.Target != "" {
			placement = string(operation.Target) + "/skills/" + operation.Skill
		}
		if quoted := strconv.QuoteToASCII(placement); quoted != "\""+placement+"\"" {
			placement = quoted
		}
		fmt.Fprintf(output, "%s: %s (%s)\n", operation.Action, placement, operation.Reason)
	}
}

func executeWithInput(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, directory string) int {
	if ctx == nil {
		ctx = context.Background()
	}
	jsonMode := isJSONRequested(args)
	if isExactVersionRequest(args) {
		if jsonMode {
			envelope := sjskills.Envelope{Operation: sjskills.CommandOperationVersion, Result: sjskills.ResultSuccess, Warnings: []sjskills.Warning{}, Evidence: []sjskills.Evidence{{Kind: "version", Detail: sjskills.ToolVersion}}}
			return emitEnvelope(stdout, stderr, true, envelope)
		}
		fmt.Fprintf(stdout, "sjskills %s\n", sjskills.ToolVersion)
		return int(sjskills.ExitSuccess)
	}
	var commands cli
	kongParser, err := kong.New(&commands, kong.Name("sjskills"), kong.Description("Resolve reproducible project and global skills."))
	if err != nil {
		fmt.Fprintf(stderr, "sjskills: configure parser: %v\n", err)
		return int(sjskills.ExitExecutionFailure)
	}
	parsed, err := kongParser.Parse(args)
	if err != nil {
		if jsonMode {
			envelope := sjskills.Envelope{Operation: sjskills.CommandOperationParse, Result: sjskills.ResultInvalid, Error: &sjskills.Issue{Code: sjskills.IssueMalformedInput, Path: "arguments", Message: err.Error()}, Warnings: []sjskills.Warning{}, Evidence: []sjskills.Evidence{}}
			_ = json.NewEncoder(stdout).Encode(envelope)
		} else {
			fmt.Fprintf(stderr, "sjskills: %v\n", err)
		}
		return int(sjskills.ExitInvalidInvocation)
	}
	app := &application{
		noStatusCheck: commands.NoStatusCheck,
		directory:     directory,
		homeDirectory: os.UserHomeDir,
		jsonMode:      commands.JSON,
		input:         stdin,
		promptOutput:  stderr,
		registries:    sjskills.RegistrySource{NoCache: commands.NoStatusCheck},
	}
	if err := parsed.Run(&commandContext{application: app, context: ctx}); err != nil {
		if jsonMode {
			envelope := sjskills.Envelope{Operation: sjskills.CommandOperationParse, Result: sjskills.ResultInvalid, Error: &sjskills.Issue{Code: sjskills.IssueMalformedInput, Path: "command", Message: err.Error()}, Warnings: []sjskills.Warning{}, Evidence: []sjskills.Evidence{}}
			_ = json.NewEncoder(stdout).Encode(envelope)
		} else {
			fmt.Fprintf(stderr, "sjskills: %v\n", err)
		}
		return int(sjskills.ExitExecutionFailure)
	}
	if app.envelope.Operation == sjskills.CommandOperationStatus || app.envelope.Operation == sjskills.CommandOperationSync {
		return emitEnvelope(stdout, stderr, commands.JSON, app.envelope)
	}
	if commands.NoStatusCheck || app.envelope.Result != sjskills.ResultSuccess || ctx.Err() != nil {
		return emitEnvelope(stdout, stderr, commands.JSON, app.envelope)
	}
	if !commands.JSON {
		renderHuman(stdout, stderr, app.envelope)
	}
	report := app.collectStatus(ctx)
	app.envelope.Advisories = report.advisories
	app.envelope.CLIAdvisory = report.cli
	if commands.JSON {
		return emitEnvelope(stdout, stderr, true, app.envelope)
	}
	var explicit *sjskills.Plan
	if app.envelope.Operation == sjskills.CommandOperationPlan {
		explicit = app.envelope.Plan
	}
	renderCLIStatus(stderr, app.envelope.CLIAdvisory, false, time.Now())
	renderStatus(stderr, app.envelope.Advisories, explicit, time.Now())
	return int(app.envelope.ExitStatus())
}

func isExactVersionRequest(args []string) bool {
	if len(args) == 1 && args[0] == "--version" {
		return true
	}
	return len(args) == 2 && ((args[0] == "--json" && args[1] == "--version") || (args[0] == "--version" && args[1] == "--json"))
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == sjskills.GitHubCredentialCommand {
		if err := sjskills.RunGitHubCredential(context.Background(), os.Args[2:], os.Stdin, os.Stdout, os.Environ()); err != nil {
			os.Exit(1)
		}
		return
	}
	directory, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "sjskills: get working directory: %v\n", err)
		os.Exit(int(sjskills.ExitExecutionFailure))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	go func() {
		<-ctx.Done()
		// Restore the default signal action after cancellation, so a repeated
		// signal can force exit even when confirmation is still reading stdin.
		stop()
	}()
	code := executeWithInput(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr, directory)
	stop()
	os.Exit(code)
}
