package main

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sjunepark/agent-scripts/internal/sjskills"
)

func TestExternalOverrideQuarantinesUnmanagedDesiredCopy(t *testing.T) {
	for _, scope := range []string{"project", "global"} {
		t.Run(scope, func(t *testing.T) {
			dir := t.TempDir()
			env := isolatedExternalHomes(t)
			root, skill := dir, "fixture-skill"
			if scope == "global" {
				root, skill = env["HOME"], "sjskills"
				env["USERPROFILE"] = root
			} else {
				manifest := "version = 1\n[[direct]]\nname = \"fixture-skill\"\nsource = \"example/fixture-skill\"\n"
				if err := os.WriteFile(filepath.Join(dir, "sjskills.toml"), []byte(manifest), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			dest := filepath.Join(root, ".agents", "skills", skill)
			writePlanFixtureSkill(t, dest, "# local\n")
			before := captureFixtureTree(t, root)
			run := func(args ...string) string {
				t.Helper()
				if scope == "global" {
					args = append(args, "--global")
				}
				code, stdout, stderr := runCLIWithEnvironment(t, dir, env, append([]string{"--json"}, args...)...)
				if code != 0 || stderr != "" {
					t.Fatalf("%v: %d %s %s", args, code, stdout, stderr)
				}
				return stdout
			}
			check := func(output, action string) {
				t.Helper()
				for _, op := range decodeEnvelope(t, output).Plan.Operations {
					if op.Target == ".agents" && op.Skill == skill && op.Action == action {
						return
					}
				}
				t.Fatalf("missing %s for %s: %s", action, skill, output)
			}
			plan := run("plan")
			args := []string{"apply", "--yes"}
			if scope == "project" {
				check(plan, "blocked")
				plan = run("plan", "--override")
				args = append(args, "--override")
			}
			check(plan, "update")
			if !reflect.DeepEqual(before, captureFixtureTree(t, root)) {
				t.Fatal("override plan changed the selected scope")
			}
			if scope == "global" {
				path, digest := writeReviewedPlan(t, []byte(plan))
				args = append(args, "--approved-plan", path, "--approved-plan-sha256", digest)
			}
			result := decodeEnvelope(t, run(args...))
			if !strings.HasSuffix(serializedEvidenceDetail(result.Evidence, "quarantine"), " status=committed") {
				t.Fatal("missing committed quarantine", result.Evidence)
			}
			check(run("plan"), "unchanged")
			if data, err := os.ReadFile(filepath.Join(dest, "SKILL.md")); err != nil || string(data) != "# "+skill+"\n" {
				t.Fatalf("unexpected replacement %q, %v", data, err)
			}
		})
	}
}

func TestExternalOverrideRequiresMatchingGlobalApprovalEvenWithoutConflict(t *testing.T) {
	dir := t.TempDir()
	env := isolatedExternalHomes(t)
	env["USERPROFILE"] = env["HOME"]
	before := captureFixtureTree(t, env["HOME"])
	for _, reviewOverride := range []bool{false, true} {
		plan := []string{"--json", "plan", "--global"}
		apply := []string{"--json", "apply", "--global", "--yes"}
		if reviewOverride {
			plan = append(plan, "--override")
		} else {
			apply = append(apply, "--override")
		}
		code, stdout, stderr := runCLIWithEnvironment(t, dir, env, plan...)
		if code != 0 {
			t.Fatalf("plan: %d %s %s", code, stdout, stderr)
		}
		path, digest := writeReviewedPlan(t, []byte(stdout))
		apply = append(apply, "--approved-plan", path, "--approved-plan-sha256", digest)
		code, stdout, stderr = runCLIWithEnvironment(t, dir, env, apply...)
		result := decodeEnvelope(t, stdout)
		if code != int(sjskills.ExitExecutionFailure) || result.Result != "conflict" || result.Error == nil || result.Error.Path != "apply.approvedPlan" {
			t.Fatalf("mismatched approval: %d %s %s", code, stdout, stderr)
		}
		if !reflect.DeepEqual(before, captureFixtureTree(t, env["HOME"])) {
			t.Fatal("mismatched approval mutated home")
		}
	}
}

func TestGlobalRestoreReportsInvalidLocalConfig(t *testing.T) {
	home := t.TempDir()
	a := application{homeDirectory: func() (string, error) { return home, nil }}
	layout, err := sjskills.LayoutForGlobal(home)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(layout.LocalConfigPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(layout.LocalConfigPath, []byte("[[preserve"), 0o600); err != nil {
		t.Fatal(err)
	}
	result := a.restoreScoped(context.Background(), strings.Repeat("a", 32), true, true)
	if result.Error == nil || result.Error.Code != sjskills.IssueMalformedInput || !strings.Contains(result.Error.Message, "local.toml") || strings.Contains(result.Error.Message, home) {
		t.Fatalf("wrong diagnostic: %v", result.Error)
	}
}
