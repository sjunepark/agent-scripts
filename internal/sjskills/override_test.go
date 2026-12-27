package sjskills

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func overrideProjectPlan(t *testing.T, s *ProjectApplySession) {
	t.Helper()
	s.Override = true
	plan, err := refreshApplyPlan(s)
	if err != nil {
		t.Fatal(err)
	}
	s.Plan = plan
}

func linkFixture(t *testing.T, path, target string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Skipf("links unavailable: %v", err)
	}
}

func TestOverrideLinkQuarantineAndRestore(t *testing.T) {
	for _, name := range []string{"demo", "extra"} {
		t.Run(name, func(t *testing.T) {
			s, _, skill, expected := newApplyFixture(t, []Target{TargetAgents})
			dest := filepath.Join(s.Layout.AgentsSkillsPath, name)
			source := t.TempDir()
			marker := filepath.Join(source, "keep")
			if err := os.WriteFile(marker, []byte("working copy"), 0o600); err != nil {
				t.Fatal(err)
			}
			linkFixture(t, dest, source)
			makeSessionPlanCurrent(t, s)
			if name == skill.Name && s.Plan.Operations[0].Action != PlanActionBlocked {
				t.Fatal("unowned noncentral link allowed")
			}
			if name != skill.Name && !hasPlanWarning(s.Plan.Warnings, "unmanaged-preserved", name) {
				t.Fatal("unrelated link not preserved")
			}
			overrideProjectPlan(t, s)
			result, err := ApplyProjectChanges(context.Background(), s, updateTestDeps())
			if err != nil {
				t.Fatal(err)
			}
			manifest := readUpdateManifest(t, s)
			entry := manifest.Entries[0]
			if entry.TreeHashAlgorithm != symlinkHashAlgorithm || entry.OldSourceIdentity != "" || entry.OldTreeHash != symlinkHash(source).Digest {
				t.Fatalf("incorrect link evidence: %+v", entry)
			}
			backup := filepath.Join(s.Layout.QuarantinePath, result.Quarantine.ID, entry.QuarantinedPlacement)
			if got, err := os.Readlink(backup); err != nil || got != source {
				t.Fatalf("wrong backup %q %v", got, err)
			}
			if hashPlacedSkill(t, s, skill.Name, TargetAgents) != expected {
				t.Fatal("replacement differs from snapshot")
			}
			if name == skill.Name {
				if _, err := RestoreProjectQuarantine(context.Background(), s.Layout, result.Quarantine.ID, ApplyDeps{}); err == nil {
					t.Fatal("restore overwrote an active copy")
				}
				if err := os.Rename(dest, filepath.Join(s.Layout.Root, "aside")); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := RestoreProjectQuarantine(context.Background(), s.Layout, result.Quarantine.ID, ApplyDeps{}); err != nil {
				t.Fatal(err)
			}
			if got, err := os.Readlink(dest); err != nil || got != source {
				t.Fatalf("link not restored: %q %v", got, err)
			}
			if data, err := os.ReadFile(marker); err != nil || string(data) != "working copy" {
				t.Fatalf("link destination changed: %s %v", data, err)
			}
			for _, record := range readApplyState(t, s).Records {
				if record.Skill == name {
					t.Fatal("restored link acquired ownership")
				}
			}
		})
	}
}

func TestOverrideLinkRollbackAndRetarget(t *testing.T) {
	for _, mode := range []string{"retarget", "rollback"} {
		t.Run(mode, func(t *testing.T) {
			s, _, skill, _ := newApplyFixture(t, []Target{TargetAgents})
			dest := filepath.Join(s.Layout.AgentsSkillsPath, skill.Name)
			target := filepath.Join("..", "missing")
			linkFixture(t, dest, target)
			overrideProjectPlan(t, s)
			deps := updateTestDeps()
			if mode == "retarget" {
				deps.beforeQuarantine = func(AppliedPlacement) error {
					if err := os.Remove(dest); err != nil {
						return err
					}
					target = filepath.Join("..", "other")
					return os.Symlink(target, dest)
				}
			} else {
				deps.BeforePublish = func(AppliedPlacement) error { return errors.New("publication interrupted") }
			}
			result, err := ApplyProjectChanges(context.Background(), s, deps)
			if err == nil || result.Quarantine == nil || result.Quarantine.Status != ProjectQuarantineRolledBack {
				t.Fatalf("expected rollback, got %+v, %v", result.Quarantine, err)
			}
			if got, err := os.Readlink(dest); err != nil || got != target {
				t.Fatalf("link lost: %q %v", got, err)
			}
		})
	}
}

func TestOverrideCannotClaimMatchingCopy(t *testing.T) {
	s, _, skill, expected := newApplyFixture(t, []Target{TargetAgents})
	dest := filepath.Join(s.Layout.AgentsSkillsPath, skill.Name)
	if writeGlobalSkill(t, s.Layout.AgentsSkillsPath, skill.Name, "demo\n") != expected {
		t.Fatal("fixture mismatch")
	}
	before, err := lstatIdentity(dest)
	if err != nil {
		t.Fatal(err)
	}
	overrideProjectPlan(t, s)
	s.Override = false
	if _, err := ApplyProjectChanges(context.Background(), s, updateTestDeps()); err == nil {
		t.Fatal("apply dropped explicit override requirement")
	}
	s.Override = true
	if _, err := ApplyProjectChanges(context.Background(), s, updateTestDeps()); err != nil {
		t.Fatal(err)
	}
	after, err := os.Lstat(dest)
	if err != nil || os.SameFile(before, after) {
		t.Fatalf("copy was adopted: %v", err)
	}
	entry := readUpdateManifest(t, s).Entries[0]
	if entry.OldSourceIdentity != "" || entry.NewTreeHash != entry.OldTreeHash {
		t.Fatalf("unexpected ownership: %+v", entry)
	}
}

func TestOverrideKeepsNonRecoverableBlocks(t *testing.T) {
	for _, mode := range []string{"managed-link", "source-mismatch", "bad-state", "unsafe-root", "file"} {
		t.Run(mode, func(t *testing.T) {
			s, _, skill, _ := newApplyFixture(t, []Target{TargetAgents})
			dest := filepath.Join(s.Layout.AgentsSkillsPath, skill.Name)
			applyFixture(t, s)
			switch mode {
			case "managed-link":
				if err := os.Rename(dest, filepath.Join(s.Layout.Root, "original")); err != nil {
					t.Fatal(err)
				}
				linkFixture(t, dest, t.TempDir())
			case "source-mismatch":
				state := readApplyState(t, s)
				state.Records[0].SourceIdentity = "github:other/owner"
				data, err := marshalApplyState(state)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(s.Layout.ReconcilerStatePath, data, 0o600); err != nil {
					t.Fatal(err)
				}
			case "bad-state":
				if err := os.WriteFile(s.Layout.ReconcilerStatePath, []byte("bad"), 0o600); err != nil {
					t.Fatal(err)
				}
			case "unsafe-root":
				linkFixture(t, s.Layout.ClaudeSkillsPath, t.TempDir())
			case "file":
				if err := os.WriteFile(filepath.Join(s.Layout.AgentsSkillsPath, "other"), []byte("keep"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			overrideProjectPlan(t, s)
			if len(operationsWithActions(s.Plan.Operations, PlanActionBlocked)) == 0 {
				t.Fatal("conflict bypassed")
			}
			if _, err := ApplyProjectChanges(context.Background(), s, updateTestDeps()); err == nil {
				t.Fatal("unsafe override")
			}
		})
	}
}

func TestCentralReplacementRequiresFreshEvidence(t *testing.T) {
	for _, mode := range []string{"matching", "link", "retarget", "file", "untrusted", "different-source"} {
		t.Run(mode, func(t *testing.T) {
			s, _, skill, expected := newApplyFixture(t, []Target{TargetAgents})
			skill.Origin = "profile:dev"
			s.Desired.Skills[0] = skill
			s.Materialized.snapshots[skill.Name].Skill = skill
			dest := filepath.Join(s.Layout.AgentsSkillsPath, skill.Name)
			target := t.TempDir()
			marker := filepath.Join(target, "untouched")
			if err := os.WriteFile(marker, []byte("keep"), 0600); err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "link", "retarget":
				linkFixture(t, dest, target)
			case "file":
				if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(dest, []byte("regular file"), 0600); err != nil {
					t.Fatal(err)
				}
			case "different-source", "untrusted":
				makeSessionPlanCurrent(t, s)
				applyFixture(t, s)
				data := []byte("invalid")
				if mode == "different-source" {
					state := readApplyState(t, s)
					state.Records[0].SourceIdentity = "github:another/source"
					var err error
					data, err = marshalApplyState(state)
					if err != nil {
						t.Fatal(err)
					}
				}
				if err := os.WriteFile(s.Layout.ReconcilerStatePath, data, 0600); err != nil {
					t.Fatal(err)
				}
			default:
				writeGlobalSkill(t, s.Layout.AgentsSkillsPath, skill.Name, "demo\n")
			}
			makeSessionPlanCurrent(t, s)
			before, err := lstatIdentity(dest)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "file" || mode == "different-source" || mode == "untrusted" {
				if len(operationsWithActions(s.Plan.Operations, PlanActionBlocked)) == 0 {
					t.Fatal("unsafe replacement allowed")
				}
				if _, err := ApplyProjectChanges(context.Background(), s, updateTestDeps()); err == nil {
					t.Fatal("unsafe apply succeeded")
				}
				return
			}
			if len(s.Plan.Operations) != 1 || s.Plan.Operations[0].Reason != string(ProjectStateReasonOverrideUnmanaged) {
				t.Fatal(s.Plan.Operations)
			}
			if mode == "retarget" {
				if err := os.Remove(dest); err != nil {
					t.Fatal(err)
				}
				other := t.TempDir()
				linkFixture(t, dest, other)
				if _, err := ApplyProjectChanges(context.Background(), s, updateTestDeps()); err == nil {
					t.Fatal("stale plan accepted")
				}
				if got, err := os.Readlink(dest); err != nil || got != other {
					t.Fatal("retargeted link changed", got, err)
				}
				return
			}
			result, err := ApplyProjectChanges(context.Background(), s, updateTestDeps())
			if err != nil || result.Quarantine == nil || result.Quarantine.Status != ProjectQuarantineCommitted {
				t.Fatal(result.Quarantine, err)
			}
			entry := readUpdateManifest(t, s).Entries[0]
			backup := filepath.Join(s.Layout.QuarantinePath, result.Quarantine.ID, entry.QuarantinedPlacement)
			saved, err := os.Lstat(backup)
			if err != nil || !os.SameFile(before, saved) || entry.OldSourceIdentity != "" {
				t.Fatal("unowned preimage missing or adopted", entry, err)
			}
			if got := hashPlacedSkill(t, s, skill.Name, TargetAgents); got != expected {
				t.Fatal("unexpected published tree", got)
			}
			if b, err := os.ReadFile(marker); err != nil || string(b) != "keep" {
				t.Fatal("link target changed")
			}
		})
	}
}

func TestProjectPreserveAppliesEvenWithOverride(t *testing.T) {
	for _, input := range []string{"['../escape']", "['demo','demo']", "['z','a']"} {
		if _, err := ParseManifest([]byte("version=1\nprofiles=['dev']\npreserve=" + input)); err == nil {
			t.Fatal("invalid exception accepted", input)
		}
	}
	s, _, skill, _ := newApplyFixture(t, []Target{TargetAgents})
	applyFixture(t, s)
	before := readApplyState(t, s)
	preserved := writeGlobalSkill(t, s.Layout.AgentsSkillsPath, skill.Name, "local edits\n")
	linkFixture(t, filepath.Join(s.Layout.ClaudeSkillsPath, skill.Name), t.TempDir())
	s.Desired = DesiredState{Scope: ScopeProject, Preserve: []string{skill.Name}, GlobalCopies: map[string][]Target{skill.Name: {TargetAgents, TargetClaude}}}
	s.Expected = map[string]TreeHash{}
	addApplyFixtureSkill(t, s, "another", []Target{TargetAgents})
	makeSessionPlanCurrent(t, s)
	overrideProjectPlan(t, s)
	if len(s.Plan.Operations) != 1 || s.Plan.Operations[0].Skill != "another" {
		t.Fatal(s.Plan.Operations)
	}
	if _, err := ApplyProjectChanges(context.Background(), s, updateTestDeps()); err != nil {
		t.Fatal(err)
	}
	after := readApplyState(t, s)
	if len(after.Records) != 2 || after.Records[1] != before.Records[0] || hashPlacedSkill(t, s, skill.Name, TargetAgents) != preserved {
		t.Fatal("preserved content or provenance changed", after)
	}
}
