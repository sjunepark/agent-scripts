package sjskills

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeGlobalPreserves(t *testing.T, layout GlobalLayout, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(layout.LocalConfigPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(layout.LocalConfigPath, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestGlobalPreserveSkipsLinkedSkillsDuringApplyAndStatus(t *testing.T) {
	session := newGlobalApplyFixture(t)
	layout := session.Layout
	writeGlobalPreserves(t, layout, `[[preserve]]
name = "drive-process"
targets = [".agents", ".claude"]
[[preserve]]
name = "draft"
targets = [".agents"]
`)
	outside := canonicalTempHome(t)
	source := filepath.Join(outside, "drive-process")
	want := writeGlobalSkill(t, outside, "drive-process", "working copy\n")
	for _, root := range []string{layout.AgentsSkillsPath, layout.ClaudeSkillsPath} {
		writeGlobalSkill(t, root, "draft", "draft\n")
		if err := os.Symlink(source, filepath.Join(root, "drive-process")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	session = replanGlobalApplyFixture(t, session, session.Registry)
	inventory, err := InspectGlobal(layout)
	if err != nil {
		t.Fatal(err)
	}
	override, err := ClassifyGlobalWithOverride(session.Registry, session.Desired, session.Expected, inventory)
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range override.Managed.States {
		if state.Skill == "drive-process" || state.Skill == "draft" && state.Target == TargetAgents {
			t.Fatalf("override included preserved placement: %+v", state)
		}
	}
	for _, target := range []Target{TargetAgents, TargetClaude} {
		if hasGlobalOperation(session.Plan, "drive-process", target) {
			t.Fatalf("local symlink in operations: %#v", session.Plan.Operations)
		}
	}
	if hasGlobalOperation(session.Plan, "draft", TargetAgents) {
		t.Fatal("preserved directory in operations")
	}
	assertGlobalAction(t, session.Plan, PlanActionQuarantine, "draft", TargetClaude)
	var warnings int
	for _, warning := range session.Plan.Warnings {
		if warning.Code == "global-protected" && strings.Contains(warning.Message, "local.toml") {
			warnings++
		}
	}
	if warnings != 3 {
		t.Fatalf("expected one warning per exception: %+v", session.Plan.Warnings)
	}
	result, err := ApplyGlobalChanges(context.Background(), session, ApplyDeps{})
	if err != nil || len(result.Quarantined) != 1 || len(result.Installed) != 2 {
		t.Fatalf("apply = %+v, %v", result, err)
	}
	for _, root := range []string{layout.AgentsSkillsPath, layout.ClaudeSkillsPath} {
		if dest, err := os.Readlink(filepath.Join(root, "drive-process")); err != nil || dest != source {
			t.Fatalf("symlink target = %q, %v", dest, err)
		}
	}
	if hashSkillAt(t, source) != want {
		t.Fatal("linked source changed")
	}
	if _, err := os.Stat(filepath.Join(layout.AgentsSkillsPath, "draft", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	scope, err := ResolveStatusScope(layout.Home, session.Registry, true)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := InspectStatusPlan(scope, session.Expected)
	if err != nil || len(summarizeStatus(plan)) != 0 {
		t.Fatalf("status after apply = %+v, %v", summarizeStatus(plan), err)
	}
	if err := os.Remove(layout.LocalConfigPath); err != nil {
		t.Fatal(err)
	}
	plan, err = InspectStatusPlan(scope, session.Expected)
	if err != nil || len(summarizeStatus(plan)) != 3 {
		t.Fatalf("status after removing exceptions = %+v, %v", summarizeStatus(plan), err)
	}
}

func TestGlobalPreserveRejectsUnsafeConfig(t *testing.T) {
	layout, err := LayoutForGlobal(canonicalTempHome(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, config := range []string{
		"[[preserve",
		"preserved = []",
		"[[preserve]]\nname = 'x'\ntargets = ['.agents']\nextra = true",
		"[[preserve]]\nname = '../x'\ntargets = ['.agents']",
		"[[preserve]]\nname = 'x'",
		"[[preserve]]\nname = 'x'\ntargets = ['.pi']",
		"[[preserve]]\nname = 'x'\ntargets = ['.agents','.agents']",
		"[[preserve]]\nname = 'synced'\ntargets = ['.claude']",
		strings.Repeat(" ", 65537),
	} {
		writeGlobalPreserves(t, layout, config)
		if _, err := InspectGlobal(layout); err == nil {
			t.Fatalf("accepted invalid configuration (length %d)", len(config))
		}
	}
}

func TestGlobalPreserveRefusesSymlinkedConfigAncestor(t *testing.T) {
	layout, err := LayoutForGlobal(canonicalTempHome(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(layout.Home, ".config")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := InspectGlobal(layout); err == nil {
		t.Fatal("accepted symlinked configuration directory")
	}
}

func TestGlobalPreserveRejectsOwnedAndDesiredPlacements(t *testing.T) {
	session := newGlobalApplyFixture(t)
	writeGlobalPreserves(t, session.Layout, "[[preserve]]\nname = 'base'\ntargets = ['.agents']")
	inventory, err := InspectGlobal(session.Layout)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ClassifyGlobal(session.Registry, session.Desired, session.Expected, inventory); err == nil {
		t.Fatal("accepted exception for missing baseline skill")
	}
	writeGlobalPreserves(t, session.Layout, "[[preserve]]\nname = 'former'\ntargets = ['.agents']")
	writeLegacyGlobalState(t, session.Layout.ProvenanceStatePath, []legacyGlobalRecordFixture{{
		Root: "shared", Skill: "former", Source: "example/skills", RecordedAt: fixedApplyTime(),
		HashAlgorithm: TreeHashAlgorithmSHA256V3, Hash: session.Expected["base"].Digest,
	}})
	inventory, err = InspectGlobal(session.Layout)
	if err != nil || !inventory.StateTrusted {
		t.Fatalf("untrusted fixture: %+v, %v", inventory.Problems, err)
	}
	if _, err := ClassifyGlobal(session.Registry, session.Desired, session.Expected, inventory); err == nil {
		t.Fatal("accepted exception for former managed placement")
	}
}

func TestGlobalPreserveChangeInvalidatesReviewEvenWhenAbsent(t *testing.T) {
	session := newGlobalApplyFixture(t)
	_, err := ApplyGlobalChanges(context.Background(), session, ApplyDeps{
		beforeLock: func() error {
			writeGlobalPreserves(t, session.Layout, "[[preserve]]\nname = 'draft'\ntargets = ['.agents']")
			return nil
		},
	})
	if err == nil || !strings.Contains(err.Error(), "global state changed after planning") {
		t.Fatalf("expected review conflict, got %v", err)
	}
}

func TestGlobalPreserveAddedDuringApplyRollsBackRemoval(t *testing.T) {
	s := newGlobalApplyFixture(t)
	hash := writeGlobalSkill(t, s.Layout.AgentsSkillsPath, "extra", "local")
	s = replanGlobalApplyFixture(t, s, s.Registry)
	_, err := ApplyGlobalChanges(context.Background(), s, ApplyDeps{beforeCommit: func() error {
		writeGlobalPreserves(t, s.Layout, "[[preserve]]\nname='extra'\ntargets=['.agents']")
		return nil
	}})
	if err == nil || hashSkillAt(t, filepath.Join(s.Layout.AgentsSkillsPath, "extra")) != hash {
		t.Fatalf("expected a conflict and original copy, got %v", err)
	}
}

func TestGlobalPreserveBlocksReinstatingOwnership(t *testing.T) {
	s := newGlobalApplyFixture(t)
	hash := writeGlobalSkill(t, s.Layout.AgentsSkillsPath, "former", "old")
	writeLegacyGlobalState(t, s.Layout.ProvenanceStatePath, []legacyGlobalRecordFixture{{
		Root: "shared", Skill: "former", Source: "example/skills", RecordedAt: fixedApplyTime(), HashAlgorithm: hash.Algorithm, Hash: hash.Digest,
	}})
	s = replanGlobalApplyFixture(t, s, s.Registry)
	result, err := ApplyGlobalChanges(context.Background(), s, ApplyDeps{})
	if err != nil || result.Quarantine == nil {
		t.Fatalf("apply failed: %v", err)
	}
	preserve := "[[preserve]]\nname='former'\ntargets=['.agents']"
	for _, config := range []string{preserve, "[[preserve"} {
		_, err = RestoreGlobalQuarantine(context.Background(), s.Layout, result.Quarantine.ID, ApplyDeps{beforeRestoreCommit: func() error {
			writeGlobalPreserves(t, s.Layout, config)
			return nil
		}})
		if err == nil || !strings.Contains(err.Error(), "local preservation settings changed") {
			t.Fatalf("expected restore to detect changed settings: %v", err)
		}
		if _, err := os.Lstat(filepath.Join(s.Layout.AgentsSkillsPath, "former")); !os.IsNotExist(err) {
			t.Fatalf("restore did not roll back: %v", err)
		}
		if err := os.Remove(s.Layout.LocalConfigPath); err != nil {
			t.Fatal(err)
		}
	}
	writeGlobalPreserves(t, s.Layout, preserve)
	_, err = RestoreGlobalQuarantine(context.Background(), s.Layout, result.Quarantine.ID, ApplyDeps{})
	if err == nil || !strings.Contains(err.Error(), "local preservation setting") {
		t.Fatalf("expected ownership conflict: %v", err)
	}
}
