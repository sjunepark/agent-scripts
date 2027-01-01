"use strict";

const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const { spawnSync } = require("node:child_process");
const test = require("node:test");
const { splitEntry } = require("./size");

for (const name of ["agent-readiness", "catch-up", "long-run", "triage-threads"]) {
  test(`${name} requires explicit invocation in both hosts`, () => {
    const dir = path.resolve(__dirname, "../../skills", name);
    const entry = splitEntry(fs.readFileSync(path.join(dir, "SKILL.md"), "utf8"));
    assert.match(entry.header, /^disable-model-invocation:[ \t]+true[ \t]*$/m);
    // The catalog validator checks policy nesting and agreement with the description.
    const adapter = fs.readFileSync(path.join(dir, "agents/openai.yaml"), "utf8");
    assert.match(adapter, /^  allow_implicit_invocation: +false[ \t]*(?:#.*)?$/m);
  });
}

test("coordinate supports explicit inline routing in Claude and stays manual in Codex", () => {
  const dir = path.resolve(__dirname, "../../skills/coordinate");
  const entry = splitEntry(fs.readFileSync(path.join(dir, "SKILL.md"), "utf8"));
  // Claude needs the Skill tool for an explicit command within a longer request.
  assert.doesNotMatch(entry.header, /^disable-model-invocation:/m);
  const adapter = fs.readFileSync(path.join(dir, "agents/openai.yaml"), "utf8");
  assert.match(adapter, /^  allow_implicit_invocation: false$/m);
});

test("agent-readiness exposes the same default and inspect commands on both hosts", () => {
  const root = path.resolve(__dirname, "../..");
  const read = file => fs.readFileSync(path.join(root, file), "utf8");
  const guide = read("skills/agent-readiness/SKILL.md");
  for (const command of ["$agent-readiness", "/agent-readiness"]) {
    assert.ok(guide.includes(`\`${command}\``));
    assert.ok(guide.includes(`\`${command} inspect\``));
  }
  const { evals } = JSON.parse(read("skills/agent-readiness/evals/evals.json"));
  const prompts = evals.map(item => item.prompt.replace(/^\//, "$"));
  assert.ok(prompts.includes("$agent-readiness"));
  assert.ok(prompts.some(prompt => prompt.startsWith("$agent-readiness inspect ")));
  for (const text of [guide, read("skills/agent-readiness/agents/openai.yaml"),
    read("README.md"), read("docs/t3-code-playbook.md"), ...prompts]) {
    assert.doesNotMatch(text, /[$/]agent-readiness\s+verify\b/);
  }
});

test("the catalog hook checks supporting links, direct pointers and invocation without npm", t => {
  const source = path.resolve(__dirname, "../..");
  const tmp = path.resolve(".tmp");
  fs.mkdirSync(tmp, { recursive: true });
  const root = fs.mkdtempSync(path.join(tmp, "validate-skills-"));
  t.after(() => fs.rmSync(root, { recursive: true, force: true }));
  for (const file of ["scripts/validate-skills", "scripts/lib", "scripts/skill-docs/size.js",
    "skills", "skill-registry.json"]) {
    fs.cpSync(path.join(source, file), path.join(root, file), { recursive: true });
  }
  const check = () => spawnSync(process.execPath, ["scripts/validate-skills"], { cwd: root, encoding: "utf8" });
  const dir = path.join(root, "skills/github-pr");
  const adapter = path.join(root, "skills/codex-cleanup/agents/openai.yaml");
  fs.writeFileSync(adapter, "policy:\n  allow_implicit_invocation: false # manual\n");
  const guide = path.join(dir, "workflows/address-feedback.md");
  fs.appendFileSync(guide, "\n[Review](../references/review-bots.md)\n");
  const ok = check();
  assert.equal(ok.status, 0, ok.stderr);
  fs.writeFileSync(adapter, "interface:\n  allow_implicit_invocation: false\n");
  fs.appendFileSync(guide, "[Missing](gone.md) [Outside](../../other.md)\n");
  fs.writeFileSync(path.join(dir, "orphan.md"), "No route");
  fs.writeFileSync(path.join(dir, "agents/openai.yaml"), "policy:\n  allow_implicit_invocation: false\n");
  const bad = check();
  assert.equal(bad.status, 1);
  assert.match(bad.stderr, /address-feedback.md: linked file does not exist: gone.md/);
  assert.match(bad.stderr, /must stay inside the skill/);
  assert.match(bad.stderr, /orphan.md: .*direct inline link/);
  assert.match(bad.stderr, /align Explicit invocation only/);
  assert.match(bad.stderr.replaceAll("\\", "/"), /codex-cleanup\/agents\/openai\.yaml: .*under policy/);
});
