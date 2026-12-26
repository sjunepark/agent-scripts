---
name: explore-repo
description: "Inspect external Git source at pinned refs or compare upstream behavior using the centralized ~/.repos cache. Use when a question needs another repository's actual source or history: how a dependency or upstream project implements something, or what changed between its versions."
---

# Explore Repo

Use external source when implementation details, version-specific behavior, or
history are needed; prefer installed source or primary documentation when they
answer the question. Requires Git and access to the target repository.

## Cache and ref

Use `~/.repos/<host>/<owner-or-group>/<repo>`, stripping a trailing `.git`.
Do not clone into the current project, a tracked worktree, or `.tmp/` unless the
user requests that location. Do not add ignore rules to hide external clones or
wire cached repositories into the project as dependencies.

Before reusing a clone, inspect its status and remote identity:

```bash
git -C <cache-path> status --short --branch
git -C <cache-path> remote -v
```

For a dirty clone, inspect read-only or use an isolated worktree; do not reset,
clean, pull, check out, or overwrite it without explicit authorization.
For a new clone, prefer `git clone --filter=blob:none <url> <cache-path>`.
Use `--depth=1` only when history and older refs are unnecessary.

For fresh evidence in a clean cache, fetch only the verified remote ref
(`refs/heads/…`, `refs/tags/…` or a full commit ID). Run in the cache and
capture the commit immediately. The empty refmap avoids updating local
tracking refs. Disable pruning explicitly because Git settings can otherwise
delete local tags during inspection.

```bash
git fetch --no-prune --no-prune-tags --no-tags --refmap= -- "$remote" "$ref" &&
git rev-parse --verify --end-of-options "FETCH_HEAD^{commit}"
```

On failure, do not use a previous fetch or a stale local branch as current
evidence. For a local-only ref, resolve `<ref>^{commit}` directly. Use the
resolved commit for file reads, history and experiments.

## Inspection and experiments

Use focused search and file/history reads. When delegating independent
exploration, pass the resolved commits, scope and user constraints. Ask for
paths, refs and evidence that another session can verify.

Keep cached clones read-only by default. For builds, edits, generated files, or
risky checkouts, create an isolated worktree in the host's designated location
or, when none is specified, under `~/.repos/.worktrees/`:

```bash
git -C <cache-path> worktree add --detach <worktree-path> <resolved-commit>
```

Remove only worktrees created for this task and no longer needed. Cached clones
are retained; delete them only for requested cleanup, after inspecting the
specific candidates and their state, size, and age.

Report the answer with remote URL, cache path, inspected commit, and relevant
files or symbols. Distinguish direct source observations from inference.
