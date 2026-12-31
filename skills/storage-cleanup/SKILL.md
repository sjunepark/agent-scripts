---
name: storage-cleanup
description: "Reclaim disk space on macOS or Windows by ranking and clearing build output, dependency folders and developer caches, then supported system storage, and by retiring projects recoverable from their remotes. Explicit invocation only; excludes slow-PC diagnosis, Git branch cleanup and cleaning Codex data."
disable-model-invocation: true
---

# Storage Cleanup

Free the most space for the least rebuilding, without losing anything that
exists only on this machine. On development machines build output, above all
Rust `target` folders, is usually the largest item, so measure it first on
either operating system. Invoked without a requested action, measure, report a
ranked plan and stop.

Read a reference when its part comes up:

- [macOS storage](references/macos.md) on a Mac, before judging freed space or
  proposing `~/Library`, Xcode or Homebrew cleanup.
- [Windows storage](references/windows.md) on Windows, before running the
  inventory, deleting anything or touching system storage.
- [Retiring projects](references/retire-projects.md) only when deleting whole
  projects is in scope. Verify remote branches and preserve local tags before
  retirement. A request to clean build output does not include projects.

## Measure

1. Record the drive's exact free space (`df -m` on the root, or `Get-PSDrive`).
   Never recursively measure a whole drive or projects root.
2. Take the projects root the user names, else the parent of the current
   project. Run `scripts/inventory.sh <root>` from this skill with bash, in the
   background on a large root. It is read-only and prints build and dependency
   output, largest first. Its header defines each column and kind.
3. Size the shared caches below, other storage named in the request, and
   `~/.codex` or `$CODEX_HOME`. Only report Codex data: `codex-cleanup` owns
   it. If that skill is not available in this app, say it is installed for
   Codex and leave the data alone.
4. Present the largest items first and stop where the rest no longer matters to
   the goal. Folder sizes are upper bounds: hard links and copy-on-write clones
   are counted in every folder that shares them.

## Before deletion on macOS

For caches run `mo clean --dry-run`. For build artifacts run
`mo purge --dry-run`. Show the relevant estimates separately and ask
once for the reviewed targets, including temporary Rust builds. Reuse
approval for the same reviewed scope. If a required preview is unavailable,
report the gap and finish the inventory. Leave those files in place.
Never treat an idle classification or a broad cleanup request as approval
to skip this review.

## Clean build output

After the applicable review, a request to clean build artifacts or packages
authorizes deleting `idle`, non-`review:` rows within the approved scope.
Group any remaining decisions in the same request for approval:

- `recent-output` and `recent-project` rows belong to work that may be active,
  and clearing a large `target` forces a full rebuild. They are often most of
  the space, so do not skip them silently: ask once, grouped by project, with
  each size. If nearly everything is recent, rerun with `--recent-days 1` to
  separate today's work from finished work, such as scratch copies and old
  worktrees. A request that names a folder or includes active projects
  already answers this. Treat `unknown` as recent.
- For an active Rust project, offer a partial cleanup first. Rank the parts
  with `du -sm <target>/* <target>/*/*`, then remove whole profile or
  target-triple folders the user no longer builds. From the project, preview
  with `cargo clean -n` plus `--profile <name>`, `--target <triple>` or
  `--doc`.
- `cargo sweep --dry-run --time <days> <project>` can propose old artifacts if
  `cargo-sweep` is installed. It is unmaintained, and version 0.7.0 finds
  nothing in the build layout Cargo uses since 1.100, so 0 bytes does not mean
  the folder is lean. Do not install it for this.
- Leave `review:` rows and mention them. Rollback and backup folders are
  preserved copies even though they contain `node_modules`; deploy output such
  as `.vercel` may be what a deployment was built from.
- Do not delete `dist`, `build`, `out`, `bin`, or `vendor` by name alone; in
  some projects they are source or vendored code. Include one only when the
  inventory verified it, or when `git check-ignore` confirms it is ignored and
  the project's build produces it.
- Artifacts in agent worktrees under the root follow the same rules. Keep
  worktrees outside that root out of scope. Removing a worktree itself is a
  project decision.

Immediately before deleting each folder:

1. Recheck its absolute path against the inventory and the intended root. Skip
   paths that escape the root, including through linked ancestors, and never
   follow links or junctions. Use one shell for path checks and deletion.
2. Check that nothing is using it: a build, dev server, editor language server
   or a program started from it. On macOS or Linux run `lsof -nP` and search
   the output for the folder's physical path (`pwd -P`). A sandboxed agent
   shell may see only its own processes, so an empty result there proves
   nothing; run the check where other processes are visible or ask the user.
   If it is in use, skip it and say what holds it. Never kill the process.
3. Delete that one folder. Report failures and locked paths without changing
   ownership or permissions.

## Clean shared caches

These serve every project, so a request for one project's build output does not
cover them. Propose removing unused entries before emptying a cache, and
do neither while the tool is running an install or build. Find each location with
the tool, and check the syntax against the installed version's help.

| Cache | Locate | Remove unused | Empty, then download again |
| --- | --- | --- | --- |
| pnpm | `pnpm store path` | `pnpm store prune` | |
| npm | `npm config get cache` | `npm cache verify` | `npm cache clean --force` |
| Bun | `bun pm cache` | | `bun pm cache rm` |
| uv | `uv cache dir` | `uv cache prune` | `uv cache clean` |
| pip | `pip cache dir` | | `pip cache purge` |
| Go | `go env GOCACHE GOMODCACHE` | | `go clean -cache`, `go clean -modcache` |

- pnpm keeps one store per disk, so run its commands from the projects' disk.
  `bun pm cache` needs a folder with a `package.json`.
- Cargo has no stable cleanup command for its home folder (`$CARGO_HOME`,
  default `~/.cargo`) and already drops long-unused downloads by itself. When
  that space matters, `registry/src` and `git/checkouts` are restored from the
  neighboring `registry/cache` and `git/db`; those two need a new download.
  Delete only these four, with no Cargo or rust-analyzer process running. Never
  touch `bin`, `credentials.toml`, `config.toml` or the `.crates` files.
- Remove a Rust toolchain only with `rustup toolchain uninstall <name>`. First
  compare `rustup toolchain list` with the default, `rustup override list`, and
  `rust-toolchain` or `rust-toolchain.toml` files and `+<toolchain>` commands in
  the projects. Ask before removing one, since a build may depend on it.
- `~/.repos` holds clones kept by `explore-repo`. Its clones and worktrees can
  carry local edits: propose specific ones after checking status, unpushed
  commits, linked worktrees and age, never the whole folder.
- For any other cache, find its owner and that owner's documented cleanup. A
  name containing `cache` or a large size does not make it disposable. Browser
  profiles, app data, containers, virtual machines and model weights need an
  item-specific yes.

## Verify and report

Confirm each deleted path is absent, then read free space again. Report the
observed change as the drive's delta, separately from the measured folder sizes:
other processes write too, and shared data stays until its last user is gone.
Do not attribute unexplained changes to the cleanup.

Report what was removed by kind and project, failures and folders in use,
`review:` and recent items left with their sizes, what the next build or install
will have to redo, and anything still awaiting the user's decision.
