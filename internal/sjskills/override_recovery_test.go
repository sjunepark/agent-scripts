package sjskills

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOverrideLinkCrashRecovery(t *testing.T) {
	const phaseEnv = "SJSKILLS_LINK_CRASH"
	const rootEnv = "SJSKILLS_LINK_ROOT"
	const stageEnv = "SJSKILLS_LINK_STAGE"
	if phase := os.Getenv(phaseEnv); phase != "" {
		session, _, _, _ := newApplyFixtureAt(t, os.Getenv(rootEnv), os.Getenv(stageEnv), []Target{TargetAgents})
		deps := updateTestDeps()
		switch phase {
		case "prepared":
			deps.afterQuarantineRunSync = func() { os.Exit(91) }
		case "quarantined":
			deps.BeforePublish = func(AppliedPlacement) error { os.Exit(91); return nil }
		case "published":
			deps.afterStateCommit = func() { os.Exit(91) }
		case "restored":
			_, _ = RestoreProjectQuarantine(context.Background(), session.Layout, testQuarantineID, ApplyDeps{afterStateCommit: func() { os.Exit(91) }})
			os.Exit(92)
		default:
			t.Fatal(phase)
		}
		overrideProjectPlan(t, session)
		_, _ = ApplyProjectChanges(context.Background(), session, deps)
		os.Exit(92)
	}

	for _, phase := range []string{"prepared", "quarantined", "published", "restored"} {
		t.Run(phase, func(t *testing.T) {
			session, _, skill, _ := newApplyFixture(t, []Target{TargetAgents})
			link := filepath.Join(session.Layout.AgentsSkillsPath, skill.Name)
			if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
				t.Fatal(err)
			}
			target := t.TempDir()
			if err := os.Symlink(target, link); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			original, err := lstatIdentity(link)
			if err != nil {
				t.Fatal(err)
			}
			overrideProjectPlan(t, session)
			ctx := context.Background()
			if phase == "restored" {
				if _, err := ApplyProjectChanges(ctx, session, updateTestDeps()); err != nil {
					t.Fatal(err)
				}
				removeRestoreDestinations(t, session, skill, []Target{TargetAgents})
			}
			runModifiedRecoveryChild(t, "TestOverrideLinkCrashRecovery", phaseEnv+"="+phase, rootEnv+"="+session.Layout.Root, stageEnv+"="+session.Materialized.root)
			if phase == "restored" {
				if _, err := RestoreProjectQuarantine(ctx, session.Layout, testQuarantineID, ApplyDeps{}); err == nil || !strings.Contains(err.Error(), "rerun restore") {
					t.Fatalf("restore recovery: %v", err)
				}
				if _, err := os.Lstat(link); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("recovery left destination occupied: %v", err)
				}
				for range 2 {
					if _, err := RestoreProjectQuarantine(ctx, session.Layout, testQuarantineID, ApplyDeps{}); err != nil {
						t.Fatal(err)
					}
				}
				if len(readApplyState(t, session).Records) != 0 {
					t.Fatal("restored link gained provenance")
				}
			} else {
				if _, err := ApplyProjectChanges(ctx, session, updateTestDeps()); err == nil || !strings.Contains(err.Error(), "rerun apply") {
					t.Fatalf("apply recovery: %v", err)
				}
				if _, err := os.Lstat(session.Layout.ReconcilerStatePath); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("recovery left provenance behind: %v", err)
				}
			}
			if info, err := os.Lstat(link); err != nil || !os.SameFile(original, info) {
				t.Fatalf("original link was not recovered: %v", err)
			}
			if entries, err := os.ReadDir(target); err != nil || len(entries) != 0 {
				t.Fatalf("link target changed: %v, %v", entries, err)
			}
		})
	}
}

func TestRecoveryAllowsOnlyRecordedLeafLinks(t *testing.T) {
	root := t.TempDir()
	link := filepath.Join(root, "link")
	if err := os.Symlink(t.TempDir(), link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, _, err := inspectRecoveryTree(link, link, symlinkHashAlgorithm); err == nil {
		t.Fatal("linked root accepted as a leaf link")
	}
	if _, _, err := inspectRecoveryTree(root, link, TreeHashAlgorithmSHA256V3); err == nil {
		t.Fatal("unexpected leaf link accepted as a directory")
	}
	if _, _, err := inspectRecoveryTree(root, filepath.Join(link, "skill"), symlinkHashAlgorithm); err == nil {
		t.Fatal("linked ancestor accepted as a leaf link")
	}
}
