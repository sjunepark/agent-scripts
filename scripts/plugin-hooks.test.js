"use strict";
const assert = require("node:assert/strict");
const { spawnSync } = require("node:child_process");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const { test } = require("node:test");
const { pathToFileURL } = require("node:url");

const repo = path.resolve(__dirname, "..");
const windows = process.platform === "win32";
const bash = windows ? path.join(process.env.ProgramFiles, "Git/bin/bash.exe") : "/bin/bash";

function fixture(t, name) {
  const base = fs.realpathSync(os.tmpdir());
  const cwd = fs.mkdtempSync(path.join(base, "plugin-hooks-"));
  t.after(() => {
    assert.equal(path.dirname(fs.realpathSync(cwd)), base);
    fs.rmSync(cwd, { recursive: true, force: true });
  });
  const root = path.join(cwd, "user's 한글 & plugins", name);
  // Windows runners keep the checkout and temporary home on different drives.
  const source = path.join(repo, "plugins", name);
  for (const file of fs.readdirSync(source, { recursive: true })) {
    const from = path.join(source, file);
    if (fs.statSync(from).isDirectory()) continue;
    const to = path.join(root, file);
    fs.mkdirSync(path.dirname(to), { recursive: true });
    fs.copyFileSync(from, to);
  }
  const env = { ...process.env, HOME: cwd, USERPROFILE: cwd, PATH: cwd + path.delimiter + process.env.PATH };
  delete env.PLUGIN_ROOT;
  delete env.CLAUDE_PLUGIN_ROOT;
  const hooks = JSON.parse(fs.readFileSync(path.join(root, "hooks/hooks.json"))).hooks;
  return { cwd, root, env, hooks };
}

function run(command, args, cwd, env, windowsVerbatimArguments = false, input) {
  const r = spawnSync(command, args, { cwd, env, encoding: "utf8", input, windowsHide: true, windowsVerbatimArguments });
  assert.equal(r.status, 0, r.error?.message || r.stderr);
  return r.stdout;
}

function windowsHook(hook, cwd, env) {
  return run(process.env.ComSpec, ["/d", "/c", hook.commandWindows], cwd, env, true);
}

test("shared plugins resolve to one hook file in both marketplaces", () => {
  const codex = require("../.agents/plugins/marketplace.json").plugins;
  const claude = require("../.claude-plugin/marketplace.json").plugins;
  for (const name of ["chezmoi-sync", "sjskills-maintenance", "xllock-audit"]) {
    const source = "./plugins/" + name;
    assert.deepEqual(codex.filter(p => p.name === name).map(p => p.source.path), [source]);
    assert.deepEqual(claude.filter(p => p.name === name).map(p => p.source), [source]);
    for (const dir of [".codex-plugin", ".claude-plugin"]) {
      const manifest = JSON.parse(fs.readFileSync(path.join(repo, source, dir, "plugin.json")));
      assert.equal(manifest.name, name);
      assert.equal(manifest.hooks, undefined);
    }
  }
});

test("chezmoi checks the installed copy and reserves raw details for manual review", t => {
  const { cwd, root, env, hooks } = fixture(t, "chezmoi-sync");
  fs.writeFileSync(path.join(cwd, "chezmoi"), [
    "#!/bin/sh",
    'echo "$1" >> calls',
    'case "$1:$STATE" in',
    '  status:drift) printf " M private-file\\n R private-script\\n" ;;',
    '  status:error) echo private-error >&2; exit 1 ;;',
    "esac", "",
  ].join("\n"), { mode: 0o755 });
  const [group] = hooks.SessionStart, [hook] = group.hooks;
  const matches = new RegExp(group.matcher);
  assert.deepEqual(["startup", "resume", "clear", "compact", "startup-extra"].filter(s => matches.test(s)), ["startup", "resume"]);
  const claude = { ...env, CLAUDE_PLUGIN_ROOT: root.replaceAll("\\", "/"), CHEZMOI_SYNC_VERBOSE: "1" };
  const codex = { ...claude, PLUGIN_ROOT: root, STATE: "drift" };
  const invoke = state => run(bash, ["-c", hook.command], cwd, { ...claude, STATE: state });
  assert.equal(invoke("clean"), "");
  const summary = invoke("drift");
  assert.match(summary, /1 managed file/);
  assert.match(summary, /1 chezmoi script/);
  assert.doesNotMatch(summary, /private|Codex|Claude/);
  assert.equal(windows ? windowsHook(hook, cwd, codex) : run("/bin/sh", ["-c", hook.command], cwd, codex), summary);
  const failure = invoke("error");
  assert.match(failure, /incomplete/);
  assert.doesNotMatch(failure, /private/);
  const review = run(bash, [path.join(root, "scripts/chezmoi-review.sh")], cwd, codex);
  assert.match(review, /private-file/);
  assert.ok(fs.readFileSync(path.join(cwd, "calls"), "utf8").trim().split(/\r?\n/).every(c => ["status", "source-path"].includes(c)));
});

test("xllock keeps the shell result in Codex and uses native exec on Claude success and failure", t => {
  const { cwd, root, env, hooks } = fixture(t, "xllock-audit");
  for (const event of ["PostToolUse", "PostToolUseFailure"]) {
    const [group] = hooks[event];
    assert.equal(group.matcher, "Bash|PowerShell");
    assert.equal(group.hooks[0].command, "xllock.exe");
    assert.deepEqual(group.hooks[0].args, ["hook"]);
  }
  run("go", ["build", "-o", path.join(cwd, "xllock.exe"), "scripts/fixtures/startup-cli.go"], repo, process.env);
  const hook = hooks.PostToolUse[0].hooks[0];
  const invoke = message => {
    const vars = { ...env, PLUGIN_ROOT: root, HOOK_FIXTURE_REPORT: message };
    return windows ? windowsHook(hook, cwd, vars) : run(process.execPath, [path.join(root, "scripts/codex-hook.cjs")], cwd, vars);
  };
  assert.equal(invoke(""), "");
  const message = 'xllock: "예시 & report.xlsx" was saved outside xllock.';
  assert.deepEqual(JSON.parse(invoke(message)), {
    hookSpecificOutput: { hookEventName: "PostToolUse", additionalContext: message },
  });
  const failure = JSON.parse(invoke("unrecognized private error"));
  assert.match(failure.systemMessage, /unavailable/);
  assert.equal(failure.hookSpecificOutput, undefined);
  assert.doesNotMatch(failure.systemMessage, /private/);
});

test("Pushover hooks find the installed script and complete a dry run", t => {
  const { cwd, root, env, hooks } = fixture(t, "codex-pushover-notify");
  const state = path.join(cwd, "state.json");
  const vars = {
    ...env, PLUGIN_ROOT: root, CODEX_PUSHOVER_STATE_FILE: state, CODEX_PUSHOVER_DRY_RUN: "1",
    PUSHOVER_APP_TOKEN: "fixture", PUSHOVER_USER_KEY: "fixture", CODEX_PUSHOVER_MIN_MS: "0",
  };
  fs.writeFileSync(state, JSON.stringify({
    lastNotificationKey: "old:turn\nFictional-Whale\npreview",
    turns: { "old:turn": { startedAt: 1, cwd: "Fictional-Whale" } },
  }));
  for (const event of ["UserPromptSubmit", "Stop"]) {
    const hook = hooks[event][0].hooks[0];
    const input = JSON.stringify({
      hook_event_name: event, session_id: "test", turn_id: "one",
      cwd: path.join(cwd, "Audit", "Fictional-Whale"), last_assistant_message: "Fictional-Whale preview",
    });
    const shell = windows ? process.env.ComSpec : "/bin/sh";
    const args = windows ? ["/d", "/c", hook.commandWindows] : ["-c", hook.command];
    const output = run(shell, args, cwd, vars, windows, input);
    assert.deepEqual(JSON.parse(output), { continue: true });
    const saved = fs.readFileSync(state, "utf8");
    assert.doesNotMatch(saved, /Fictional-Whale/);
    const turns = JSON.parse(saved).turns;
    assert.deepEqual(turns["old:turn"], { startedAt: 1 });
    assert.equal(Object.hasOwn(turns, "test:one"), event !== "Stop");
  }
});

test("Pushover Stop omits client details even with legacy settings or an Audit directory opt-in", async t => {
  const { cwd, root } = fixture(t, "codex-pushover-notify");
  const { completionNotification } = await import(pathToFileURL(path.join(root, "scripts/pushover-client.mjs")));
  const client = path.join(cwd, "Audit", "Fictional-Whale");
  fs.mkdirSync(client, { recursive: true });
  const input = { cwd: client, last_assistant_message: "Fictional-Whale preview" };
  const config = { title: "Fictional-Whale", message: "Fictional-Whale", includeCwd: true, includePreview: true };
  const neutral = { title: "Codex finished", message: "Ready for your next prompt" };
  for (const directory of [undefined, client, cwd]) {
    assert.deepEqual(completionNotification({ ...config, nonEngagementDir: directory }, input, 4000), neutral);
  }
  const personal = { nonEngagementDir: cwd, title: "Done", message: "See thread" };
  assert.deepEqual(completionNotification(personal, { ...input, cwd: undefined }, 4000), neutral);
  assert.deepEqual(completionNotification(personal, { ...input, cwd }, 4000),
    { title: "Done", message: "See thread (took 4s)" });
  assert.deepEqual(completionNotification({ ...personal, includeCwd: true, includePreview: true },
    { cwd, last_assistant_message: "Build passed" }, 0),
    { title: `Done - ${path.basename(cwd)}`, message: "See thread\n\nBuild passed" });
});

test("Pushover MCP calls keep private text and links out of both alerts", async t => {
  const { cwd, root } = fixture(t, "codex-pushover-notify");
  const { mcpNotificationArgs } = await import(pathToFileURL(path.join(root, "scripts/pushover-client.mjs")));
  const audit = path.join(cwd, "Audit", "Fictional-Whale");
  fs.mkdirSync(audit, { recursive: true });
  const secret = "Fictional-Whale";
  const args = { non_engagement: true, priority: 1, urgency: "high", title: secret, message: secret,
    question: secret, context: secret, options: [secret], sound: secret, device: secret, url: secret, url_title: secret };
  for (const [dir, input, working] of [
    [undefined, args, cwd], [cwd, args, audit], [audit, args, audit], [cwd, { ...args, non_engagement: false }, cwd],
  ]) {
    const safe = mcpNotificationArgs({ nonEngagementDir: dir }, input, working);
    assert.doesNotMatch(JSON.stringify(safe), /Fictional-Whale/);
    assert.equal(safe.priority, 1);
    assert.equal(safe.urgency, "high");
    assert.ok(safe.message && safe.question);
  }
  const personal = { message: "Build passed", non_engagement: true };
  assert.deepEqual(mcpNotificationArgs({ nonEngagementDir: cwd }, personal, cwd), personal);
});

test("Pushover skill sends only a fixed status for engagement work", t => {
  const { cwd } = fixture(t, "codex-pushover-notify");
  const client = path.join(cwd, "Audit", "Fictional-Whale");
  fs.mkdirSync(client, { recursive: true });
  const script = path.join(repo, "skills/pushover/scripts/send.mjs");
  const invoke = (folder, ...args) => spawnSync(process.execPath, [script, "--dry-run", ...args],
    { cwd: folder, encoding: "utf8", env: { PATH: process.env.PATH } });
  const payload = result => {
    assert.equal(result.status, 0, result.stderr);
    return JSON.parse(result.stdout.slice(result.stdout.indexOf("{")));
  };
  const details = ["--title", "Fictional-Whale", "--message", "Fictional-Whale preview",
    "--url", "https://example.invalid/Fictional-Whale", "--url-title", "Fictional-Whale"];
  assert.deepEqual(payload(invoke(client, "--status", "확인 필요", "--priority", "1", ...details)), {
    user: "***", token: "***", title: "확인 필요", message: "자세한 내용은 대화에서 확인해 주세요.", priority: "1",
  });
  assert.equal(invoke(client, "--non-engagement", ...details).status, 2);
  assert.equal(invoke(cwd, ...details).status, 2);
  assert.equal(invoke(cwd, "--status", "Fictional-Whale").status, 2);
  assert.equal(payload(invoke(cwd, "--status", "done")).title, "Task complete");
  assert.equal(payload(invoke(cwd, "--non-engagement", "--message", "Build passed")).message, "Build passed");
});
