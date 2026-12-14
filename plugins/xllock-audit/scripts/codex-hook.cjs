"use strict";
const { spawnSync } = require("node:child_process");

// On Codex, passing through xllock's exit 2 would hide the shell result.
const result = spawnSync("xllock.exe", ["hook"], {
  encoding: "utf8", windowsHide: true, timeout: 4000, stdio: ["ignore", "ignore", "pipe"],
});
if (result.status === 2 && result.stderr?.startsWith("xllock: ")) {
  process.stdout.write(JSON.stringify({
    hookSpecificOutput: { hookEventName: "PostToolUse", additionalContext: result.stderr.trim() },
  }) + "\n");
} else if (result.status !== 0) {
  process.stdout.write(JSON.stringify({
    systemMessage: "xllock audit unavailable. Check that xllock 0.1.2 or later is on PATH.",
  }) + "\n");
}
