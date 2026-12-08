# Flashes the Claude desktop window's taskbar button until you switch to it.
# Run by the plugin's hooks (see ../hooks/hooks.json); the hook's stdin JSON is ignored.
# Skips flashing when Claude is already the foreground window, since you are looking at it.

$ErrorActionPreference = 'Stop'

Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class Flasher {
    [StructLayout(LayoutKind.Sequential)]
    public struct FLASHWINFO {
        public uint cbSize; public IntPtr hwnd; public uint dwFlags; public uint uCount; public uint dwTimeout;
    }
    [DllImport("user32.dll")] public static extern bool FlashWindowEx(ref FLASHWINFO pwfi);
    [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();

    // FLASHW_ALL (caption + taskbar) | FLASHW_TIMERNOFG (keep flashing until the window is focused)
    public static bool Flash(IntPtr hwnd) {
        var fi = new FLASHWINFO();
        fi.cbSize = (uint)Marshal.SizeOf(fi);
        fi.hwnd = hwnd;
        fi.dwFlags = 0x3 | 0xC;
        fi.uCount = 0;
        fi.dwTimeout = 0;
        return FlashWindowEx(ref fi);
    }
}
'@

# The desktop app's Electron processes and every Claude Code session are all claude.exe.
# Only the app's UI process owns a window titled exactly "Claude"; the title check keeps a
# CLI session running in a classic console window from being picked instead.
$window = Get-Process -Name claude -ErrorAction SilentlyContinue |
    Where-Object { $_.MainWindowHandle -ne [IntPtr]::Zero -and $_.MainWindowTitle -ceq 'Claude' } |
    Select-Object -First 1

if (-not $window) { exit 0 }
if ([Flasher]::GetForegroundWindow() -eq $window.MainWindowHandle) { exit 0 }

[void][Flasher]::Flash($window.MainWindowHandle)
