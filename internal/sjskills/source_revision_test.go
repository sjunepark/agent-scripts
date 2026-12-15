package sjskills

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSourceRevisionPublic(t *testing.T) {
	ctx := context.Background()
	s := RegistrySource{Client: &http.Client{Transport: releaseTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "https://github.com/owner/repo.git/info/refs?service=git-upload-pack" || r.Header.Get("Authorization") != "" {
			t.Fatal("unexpected repository or authorization")
		}
		h := make(http.Header)
		h.Set("Content-Type", "application/x-git-upload-pack-advertisement")
		return &http.Response{StatusCode: http.StatusOK, Header: h, Body: io.NopCloser(strings.NewReader(refAdvertisement(testCommitA)))}, nil
	})}}
	for ref, want := range map[string]string{"HEAD": testCommitA, "refs/heads/main": testCommitA, "refs/heads/dev": strings.Repeat("3", 40), "refs/heads/nope": ""} {
		got, err := publicRevision(ctx, s, "owner/repo", ref)
		if got != want || (err != nil) != (want == "") {
			t.Fatalf("%s: got %q %v", ref, got, err)
		}
	}
	m, _ := testMaterializer(t, defaultMaterializeRunner(), MaterializerLimits{})
	pinned := desiredMaterializeSkill("demo", "https://github.com/owner/repo/tree/"+strings.Repeat("A", 40)+"/demo")
	if got, err := m.sourceRevision(ctx, t.TempDir(), pinned); err != nil || got != strings.Repeat("a", 40) {
		t.Fatalf("pin %q: %v", got, err)
	}
	pinned.Access = AccessGitHubAuthenticated
	if _, err := m.sourceRevision(ctx, t.TempDir(), pinned); err == nil {
		t.Error("private pin bypassed authentication")
	}
}

func TestSourceRevisionAuthenticated(t *testing.T) {
	root := t.TempDir()
	runner := &materializeRunner{}
	m := NewMaterializer(MaterializerConfig{Runner: runner, BaseEnvironment: []string{"GH_TOKEN=test", "GIT_DIR=other", "GIT_TRACE=1"}})
	skill := desiredMaterializeSkill("demo", "https://github.com/owner/private/tree/main/skills")
	skill.Access = AccessGitHubAuthenticated
	runner.invoke = func(_ context.Context, cmd string, args, env []string) (ProcessResult, error) {
		assertCanonicalCheckoutConfig(t, env)
		want := []string{"-C", root, "ls-remote", "--exit-code", "--", "https://github.com/owner/private.git", "refs/heads/main"}
		if cmd != "git" || len(args) < len(want) || !slices.Equal(args[len(args)-len(want):], want) ||
			!strings.Contains(strings.Join(args, " "), "credential.helper=!") || envValue(env, "SJSKILLS_GH_REPOSITORY") != "owner/private" ||
			envHas(env, "GIT_DIR") || envHas(env, "GIT_TRACE") || envValue(env, "GIT_CEILING_DIRECTORIES") != filepath.Dir(root) {
			t.Fatal("revision lookup escaped the Git authentication boundary")
		}
		return ProcessResult{Stdout: []byte(testCommitB + "\trefs/heads/prefix/refs/heads/main\n" + testCommitA + "\trefs/heads/main\n")}, nil
	}
	if got, err := m.sourceRevision(context.Background(), root, skill); err != nil || got != testCommitA {
		t.Fatalf("got %q: %v", got, err)
	}
	for _, failure := range []error{errProcessTreeActive, context.Canceled, context.DeadlineExceeded, errors.New("secret")} {
		runner.invoke = func(context.Context, string, []string, []string) (ProcessResult, error) {
			return ProcessResult{Stderr: []byte("secret")}, failure
		}
		_, err := m.sourceRevision(context.Background(), root, skill)
		if err == nil || strings.Contains(err.Error(), "secret") || (failure.Error() != "secret" && !errors.Is(err, failure)) {
			t.Fatalf("revision error %v", err)
		}
	}
}

func TestSourceTreeFingerprint(t *testing.T) {
	git := requireGitWithSystemConfig(t)
	ctx := context.Background()
	root := t.TempDir()
	repo := filepath.Join(root, "source")
	sub := filepath.Join(repo, "skills", "demo")
	if err := os.MkdirAll(sub, 0700); err != nil {
		t.Fatal(err)
	}
	m := NewMaterializer(MaterializerConfig{})
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(git, args...)
		cmd.Dir = repo
		cmd.Env = credentialEnvironment(os.Environ(), root, m.platform)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %q: %s (%v)", args, out, err)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "--template=", "--quiet")
	run("config", "uploadpack.allowFilter", "true")
	commit := func(name, data string) string {
		t.Helper()
		if err := os.WriteFile(filepath.Join(repo, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		run("add", "--all")
		run("-c", "user.name=Fixture", "-c", "user.email=test@example.invalid", "commit", "--quiet", "-m", "fixture")
		return run("rev-parse", "HEAD")
	}
	skill := desiredMaterializeSkill("demo", "https://github.com/owner/repo/tree/main/skills/demo")
	initial := commit("skills/demo/SKILL.md", "body\n")
	fingerprint := func(sha string) string {
		t.Helper()
		result, err := m.checkoutTree(ctx, root, skill, sub, sha)
		if err != nil || !lowercaseDigestPattern.MatchString(result) {
			t.Fatalf("got %q: %v", result, err)
		}
		return result
	}
	first := fingerprint(initial)
	if fingerprint(commit("unrelated.txt", "a")) != first {
		t.Fatal("unrelated change invalidated cache")
	}
	second := fingerprint(commit(".gitattributes", "*.md text eol=lf\n"))
	third := fingerprint(commit("skills/.gitattributes", "*.md text eol=crlf\n"))
	latest := commit("skills/demo/SKILL.md", "new\n")
	if second == first || third == second || fingerprint(latest) == third {
		t.Fatal("changed checkout inputs did not invalidate cache")
	}
	file := skill
	file.Source += "/SKILL.md"
	if _, err := m.checkoutTree(ctx, root, file, filepath.Join(sub, "SKILL.md"), latest); err == nil {
		t.Fatal("accepted a blob as a source directory")
	}

	// Route only the pinned metadata fetch to this local Git repository.
	// Run every other command with the production runner and environment.
	native := m.runner
	m.runner = runnerFunc(func(ctx context.Context, command string, args, env []string) (ProcessResult, error) {
		if slices.Contains(args, "fetch") {
			if !slices.Contains(args, "--filter=blob:none") || args[len(args)-1] != initial || args[len(args)-2] != "https://github.com/owner/repo.git" {
				t.Fatal("non-pinned tree fetch")
			}
			// Git rejects promisor remote names beginning with a slash.
			// Use URL transport just like the real filtered fetch.
			local := "/" + strings.TrimPrefix(filepath.ToSlash(repo), "/")
			args[len(args)-2] = (&url.URL{Scheme: "file", Path: local}).String()
			for i, entry := range env {
				if strings.HasPrefix(entry, "GIT_ALLOW_PROTOCOL=") {
					env[i] = "GIT_ALLOW_PROTOCOL=file"
				}
			}
		} else if !slices.Contains(args, "init") && !slices.Contains(args, "ls-tree") {
			t.Fatal("unexpected checkout or blob read")
		}
		result, err := native.Run(ctx, command, args, env)
		if err != nil || result.ExitCode != 0 {
			t.Fatalf("local Git fixture %q: %v (%d) %s", args, err, result.ExitCode, result.Stderr)
		}
		return result, err
	})
	if got, err := m.sourceTree(ctx, root, skill, initial); err != nil || got != first {
		t.Fatalf("tree probe %q %v, expected %q", got, err, first)
	}
}
