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
clean, pull, check out, or overwrite it without explicit authorization. Update
a clean clone with `git -C <cache-path> fetch --prune --tags` when fresh refs are
needed. For a new clone, prefer `git clone --filter=blob:none <url> <cache-path>`.
Use `--depth=1` only when history and older refs are unnecessary.

Fetch and inspect the named branch, tag, commit, release, or dependency version.
For a remote branch use the freshly fetched `refs/remotes/<remote>/<branch>`
or the exact fetched commit. The cache's local branch and `HEAD` may lag.
Resolve tags and other requested refs to commits too:

```bash
git -C <cache-path> rev-parse --verify --end-of-options "<ref>^{commit}"
```

Use each resolved commit for file reads, history and any experiment.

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
