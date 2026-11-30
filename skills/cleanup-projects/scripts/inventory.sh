#!/usr/bin/env bash
# Read-only inventory of a folder of local projects for storage cleanup.
#
# Usage: inventory.sh <projects-root> [--sizes] [--only <project>]
#
# --only prints just that top-level project's PROJECT row, for the recheck
# immediately before deleting it.
#
# Prints three tab-separated sections:
#   ARTIFACT  kind  [size_mb]  path
#   PROJECT   name  state  last_commit  real_changes  untracked  ignored_other
#             unpushed  stashes  worktrees  remote  [size_mb]
#   LOOSE     [size_mb]  path        (top-level files over 10 MB)
#
# ARTIFACT kinds: node-modules, rust-target, python-venv, python-cache,
# framework-cache, dotnet-build. Kinds starting with "review:" (preserved
# copies, deploy output, unverified target or venv folders, folders holding
# files tracked by Git) are not routine.
#
# PROJECT states, first match wins:
#   unknown         a git command failed; treat as local-only work
#   not-git         no repository at the folder root
#   contains-repos  not a repository, but repositories exist inside it
#   bare            a bare repository (may be some other clone's only remote)
#   no-commits      no commits yet
#   no-remote       no remote; unpushed counts every commit
#   local-remote    no remote can serve as verified off-machine evidence: each
#                   is a local path, skipped by fetch --all, uses a
#                   non-default fetch refspec, or shares its ref namespace
#                   with another remote
#   unpushed        commits reachable from any ref or HEAD but from no
#                   off-machine remote's tracking refs, or stashes
#   local-changes   staged or unstaged edits (line-ending churn excluded),
#                   untracked files, or ignored files that are not verified
#                   generated output
#   has-worktrees   linked worktrees, whose state is reported separately only
#                   when they sit directly under the root
#   has-submodules  submodules, whose own commits are not inspected
#   clean-pushed    none of the above, judged from local remote-tracking refs;
#                   confirm against the live remote before deleting
#
# Nothing is modified. Requires bash, git, find, and du (only with --sizes).
# Sizes are opt-in because measuring large trees is the slow part.

set -u
export GIT_OPTIONAL_LOCKS=0 # keep git status from refreshing the index
# Inherited repository overrides would make git -C inspect another repository.
unset GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR GIT_INDEX_FILE GIT_OBJECT_DIRECTORY \
  GIT_ALTERNATE_OBJECT_DIRECTORIES GIT_NAMESPACE

usage() {
  echo "usage: inventory.sh <projects-root> [--sizes] [--only <project>]" >&2
  exit 2
}
root=${1:-}
{ [ -n "$root" ] && [ -d "$root" ]; } || usage
shift
sizes=0
only=""
while [ $# -gt 0 ]; do
  case "$1" in
    --sizes) sizes=1 ;;
    --only)
      [ $# -ge 2 ] || usage
      only=${2%/}
      shift
      ;;
    *) usage ;;
  esac
  shift
done
cd "$root" || exit 2

size_mb() {
  # One du per path: a batched du/xargs aborts on paths with unusual
  # characters and loses every result.
  du -sm -- "$1" 2>/dev/null | cut -f1
}

has_dotnet_project() {
  local f
  for f in "$1"/*.csproj "$1"/*.fsproj "$1"/*.vbproj; do
    [ -e "$f" ] && return 0
  done
  return 1
}

# Sets KIND to the artifact kind of a directory, or empty when it is not one.
# It assigns rather than prints so callers avoid a subshell per path, which is
# expensive on Windows.
artifact_kind() {
  local path=${1%/} name parent k=""
  KIND=""
  [ -d "$path" ] || return 0
  name=${path##*/}
  parent=${path%/*}
  [ "$parent" = "$path" ] && parent=.
  case "$name" in
    # Preserved copies and deploy output are pruned whole and reported once for
    # review, never as routine artifacts, even though they contain dependency
    # folders.
    rollback | backup | backups | *.bak) k=review:preserved-copy ;;
    .vercel | .netlify) k=review:deploy-output ;;
    bin | obj) has_dotnet_project "$parent" && k=dotnet-build ;;
    node_modules) k=node-modules ;;
    target)
      if [ -f "$path/CACHEDIR.TAG" ] || [ -f "$path/.rustc_info.json" ] ||
        [ -f "$parent/Cargo.toml" ]; then
        k=rust-target
      else
        k=review:target-unverified
      fi
      ;;
    .venv | venv)
      if [ -f "$path/pyvenv.cfg" ]; then k=python-venv; else k=review:venv-unverified; fi
      ;;
    __pycache__ | .pytest_cache | .mypy_cache | .ruff_cache) k=python-cache ;;
    .next | .nuxt | .svelte-kit | .turbo | .parcel-cache | .gradle) k=framework-cache ;;
  esac
  KIND=$k
}

emit_artifact() {
  local path=$1 kind
  artifact_kind "$path"
  kind=$KIND
  [ -n "$kind" ] || return 0
  # A folder holding files tracked by Git is source, such as a test fixture
  # named node_modules, whatever its name.
  # When Git cannot answer inside a repository, the folder goes to review too.
  case "$kind" in
    review:*) ;;
    *)
      local tracked p
      if git -C "$path" rev-parse --git-dir >/dev/null 2>&1; then
        if tracked=$(git -C "$path" ls-files -- . 2>/dev/null); then
          [ -n "$tracked" ] && kind=review:tracked-files
        else
          kind=review:git-unreadable
        fi
      else
        # Git failed here, so any .git in the folder itself or an ancestor
        # means broken repository metadata rather than plain output.
        p=$path
        while :; do
          if { [ -e "$p/.git" ] || [ -L "$p/.git" ]; }; then
            kind=review:git-unreadable
            break
          fi
          [ "$p" = . ] || [ "$p" = "${p%/*}" ] && break
          p=${p%/*}
        done
      fi
      ;;
  esac
  if [ "$sizes" = 1 ]; then
    printf 'ARTIFACT\t%s\t%s\t%s\n' "$kind" "$(size_mb "$path")" "$path"
  else
    printf 'ARTIFACT\t%s\t%s\n' "$kind" "$path"
  fi
}

# -prune keeps find out of matched folders and .git, which is what makes this
# fast enough to run on a whole projects root. A pruned non-.NET bin/obj is
# not searched further; dependency folders rarely live inside one.
[ -z "$only" ] && find . -name .git -prune -o -type d \( \
  -name node_modules -o -name target -o -name .venv -o -name venv \
  -o -name __pycache__ -o -name .pytest_cache -o -name .mypy_cache \
  -o -name .ruff_cache -o -name .next -o -name .nuxt -o -name .svelte-kit \
  -o -name .turbo -o -name .parcel-cache -o -name .gradle \
  -o -name bin -o -name obj -o -name rollback -o -name backup \
  -o -name backups -o -name '*.bak' -o -name .vercel -o -name .netlify \
  \) -prune -print 2>/dev/null | sort | while IFS= read -r p; do emit_artifact "$p"; done

# Counts ignored entries that are not verified generated output. Names such as
# bin, build, out, or *.log are not assumed generated: they can hold real data.
count_ignored_other() {
  local repo=$1 entry n=0
  while IFS= read -r entry; do
    case "$entry" in
      *.pyc | */.DS_Store | .DS_Store | */Thumbs.db | Thumbs.db) continue ;;
    esac
    artifact_kind "$repo/$entry"
    case "$KIND" in "" | review:*) n=$((n + 1)) ;; esac
  done
  echo "$n"
}

fail_flag=$(mktemp) || exit 2
trap 'rm -f "$fail_flag"' EXIT

project_row() {
  printf 'PROJECT\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$@"
}

if [ -n "$only" ]; then dirs=("$only/"); else dirs=(*/ .[!.]*/); fi
for dir in "${dirs[@]}"; do
  [ -d "$dir" ] || continue
  name=${dir%/}
  [ "$name" = node_modules ] && continue
  sz=""
  [ "$sizes" = 1 ] && sz=$(size_mb "$name")
  dash=(- - - - - - - -)

  if bare=$(git -C "$name" rev-parse --is-bare-repository 2>/dev/null) && [ "$bare" = true ]; then
    project_row "$name" bare "${dash[@]}" "$sz"
    continue
  fi
  # A folder inside a parent repository has a non-empty prefix; only a
  # repository root (or linked worktree root) carries its own git evidence.
  if ! prefix=$(git -C "$name" rev-parse --show-prefix 2>/dev/null) || [ -n "$prefix" ]; then
    if { [ -e "$name/.git" ] || [ -L "$name/.git" ]; }; then
      # Has a .git but git refused it (for example dubious ownership).
      project_row "$name" unknown "${dash[@]}" "$sz"
    elif [ -n "$(find "$name" -mindepth 2 -maxdepth 4 -name .git -print -quit 2>/dev/null)" ]; then
      project_row "$name" contains-repos "${dash[@]}" "$sz"
    else
      project_row "$name" not-git "${dash[@]}" "$sz"
    fi
    continue
  fi

  # Any failed git command makes the row unknown instead of a zero count. A
  # flag file survives the subshells that command substitution creates.
  : >"$fail_flag"
  g() { git -C "$name" "$@" 2>/dev/null || echo 1 >"$fail_flag"; }
  count() { local out; out=$(g "$@") && [ -n "$out" ] && printf '%s\n' "$out" | wc -l | tr -d ' ' || echo 0; }

  # A remote's tracking refs count as an off-machine copy only when they can be
  # verified live: a network URL (a local-path or file:// remote is another
  # folder here), not skipped by `git fetch --all`, and only the default
  # refspec, so a prune fetch of that remote refreshes and prunes every ref used as
  # evidence. No other remote may fetch into its namespace either (a nested
  # name such as origin/backup, or a custom refspec targeting
  # refs/remotes/origin/*), because --remotes=origin would count those refs.
  remotes=$(git -C "$name" remote 2>/dev/null)
  # "<remote> <destination>" for every fetch refspec of every remote.
  dests=$(git -C "$name" config --get-regexp '^remote\..*\.fetch$' 2>/dev/null |
    sed -E 's/^remote\.(.*)\.fetch [+]?[^:]*:?(.*)$/\1 \2/')
  remote=""
  exclude=()
  for r in $remotes; do
    if printf '%s\n' "$dests" | awk -v r="$r" '$1 != r && index($2, "refs/remotes/" r "/") == 1 { f = 1 } END { exit !f }'; then
      continue
    fi
    url=$(g remote get-url "$r")
    # skipDefaultUpdate is the older name for skipFetchAll; either one set to
    # true disqualifies the remote, whatever their precedence.
    skip=$(git -C "$name" config --bool "remote.$r.skipFetchAll" 2>/dev/null)
    [ "$(git -C "$name" config --bool "remote.$r.skipDefaultUpdate" 2>/dev/null)" = true ] && skip=true
    specs=$(git -C "$name" config --get-all "remote.$r.fetch" 2>/dev/null | sed 's/^+//' | sort -u)
    if printf '%s' "$url" | grep -Eq '^[A-Za-z][A-Za-z0-9+.-]*://|^[^/\\]+@[^/\\]+:' &&
      ! printf '%s' "$url" | grep -q '^file://' &&
      [ "$skip" != true ] && [ "$specs" = "refs/heads/*:refs/remotes/$r/*" ]; then
      exclude+=("--remotes=$r")
      [ -z "$remote" ] && remote=$url
    fi
  done
  last=$(git -C "$name" log --all -1 --format=%cs 2>/dev/null)
  [ -z "$last" ] && last=none

  if git -C "$name" rev-parse -q --verify HEAD >/dev/null 2>&1; then
    # --numstat honors --ignore-cr-at-eol (--name-only does not), but shows
    # 0/0 for line-ending churn and also for added, deleted, or renamed empty
    # files and mode changes, so those are collected separately.
    # The index and the working tree are each compared with HEAD: content
    # staged and then reverted in the working tree shows only with --cached.
    real=$(for c in "" --cached; do
      g diff $c --ignore-cr-at-eol --numstat HEAD | awk -F '\t' '!($1 == "0" && $2 == "0") { print $3 }'
      g diff $c --name-only --diff-filter=ADRCT HEAD
      g diff $c --summary HEAD | sed -n 's/^ mode change [0-7]* => [0-7]* //p'
    done | sort -u | wc -l | tr -d ' ')
  else
    # Unborn HEAD (new repo or orphan branch): every staged file is local work.
    real=$(count ls-files)
  fi
  untracked=$(count ls-files --others --exclude-standard)
  ignored=$(g status --ignored --porcelain --untracked-files=normal | sed -n 's/^!! //p' | count_ignored_other "$name")
  # --all covers every branch, tag, other ref, HEAD and worktree HEADs.
  unpushed=$(count rev-list --all --not ${exclude[@]+"${exclude[@]}"})
  stashes=$(count stash list)
  worktrees=$(($(count worktree list) - 1))
  submodules=$(count submodule status)

  if [ -s "$fail_flag" ]; then
    state=unknown
  elif [ "$last" = none ]; then
    state=no-commits
  elif [ -z "$remotes" ]; then
    state=no-remote
  elif [ -z "$remote" ]; then
    state=local-remote
  elif [ "$unpushed" -gt 0 ] || [ "$stashes" -gt 0 ]; then
    state=unpushed
  elif [ "$real" -gt 0 ] || [ "$untracked" -gt 0 ] || [ "$ignored" -gt 0 ]; then
    state=local-changes
  elif [ "$worktrees" -gt 0 ]; then
    state=has-worktrees
  elif [ "$submodules" -gt 0 ]; then
    state=has-submodules
  else
    state=clean-pushed
  fi
  project_row "$name" "$state" "$last" "$real" "$untracked" "$ignored" \
    "$unpushed" "$stashes" "$worktrees" "${remote:--}" "$sz"
done

[ -n "$only" ] && exit 0
find . -maxdepth 1 -type f -size +10M 2>/dev/null | sort | while IFS= read -r f; do
  if [ "$sizes" = 1 ]; then
    printf 'LOOSE\t%s\t%s\n' "$(size_mb "$f")" "$f"
  else
    printf 'LOOSE\t%s\n' "$f"
  fi
done
