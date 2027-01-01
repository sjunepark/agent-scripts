package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"

	"github.com/sjunepark/agent-scripts/internal/sjskills"
)

type syncCommand struct {
	All                bool     `required:"" help:"Include global skills and all discovered projects."`
	Root               []string `help:"Trusted absolute project tree (repeatable, replaces ~/.config/sjskills/roots.txt)."`
	Jobs               int      `default:"2" help:"Concurrent scopes (1-8)."`
	DryRun             bool     `help:"Review plans without changing managed skills."`
	Yes                bool     `help:"Apply eligible plans without prompting."`
	ApprovedPlan       string   `type:"path" help:"Reviewed plan --global --json artifact for global changes."`
	ApprovedPlanSHA256 string   `name:"approved-plan-sha256" help:"SHA-256 of that global plan."`
}

func (c *syncCommand) Run(cc *commandContext) error {
	cc.application.envelope = cc.application.syncAll(cc.context, *c)
	return nil
}

func needsSync(plan *sjskills.Plan) bool {
	return planActionCount(*plan, sjskills.PlanActionInstall)+planActionCount(*plan, sjskills.PlanActionUpdate)+planActionCount(*plan, sjskills.PlanActionQuarantine)+planSourceMigrationCount(*plan) > 0 || planHasEvidence(*plan, "provenance-migration") || planHasEvidence(*plan, "tree-hash-migration")
}

func syncConflict(message string) *sjskills.Issue {
	return &sjskills.Issue{Code: sjskills.IssueReconciliationConflict, Path: "sync", Message: message}
}

func (a *application) syncAll(ctx context.Context, c syncCommand) sjskills.Envelope {
	const op = sjskills.CommandOperationSync
	switch {
	case !c.All || c.Jobs < 1 || c.Jobs > 8:
		return a.invalid(op, errors.New("sync requires --all and 1 to 8 jobs"))
	case a.jsonMode && !c.Yes && !c.DryRun:
		return a.invalid(op, errors.New("JSON sync requires --dry-run or --yes"))
	case (c.ApprovedPlan == "") != (c.ApprovedPlanSHA256 == ""):
		return a.invalid(op, errors.New("supply both global approval flags together"))
	}
	home, err := a.selectedGlobalHome()
	if err != nil {
		return a.unavailable(op, err)
	}
	roots, err := discoverSyncProjects(ctx, home, c.Root)
	if err != nil {
		return a.invalid(op, err)
	}
	if _, err = a.registry(ctx, registryLoader.Resolve); err != nil {
		return a.registryFailure(op, err)
	}
	if a.materialize == nil {
		a.materialize = sjskills.NewSyncMaterializer(sjskills.MaterializerConfig{UseCache: !a.noStatusCheck}).Materialize
	}
	out := a.base(op)
	scopes := make([]sjskills.SyncScope, len(roots)+1)
	out.Sync = &sjskills.SyncReport{DryRun: c.DryRun, Scopes: scopes}
	scopes[0].Root = "global"
	for i, root := range roots {
		scopes[i+1].Root = root
	}
	// Each worker gets private command state. Only immutable registry data and
	// the invocation's source resolution are shared between scopes.
	phase := func(label string, work func(*application, *sjskills.SyncScope, bool)) {
		var wg sync.WaitGroup
		jobs := make(chan int)
		for range min(c.Jobs, len(scopes)) {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range jobs {
					s := &scopes[i]
					if ctx.Err() != nil {
						s.Error = &sjskills.Issue{Code: sjskills.IssueUnavailable, Message: ctx.Err().Error()}
						continue
					}
					worker := *a
					if i != 0 {
						worker.directory = s.Root
						worker.syncRoot = s.Root
					}
					work(&worker, s, i == 0)
				}
			}()
		}
		for i := range scopes {
			if !a.jsonMode && a.promptOutput != nil && ctx.Err() == nil && (label == "plan" || (scopes[i].Error == nil && needsSync(scopes[i].Before.Plan))) {
				fmt.Fprintf(a.promptOutput, "%s [%d/%d] %q\n", label, i+1, len(scopes), scopes[i].Root)
			}
			// Complete global installation and verification before projects can
			// retire copies that shadow it. Independent projects still run on failure.
			if i == 0 && label == "apply" {
				worker := *a
				work(&worker, &scopes[i], true)
				continue
			}
			jobs <- i
		}
		close(jobs)
		wg.Wait()
	}
	phase("plan", func(w *application, s *sjskills.SyncScope, global bool) {
		s.Before = w.plan(ctx, global)
		if s.Before.Error != nil {
			s.Error = s.Before.Error
			return
		}
		if reason := unsupportedApplyActionForScope(*s.Before.Plan, global); reason != "" {
			s.Error = syncConflict(reason)
			return
		}
		if global && needsSync(s.Before.Plan) && !c.DryRun && c.ApprovedPlan == "" {
			s.Error = syncConflict("global changes require --approved-plan and --approved-plan-sha256 from plan --global --json")
		}
	})
	// Parallel planners can observe different edits of local.toml. Never
	// combine previews from different global selections into one sync.
	profiles, err := sjskills.ReadGlobalProfiles(home)
	if err != nil {
		return a.invalid(op, err)
	}
	changes := 0
	for i := range scopes {
		s := &scopes[i]
		if s.Before.Plan != nil && !slices.Equal(profiles, s.Before.Plan.Desired.GlobalProfiles) {
			return a.conflict(op, syncConflict("global profiles changed during sync preview"))
		}
		if s.Error == nil && needsSync(s.Before.Plan) {
			changes++
		}
	}
	if !c.DryRun && changes > 0 && ctx.Err() == nil {
		if !c.Yes {
			renderSync(a.promptOutput, out)
			ok, err := confirmPrompt(a.input, a.promptOutput, fmt.Sprintf("Apply changes to %d eligible scopes? [y/N] ", changes))
			if err != nil || !ok {
				out.Result = sjskills.ResultUnavailable
				out.Error = &sjskills.Issue{Code: sjskills.IssueUnavailable, Message: "sync was not confirmed"}
				return out
			}
		}
		phase("apply", func(w *application, s *sjskills.SyncScope, global bool) {
			if s.Error != nil || !needsSync(s.Before.Plan) {
				return
			}
			path, digest := "", ""
			if global {
				path, digest = c.ApprovedPlan, c.ApprovedPlanSHA256
			}
			attempt := w.applyChecked(ctx, global, true, path, digest, s.Before.Plan)
			s.Attempts = append(s.Attempts, attempt)
			if !global && ctx.Err() == nil && rolledBack(attempt) {
				// Retry only a completed rollback. applyChecked revalidates the entire
				// preview again, including the current and expected tree hashes.
				attempt = w.applyChecked(ctx, false, true, "", "", s.Before.Plan)
				s.Attempts = append(s.Attempts, attempt)
			}
			s.Error = attempt.Error
			if ctx.Err() != nil {
				return
			}
			after := w.plan(ctx, global)
			s.After = &after
			if s.Error == nil {
				s.Error = after.Error
				if s.Error == nil && (needsSync(after.Plan) || unsupportedApplyActionForScope(*after.Plan, global) != "") {
					s.Error = syncConflict("verification found outstanding changes or blocked placements")
				}
			}
		})
	}
	failures := 0
	for _, s := range scopes {
		if s.Error != nil {
			failures++
		}
	}
	if failures > 0 || ctx.Err() != nil {
		out.Result = sjskills.ResultUnavailable
		out.Error = &sjskills.Issue{Code: sjskills.IssueUnavailable, Message: fmt.Sprintf("%d of %d sync scopes failed or blocked", failures, len(scopes))}
		if ctx.Err() != nil {
			out.Error.Message = "sync canceled"
		}
	}
	return out
}

func rolledBack(e sjskills.Envelope) bool {
	if e.Result != sjskills.ResultUnavailable || e.Error == nil || e.Error.Path != "apply" {
		return false
	}
	for _, item := range e.Evidence {
		if item.Kind == "quarantine" && strings.HasSuffix(item.Detail, " status=rolled-back") {
			return true
		}
	}
	return false
}

func renderSync(w io.Writer, e sjskills.Envelope) {
	if e.Sync == nil {
		return
	}
	fmt.Fprintf(w, "sync: %d projects and global (dry-run=%t)\n", len(e.Sync.Scopes)-1, e.Sync.DryRun)
	for _, s := range e.Sync.Scopes {
		fmt.Fprintf(w, "%q", s.Root)
		switch {
		case s.Error != nil:
			fmt.Fprintf(w, " failed: %s", s.Error)
		case s.After != nil:
			fmt.Fprint(w, " verified")
		case needsSync(s.Before.Plan):
			fmt.Fprint(w, " planned")
		default:
			fmt.Fprint(w, " current")
		}
		fmt.Fprintln(w)
		if p := s.Before.Plan; p != nil {
			if p.Desired.Scope == sjskills.ScopeGlobal {
				renderGlobalProfiles(w, p.Desired.GlobalProfiles)
			}
			renderOperationCounts(w, p.Operations)
			if s.After == nil {
				renderPlanOperations(w, p.Operations)
			}
			if planHasEvidence(*p, "tree-hash-migration") {
				fmt.Fprintln(w, "  migrate tree hashes")
			}
			if planHasEvidence(*p, "provenance-migration") {
				fmt.Fprintln(w, "  migrate provenance")
			}
		}
		for _, warning := range s.Before.Warnings {
			fmt.Fprintln(w, "  warning:", warning.Message)
		}
		for _, attempt := range s.Attempts {
			for _, item := range attempt.Evidence {
				if item.Kind == "quarantine" || item.Kind == "recovery-command" {
					fmt.Fprintln(w, " ", item.Kind, item.Detail)
				}
			}
		}
	}
}
