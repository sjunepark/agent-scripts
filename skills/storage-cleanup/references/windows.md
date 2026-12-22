# Windows storage

Start with build output here too. The system surfaces below usually return less
than one large `target` folder. If the reported problem is slowness, startup or
background load rather than space, use `windows-cleanup`.

Sections: [Build output](#build-output), [System storage](#system-storage),
[Component store](#component-store),
[Stop conditions and prohibited operations](#stop-conditions-and-prohibited-operations).
Read the last one before any system cleanup.

## Build output

- Run the inventory from Git Bash. From PowerShell, plain `bash` may resolve to
  WSL instead. The size column makes `du` read every listed folder, which is
  slow on a busy disk or under real-time scanning, so run it in the background
  and pass a subfolder when the root is large.
- Use native literal paths in PowerShell (`-LiteralPath`) for both checking and
  deleting, or stay in Git Bash for both. Check for junctions as well as links.
- Look for programs using a folder before deleting it. Windows locks running
  executables, so a deletion can stop halfway:

  ```powershell
  Get-CimInstance Win32_Process |
    Where-Object { "$($_.ExecutablePath) $($_.CommandLine)" -like '*<folder>*' -or
      $_.Name -match '^(cargo|rustc|rust-analyzer|node|bun|MSBuild|dotnet)\.exe$' } |
    Select-Object ProcessId, Name, CommandLine
  ```

  A listed tool may belong to another project; read its command line. Leave a
  locked path in place and report it.

## System storage

UI labels vary by build, edition, locale and organizational policy. Inspect the
installed system, respect policy-managed settings, and check version-sensitive
syntax against installed help or current Microsoft documentation. Work without
elevation until an authorized operation needs it, and never disable UAC.

A broad "clean my drive" leaves deletion and retention choices open: preview
each category with its size, data effect and reversibility, then ask about the
ones the request does not cover.

- Prefer Settings > System > Storage > Temporary files or Cleanup
  recommendations. Disk Cleanup is the supported fallback; **Clean up system
  files** adds categories whose consequences need separate review.
- Downloads, Recycle Bin, Desktop, personal folders, browser profiles,
  application data, virtual machines, WSL disks and local backups are user data.
  Inventory exact targets and verify specific authority; a request for
  temporary-file cleanup does not cover them.
- Storage Sense changes persistent policy. Preview its schedule, Recycle Bin and
  Downloads ages and cloud-content behavior before enabling or running it. It
  normally applies only to the system drive. On Windows 11 22H2 and later,
  configured cloud-content management can make inactive OneDrive files
  online-only after 30 days.
- Before making OneDrive content online-only, verify sync is healthy and preserve
  **Always keep on this device**. Restoring those files needs network access.
  Prefer **Free up space** over deletion, which normally propagates to OneDrive.
- Delete `Windows.old` only through the supported Storage or cleanup surface and
  only with authority for losing rollback and file recovery. It is irreversible
  and normally removes the time-limited **Go back** option.
- Uninstall an exact unused app only after reviewing local data, dependencies,
  installer availability and license or account requirements.

## Component store

The apparent size of `WinSxS` is not reclaimable space. Read the actual figure
and recommendation with
`DISM.exe /Online /Cleanup-Image /AnalyzeComponentStore`.

- Prefer Windows' scheduled servicing. The supported
  `schtasks.exe /Run /TN "\Microsoft\Windows\Servicing\StartComponentCleanup"`
  keeps superseded components for a grace period but still changes system state
  and needs applicable cleanup authority.
- `DISM.exe /Online /Cleanup-Image /StartComponentCleanup` removes superseded
  versions immediately. Use it only when the analysis justifies it and authority
  covers that consequence. Do not interrupt servicing.

## Stop conditions and prohibited operations

Stop before any cleanup when the drive's Properties surface or
`Get-PhysicalDisk` reports a critical health warning. Back up first and hand
off. The red capacity bar in Storage only means low free space.

- Never manually delete, take ownership of, change ACLs on or replace content
  under `%WINDIR%`, `System32`, `WinSxS` or `C:\Windows\Installer`. Never delete
  arbitrary content under `ProgramData` or user `AppData` without a documented
  owner-specific cleanup.
- Never offer DISM `/ResetBase` or `/SPSuperseded`. They remove the ability to
  uninstall installed updates or service packs.
- Never manually delete or disable `pagefile.sys`. Page files support the system
  commit limit and crash dumps.
- Never manually delete `hiberfil.sys`. `powercfg /hibernate off` disables
  hibernation and affects Fast Startup, so treat it as a separate power decision.
- Never purge restore points or weaken security controls to gain space.
- Never repartition, reset or securely erase under this skill.
- Never run third-party cleaner or registry utilities for space.

## Microsoft references

Checked on 2026-08-13. Prefer the installed system and current pages when
behavior differs.

- [Manage drive space with Storage Sense](https://support.microsoft.com/en-US/Windows/Experience/Storage-FileManagement/manage-drive-space-with-storage-sense)
- [Free up drive space in Windows](https://support.microsoft.com/en-US/Windows/Experience/Storage-FileManagement/free-up-drive-space-in-windows)
- [Clean up the WinSxS folder](https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/clean-up-the-winsxs-folder?view=windows-11)
- [Missing Windows Installer cache requires computer rebuild](https://learn.microsoft.com/en-us/troubleshoot/windows-client/application-management/missing-windows-installer-cache)
