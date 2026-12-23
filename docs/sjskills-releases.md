# sjskills releases

[sjskills v1.9.4](https://github.com/sjunepark/agent-scripts/releases/tag/sjskills-v1.9.4)
leaves Claude's `~/.claude/skills/.trash` in place instead of blocking global sync.
The immutable release passed native tests and installer checks on macOS
Intel, macOS Apple silicon, and Windows x64. The
[delivery record](../plans/sjskills-release.md) records publication evidence and
the remaining hosted-publication permission limitation.

## Distribution contract

Follow [mytech's standalone CLI guidance](https://github.com/sjunepark/mytech/blob/main/practices/standalone-cli-distribution.md).
GitHub Releases are the canonical binary source. `packaging/targets.json` owns
both the native verification matrix and installer target selection: macOS Intel,
macOS Apple silicon, and Windows x64. Linux reconciliation is unsupported.

`internal/sjskills/VERSION` is embedded in the executable. The skill registry
is not: `sjskills` reads it from `main` at run time (see
[publication and loading](skill-registry.md#publication-and-loading)), so
registry changes need no release. Release only for a registry schema change or
a CLI change. Tags use
`sjskills-vX.Y.Z`; archives use `sjskills_X.Y.Z_OS_ARCH.tar.gz` or `.zip`.
Each archive contains only the executable and `release.json`, which records its
version, target, and source commit. `SHA256SUMS` covers every archive and both
installers. Checksums detect corruption; publisher authenticity depends on the
GitHub HTTPS channel and immutable release identity.

The installers require no checkout, Go, or GitHub CLI. macOS uses system shell,
`curl`, `tar`, and `shasum`; Windows uses Windows PowerShell 5.1 or newer and
.NET. `plan` and `apply` require network access to the published registry,
Git for remote skills and Bun (`bunx`) for the pinned Skills CLI on cache
misses. See the [verified source cache](skill-registry.md#verified-source-cache)
for reuse across projects. Local-only selections need neither Git nor Bun.
Help and version perform no status checks. Profiles and manifest
initialization retain their primary behavior without Bun; their incidental
notices may report unavailable upstream evidence. Bare/named `status` also
succeeds with explicit unavailable skill evidence when no cached evidence or Bun
is available. CLI release comparison independently uses public HTTPS metadata
and needs no external command. `--no-status-check` skips those checks entirely. See the
[status contract](skill-registry.md#automatic-status-evidence) for latency and
stream/exit semantics.

## Install and update

The `sjskills update` self-update command is deferred. The release installers
remain the supported way to update the CLI, with advisory notices for newer
releases. Self-update is feasible, but replacing a running executable across
macOS and Windows adds platform-specific replacement, recovery, and testing
work. Revisit this decision when recurring friction with installer-based updates
justifies that maintenance burden. Skill updates remain part of `plan`/`apply`.

Select a numeric version from the repository's
[releases](https://github.com/sjunepark/agent-scripts/releases). Download the
installer from that exact release and run it with the same version.

macOS (replace `X.Y.Z` with the selected version):

```sh
version=X.Y.Z
curl --fail --location --proto '=https' --proto-redir '=https' \
  "https://github.com/sjunepark/agent-scripts/releases/download/sjskills-v$version/install.sh" \
  -o install.sh
sh install.sh "$version"
```

Windows, in Windows PowerShell 5.1 or newer:

```powershell
$version = 'X.Y.Z'
Invoke-WebRequest "https://github.com/sjunepark/agent-scripts/releases/download/sjskills-v$version/install.ps1" -OutFile install.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File ./install.ps1 -Version $version
```

Add `~/.local/bin` on macOS or `%LOCALAPPDATA%\sjskills\bin` on Windows to PATH.
Place it before the checkout's `bin/` so the development wrapper does not shadow
the installed executable and rebuild the CLI on every invocation.
Use the same installer and destination to update or reinstall a chosen version.
Status checks offer an advisory update notice linking to the selected stable
release. Updates are explicit unless the user enables the
[automatic startup maintenance hook](sjskills-startup-hook.md), which supplies
standing update authority to the session agent. A failed download, checksum, or
binary identity check leaves an existing executable untouched. Symlink and
directory destinations are refused; remove an old checkout symlink explicitly
before migrating that path, or select another directory.

For offline installation, download the selected archive and `SHA256SUMS` along
with the installer. Use `sh install.sh X.Y.Z INSTALL_DIR ARCHIVE_DIR` or
`powershell -ExecutionPolicy Bypass -File ./install.ps1 -Version X.Y.Z -InstallDir INSTALL_DIR -ArchiveDir ARCHIVE_DIR`.
Installation verifies the archive before staging and replacing the executable.
The installer does not modify PATH or install Bun.

## Verification and publication

Install the [portable check prerequisites](../README.md#validation), then run:

```sh
python3.12 scripts/quick-check.py HEAD
go vet ./...
python3.12 scripts/release_test.py
python3 scripts/release.py build --output .tmp/release-check
python3 scripts/release.py verify --output .tmp/release-check
```

The output directory must be empty. On a supported native target, also run:

```sh
go test ./...
python3 scripts/test-release.py --output .tmp/release-check
```

The consumer checks install the exact archives into a temporary location,
exercise help/version, profiles/init, and bare/named/JSON/disabled status from an
unrelated directory with an empty PATH and isolated home/cache/staging roots,
and verify reinstallation and failure preservation. Status checks cover both
unconfigured and configured projects without Bun, plus CLI update comparison
from seeded release metadata with network access blocked. A seeded registry
cache stands in for the published registry: status uses it, `profiles` and
`init` fall back to it with a stale warning, and `plan` fails because it never
uses a cached registry. Linux runs source checks and
cross-builds, not reconciliation tests. Every Checks event runs the portable
checks, Go vet and release unit tests on Linux. Pushes to `main` also exercise
the native targets when they change Go, packaging, release or workflow files.
PRs and merge groups targeting `dev` stay on Linux.
Integration PRs to `main`, merge-queue runs targeting `main`, manual Checks
runs and releases exercise every release target. Set the `required` job
from `Checks` as the required branch check. Merging a PR that changes those
files repeats the matrix on the merged commit.

The `Release sjskills` workflow verifies an existing tag and defaults to
verification only. Its publication mode is restricted to the `main` workflow
ref, requires repository release immutability to be enabled, and publishes only
after every native consumer job succeeds. It checks tag/version/checkout
identity, refuses tracked source changes, uploads to a draft, verifies server
asset SHA-256 identities, and only then publishes. Existing published releases
and mismatched draft assets are never overwritten; corrections use new versions.

Repository release immutability is enabled. The first release uses a manually
created version tag. Hosted verification works with the default workflow token;
publication's immutability preflight requires repository administration read
access, which that token lacks. Until a suitable publisher identity is configured,
run verification with `publish=false` and publish the exact successful workflow
artifacts using an authenticated administrator session. Recheck tag/commit,
archive contents, immutability, and every uploaded asset digest before publication.
The delivery record owns the current operational limitation.
