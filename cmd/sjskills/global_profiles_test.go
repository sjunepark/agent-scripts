package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sjunepark/agent-scripts/internal/sjskills"
)

func TestGlobalProfileLifecycle(t *testing.T) {
	f := newStatusCLIFixture(t, "")
	dir, err := filepath.EvalSymlinks(f.project)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(f.home, filepath.FromSlash(sjskills.LocalConfigRelativePath))
	if err := os.MkdirAll(filepath.Dir(config), 0700); err != nil {
		t.Fatal(err)
	}
	setConfig := func(data string) {
		t.Helper()
		if err := os.WriteFile(config, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(success bool, args ...string) sjskills.Envelope {
		t.Helper()
		code, out, stderr := f.run(t, nil, append([]string{"--json"}, args...)...)
		if (code == 0) != success || stderr != "" {
			t.Fatalf("%v: %d %.1000s %s", args, code, out, stderr)
		}
		return decodeStatusEnvelope(t, out)
	}
	const exceptions = `[[preserve]]
name = "personal"
targets = [".agents"]
`
	const optedIn = "profiles = ['dev']\n" + exceptions
	setConfig(exceptions)
	baseline := run(true, "plan", "--global")
	path, digest := writeReviewedPlanEnvelope(t, baseline)
	setConfig(optedIn)
	before := captureFixtureTree(t, dir)
	stale := run(false, "apply", "--global", "--yes", "--approved-plan", path, "--approved-plan-sha256", digest)
	if stale.Result != sjskills.ResultConflict {
		t.Fatal(stale.Error)
	}
	for _, host := range []string{".agents", ".claude"} {
		if _, err := os.Stat(filepath.Join(f.home, host, "skills")); !os.IsNotExist(err) {
			t.Fatal("stale review mutated home", err)
		}
	}
	status := run(true, "status")
	if status.Status.ProjectConfiguration != sjskills.ProjectNotConfigured || !slices.Equal(status.Status.GlobalProfiles, []string{"dev"}) ||
		!slices.ContainsFunc(advisoryFor(t, status, sjskills.ScopeGlobal).Findings, func(v sjskills.AdvisoryFinding) bool {
			return v.Skill == "cleanup-branches" && v.Category == sjskills.AdvisoryMissing
		}) {
		t.Fatal(status.Status, status.Advisories)
	}
	if code, out, _ := f.run(t, nil, "status"); code != 0 || !strings.Contains(out, "Global profiles: dev") {
		t.Fatal(code, out)
	}
	applyGlobal := func() sjskills.Envelope {
		t.Helper()
		plan := run(true, "plan", "--global")
		if !slices.ContainsFunc(plan.Warnings, func(w sjskills.Warning) bool {
			return w.Code == "global-protected" && strings.Contains(w.Message, "personal")
		}) {
			t.Fatal(plan.Warnings)
		}
		path, digest := writeReviewedPlanEnvelope(t, plan)
		result := run(true, "apply", "--global", "--yes", "--approved-plan", path, "--approved-plan-sha256", digest)
		if needsSync(run(true, "plan", "--global").Plan) {
			t.Fatal("global drift after apply")
		}
		return result
	}
	applyGlobal()
	if !reflect.DeepEqual(before, captureFixtureTree(t, dir)) {
		t.Fatal("global apply changed manifest-free repository")
	}
	for _, host := range []string{".agents", ".claude"} {
		if data, err := os.ReadFile(filepath.Join(f.home, host, "skills", "cleanup-branches", "SKILL.md")); err != nil || string(data) != "# cleanup-branches\n" {
			t.Fatal(host, string(data), err)
		}
	}
	if _, err := os.Stat(filepath.Join(f.home, ".claude", "skills", "delegate-ui-to-claude")); !os.IsNotExist(err) {
		t.Fatal("ignored target exception", err)
	}
	other := newStatusCLIFixture(t, "")
	other.home, other.cache = f.home, f.cache
	if err := os.Mkdir(filepath.Join(other.project, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	code, out, stderr := other.run(t, nil, "--json", "status")
	if code != 0 || stderr != "" {
		t.Fatal(code, stderr)
	}
	fresh := decodeStatusEnvelope(t, out)
	advisory := advisoryFor(t, fresh, sjskills.ScopeGlobal)
	if fresh.Status.ProjectConfiguration != sjskills.ProjectNotConfigured || advisory.Freshness != sjskills.AdvisoryFresh || len(advisory.Findings) > 0 {
		t.Fatal(fresh.Status, advisory)
	}

	const manifest = `version = 1
profiles = ["dev"]
preserve = ["consult-mytech"]
[[direct]]
name = "cleanup-branches"
source = "./absent"
`
	manifestPath := filepath.Join(dir, "sjskills.toml")
	if err := os.WriteFile(manifestPath, []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, ".agents", "skills")
	for _, name := range []string{"cleanup-branches", "consult-mytech", "personal"} {
		writePlanFixtureSkill(t, filepath.Join(root, name), "# local\n")
	}
	project := run(true, "plan")
	if len(project.Plan.Desired.Skills) != 0 {
		t.Fatal(project.Plan.Desired)
	}
	for _, code := range []string{"profile-shadowed", "direct-shadowed", "global-shadow", "project-preserved"} {
		if !slices.ContainsFunc(project.Warnings, func(w sjskills.Warning) bool { return w.Code == code }) {
			t.Fatal(code, project.Warnings)
		}
	}
	// A verified copy in the other host cannot authorize retiring this copy.
	globalCopy := filepath.Join(f.home, ".agents", "skills", "cleanup-branches")
	writePlanFixtureSkill(t, globalCopy, "local edit\n")
	before = captureFixtureTree(t, dir)
	if e := run(false, "apply", "--yes"); e.Result != sjskills.ResultConflict || !reflect.DeepEqual(before, captureFixtureTree(t, dir)) {
		t.Fatal(e.Error)
	}
	batch := []string{"sync", "--all", "--root", dir}
	dry := run(true, append(batch, "--dry-run")...)
	for _, scope := range dry.Sync.Scopes {
		if !slices.Equal(scope.Before.Plan.Desired.GlobalProfiles, []string{"dev"}) {
			t.Fatal(scope.Root)
		}
	}
	path, digest = writeReviewedPlanEnvelope(t, run(true, "plan", "--global"))
	done := run(true, append(batch, "--yes", "--approved-plan", path, "--approved-plan-sha256", digest)...)
	for _, s := range done.Sync.Scopes {
		if s.After == nil || needsSync(s.After.Plan) || !strings.Contains(syncQuarantine(t, s), "status=committed") {
			t.Fatal(s.Root, s.Error)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "cleanup-branches")); !os.IsNotExist(err) {
		t.Fatal("shadow remains", err)
	}
	for _, name := range []string{"consult-mytech", "personal"} {
		if data, err := os.ReadFile(filepath.Join(root, name, "SKILL.md")); err != nil || string(data) != "# local\n" {
			t.Fatal(name, err)
		}
	}
	if data, err := os.ReadFile(manifestPath); err != nil || string(data) != manifest {
		t.Fatal("manifest changed", err)
	}
	setConfig("profiles = []\n" + exceptions)
	removed := applyGlobal()
	if !slices.ContainsFunc(removed.Evidence, func(e sjskills.Evidence) bool {
		return e.Kind == "quarantine" && strings.Contains(e.Detail, "status=committed")
	}) {
		t.Fatal("no recovery ID")
	}
	if _, err := os.Stat(globalCopy); !os.IsNotExist(err) {
		t.Fatal("removed profile still active", err)
	}
	if got := run(true, "plan", "--global"); !reflect.DeepEqual(got.Plan.Desired, baseline.Plan.Desired) {
		t.Fatal("baseline changed")
	}
	if e := run(true, "plan"); !slices.ContainsFunc(e.Plan.Operations, func(op sjskills.PlanOperation) bool {
		return op.Skill == "cleanup-branches" && op.Action == sjskills.PlanActionInstall
	}) {
		t.Fatal("project selection did not resume")
	}
}

func TestGlobalProfilesCannotBeRetiredByHomeManifest(t *testing.T) {
	f := newStatusCLIFixture(t, "version = 1\nprofiles = ['dev']\n")
	f.home = f.project
	if err := os.MkdirAll(filepath.Join(f.home, ".config", "sjskills"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.home, sjskills.LocalConfigRelativePath), []byte("profiles=['dev']"), 0600); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := f.run(t, nil, "--no-status-check", "apply", "--yes"); code == 0 || !strings.Contains(stderr, "separate from the global home") {
		t.Fatalf("home project apply: %d %s", code, stderr)
	}
}

func TestUnknownGlobalProfileBlocksBothScopesBeforeStaging(t *testing.T) {
	f := newStatusCLIFixture(t, "version = 1\nprofiles = ['dev']\n")
	path := filepath.Join(f.home, sjskills.LocalConfigRelativePath)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("profiles=['missing']"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"plan", "--global"}, {"apply", "--yes"}} {
		code, _, stderr := f.run(t, nil, args...)
		if code == 0 || !strings.Contains(stderr, "unknown profile") {
			t.Fatalf("%v: %d %s", args, code, stderr)
		}
	}
	_, out, _ := f.run(t, nil, "--json", "status")
	status := decodeStatusEnvelope(t, out)
	for _, scope := range []sjskills.Scope{sjskills.ScopeProject, sjskills.ScopeGlobal} {
		a := advisoryFor(t, status, scope)
		if a.Freshness != sjskills.AdvisoryUnavailable || !strings.Contains(a.Error, "local.toml") {
			t.Fatal(a)
		}
	}
	if status.Status.ProjectConfiguration != sjskills.ProjectConfigured || len(f.calls(t)) != 0 {
		t.Fatal("global configuration error attributed to project or reached staging")
	}
}
