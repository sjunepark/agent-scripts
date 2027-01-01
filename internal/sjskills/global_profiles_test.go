package sjskills

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestGlobalProfilesUseCentralDeclarations(t *testing.T) {
	registry, err := ReadRegistry("testdata/registry-v5.json")
	if err != nil {
		t.Fatal(err)
	}
	profiles := []string{"dev", "kicpa-private"}
	global, err := ResolveGlobal(registry, profiles...)
	if err != nil {
		t.Fatal(err)
	}
	project, err := ResolveProject(registry, Manifest{Version: ManifestVersion, Profiles: profiles}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(global.Skills) != len(registry.Global.Baseline)+len(project.Skills) {
		t.Fatal(global)
	}
	for _, want := range project.Skills {
		want.Scope = ScopeGlobal
		if !slices.ContainsFunc(global.Skills, func(got DesiredSkill) bool { return reflect.DeepEqual(got, want) }) {
			t.Fatalf("lost central metadata: %+v", want)
		}
	}
	dedup, err := ResolveProject(registry, Manifest{Version: ManifestVersion, Profiles: profiles}, "", profiles...)
	if err != nil || len(dedup.Skills) != 0 || !dedup.ShadowsGlobal(TargetAgents, "delegate-ui-to-claude") || dedup.ShadowsGlobal(TargetClaude, "delegate-ui-to-claude") {
		t.Fatalf("profile overlap: %+v, %v", dedup, err)
	}
	for _, names := range [][]string{{"unknown"}, {"dev", "dev"}, {"go", "dev"}, {"../dev"}} {
		if _, err := ResolveGlobal(registry, names...); err == nil {
			t.Errorf("accepted profiles %q", names)
		}
	}
}

func TestGlobalProfileConfigAndPreservation(t *testing.T) {
	layout, err := LayoutForGlobal(canonicalTempHome(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, data := range []string{"profiles = 'dev'", "profiles = [1]", "profiles=['dev','dev']", "profiles=['go','dev']", "profiles=['../dev']", "profiles=['dev']\n[[direct]]\nname='personal'"} {
		writeGlobalPreserves(t, layout, data)
		if _, err := ReadGlobalProfiles(layout.Home); err == nil {
			t.Errorf("accepted %q", data)
		}
	}
	writeGlobalPreserves(t, layout, "profiles=['dev']\n[[preserve]]\nname='former'\ntargets=['.agents']")
	inventory, err := InspectGlobal(layout)
	if err != nil {
		t.Fatal(err)
	}
	registry := minimalGlobalRegistry(t)
	desired, err := ResolveGlobal(registry, "dev")
	if err != nil {
		t.Fatal(err)
	}
	hash := writeGlobalSkill(t, t.TempDir(), "base", "body")
	_, err = ClassifyGlobalWithOverride(registry, desired, map[string]TreeHash{"base": hash, "former": hash}, inventory)
	var issue *Issue
	if !errors.As(err, &issue) || issue.Code != IssueCollision {
		t.Fatalf("preserve overlap: %v", err)
	}
}

func TestGlobalProfileChangeInvalidatesActiveTransactions(t *testing.T) {
	for _, phase := range []string{"before lock", "before commit"} {
		t.Run(phase, func(t *testing.T) {
			session := newGlobalApplyFixture(t)
			change := func() error { writeGlobalPreserves(t, session.Layout, "profiles = ['dev']"); return nil }
			deps := ApplyDeps{beforeLock: change}
			if phase == "before commit" {
				deps = ApplyDeps{beforeCommit: change}
			}
			if _, err := ApplyGlobalChanges(context.Background(), session, deps); err == nil {
				t.Fatal("accepted changed profiles")
			}
			for _, root := range []string{session.Layout.AgentsSkillsPath, session.Layout.ClaudeSkillsPath} {
				if _, err := os.Lstat(filepath.Join(root, "base")); !os.IsNotExist(err) {
					t.Fatal("global mutation survived", err)
				}
			}
		})
	}
	t.Run("project removal", func(t *testing.T) {
		session, _, skill, hash := removedApplyFixture(t, []Target{TargetAgents})
		layout, err := LayoutForGlobal(canonicalTempHome(t))
		if err != nil {
			t.Fatal(err)
		}
		writeGlobalPreserves(t, layout, "profiles=['dev']")
		session.GlobalHome = layout.Home
		session.Desired.GlobalProfiles = []string{"dev"}
		session.Desired.GlobalCopies = map[string][]Target{skill.Name: {TargetAgents}}
		makeSessionPlanCurrent(t, session)
		_, err = ApplyProjectChanges(context.Background(), session, ApplyDeps{beforeCommit: func() error { return os.Remove(layout.LocalConfigPath) }})
		if err == nil || hashPlacedSkill(t, session, skill.Name, TargetAgents) != hash {
			t.Fatal("expected restored shadow", err)
		}
	})
}
