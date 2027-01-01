# Skill registry

`skill-registry.json` is the version 5 desired-state contract consumed by
`sjskills`. It classifies this repository's published skills and deliberately
recommended external skills without duplicating a skill declaration across
global and project policy.

## Publication and loading

`sjskills` embeds the registry's location, not its contents: it reads
`skill-registry.json` from `sjunepark/agent-scripts` on `main` at run time.
Registry changes take effect once they reach `main`; a new `sjskills` release
is needed only for a registry schema or CLI change. There is no flag to read a
working-tree registry, because reconciliation consumes only published content.
Validate local edits with the commands under
[Validation and consumers](#validation-and-consumers).

Each invocation resolves `main` to one commit through Git's anonymous smart-HTTP
ref advertisement, which needs no credentials or GitHub API quota, and reads the
registry at that commit from `raw.githubusercontent.com`. Sources declared at
`https://github.com/sjunepark/agent-scripts/tree/main/...` are pinned to the
same commit, so registry and contents cannot drift. Other sources, including
other refs of this repository, keep their declared locations. Provenance
identity ignores the ref, so pinning does not change ownership of installed
copies. The registry is loaded once per invocation and shared by planning,
status, and notices.

Plans record `registry` evidence as
`sjunepark/agent-scripts@<commit> sha256:<digest>`. Global apply reloads the
registry at the reviewed commit instead of resolving `main`, so a push after
review cannot change the reviewed desired state; the recorded digest then
participates in the reviewed-plan comparison. A reviewed commit that no longer
exists is a conflict requiring a new plan. Plans from releases that embedded the
registry lack this evidence and must be reviewed again.

`plan` and `apply` always fetch the registry afresh. `status` reuses a
resolution for 24 hours and otherwise follows the status retry cooldown;
`profiles` and `init` always try to refresh. When refreshing fails, those three
commands use the last verified registry, cached by commit under the platform
user-cache directory in `sjskills/registry/`, and warn with
`registry-stale`, naming its commit and age. Without a cached registry, status
reports the registry unavailable and other commands fail. A published registry
whose `version` differs from the binary's supported version fails closed with a
message naming the required `sjskills` update; a cached registry never masks it.
`--no-status-check` neither reads nor writes this cache, so it has no offline
fallback.

## Desired sets

`global.baseline` is one fixed, machine-independent set. By default
`sjskills plan --global` selects just this set. A machine can also opt into
[registry profiles](#machine-local-global-profiles).

`profiles` contains composable selections such as `dev`, `go`,
`rust`, `kicpa`, and `kicpa-private`. A project's committed `sjskills.toml`
selects those profiles and may add direct third-party declarations. Profile
membership does not make a skill global. Required profiles remain public;
additional profiles have portable names, nonempty members, and the same
selection and collision rules. `sjskills profiles` reports each access policy.

The global baseline installs [coordinate](../skills/coordinate/SKILL.md)
for both apps, including scratch sessions. Sync globally before syncing
projects to retire the old `dev` copies. No manifest changes are needed.
[Agent-readiness](../skills/agent-readiness/SKILL.md) and
[proceed](../skills/proceed/SKILL.md) stay in `dev`.
All three require explicit invocation. Routine T3 overlap checks use
the personal instructions independently of these skills.

The global baseline installs [Impeccable](https://impeccable.style/) for
Codex and Claude Code. Let `sjskills` manage both copies. Running Impeccable's
installer or updater against the same paths can cause ownership conflicts or
have its changes replaced on the next sync. This setup skips the optional
design hook and native subagents from the [upstream installer](https://github.com/pbakaus/impeccable#installation).

When migrating from `dev`, sync the global baseline first so the skill remains
available when project sync quarantines the old project copies. Remove any
`[[direct]]` declaration for `impeccable` before syncing that project.

The baseline includes the manual [catch-up](../skills/catch-up/SKILL.md)
in both apps. It works across code, research and engagement folders, including
projects without a manifest. Keep it out of project profiles and direct lists.

The manual [triage-threads](../skills/triage-threads/SKILL.md) belongs in
the baseline for both apps so a single T3 session can review priorities
across projects, including those without a manifest.

The baseline installs [rename-threads](../skills/rename-threads/SKILL.md)
for both apps. Sync globally on each machine before syncing projects that
use `dev`. Project sync quarantines the redundant local copies. Review
history stays on each machine across the move.

The baseline installs [long-run](../skills/long-run/SKILL.md) for both apps.
Long runs often start in projects without a manifest, where a `dev` copy
would be missing. It requires explicit invocation and needs T3 Code. Keep
it out of project profiles and direct lists.

The baseline also installs [aitasks](https://github.com/cpaikr/aitasks), which
reads figures from a Windows tray app. The set stays the same on every machine,
so other systems receive the skill too, but its command works only on Windows.

Each profile has `access: public` or `access: github-authenticated`; omission
means public. `kicpa` retains its public members, while `kicpa-private` selects
the enrolled private catalog. Select both to combine them. A direct declaration
can use `access = "github-authenticated"` with the same policy. Unknown, empty,
and malformed access values are rejected. Access is a fetching requirement,
not a visibility check; private-source names and URLs in the registry are public.

Keep the baseline and profile sets disjoint. A project may select the
same name in `[[direct]]` as a global skill or a member of a selected
profile. The central selection wins. Plans report `direct-shadowed` and
skip that direct source without editing the manifest. Other direct entries
remain active. Invalid source syntax, duplicate direct names and collisions
within the central registry still fail validation.

The default targets are `.agents` and `.claude`, mapping to the
`.agents/skills` and `.claude/skills` roots in the selected project or
home. `targetExceptions` records the small set of skills that support only
one target. The reconciler never synthesizes a Pi placement and never invokes
the Skills CLI with `--all`.

## Machine-local global profiles

Check for `local.toml` in `sjskills plan --help` on each machine. Older
executables can reject the setting or treat profile copies as extras.
Publishing the registry or skill alone does not upgrade the executable.

Use `sjskills profiles` to check names and access. To add `dev` to the
baseline on this machine, edit `~/.config/sjskills/local.toml`. Put the
top-level list before any [exceptions](#local-exceptions-and-one-time-overrides).

```toml
profiles = ["dev"]
```

Use unique registry names in alphabetical order, for example
`profiles = ["dev", "go"]`. The list accepts no direct sources. The registry
still defines the skills, target exceptions, authentication and provisioning
rules. A private selection requires access on this machine and makes its
installed content available across projects. Nothing is inferred from a
hostname, checkout or installed copy.

Run `sjskills plan --global` and follow the [reviewed global apply
procedure](../skills/sjskills/references/global-rollout.md). The CLI installs
one copy per supported host in the home directory. New sessions can discover
those skills in independent Git repositories, including ones without
`sjskills.toml`. This works outside the roots for batch sync. No project
files change during global apply. Existing project copies may still take
precedence in the host until you reconcile those projects.

Plans show the selection in `plan.desired.globalProfiles`. Explicit status
shows it in `status.globalProfiles`. Both omit an empty list. Global apply
rechecks the selection against the reviewed registry revision, under the
mutation lock and before commit. A changed selection needs fresh review.
Both scopes need readable, valid machine settings to determine precedence.

A global profile wins over the same project profile (`profile-shadowed`)
and duplicate direct declarations (`direct-shadowed`). Leave the manifest
portable for other machines. Project `preserve` still leaves local copies
untouched. Other shadows are quarantined only after verifying the global
copy for that host. Use `sync --all` for configured projects or reconcile
them individually. Do not use the home directory itself as a project.

To opt out, remove a name from the list. An absent list or `profiles = []`
selects only the baseline. Review the global plan again. Former global
copies go to recoverable quarantine on apply. Projects that still select
the profile resume installing it locally on their next reconciliation.
To avoid a gap there, reconcile those projects after editing the list and
before applying the global removal. Retain every quarantine ID.

## Skill and source records

Each `skills` entry records:

- `name`: the portable skill identity.
- `source`: a key in `sources`.
- `manager`: `skills-cli`, `manual`, `workflow`, or `none`.
- `mode`: `copy` for Skills CLI-managed entries.
- `fullDepth`: an optional Skills CLI materialization requirement.
- `workflow`: the provisioning workflow for workflow-managed entries.

A source may also record `formerIdentities`; see
[Renamed sources](#renamed-sources).

A `repository` source names the published GitHub `skills/` catalog.
An `external` source names a deliberately tracked upstream or a manual
boundary. Skills CLI-managed sources must be Git shorthand
(`owner/repo[/path]`) or credential-free HTTPS. Local paths, embedded
credentials, URL query strings, npm specifiers, and other schemes are rejected
for that manager.

A project manifest's `[[direct]]` entry may instead name a local skill
directory, so a project can install a skill it develops in-repo. The registry
and the fixed global baseline stay remote-only. Local sources use forward
slashes and are either relative to the directory containing `sjskills.toml`
(starting `./` or `../`) or absolute (`/path` or `C:/path`); home-relative and
backslash spellings are rejected, as are `access` other than public and
`full_depth`. Paths outside the project resolve but warn
(`machine-specific-source`), because other checkouts need the same path.
`sjskills` copies the directory into staging itself, without Skills CLI, and
then treats it like any fetched tree. Provenance records
`local:<normalized manifest path>` with the tree hash, so editing the source
produces an ordinary update. The directory must be a real directory with a
`SKILL.md` whose frontmatter `name` matches the entry, contain only regular
files and directories, not lie inside a generated `.agents/skills`,
`.claude/skills`, or `.sjskills` directory, and neither contain generated
skill roots nor be or contain a project (any `sjskills.toml`). Checks use the
symlink-resolved path, and the copy is read from that same path. A missing or invalid source makes `plan` and
`apply` fail as invalid input (exit 65) with a message naming it; status
reports the project scope unavailable with the same message. Switching an
installed skill between remote and local sources, or respelling its path,
changes its provenance identity and blocks as `provenance-source-mismatch`:
remove the entry and apply, then re-add it and apply. Provenance containing
`local:` identities requires an `sjskills` build that supports local sources.

Public selections do not invoke gh. For a resolved GitHub commit,
`sjskills` fetches anonymously with Git and uses the pinned Skills CLI's
local-source discovery. That fetch disables credential helpers, redirects
and submodules and drops inherited `GIT_*`, `GH_*`, askpass and token variables.
Other public selections use the Skills CLI's remote-fetch path.

File contents do not depend on the host's Git setup. No Git process that
sjskills or its Skills CLI subprocess runs (public, commit-pinned, and
authenticated) reads host Git configuration or attribute files.
`GIT_CONFIG_NOSYSTEM` and `GIT_ATTR_NOSYSTEM` are set, the global
configuration and `HOME` point into private staging, and inherited
`GIT_CONFIG*` and `GIT_ATTR_*` variables are dropped. On top of that,
`core.autocrlf=false`, `core.eol=lf`, and `core.symlinks=false` are forced
through `GIT_CONFIG_COUNT`. This needs Git 2.31 or later, and remote
materialization refuses older Git before fetching.

So no host can add line-ending conversion, attributes such as a
`core.attributesFile`, or filter drivers (LFS or any other `filter=<name>` a
source names). Installed files equal the committed blobs, except where the
source's own `.gitattributes` asks for a built-in conversion such as
`eol=crlf`, which applies identically on every host. Windows, whose Git for
Windows system configuration sets `core.autocrlf=true` and an LFS filter, thus
installs the same contents as macOS and Linux. Network settings in Git
configuration files (proxies, certificate bundles) do not apply. Supply a proxy
through `HTTPS_PROXY`, as authenticated fetching already required. Installs
made by earlier sjskills releases on a host that converted line endings (any
Windows host with that default) hold converted bytes, so the first plan after
upgrading reports those skills as updates once.

The tree identity does not depend on the host either. Provenance, plans, and
quarantine evidence use `tree-sha256-v3`, which hashes directories, paths, file
bytes, and symlink targets but not the executable bit, which Windows cannot
represent. A committed placement therefore hashes the same after a Windows
checkout as on macOS and Linux. Installs and updates still copy a source's
executable bits where the filesystem supports them, but a change to the bit
alone is not a change to the identity. On macOS and Linux, a source commit that
only makes a file executable or not executable leaves existing placements
reported as unchanged, with their old modes. A local `chmod` on a placement is
not reported either. To pick up such a source change, remove the skill from
`sjskills.toml`, apply, then restore the entry and apply again. Because of
`core.symlinks=false`, a
symlink committed in a source installs on every host as a regular file that
holds its target path, which is what Git for Windows writes by default. Before
this, macOS and Linux installed a copy of the linked content instead. A skill
that needs that content must commit real files.

Releases before `tree-sha256-v3` recorded `tree-sha256-v2`, which also hashes
the executable bit. A `tree-sha256-v2` record still counts as ownership
evidence while its placement holds exactly the recorded tree. Plans then treat
it as the placement's `tree-sha256-v3` digest and report a
`tree-hash-migration` evidence item. The next `apply` rewrites those records
before it changes anything else, even when no placement changes. A
`tree-sha256-v2` record whose tree no longer matches stays as written and
classifies as `local-modification`. That includes a record made on macOS or
Linux for a skill with executable files, when Windows reads it. Quarantines and
interrupted transactions recorded with `tree-sha256-v2` are still verified with
that algorithm, so recovery and `restore` keep working. The exception is
restoring an update quarantined by an earlier release after an `apply` has
rewritten that skill's record: restore then reports a conflict and leaves the
quarantined copy in place. Restore such quarantines before the first `apply`
with the new release. To end cross-platform churn in a project that commits
`.sjskills/state.json`, run `apply` once on the host that wrote the state, or
on any host where `plan` reports no `local-modification`, and commit the
rewritten state.

Authenticated selections require Git, GitHub CLI,
and an existing gh login with repository access. They accept GitHub.com
shorthand or credential-free `https://github.com` sources, including supported
`/tree/<ref>[/<subpath>]` forms. A ref may be a branch, tag, or full 40-character
commit hash. Other GitHub page URLs (such as `/blob/` or `/issues/`), hosts,
ports, escaped paths, and embedded credentials are rejected before fetching.
Manual and workflow-managed entries do not fetch or validate a GitHub source.

Authenticated fetching uses bounded HTTPS Git operations in private staging,
then the pinned Skills CLI's local-source discovery. Resolved branches and
full commit pins use shallow fetch and detached checkout, failing if the
server cannot supply that commit. Other named refs use a shallow clone. Redirects, alternative
protocols, submodules, inherited Git credential helpers/configuration, and
tracing are disabled. The internal credential helper permits only the selected
GitHub repository and forwards a bounded credential response directly to Git's
private pipe. No credential or local staging path becomes installed source
identity, reviewed evidence, or diagnostic output. Git/gh descendants share the
existing process containment and cleanup boundary.

Git can send several capabilities or HTTP authentication challenges in
[one credential request](https://git-scm.com/docs/git-credential).
sjskills 1.9.1 accepts repeated list fields and forwards only the verified
protocol, host and repository path to gh. If an older version reports a
fetch failure even though gh can read the repository, [update the CLI](sjskills-releases.md#install-and-update)
before changing your login.

The original gh configuration is located through `GH_CONFIG_DIR`,
`XDG_CONFIG_HOME/gh`, Windows `APPDATA/GitHub CLI`, or `HOME/.config/gh` in that
order. Configuration version 1 is required: gh can migrate older configuration
even during credential lookup, so sjskills refuses it before invoking gh.
Complete login or migration yourself with `gh auth status` (or `gh auth login`
when needed), then retry. Existing `GH_TOKEN` or `GITHUB_TOKEN` authentication
uses isolated version-only configuration; tokens remain transient and are not
written into it. sjskills never starts interactive login, switches accounts,
or copies credentials into staging.

On macOS, gh can keep its login in the keychain. sjskills 1.10.0 hides the home
folder from gh, so that lookup fails and private sources report "authenticated
Git fetch failed" even though gh itself works. Pass the login for that one
command with `GH_TOKEN="$(gh auth token)" sjskills plan`.

Missing tooling/configuration is reported directly. Fetch failure asks the
operator to check login, repository access, ref, and network without exposing
helper output or guessing whether a not-found response means denied access.
Any selected-source failure prevents reconciliation for that scope; no anonymous
retry, optional skipping, or partial successful snapshot is allowed.

Older public manifests remain usable; explicit and omitted public access have
the same meaning. Older executables may reject the
new fields/profiles: use a build supporting authenticated access for private
selections and the same executable for plan/apply. Source installation support
in this checkout does not imply a published binary release; delivery evidence
is tracked in the [private-source plan](../plans/sjskills-private-github-sources.md).

`manual` entries remain externally owned. `workflow` entries are provisioned
by the named project workflow. `none` entries are catalog-only: they are
classified for discovery but never selected by a desired set.

## Ownership and reconciliation

The registry owns desired classification; each `SKILL.md` owns skill
behavior. Installed trees and reconciler provenance are derived state, not
additional configuration.

`sjskills` invokes the exactly pinned Skills CLI only inside isolated
temporary homes, verifies one staged tree per desired skill, and owns final
placement itself. Skills with the same source, effective access, and
`fullDepth` option share one fetch; every requested tree must still be present and verified. Materializer
process groups on Unix and jobs on Windows stop descendants before staging
cleanup, including after a parent exits. Byte equality and Skills CLI lock
metadata do not grant ownership. A trusted record must match its source
or a registered former identity.

In both hosts, an unowned directory or readable top-level link at a baseline
or selected profile path goes to recoverable quarantine before a verified
copy is installed. The old entry stays unowned, even with identical content.
Project sync also quarantines copies masking global skills. Before removing
a shadow, apply checks a fresh global plan for `verified-exact` at the same
target. This read-only check never grants authority to apply globally.

Keep unrelated unowned project directories and links active. Plans report
`unmanaged-preserved`. Former managed copies and unprotected undeclared
global directories still go to quarantine. For a locally edited managed
copy, quarantine the current tree, install verified published content and
record fresh provenance. Plans and status classify these
as updates with reason `local-modification`, including when edited bytes already
equal the published tree but differ from the recorded installation. No force
flag is needed. Every move remains bound to the reviewed current hash, and
changes after review still stop apply.

Quarantine retains ownership only when prior provenance matched the preserved
bytes. Modified backups carry an empty old source identity. Restore removes
the replacement's provenance. The next plan applies the same rules to the
restored unowned entry. Restore still requires absent
destinations. Use a binary supporting modified-copy updates to restore their
quarantines; older binaries reject that recovery metadata. Existing quarantine
and journal formats remain readable by the updated binary.

On Windows, identity checks around publication, quarantine, and recovery use
handle-based file information captured before a move or content check. Long
drive and UNC paths use extended-length forms for the native handle open. Plain
`os.Lstat` defers file-ID lookup on Windows, so comparing its result after a
rename can incorrectly report a conflict or resolve a reused path. Identity
checks remain separate from content hashes; identical bytes do not establish
ownership of a replacement directory.

Unowned direct-only conflicts and extra global links block ordinary apply. Source
mismatches, malformed or untrusted provenance, unsafe roots and unverifiable
entries always block it. Declared manual and workflow entries retain their
external provisioning boundaries. Built-in skills, plugin caches, legacy Pi
copies, and legacy provenance outside the managed roots remain outside strict
sync. So do `~/.claude/skills/synced`, where Claude keeps its own copies of
account skills, and `~/.claude/skills/.trash`, where it moves the copies it
replaces: global plans report them as the protected locations `claude-synced`
and `claude-trash` and never hash, block on, or quarantine them. The exceptions
are those exact global paths; the same names in any other managed root are
ordinary entries.

### Local exceptions and one-time overrides

For an intentional project exception, add a top-level sorted list such as
`preserve = ["team-tool"]` before the first table in `sjskills.toml`. The plan
reports `project-preserved` for each name. Both project placements stay as
they are, including missing paths and existing ownership records. This also
applies with `--override`. No global placement changes. Remove the exception
to resume normal reconciliation. Older clients reject this field.

For a global skill maintained on this machine, create
`~/.config/sjskills/local.toml` with one entry per name and target set.
For example, to keep a development link in both apps, use

```toml
[[preserve]]
name = "my-local-tool"
targets = [".agents", ".claude"]
```

Use a regular file of up to 64 KiB under real directories. Each placement
needs a portable skill name and an explicit target. Duplicate placements,
unknown fields and overlap with a selected global placement or trusted installation
record fail planning. The exception leaves the exact global path outside
inventory even with `--override`. It neither installs missing skills nor
follows links. The plan lists each exception under `global-protected`.
Removing an entry puts that path back in scope for the next plan. Project
manifests and the published registry stay unchanged. Older binaries can ignore
this file. Check for `local.toml` in `sjskills plan --help` before syncing.

Central replacements need no flag. Use `sjskills plan --override` and
`sjskills apply --override` to extend a single authorized run to unowned
direct-only conflicts and extra links. For global sync, add `--override` to
both the reviewed JSON plan and the matching apply command. The digest and
fresh-plan checks still apply. Batch sync does not accept this flag.

- `override-unmanaged` moves a verifiable unowned directory or readable
  top-level symlink at a desired path to quarantine, then installs a verified
  copy. Even a byte-identical original stays unowned.
- `override-extra-symlink` quarantines an undeclared, unowned link without
  installing anything. A digest of its literal target text
  (`symlink-sha256-v1`) binds the move and restore. Neither operation
  reads or modifies the destination.
- A link with an installation record stays blocked. The flag never relaxes
  ancestor checks, source identity, trusted state or restoration requirements.
  Restore with a compatible binary only when every destination is absent.
  Restoring an unowned copy or link grants no ownership. Restoring ownership
  to a locally preserved path requires removing the exception first.

### Global state and migration

Global provenance is stored at
`~/.agents/.global-skill-state.json`. Private global locks, journals,
recovery data, and manifest-backed quarantine live under
`~/.agents/.sjskills-global/`. The prior `~/.skill-quarantine` location is
protected and never reused by `sjskills`.

### Renamed sources

A source whose repository was renamed or transferred keeps ownership of copies
installed under its old name only when the registry says so. Its
`formerIdentities` lists the canonical provenance identities it was installed
under, such as `github:sjunepark/kicpa` for `kicpa`, whose location is now
`https://github.com/cpaikr/kicpa/tree/main/skills`. Entries are sorted,
lowercase `github:<owner>/<repo>` or canonical HTTPS identities, never `local:`;
each differs from every source's current identity, and only sources sharing one
current identity may list the same former identity. The list requires a remote
location and is version 5's only schema addition, so a binary that reads
registry version 4 (sjskills 1.5.0) fails closed and asks for the sjskills
release that supports version 5.

A trusted record from a declared former identity of the placement's own
central source is then classified like a record from the current identity:
identical bytes are `unchanged` with reason `former-source-identity`, and
other bytes follow the ordinary `verified-update` and `local-modification`
rules. Any other identity still blocks as `provenance-source-mismatch`. Apply
re-records every such record under the current identity, keeping its tree hash
and recorded time when the bytes are unchanged; a plan of only these rewrites
is still applied, and status reports them as update findings. Quarantine and
the recovery journal describe migrated records by the current identity, and the
journal lists each rewrite so crash recovery can verify the state transition.
Backups quarantined after the migration therefore restore under the current
identity. A same-source update backup quarantined before it still names the
former identity, so its restore fails closed once the migration commits; its
bytes stay in the quarantine run for manual recovery. Removed placements and
direct declarations never migrate.

## Verified source cache

Each OS user shares one disposable cache across projects on that computer.
The default root is `os.UserCacheDir()/sjskills`, typically
`%LOCALAPPDATA%\sjskills` on Windows, `~/Library/Caches/sjskills` on macOS
and `~/.cache/sjskills` on Linux. Set `SJSKILLS_CACHE_DIR` to an absolute,
private local directory to override the root for all caches. Relative values
disable caching. Do not share this directory between users or sync it across
machines. Anyone able to replace the cache and its key can supply content.

For GitHub branches and default HEAD, each plan and apply checks the upstream
revision. Public checks use Git's ref advertisement. Private checks use
authenticated `git ls-remote` even on a hit. Public commit pins already
identify a revision. On a miss, checkout uses the exact resolved commit.
Tags, authenticated commit pins and unsupported sources follow ordinary
materialization. If a probe fails, `sjskills` needs a successful fresh fetch
to proceed. It never uses stale status evidence to authorize a change.

Up to four workers stage source groups in separate temporary homes.
Each cache entry binds a skill to its source and discovery options, access
policy, Skills CLI version and hash format. Projects can reuse individual
skills across different profile combinations. After a commit changes,
a metadata-only Git fetch can prove that the declared source directory and
its ancestor `.gitattributes` files are unchanged. A change within a shared
catalog like `skills/` invalidates the whole discovery directory, since a
sibling can affect which skill the CLI discovers.

`objects/` holds authenticated, encrypted bundles of revision metadata,
files, modes and tree hashes. `sources/` holds the disposable local key.
Damaged entries, linked trees and bundles larger than 16 MiB use ordinary
fetching. Each hit reconstructs a temporary tree and verifies its hash.
Local sources, installed files and ownership records are checked live.
No source project needs to publish cache metadata. To reset skill downloads,
remove only `objects/` and `sources/` while no sync is running. Preserve
`bin/` on Windows and the project's `.sjskills/` state.

## Automatic status evidence

`sjskills` and `sjskills status` share one explicit report of the running CLI
version, nearest project, and configured global skills. Project discovery follows
the nearest ancestor
`sjskills.toml`, independently of Git boundaries, and displays its resolved root.
Claude Code and Codex instead stop looking for skills at the Git repository root.
When the manifest is outside the current repository, `status`, `plan`, and
`apply` add a `manifest-outside-repository` warning and otherwise proceed.
An inspectable directory without a manifest gets optional setup guidance through
`profiles` and `init`; no manifest or project cache entry is created. Invalid or
unreadable configuration and invalid starting directories are unavailable
inspection, with review/repair guidance. A project discovery failure leaves
global inspection available.
Absent global installation roots ordinarily mean missing skills, not missing setup.

Explicit human reports go to stdout, CLI before project before global. Fresh
empty findings
say “no drift detected”; stale empty findings say “no drift detected against stale
evidence.” Reports include cache observation age when applicable and review
commands for drift or unavailable/stale evidence. A produced report exits 0 for
all advisory outcomes, including missing setup. Invalid command/flag/argument
invocations exit 64 without checking; cancellation uses execution-failure exit 2
and a diagnostic on stderr in human mode. JSON encodes failures in its envelope.

Successful `init`, `profiles`, `plan`, `apply`, and `restore` instead emit
incidental notices on stderr after primary output, omitting unconfigured projects
and fresh scopes without findings. Both paths share the reconciliation classifier
and inspect current files and provenance each time; cached findings are never
reused. “No drift detected” does not verify externally provisioned manual or
workflow tools. Protected locations retain their existing ownership boundaries.

Disposable complete expected-hash snapshots live under the platform user-cache
directory in `sjskills/status/`. Local direct sources are never cached; each
check hashes them afresh. Identity includes the sorted Skills CLI-managed
selection's names, exact source strings, effective access, copy mode, full-depth
options, and the Skills CLI, tree-hash, and cache format versions. Matching selections share
evidence across roots and scopes. Placement targets, profile names, and unrelated
registry metadata do not trigger another fetch, but source strings pinned to a
new registry commit do; local classification always uses
the current scope, registry, files, and provenance. Older cache keys without
access are not reused; the first check after upgrading refreshes upstream. Changing access requires new fetch/review evidence but does
not change same-repository installed ownership.

Snapshots refresh after 24 hours, with a shared 30-second foreground budget and
at most two concurrent skill-scope refreshes alongside one independent CLI
release lookup within that same budget. Failed attempts retain matching stale
evidence and a 15-minute retry cooldown; incompatible or incomplete evidence
cannot establish status. Matching selections share refresh locks and cooldowns;
a concurrent cold check reports unavailable evidence while another refresh holds
the lock, then reuses the completed snapshot on its next invocation.
Bounded reads, atomic replacement, and bounded pruning of entries older than
30 days protect this disposable cache.
Deleting it causes a cold check without changing installed state or provenance.
SIGINT and SIGTERM cancel ongoing checks and permit cleanup; a repeated signal
restores the normal force-exit behavior when a command remains blocked on input.

A successful verified plan or apply supplies its scope's hashes only after
staging verification and cleanup and an exact scope match. Those hashes then
populate the shared upstream cache. Notices inspect post-operation state, run after
mutation locks are released, and never run during confirmation. Human output
groups at most five names per category, with remaining counts and cached age;
fresh explicit plans suppress duplicate notices for their scope. Fresh scopes
with no findings are silent in incidental notices; explicit reports always show
checked scopes.

CLI release evidence uses the public GitHub releases API for
`sjunepark/agent-scripts`, without credentials or a dependency on the registry,
project setup, Bun, Git, or `gh`. It selects the highest numeric stable
`sjskills-vX.Y.Z` published release, ignoring other tags, drafts, and prereleases.
Lookup is bounded to ten pages of at most 100 releases and 4 MiB per response;
incomplete listings and HTTP failures are unavailable evidence. Required uploaded
assets are the current target's archive, `SHA256SUMS`, and platform installer,
with exact release download URLs. Missing assets produce a distribution problem
instead of an installable update notice. Archive contents are not downloaded or
verified during status; installation performs its own verification.

The explicit CLI report distinguishes update, equal version, ahead of release,
no published stable release, uncomparable running identity, distribution
unavailable, and unavailable evidence. Equality compares the embedded version;
it establishes neither source-commit freshness nor binary integrity. An update
links to the exact release's installation assets and never installs anything.
Incidental CLI notices stay silent for fresh equal/ahead/no-release results;
updates, uncomparable identities, distribution problems, and evidence errors
remain visible. Stale results always retain their label and observation age.

A fixed release metadata record lives separately in `sjskills/cli-status/`, keyed
by repository and platform identity. It shares the daily refresh and 15-minute
failure cooldown policy, preserves explicit no-release observations and stale
successes, and recompares against the running executable on every invocation.
Replacing the executable therefore changes the comparison immediately. Cache
schema and required fields are checked strictly; future observations cannot
extend freshness. Nonblocking locks, safe regular-file reads, atomic replacement,
and bounded cleanup of abandoned temporary files protect this separate cache.
Cache access failures are advisory; skill-cache pruning never touches it.

The optional JSON `advisories` field carries skill findings, targets, reason
codes, observation time, freshness, and review commands. The optional
`cliAdvisory` carries `runningVersion`, `availableVersion` when observed,
`comparison`, `freshness`, `observedAt`, `cached`, `releaseURL`, and `error` as
applicable. Both are separate from stable warnings and approval evidence. The
artifact SHA-256 binds every byte, including both advisory fields; only the
subsequent fresh-plan semantic comparison excludes them. The strict loader
validates their structure and still rejects unknown fields. Older artifacts
without CLI metadata remain readable; older strict loaders may reject the new
field. Use the same compatible executable for plan and apply. Advisory failures
never change primary command success or grant mutation authority.

Only status envelopes include the optional `status` result object:
`projectConfiguration` is `configured`, `not-configured`, `unavailable`, or
`skipped`; `projectRoot` is present when discovery resolved it. A configured or
unavailable project has a project advisory, including empty findings; an
unconfigured project has only the global skill advisory. CLI evidence remains
independent of these setup states. Setup states never replace advisory freshness. Status contains no plan or approval evidence. Reviewed global
apply rejects status envelopes and any `status` field on a plan, including null;
only `advisories` and `cliAdvisory` retain the limited semantic-comparison exclusion.

`--no-status-check` disables all status discovery, inventory, refresh, and cache
work, including the registry and verified source caches. Explicit status then prints “Status checks disabled (--no-status-check).”
or emits `projectConfiguration: "skipped"` with no root, skill advisories, or CLI
advisory in JSON.
For other commands the flag does not disable primary live verification. Root
flags work before or after a named command. Help and exact version requests
perform no status work.

## Maintainer install rules

- Install for ongoing use only from the remote GitHub `skills/` subpath, never
  from `.`, `./skills`, or another working tree. Local-path installs are for
  validation, unpublished work, or explicitly requested temporary testing.
- Commit and push a skill change before reinstalling or reconciling from the
  remote. Before reconciling, fetch the registry's remote ref and verify each
  intended skill tree matches the published tree, including after squash or
  rebase.
- Use `bin/sjskills plan`, `apply`, and `restore <quarantine-id>` in a project
  that commits `sjskills.toml`, and `bin/sjskills plan --global` for read-only
  global inspection.
- Do not run `sjskills apply --global` or global restore against a real home
  as repository validation. A user-requested `sjskills` sync authorizes the
  configured scopes under `skills/sjskills/SKILL.md`; the agent reviews the
  plans and may use `--yes` without another approval turn. Global apply still
  requires the reviewed JSON artifact through `--approved-plan` and its digest
  through `--approved-plan-sha256`. Preserve provenance, current-tree, and
  filesystem checks; those flags bind evidence rather than expanding scope.
- Byte equality does not grant ownership. Quarantine unowned central conflicts
  before replacement. Require an explicitly authorized
  [one-time override](#local-exceptions-and-one-time-overrides) for direct-only
  conflicts and extra links. Never adopt a copy in place.
- Restore project or global quarantines only with the identifier `sjskills`
  reported; restoration refuses to overwrite an active path. State and
  quarantine locations are in `docs/skill-registry.md`.
- Use `-g` with `bunx skills` only for a task specifically about a global
  install. Do not use `--all` for scoped installs: it expands to both
  `--skill '*'` and `--agent '*'`, which overrides the intended agent
  restriction and recreates shared `~/.agents/skills` installs.

## Validation and consumers

On a supported native target, after changing the registry or published
catalog, install the
[portable check prerequisites](../README.md#validation) and run:

```bash
python3.12 scripts/quick-check.py HEAD
go test ./...
```

Run the Go suite on Windows as well as Unix when changing reconciliation.
CLI integration tests build a native fake `bunx` and fake `git` in a temporary
directory so they do not fall through to a real Skills CLI or network on
Windows. They build the binary with the `sjskillstest` tag, which alone lets it
read a local fixture registry server; release builds never set it. Go tests use
the frozen `internal/sjskills/testdata/registry-v5.json` for contract tests.
The consumer check uses the candidate `skill-registry.json`, this checkout's
manifest and common profile combinations. For a registry change, include
affected projects locally, for example
`python3.12 scripts/quick-check.py HEAD --consumer ../one/sjskills.toml --consumer ../two/sjskills.toml`.
The check uses the project resolver and rejects missing direct names from
this catalog. It never scans sibling folders or contacts remote sources.
Use a fresh plan after publication to verify materialization and ownership.

Unix permission-bit
assertions apply only on Unix; Windows uses native ACLs and synthesized mode
bits. All global mutation tests use isolated temporary homes.

`scripts/validate-skills` requires every `skills/*/SKILL.md` to have exactly
one repository-source record and rejects missing sources, unused sources,
invalid desired-set membership, unsupported target exceptions, and invalid
manager/source combinations.

Use `sjskills plan` in a project and `sjskills plan --global` for the baseline
plus any machine-local profiles. Planning establishes current remote content
in temporary storage and leaves managed roots unchanged. `scripts/audit-global-skills` remains only as a
read-only compatibility wrapper for the global plan; its version 3 profile and
mutation arguments are retired.

Global apply requires `--approved-plan <plan.json>` together with
`--approved-plan-sha256 <digest>`. The command reads the artifact once, verifies
its approved digest and strict successful-global-plan shape, reloads the
registry at the artifact's recorded commit, then rematerializes and recomputes
the complete plan. All stable warnings, operations, current and
expected evidence must match before confirmation or mutation. Apply uses that
same still-live verified materialization session, so a remote ref change cannot
replace reviewed expected content after the recheck. Missing evidence, artifact
substitution, content movement, or inventory drift fails closed.

Real-home global apply, restore, migration, and quarantine are operational
changes, not repository validation. The [sjskills skill](../skills/sjskills/SKILL.md)
defines request scope: a configured sync authorizes reconciliation, while the
agent prepares and reviews the required evidence. No separate human approval of
hashes or counts is required. Restore still needs its named-quarantine request;
sync never bypasses provenance, conflict, or filesystem checks.

## Batch sync

With sjskills 1.9.0 or later, list trusted project folders in
`~/.config/sjskills/roots.txt`, one absolute path per line in UTF-8. A folder
can be a project or a parent with nested projects. Alternatively, repeat
`--root` to replace the saved list for one run. The baseline and any profiles
selected in `local.toml` are always included on builds with global profile
support. If no project has a manifest, use the reviewed global plan and
apply commands directly. For example, in PowerShell:

```powershell
sjskills sync --all --root "$HOME/Documents/IT" --dry-run
sjskills sync --all --dry-run --json
sjskills sync --all --jobs 3
```

Only include trusted trees. Every discovered regular `sjskills.toml` selects
skills using its current local contents, including uncommitted manifests and
folders without Git. Discovery deduplicates overlapping projects and skips
links, dot directories, node_modules, vendor, target, dist, build, __pycache__,
venv, fixtures, testdata and rollback subdirectories. It includes archive
folders unless excluded by those rules. A traversal error or an empty project
list stops the run before apply.

A run resolves the published registry once. With caching enabled it shares
successful revision probes within that run and verifies staged content
separately for each scope. `--jobs` limits concurrent scopes (default 2,
range 1–8). Batch sync omits incidental status checks. `--no-status-check`
also disables source cache reuse.

Review the preview before confirming. `--dry-run` leaves managed roots alone.
`--yes` skips the prompt. JSON output requires either flag and includes
before plans, apply attempts, quarantine IDs and final checks in
`sync.scopes`. Keep the report private because it contains project paths.
Global changes still require both `--approved-plan` and
`--approved-plan-sha256` from a separately reviewed
`sjskills plan --global --json` using the same registry revision.
An unchanged global selection needs no artifact.

Global apply and verification run first. Independent projects can proceed
even if global changes are blocked. Each eligible scope rechecks its preview
before writing and verifies the result afterwards. A failed project apply
can retry once after confirmed rollback.
Other projects continue independently if one scope is blocked, including a
missing global approval. Any failure yields a nonzero exit. Inspect the
individual results before retrying. Restore a committed quarantine from
its owning project, or use `--global` for a global ID.
