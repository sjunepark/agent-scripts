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
			if s.Plan.Operations[len(s.Plan.Operations)-1].Action != PlanActionBlocked {
				t.Fatal("ordinary plan allowed a link")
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
