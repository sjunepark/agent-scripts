package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sjunepark/agent-scripts/internal/sjskills"
)

func TestSyncCentralPrecedenceAcrossScopes(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	env := isolatedExternalHomes(t)
	env["USERPROFILE"] = env["HOME"]
	const manifest = `version = 1
profiles = ["go"]
preserve = ["write-go-docs"]

[[direct]]
name = "modern-go"
source = "./missing-profile-duplicate"

[[direct]]
name = "sjskills"
source = "./missing-baseline-duplicate"

[[direct]]
name = "team"
source = "example/team"
`
	path := filepath.Join(dir, "sjskills.toml")
	if err := os.WriteFile(path, []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, ".agents", "skills")
	baseline := filepath.Join(env["HOME"], ".agents", "skills", "sjskills")
	writePlanFixtureSkill(t, baseline, "# local global\n")
	for _, name := range []string{"modern-go", "sjskills", "write-go-docs", "personal"} {
		writePlanFixtureSkill(t, filepath.Join(root, name), "# local "+name+"\n")
	}
	before := captureFixtureTree(t, dir)
	run := func(success bool, args ...string) sjskills.Envelope {
		t.Helper()
		code, out, stderr := runCLIWithEnvironment(t, dir, env, append([]string{"--json"}, args...)...)
		if (code == 0) != success || stderr != "" {
			t.Fatalf("%v: %d %.1000s %s", args, code, out, stderr)
		}
		var e sjskills.Envelope
		if err := json.Unmarshal([]byte(out), &e); err != nil {
			t.Fatal(err)
		}
		return e
	}
	batch := []string{"sync", "--all", "--root", dir}
	dry := run(true, append(batch, "--dry-run")...)
	warnings := dry.Sync.Scopes[1].Before.Warnings
	counts := map[string]int{}
	for _, w := range warnings {
		counts[w.Code]++
	}
	if counts["direct-shadowed"] != 2 || counts["project-preserved"] != 1 || counts["unmanaged-preserved"] != 1 {
		t.Fatal(warnings)
	}
	blocked := run(false, "apply", "--yes")
	if blocked.Error == nil || !strings.Contains(blocked.Error.Message, "sync global") {
		t.Fatal(blocked.Error)
	}
	partial := run(false, append(batch, "--yes")...)
	if partial.Sync.Scopes[0].Error == nil || partial.Sync.Scopes[1].Error == nil || !reflect.DeepEqual(before, captureFixtureTree(t, dir)) {
		t.Fatal("missing global approval allowed a project shadow to retire")
	}
	code, out, stderr := runCLIWithEnvironment(t, dir, env, "--json", "plan", "--global")
	if code != 0 || stderr != "" {
		t.Fatal(code, stderr)
	}
	artifact, digest := writeReviewedPlan(t, []byte(out))
	done := run(true, append(batch, "--yes", "--approved-plan", artifact, "--approved-plan-sha256", digest)...)
	for _, scope := range done.Sync.Scopes {
		if scope.After == nil || needsSync(scope.After.Plan) || !strings.Contains(syncQuarantine(t, scope), "status=committed") {
			t.Fatalf("missing verification or recovery ID for %s", scope.Root)
		}
	}
	if _, err := os.Lstat(filepath.Join(root, "sjskills")); !os.IsNotExist(err) {
		t.Fatal("project still shadows baseline", err)
	}
	for file, want := range map[string]string{
		path:                                manifest,
		filepath.Join(baseline, "SKILL.md"): "# sjskills\n",
		filepath.Join(root, "modern-go", "SKILL.md"):     "# modern-go\n",
		filepath.Join(root, "team", "SKILL.md"):          "# team\n",
		filepath.Join(root, "personal", "SKILL.md"):      "# local personal\n",
		filepath.Join(root, "write-go-docs", "SKILL.md"): "# local write-go-docs\n",
	} {
		if b, err := os.ReadFile(file); err != nil || string(b) != want {
			t.Fatalf("%s: %q %v", file, b, err)
		}
	}
	if _, err := os.Lstat(filepath.Join(dir, ".claude", "skills", "write-go-docs")); !os.IsNotExist(err) {
		t.Fatal("exception installed in second host", err)
	}
	for _, scope := range run(true, append(batch, "--yes")...).Sync.Scopes {
		if len(scope.Attempts) != 0 {
			t.Fatal("second sync changed", scope.Root)
		}
	}
}
