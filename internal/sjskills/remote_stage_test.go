package sjskills

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type syncProbeRunner struct {
	probes atomic.Int32
}

func (r *syncProbeRunner) Run(ctx context.Context, cmd string, args, env []string) (ProcessResult, error) {
	if slices.Contains(args, "ls-remote") {
		if r.probes.Add(1) == 1 {
			return ProcessResult{ExitCode: 1}, nil
		}
		return ProcessResult{Stdout: []byte(testCommitA + "\trefs/heads/main\n")}, nil
	}
	return defaultMaterializeRunner().Run(ctx, cmd, args, env)
}

func TestSyncMaterializerSharesOnlySuccessfulRevisions(t *testing.T) {
	t.Setenv("SJSKILLS_CACHE_DIR", t.TempDir())
	runner := new(syncProbeRunner)
	config := MaterializerConfig{Runner: runner, UseCache: true, BaseEnvironment: []string{"GH_TOKEN=fixture"}}
	m := NewSyncMaterializer(config)
	skill := desiredMaterializeSkill("example", "https://github.com/owner/private/tree/main/skills")
	skill.Access = AccessGitHubAuthenticated
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte("# example\n"), 0600); err != nil {
		t.Fatal(err)
	}
	hash, err := hashSkillTree(root, m.limits)
	if err != nil {
		t.Fatal(err)
	}
	cache := openContentCache()
	cache.save(sourceCacheKey(skill), testCommitA, "", root, hash, m.limits)
	worker := batchWorker{Materializer: m, root: t.TempDir(), cache: cache}
	ctx := context.Background()
	if got, err := worker.resolveRevision(ctx, skill); err == nil || got != "" {
		t.Fatalf("failed probe: %q, %v", got, err)
	}
	plans := make([]*MaterializationPlan, 4)
	var wg sync.WaitGroup
	for i := range plans {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p, err := m.Materialize(ctx, []DesiredSkill{skill})
			if err != nil {
				t.Error(err)
				return
			}
			t.Cleanup(func() { _ = p.Cleanup() })
			plans[i] = p
		}()
	}
	wg.Wait()
	if t.Failed() {
		return
	}
	if runner.probes.Load() != 2 {
		t.Fatal("concurrent plans did not share the successful probe")
	}
	for _, p := range plans {
		if err := p.Verify(); err != nil {
			t.Fatal(err)
		}
		if err := p.Cleanup(); err != nil {
			t.Fatal(err)
		}
	}
	worker.Materializer = NewSyncMaterializer(config)
	if got, err := worker.resolveRevision(ctx, skill); err != nil || got != testCommitA || runner.probes.Load() != 3 {
		t.Fatalf("fresh invocation must recheck private access: %q, %v", got, err)
	}
}

// Model a moving authenticated branch. Even a fully cached plan must go
// through ls-remote on every invocation, using a fresh staged copy.
func TestRevisionCacheAcrossPlans(t *testing.T) {
	t.Setenv("SJSKILLS_CACHE_DIR", t.TempDir())
	runner := defaultMaterializeRunner()
	cli := runner.invoke
	revision := testCommitA
	subtree := testCommitB
	revoked := false
	var probes, downloads, treeFetches, adds int
	runner.invoke = func(ctx context.Context, cmd string, args, env []string) (ProcessResult, error) {
		if cmd == "git" {
			if revoked {
				return ProcessResult{ExitCode: 1}, nil
			}
			switch {
			case slices.Contains(args, "ls-remote"):
				probes++
				return ProcessResult{Stdout: []byte(revision + "\trefs/heads/main\n")}, nil
			case slices.Contains(args, "fetch"):
				if args[len(args)-1] != revision {
					return ProcessResult{}, errors.New("unpinned fetch")
				}
				if slices.Contains(args, "--filter=blob:none") {
					treeFetches++
				} else {
					downloads++
				}
			case slices.Contains(args, "checkout"):
				return ProcessResult{}, os.MkdirAll(filepath.Join(args[slices.Index(args, "-C")+1], "skills"), 0700)
			case slices.Contains(args, "ls-tree"):
				return ProcessResult{Stdout: []byte("040000 tree " + subtree + "\tskills\x00")}, nil
			}
			return ProcessResult{}, nil
		}
		if slices.Contains(args, "add") {
			adds++
		}
		return cli(ctx, cmd, args, env)
	}
	m := NewMaterializer(MaterializerConfig{Runner: runner, UseCache: true, BaseEnvironment: []string{"GH_TOKEN=fixture"}})
	skill := desiredMaterializeSkill("example", "https://github.com/owner/private/tree/main/skills")
	skill.Access = AccessGitHubAuthenticated
	run := func(skills ...DesiredSkill) {
		t.Helper()
		p, err := m.Materialize(context.Background(), skills)
		if err != nil {
			t.Fatal(err)
		}
		defer p.Cleanup()
		if err := p.Verify(); err != nil || len(p.Snapshots()) != len(skills) {
			t.Fatalf("snapshots: %v", err)
		}
		s := p.Snapshots()[0]
		if err := os.WriteFile(filepath.Join(s.Path, "SKILL.md"), []byte("edited"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := p.Verify(); err == nil {
			t.Fatal("staged edit not detected")
		}
	}
	run(skill)
	skill.Targets = []Target{TargetClaude}
	run(skill)
	if probes != 2 || downloads != 1 || adds != 1 || treeFetches != 0 {
		t.Fatalf("warm calls probes=%d downloads=%d adds=%d trees=%d", probes, downloads, adds, treeFetches)
	}
	revision = testCommitB
	run(skill)
	run(skill)
	if probes != 4 || downloads != 1 || adds != 1 || treeFetches != 1 {
		t.Fatalf("unrelated revision probes=%d downloads=%d adds=%d trees=%d", probes, downloads, adds, treeFetches)
	}
	revision = strings.Repeat("c", 40)
	subtree = testCommitA
	run(skill)
	if downloads != 2 || adds != 2 || treeFetches != 2 {
		t.Fatal("changed subtree did not refresh")
	}
	second := skill
	second.Name = "other"
	run(skill, second)
	if downloads != 3 || adds != 3 {
		t.Fatal("new member not fetched")
	}
	run(second)
	if downloads != 3 || adds != 3 {
		t.Fatal("did not reuse across selections")
	}
	revoked = true
	if p, err := m.Materialize(context.Background(), []DesiredSkill{skill}); p != nil || err == nil {
		t.Fatal("accepted stale private cache")
	}
}

func TestRevisionCacheIdentityAndOverride(t *testing.T) {
	root := t.TempDir()
	t.Setenv("SJSKILLS_CACHE_DIR", root)
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, ns := range []string{"cli-status", "status", "registry", "sources", "objects"} {
		if got, err := disposableCacheDirectory("", ns); err != nil || got != filepath.Join(root, ns) {
			t.Fatalf("namespace %s: %q %v", ns, got, err)
		}
	}
	t.Setenv("SJSKILLS_CACHE_DIR", "relative")
	if openContentCache() != nil {
		t.Fatal("relative cache path accepted")
	}
	skill := desiredMaterializeSkill("demo", "owner/repo")
	for _, change := range []func(*DesiredSkill){
		func(s *DesiredSkill) { s.Access = AccessGitHubAuthenticated },
		func(s *DesiredSkill) { s.FullDepth = true },
		func(s *DesiredSkill) { s.Name = "other" },
		func(s *DesiredSkill) { s.Source = "owner/repo/path" },
	} {
		other := skill
		change(&other)
		if sourceCacheKey(skill) == sourceCacheKey(other) {
			t.Fatal("cache identity collision")
		}
	}
}

type parallelRunner struct {
	mu    sync.Mutex
	homes map[string]bool
	ready chan struct{}
}

func (r *parallelRunner) Run(ctx context.Context, cmd string, args, env []string) (ProcessResult, error) {
	if slices.Contains(args, "add") {
		r.mu.Lock()
		r.homes[envValue(env, "HOME")] = true
		if len(r.homes) == 4 {
			select {
			case <-r.ready:
			default:
				close(r.ready)
			}
		}
		r.mu.Unlock()
		select {
		case <-ctx.Done():
			return ProcessResult{}, ctx.Err()
		case <-r.ready:
		}
	}
	return defaultMaterializeRunner().Run(ctx, cmd, args, env)
}

func TestRemoteBatchBoundedParallelism(t *testing.T) {
	t.Setenv("SJSKILLS_CACHE_DIR", t.TempDir())
	r := &parallelRunner{homes: map[string]bool{}, ready: make(chan struct{})}
	m := NewMaterializer(MaterializerConfig{Runner: r, UseCache: true})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var skills []DesiredSkill
	for _, name := range []string{"first", "second", "third", "fourth", "fifth"} {
		skills = append(skills, desiredMaterializeSkill(name, "https://example.org/"+name))
	}
	p, err := m.Materialize(ctx, skills)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Cleanup()
	if len(r.homes) != 4 || len(p.Snapshots()) != 5 || p.Verify() != nil {
		t.Fatal("incomplete or unbounded staging")
	}
	if err := p.Cleanup(); err != nil {
		t.Fatal(err)
	}
	for home := range r.homes {
		if _, err := os.Stat(home); !os.IsNotExist(err) {
			t.Fatal("left worker home")
		}
	}
}
