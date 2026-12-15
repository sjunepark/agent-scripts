package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sjunepark/agent-scripts/internal/sjskills"
)

func TestExternalSyncAll(t *testing.T) {
	dir, _, _, env := newExternalUpdateFixture(t)
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	child := filepath.Join(root, "nested")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(child, "sjskills.toml"), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("version = 1\nprofiles = [\"dev\"]\n")
	run := func(success bool, args ...string) *sjskills.SyncReport {
		t.Helper()
		args = append([]string{"--json", "sync", "--all", "--jobs", "2", "--root", root}, args...)
		code, stdout, stderr := runCLIWithEnvironment(t, dir, env, args...)
		if (code == 0) != success || stderr != "" || strings.Count(stdout, "\n") != 1 {
			t.Fatalf("exit=%d stderr=%s output=%.700s", code, stderr, stdout)
		}
		var e sjskills.Envelope
		if err := json.Unmarshal([]byte(stdout), &e); err != nil {
			t.Fatal(err)
		}
		if e.Sync == nil || len(e.Sync.Scopes) != 3 {
			t.Fatalf("unexpected report: %v", e.Error)
		}
		for _, s := range e.Sync.Scopes {
			if success && s.Error != nil {
				t.Fatal(s.Root, s.Error)
			}
		}
		return e.Sync
	}
	dry := run(true, "--dry-run")
	code, _, prompt := runCLIWithInputEnvironment(t, dir, env, "n\n", "sync", "--all", "--root", root)
	if code == 0 || !strings.Contains(prompt, "eligible scopes") {
		t.Fatalf("declined sync: %d %.500s", code, prompt)
	}

	if !dry.DryRun || dry.Scopes[0].Root != "global" || dry.Scopes[1].Root != root || dry.Scopes[2].Root != child {
		t.Fatal("unexpected discovery")
	}
	if _, err := os.Stat(filepath.Join(child, ".agents")); !os.IsNotExist(err) {
		t.Fatal("dry run touched child")
	}
	write("version = 999\n")
	partial := run(false, "--yes")
	if partial.Scopes[0].Error == nil || len(partial.Scopes[0].Attempts) != 0 || partial.Scopes[1].After == nil || partial.Scopes[1].Error != nil || partial.Scopes[2].Error == nil {
		t.Fatalf("failed isolation: %v %v %v", partial.Scopes[0].Error, partial.Scopes[1].Error, partial.Scopes[2].Error)
	}
	if !strings.Contains(syncQuarantine(t, partial.Scopes[1]), "status=committed") {
		t.Fatal("missing quarantine")
	}
	write("version = 1\nprofiles = [\"dev\"]\n")
	artifact, digest := newGlobalApproval(t, dir, env)
	done := run(true, "--yes", "--approved-plan", artifact, "--approved-plan-sha256", digest)
	if done.Scopes[0].After == nil || done.Scopes[2].After == nil {
		t.Fatal("missing verification")
	}
	for _, s := range run(true, "--yes").Scopes {
		if len(s.Attempts) != 0 || needsSync(s.Before.Plan) {
			t.Fatal("expected no-op", s.Root)
		}
	}
}

func syncQuarantine(t *testing.T, s sjskills.SyncScope) string {
	t.Helper()
	for _, a := range s.Attempts {
		for _, e := range a.Evidence {
			if e.Kind == "quarantine" {
				return e.Detail
			}
		}
	}
	return ""
}

func TestSyncGuardrails(t *testing.T) {
	for _, args := range [][]string{{"sync"}, {"sync", "--all", "--jobs", "0", "--dry-run"}, {"sync", "--all", "--jobs", "9", "--yes"}, {"sync", "--all"}, {"sync", "--all", "--dry-run", "--approved-plan", "a"}} {
		var out strings.Builder
		if code := executeWithInput(context.Background(), append([]string{"--json"}, args...), strings.NewReader(""), &out, &out, t.TempDir()); code == 0 || !strings.Contains(out.String(), "\"invalid\"") {
			t.Errorf("%v: %s", args, out.String())
		}
	}
}

func TestSyncMigrationAndRetry(t *testing.T) {
	for _, kind := range []string{"provenance-migration", "tree-hash-migration"} {
		if !needsSync(&sjskills.Plan{Evidence: []sjskills.Evidence{{Kind: kind}}}) {
			t.Fatal(kind)
		}
	}
	e := sjskills.Envelope{Result: sjskills.ResultUnavailable, Error: &sjskills.Issue{Path: "apply"}, Evidence: []sjskills.Evidence{{Kind: "quarantine", Detail: "id=example status=rolled-back"}}}
	if !rolledBack(e) {
		t.Fatal("expected retry")
	}
	e.Result = sjskills.ResultConflict
	if rolledBack(e) {
		t.Fatal("retry on conflict")
	}
	e.Result = sjskills.ResultUnavailable
	e.Evidence[0].Detail = "id=example status=committed"
	if rolledBack(e) {
		t.Fatal("retry after commit")
	}
}
