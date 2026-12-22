#!/usr/bin/env bash
# Read-only inventory of a folder of local projects for storage cleanup.
#
# Usage: inventory.sh <projects-root> [--recent-days <n>]
#        inventory.sh <projects-root> --projects [--sizes]
#        inventory.sh <projects-root> --only <project> [--sizes]
#
# The first form lists build and dependency output, largest first:
#   ARTIFACT  size_mb  kind  use  path
#
# --projects lists the evidence for deleting whole projects instead:
#   PROJECT   name  state  last_commit  real_changes  untracked  ignored_other
#             unpushed  stashes  worktrees  remote  [size_mb]
#   LOOSE     [size_mb]  path        (top-level files over 10 MB)
# --only prints just that top-level project's PROJECT row, for the recheck
# immediately before deleting it. --sizes measures each whole project, which is
# slow on a large root.
#
# ARTIFACT kinds: node-modules, rust-target, python-venv, python-cache,
# framework-cache, dotnet-build. A folder of any name that Cargo created as a
# target directory is a rust-target. Kinds starting with "review:" (preserved
# copies, deploy output, unverified target or venv folders, folders holding
# files tracked by Git) are not routine.
#
# ARTIFACT use, first match wins, within --recent-days (default 7):
#   recent-output   something inside the folder was written
#   recent-project  the repository's HEAD moved, or a changed or untracked file
#                   in it was written
#   idle            neither
#   unknown         the folder could not be read completely
# Running a program or repeating an up-to-date build writes nothing, so idle
# does not prove that nothing uses the folder.
#
# size_mb is du's figure, "?" when it failed. Folders are measured separately,
# so files they share through hard links or copy-on-write clones count in each.
#
# PROJECT states, first match wins:
#   unknown         a git command failed; treat as local-only work
#   not-git         no repository at the folder root
#   contains-repos  not a repository, but repositories exist inside it
#   bare            a bare repository (may be some other clone's only remote)
#   no-commits      no commits yet
#   no-remote       no remote; unpushed counts every commit
#   local-remote    no remote can serve as verified off-machine evidence: each
#                   is a local path or skipped by fetch --all, or any remote
#                   has a non-default fetch refspec or a nested name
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
# Nothing under the root is modified. Requires bash, git, find, xargs, awk and du.

set -u
export GIT_OPTIONAL_LOCKS=0 # keep git status from refreshing the index
# Inherited repository overrides would make git -C inspect another repository.
unset GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR GIT_INDEX_FILE GIT_OBJECT_DIRECTORY \
  GIT_ALTERNATE_OBJECT_DIRECTORIES GIT_NAMESPACE

usage() {
  echo "usage: inventory.sh <projects-root> [--recent-days <n>]" >&2
  echo "       inventory.sh <projects-root> {--projects | --only <project>} [--sizes]" >&2
  exit 2
}
root=${1:-}
{ [ -n "$root" ] && [ -d "$root" ]; } || usage
shift
sizes=0
projects=0
recent_days=7
only=""
while [ $# -gt 0 ]; do
  case "$1" in
    --sizes) sizes=1 ;;
    --projects) projects=1 ;;
    --recent-days)
      [ $# -ge 2 ] || usage
      case "$2" in "" | *[!0-9]*) usage ;; esac
      recent_days=$2
      shift
      ;;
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

# An explicit template because macOS mktemp otherwise ignores TMPDIR.
tmp=$(mktemp -d "${TMPDIR:-/tmp}/inventory.XXXXXX") || exit 2
trap 'rm -rf "$tmp"' EXIT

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
    # Needs a file that Cargo wrote. A neighboring Cargo.toml is no proof: tools
    # and tests also keep their own data in a folder named target.
    target)
      if [ -f "$path/CACHEDIR.TAG" ] || [ -f "$path/.rustc_info.json" ]; then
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
    *)
      # A Cargo target directory with another name. Cargo writes CACHEDIR.TAG
      # only into a directory it created, so without it the folder may have held
      # other files first.
      if [ -f "$path/.rustc_info.json" ]; then
        if [ -f "$path/CACHEDIR.TAG" ]; then k=rust-target; else k=review:target-unverified; fi
      fi
      ;;
  esac
  KIND=$k
}

# Sets PROJECT_RECENT to 1 when the repository holding a path shows activity
# newer than $tmp/since. Paths arrive sorted, so remembering the last
# repository avoids most repeated scans.
last_top=""
project_recent() {
  local top git_dir f
  top=$(git -C "$1" rev-parse --show-toplevel 2>/dev/null) || top=""
  [ -n "$top" ] && [ "$top" = "$last_top" ] && return
  last_top=$top
  PROJECT_RECENT=0
  [ -n "$top" ] || return
  git_dir=$(git -C "$1" rev-parse --absolute-git-dir 2>/dev/null)
  if [ "$git_dir/logs/HEAD" -nt "$tmp/since" ]; then
    PROJECT_RECENT=1
    return
  fi
  while IFS= read -r -d '' f; do
    if [ "$top/$f" -nt "$tmp/since" ]; then
      PROJECT_RECENT=1
      return
    fi
  done < <(git -C "$top" ls-files -z --modified --others --exclude-standard 2>/dev/null)
}

# Prints kind, use and path for a candidate, or nothing when it is no artifact.
classify_artifact() {
  local path=$1 kind use tracked p newer
  artifact_kind "$path"
  kind=$KIND
  [ -n "$kind" ] || return 0
  # A folder holding files tracked by Git is source, such as a test fixture
  # named node_modules, whatever its name.
  # When Git cannot answer inside a repository, the folder goes to review too.
  case "$kind" in
    review:*) ;;
    *)
      if tracked=$(git -C "$path" ls-files -- . 2>/dev/null); then
        [ -n "$tracked" ] && kind=review:tracked-files
      elif git -C "$path" rev-parse --git-dir >/dev/null 2>&1; then
        kind=review:git-unreadable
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
  # Stops at the first new entry, so only idle folders are read in full. No
  # depth limit: where a build writes depends on the tool and its version.
  if ! newer=$(find "$path" -newer "$tmp/since" -print -quit 2>/dev/null) && [ -z "$newer" ]; then
    use=unknown
  elif [ -n "$newer" ]; then
    use=recent-output
  else
    project_recent "$path"
    if [ "$PROJECT_RECENT" = 1 ]; then use=recent-project; else use=idle; fi
  fi
  printf '%s\t%s\t%s\n' "$kind" "$use" "$path"
}

list_artifacts() {
  local stamp p c skip
  # BSD date, then GNU date.
  stamp=$(date -v-"$recent_days"d +%Y%m%d%H%M 2>/dev/null ||
    date -d "$recent_days days ago" +%Y%m%d%H%M) && touch -t "$stamp" "$tmp/since" || exit 2

  # -prune keeps find out of matched folders and .git, which is what makes this
  # fast enough to run on a whole projects root. A pruned non-.NET bin/obj is
  # not searched further; dependency folders rarely live inside one.
  # .rustc_info.json finds Cargo target directories with other names.
  find . -name .git -prune -o -type d \( \
    -name node_modules -o -name target -o -name .venv -o -name venv \
    -o -name __pycache__ -o -name .pytest_cache -o -name .mypy_cache \
    -o -name .ruff_cache -o -name .next -o -name .nuxt -o -name .svelte-kit \
    -o -name .turbo -o -name .parcel-cache -o -name .gradle \
    -o -name bin -o -name obj -o -name rollback -o -name backup \
    -o -name backups -o -name '*.bak' -o -name .vercel -o -name .netlify \
    \) -prune -print -o -type f -name .rustc_info.json -print 2>/dev/null |
    sed 's#/\.rustc_info\.json$##' | grep -vx '\.' | LC_ALL=C sort -u >"$tmp/found"

  # Folders inside an already listed target directory are part of it. LC_ALL=C
  # sorts a folder before its contents.
  targets=()
  while IFS= read -r p; do
    skip=0
    for c in ${targets[@]+"${targets[@]}"}; do
      case "$p" in "$c"/*) skip=1 && break ;; esac
    done
    [ "$skip" = 1 ] && continue
    artifact_kind "$p"
    [ "$KIND" = rust-target ] && targets+=("$p")
    classify_artifact "$p"
  done <"$tmp/found" >"$tmp/rows"

  # One du per path, because a du given several paths counts shared hard links
  # only once and can lose every result to one bad path.
  cut -f3- "$tmp/rows" | tr '\n' '\0' | xargs -0 -n 1 -P 4 du -sm -- 2>/dev/null >"$tmp/sizes"
  awk -F '\t' '
    { tab = index($0, "\t") }
    FILENAME == ARGV[1] { size[substr($0, tab + 1)] = substr($0, 1, tab - 1); next }
    {
      path = substr($0, length($1) + length($2) + 3)
      printf "ARTIFACT\t%s\t%s\n", (path in size) ? size[path] : "?", $0
    }
  ' "$tmp/sizes" "$tmp/rows" | sort -t "$(printf '\t')" -k2,2nr
}

if [ "$projects" = 0 ] && [ -z "$only" ]; then
  list_artifacts
  exit 0
fi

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

fail_flag=$tmp/fail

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
  # evidence. Because --remotes=<r> counts every ref under refs/remotes/<r>/,
  # no other remote may be able to write there: a nested name such as
  # origin/backup, or any custom or wildcard refspec. Rather than match
  # patterns, trust remote refs at all only when every remote, qualifying or
  # not, uses exactly its own default refspec and no name nests in another.
  remotes=$(git -C "$name" remote 2>/dev/null)
  trusted=1
  for o in $remotes; do
    ospecs=$(git -C "$name" config --get-all "remote.$o.fetch" 2>/dev/null | sed 's/^+//' | sort -u)
    [ "$ospecs" = "refs/heads/*:refs/remotes/$o/*" ] || trusted=0
    for n in $remotes; do
      case "$n" in "$o"/*) trusted=0 ;; esac
    done
  done
  remote=""
  exclude=()
  for r in $remotes; do
    [ "$trusted" = 1 ] || break
    url=$(g remote get-url "$r")
    # skipDefaultUpdate is the older name for skipFetchAll; either one set to
    # true disqualifies the remote, whatever their precedence.
    skip=$(git -C "$name" config --bool "remote.$r.skipFetchAll" 2>/dev/null)
    [ "$(git -C "$name" config --bool "remote.$r.skipDefaultUpdate" 2>/dev/null)" = true ] && skip=true
    if printf '%s' "$url" | grep -Eq '^[A-Za-z][A-Za-z0-9+.-]*://|^[^/\\]+@[^/\\]+:' &&
      ! printf '%s' "$url" | grep -q '^file://' &&
      [ "$skip" != true ]; then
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
