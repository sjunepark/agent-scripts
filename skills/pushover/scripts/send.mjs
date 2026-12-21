#!/usr/bin/env node
// Send one Pushover notification. Credentials come from PUSHOVER_APP_TOKEN and
// PUSHOVER_USER_KEY; either may hold the secret itself or an op:// reference,
// which is resolved through op-agent so the secret never touches the command line.
import { spawnSync } from "node:child_process";
import { existsSync } from "node:fs";
import { delimiter, join } from "node:path";
import { parseArgs } from "node:util";

const API_URL = "https://api.pushover.net/1/messages.json";
const TITLE_MAX = 250;
const MESSAGE_MAX = 1024;
// Emergency alerts repeat every RETRY seconds until acknowledged or EXPIRE passes.
const EMERGENCY_RETRY_S = 60;
const EMERGENCY_EXPIRE_S = 1800;

function usage() {
  return [
    "Usage: node send.mjs --message <text> [--title <text>] [--priority -2..2]",
    "                     [--url <url>] [--url-title <text>] [--sound <name>]",
    "       node send.mjs --check       verify credentials resolve, send nothing",
    "Add --dry-run to print the payload (secrets masked) instead of sending.",
  ].join("\n");
}

class ExitError extends Error {
  constructor(message, code = 1) {
    super(message);
    this.code = code;
  }
}

// Throw instead of calling process.exit: exiting while fetch's sockets are still
// closing aborts Node on Windows, so main() unwinds and sets process.exitCode.
function fail(message, code = 1) {
  throw new ExitError(message, code);
}

function truncate(text, max) {
  const value = String(text).trim();
  return value.length > max ? `${value.slice(0, max - 3)}...` : value;
}

function findOnPath(name) {
  for (const dir of (process.env.PATH ?? "").split(delimiter)) {
    if (!dir) continue;
    const candidate = join(dir, name);
    if (existsSync(candidate)) return candidate;
  }
  return undefined;
}

function opAgentRead(reference) {
  let result;
  if (process.platform === "win32") {
    const script = findOnPath("op-agent.ps1");
    if (!script) throw new Error("op-agent.ps1 is not on PATH; cannot resolve op:// reference");
    const shell = findOnPath("pwsh.exe") ? "pwsh" : "powershell";
    result = spawnSync(shell, ["-NoProfile", "-NonInteractive", "-File", script, "read", "--no-newline", reference], {
      encoding: "utf8",
      timeout: 30000,
    });
  } else {
    result = spawnSync("op-agent", ["read", "--no-newline", reference], { encoding: "utf8", timeout: 30000 });
  }
  if (result.error) throw new Error(`op-agent failed to start: ${result.error.message}`);
  if (result.status !== 0) {
    // stderr from op names the reference problem, never the secret value.
    throw new Error(`op-agent read failed for ${reference}: ${(result.stderr ?? "").trim() || `exit ${result.status}`}`);
  }
  const value = result.stdout.trim();
  if (!value) throw new Error(`op-agent read returned an empty value for ${reference}`);
  return value;
}

function resolveCredential(name) {
  const raw = (process.env[name] ?? "").trim();
  if (!raw) throw new Error(`${name} is not set`);
  return raw.startsWith("op://") ? opAgentRead(raw) : raw;
}

function parsePriority(value) {
  if (value === undefined) return 0;
  const priority = Number(value);
  if (!Number.isInteger(priority) || priority < -2 || priority > 2) {
    fail(`--priority must be an integer from -2 to 2, got ${value}`, 2);
  }
  return priority;
}

async function main() {
  let args;
  try {
    ({ values: args } = parseArgs({
      options: {
        message: { type: "string", short: "m" },
        title: { type: "string", short: "t" },
        priority: { type: "string", short: "p" },
        url: { type: "string" },
        "url-title": { type: "string" },
        sound: { type: "string" },
        check: { type: "boolean" },
        "dry-run": { type: "boolean" },
        help: { type: "boolean", short: "h" },
      },
      strict: true,
    }));
  } catch (error) {
    fail(`${error.message}\n${usage()}`, 2);
  }
  if (args.help) {
    process.stdout.write(`${usage()}\n`);
    return;
  }

  let token;
  let user;
  try {
    token = resolveCredential("PUSHOVER_APP_TOKEN");
    user = resolveCredential("PUSHOVER_USER_KEY");
  } catch (error) {
    fail(`not configured: ${error.message}. Set PUSHOVER_APP_TOKEN and PUSHOVER_USER_KEY to the values or to op:// references.`);
  }
  if (args.check) {
    process.stdout.write("pushover: credentials resolved; nothing sent\n");
    return;
  }

  const message = (args.message ?? "").trim();
  if (!message) fail(`--message is required\n${usage()}`, 2);
  const priority = parsePriority(args.priority);

  const body = new URLSearchParams({ token, user, message: truncate(message, MESSAGE_MAX), priority: String(priority) });
  if (args.title?.trim()) body.set("title", truncate(args.title, TITLE_MAX));
  if (args.url) body.set("url", args.url);
  if (args["url-title"]) body.set("url_title", truncate(args["url-title"], 100));
  const sound = args.sound?.trim() || process.env.PUSHOVER_SOUND?.trim();
  if (sound) body.set("sound", sound);
  const device = process.env.PUSHOVER_DEVICE?.trim();
  if (device) body.set("device", device);
  if (priority === 2) {
    body.set("retry", String(EMERGENCY_RETRY_S));
    body.set("expire", String(EMERGENCY_EXPIRE_S));
  }

  if (args["dry-run"]) {
    const shown = new URLSearchParams(body);
    shown.set("token", "***");
    shown.set("user", "***");
    process.stdout.write(`pushover: dry run, would POST ${JSON.stringify(Object.fromEntries(shown))}\n`);
    return;
  }

  let response;
  try {
    response = await fetch(API_URL, { method: "POST", body, signal: AbortSignal.timeout(15000) });
  } catch (error) {
    fail(`request failed: ${error.message}`);
  }
  const text = await response.text();
  let payload = {};
  try {
    payload = JSON.parse(text);
  } catch {
    // Non-JSON bodies are reported verbatim below.
  }
  if (!response.ok || payload.status !== 1) {
    const detail = Array.isArray(payload.errors) ? payload.errors.join("; ") : text.slice(0, 200);
    fail(`Pushover rejected the request (HTTP ${response.status}): ${detail}`);
  }
  const receipt = payload.receipt ? `, receipt ${payload.receipt}` : "";
  process.stdout.write(`pushover: sent (priority ${priority}${receipt})\n`);
}

try {
  await main();
} catch (error) {
  process.stderr.write(`pushover: ${error.message}\n`);
  process.exitCode = error instanceof ExitError ? error.code : 1;
}
