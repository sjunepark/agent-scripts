package sjskills

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Group by the CLI's discovery scope. In particular, two named skills from
// the same directory can share a checkout, while their cached bytes are
// independent of which other skills a project requested.
func sourceCacheKey(skill DesiredSkill) string {
	source := skill.Source
	if pinnedPublicGitHubSource(skill) {
		ref, _ := githubSourcePath(source)
		source = strings.Replace(source, "/tree/"+ref, "/tree/@commit", 1)
	}
	h := sha256.New()
	for _, s := range []string{"v1", SkillsCLIVersion, TreeHashAlgorithmSHA256V3, source, string(skill.Access.Effective()), skill.Name, string(skill.Mode), fmt.Sprint(skill.FullDepth)} {
		updateHashField(h, s)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func pinnedSource(source, commit string) string {
	repo, _ := githubRepository(source)
	_, subpath := githubSourcePath(source)
	return strings.TrimSuffix("https://github.com/"+repo+"/tree/"+commit+"/"+subpath, "/")
}

type batchWorker struct {
	*Materializer
	root     string
	cache    *contentCache
	cliReady bool
}

// Each worker owns an isolated writable home. All homes live under the
// plan's root, so wait for every worker before cleanup, including on error.
func (m *Materializer) stageRemote(ctx context.Context, plan *MaterializationPlan, remote []DesiredSkill) error {
	if len(remote) == 0 {
		return nil
	}
	batches := materializationBatches(remote)
	var cache *contentCache
	if m.useCache {
		cache = openContentCache()
	}
	if cache == nil {
		if err := m.preflightIn(ctx, plan.root); err != nil {
			return err
		}
		w := batchWorker{m, plan.root, nil, true}
		for _, batch := range batches {
			if err := w.stageBatch(ctx, plan, batch); err != nil {
				return err
			}
		}
		return nil
	}
	if err := m.checkGit(ctx, plan.root); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	jobs := make(chan []DesiredSkill, len(batches))
	for _, batch := range batches {
		jobs <- batch
	}
	close(jobs)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var failure error
	for range min(4, len(batches)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			root, err := os.MkdirTemp(plan.root, "w")
			if err == nil {
				err = prepareStagingRoot(root)
			}
			if err != nil {
				err = m.errorAt(plan.root, "staging", "cannot prepare source worker", err)
			}
			w := batchWorker{m, root, cache, false}
			// Merge only after all batches assigned to this worker are complete.
			staged := &MaterializationPlan{snapshots: map[string]*SkillSnapshot{}}
			for err == nil && ctx.Err() == nil {
				batch, ok := <-jobs
				if !ok {
					break
				}
				err = w.stageBatch(ctx, staged, batch)
			}
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				// A live child process prevents safe deletion of the entire session.
				if failure == nil || errors.Is(err, errProcessTreeActive) {
					failure = err
				}
				cancel()
				return
			}
			for name, snapshot := range staged.snapshots {
				snapshot.plan = plan
				plan.snapshots[name] = snapshot
			}
		}()
	}
	wg.Wait()
	if failure != nil {
		return failure
	}
	return ctx.Err()
}

// A probe failure may use normal materialization, never an old snapshot.
// The selected revision is pinned for the checkout to close branch races.
func (w *batchWorker) revision(ctx context.Context, skill DesiredSkill) (string, error) {
	if w.cache == nil {
		return "", nil
	}
	if _, err := githubRepository(skill.Source); err != nil {
		return "", nil
	}
	ref, _ := githubSourcePath(skill.Source)
	if skill.Access == AccessGitHubAuthenticated && fullGitCommit.MatchString(ref) {
		// A literal commit alone cannot prove continued private repository access.
		return "", nil
	}
	commit, err := w.resolveRevision(ctx, skill)
	if err != nil {
		return "", probeFailure(ctx, err)
	}
	return commit, nil
}

type revisionKey struct {
	source string
	access Access
}

type revisionProbe struct {
	done   chan struct{}
	commit string
}

func (w *batchWorker) resolveRevision(ctx context.Context, skill DesiredSkill) (string, error) {
	if w.syncRevisions == nil {
		return w.sourceRevision(ctx, w.root, skill)
	}
	key := revisionKey{skill.Source, skill.Access.Effective()}
	for ctx.Err() == nil {
		probe := &revisionProbe{done: make(chan struct{})}
		entry, loaded := w.syncRevisions.LoadOrStore(key, probe)
		if !loaded {
			commit, err := w.sourceRevision(ctx, w.root, skill)
			if err == nil {
				probe.commit = commit
			} else {
				// Failures (including cancellation and live subprocesses)
				// belong to the caller's staging root. Let others try again.
				w.syncRevisions.Delete(key)
			}
			close(probe.done)
			return commit, err
		}
		existing := entry.(*revisionProbe)
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-existing.done:
			if existing.commit != "" {
				return existing.commit, nil
			}
		}
	}
	return "", ctx.Err()
}

func probeFailure(ctx context.Context, err error) error {
	for _, stop := range []error{errProcessTreeActive, context.DeadlineExceeded, context.Canceled} {
		if errors.Is(err, stop) {
			return stop
		}
	}
	return ctx.Err()
}

func (w *batchWorker) stageBatch(ctx context.Context, plan *MaterializationPlan, batch []DesiredSkill) error {
	first := batch[0]
	commit, err := w.revision(ctx, first)
	if err != nil {
		return err
	}
	var tree string
	var checkedTree bool
	var missing []DesiredSkill
	for _, skill := range batch {
		if err := ctx.Err(); err != nil {
			return err
		}
		if commit == "" {
			missing = append(missing, skill)
			continue
		}
		key := sourceCacheKey(skill)
		cached, ok := w.cache.load(key, w.limits)
		if ok && cached.Commit != commit {
			if cached.Tree != "" && !checkedTree {
				checkedTree = true
				tree, err = w.sourceTree(ctx, w.root, skill, commit)
				if err != nil {
					if e := probeFailure(ctx, err); e != nil {
						return e
					}
					tree = ""
				}
			}
			ok = tree != "" && cached.Tree == tree
		}
		if !ok {
			missing = append(missing, skill)
			continue
		}
		path := filepath.Join(w.root, ".agents", "skills", skill.Name)
		if err := validateNoSymlinkPath(w.root, filepath.Dir(path)); err != nil {
			return err
		}
		if err := cached.stage(path, w.limits); err != nil {
			missing = append(missing, skill)
			continue
		}
		plan.snapshots[skill.Name] = &SkillSnapshot{Skill: skill, Path: path, Hash: cached.Hash, plan: plan, stageRoot: w.root, limits: w.limits}
		if cached.Commit != commit {
			w.cache.save(key, commit, tree, path, cached.Hash, w.limits)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	if !w.cliReady {
		if err := w.checkSkillsCLI(ctx, w.root); err != nil {
			return err
		}
		w.cliReady = true
	}
	checkout, err := w.installBatch(ctx, w.root, missing, commit)
	if err != nil {
		return err
	}
	if commit != "" && !checkedTree {
		tree, err = w.checkoutTree(ctx, w.root, first, checkout, commit)
		if err != nil {
			if e := probeFailure(ctx, err); e != nil {
				return e
			}
			tree = ""
		}
	}
	// CLI success can mean only a subset was installed. Check the entire
	// selection before making any freshly downloaded member reusable.
	for _, skill := range missing {
		path, err := locateStagedSkill(w.root, skill.Name)
		if err != nil {
			return w.errorAt(w.root, safeSkillName(skill.Name), "locate staged skill", err)
		}
		digest, err := hashSkillTree(path, w.limits)
		if err != nil {
			return w.errorAt(w.root, safeSkillName(skill.Name), "verify staged tree", err)
		}
		plan.snapshots[skill.Name] = &SkillSnapshot{Skill: skill, Path: path, Hash: digest, plan: plan, stageRoot: w.root, limits: w.limits}
	}
	if commit != "" {
		for _, skill := range missing {
			snap := plan.snapshots[skill.Name]
			w.cache.save(sourceCacheKey(skill), commit, tree, snap.Path, snap.Hash, w.limits)
		}
	}
	return nil
}
