# macOS storage

## Free space

`df` can lag behind a deletion. APFS clones share blocks, so deleting one of
several cloned folders, such as copied `target` directories or packages
installed by Bun, may free far less than `du` showed. Local Time Machine
snapshots also hold deleted blocks until macOS expires them: list them with
`tmutil listlocalsnapshots /` when free space barely moves, report them, and
leave them in place.

## `~/Library/Caches`

Never empty this folder as a whole. Rank it with
`du -sm ~/Library/Caches/* | sort -rn | head`, then work per owner:

- Developer tools listed in the shared cache table keep caches here too. Use
  their commands.
- For an app, prefer its own clear-cache setting. Deleting its cache folder
  needs the app quit, evidence that the folder holds only re-creatable data,
  and authority for that app. Some apps keep state, offline media or pending
  work under Caches.
- Leave `com.apple.*` and other system-owned folders to macOS. A permission
  error is a boundary; do not ask for Full Disk Access to get past it.

`~/Library/Application Support`, `~/Library/Containers`, Downloads, Trash and
device backups are user data. Report large items individually and delete only
those the user names.

## Xcode

Skip this section when `xcode-select -p` finds no Xcode.

- `~/Library/Developer/Xcode/DerivedData` is build output. Quit Xcode and check
  that no `xcodebuild` runs, then delete individual project folders. The next
  build and indexing start over. `info.plist` in each folder names its
  workspace; ask about recently modified ones as for a Rust `target`.
- `~/Library/Developer/Xcode/Archives` holds release builds and the symbols
  needed to read crash reports. Treat it as user data.
- `iOS DeviceSupport` folders are copied again when a device with that version
  connects. Propose versions no longer in use.
- Simulator devices: list with `xcrun simctl list devices`. `xcrun simctl delete
  unavailable` removes only devices the current Xcode cannot run; their app data
  goes with them. Never use `delete all` or `erase all` as cleanup.
- Simulator runtimes are often the largest item. List with `xcrun simctl runtime
  list`, preview with `xcrun simctl runtime delete --notUsedSinceDays <days>
  --dry-run`, and ask before running it for real. Deleting a runtime shuts down
  its booted simulators and requires a large download to restore.

## Homebrew

Run `brew cleanup --dry-run`, then `brew cleanup`. It removes old formula
versions and outdated downloads. Homebrew also runs it periodically, so expect
little. `--prune=all` drops every cached download. Preview `brew autoremove
--dry-run` separately, because it uninstalls formulae; ask before applying it.

## Sources

Checked on 2026-12-22: `simctl`, `brew` and `tmutil` syntax against installed
help where available, and the [Homebrew manual](https://docs.brew.sh/Manpage).
Apple's public documentation for these Xcode folders was not found, so confirm
against the installed Xcode when behavior differs.
