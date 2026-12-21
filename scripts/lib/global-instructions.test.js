"use strict";

const assert = require("node:assert/strict");
const test = require("node:test");
const fs = require("node:fs");
const path = require("node:path");
const {
  buildAll,
  checkGenerated,
  generatedNotice,
  parseOverlay,
  render
} = require("./global-instructions");

function renderWith(template, overlay) {
  const parsed = parseOverlay(overlay, "overlay.md");
  assert.deepEqual(parsed.errors, []);
  return render(template, parsed.slots, "overlay.md");
}

test("committed global instructions match their sources", () => {
  assert.deepEqual(checkGenerated(), []);
});

test("every harness renders without errors", () => {
  for (const result of buildAll()) {
    assert.deepEqual(result.errors, [], result.harness);
    assert.ok(result.output.startsWith(`${generatedNotice}\n`), result.harness);
    assert.doesNotMatch(result.output, /\{\{[a-z0-9_]+\}\}/, result.harness);
  }
});

test("both desktops share review and documentation rules without requiring skills", () => {
  const outputs = Object.fromEntries(buildAll().map(({ harness, output }) => [harness, output]));
  const { claude, codex } = outputs;
  assert.match(claude, /`CLAUDE\.md`/);
  assert.match(claude, /`CLAUDE\.local\.md`/);
  assert.match(codex, /`AGENTS\.override\.md`/);
  assert.doesNotMatch(codex, /\bFable\b|Claude in Chrome|CLAUDE\.local\.md/);
  assert.ok(codex.includes("## KICPA files"));
  assert.equal(claude.split("## KICPA files")[1], codex.split("## KICPA files")[1]);

  for (const output of [claude, codex]) {
    assert.match(output, /Standalone reviews are read-only unless fixes are requested/);
    assert.match(output, /Update affected documentation and plans/);
    assert.doesNotMatch(output, /code-review|harmonize-docs/);
  }
});

test("documentation reconciliation is available by explicit request on both desktops", () => {
  const registry = require("../../skill-registry.json");
  assert.ok(registry.profiles.dev.skills.includes("harmonize-docs"));
  const dir = path.resolve(__dirname, "../../skills/harmonize-docs");
  const header = fs.readFileSync(path.join(dir, "SKILL.md"), "utf8").split(/^---\r?$/m)[1];
  assert.match(header, /^disable-model-invocation: true$/m);
  assert.match(fs.readFileSync(path.join(dir, "agents/openai.yaml"), "utf8"),
    /^  allow_implicit_invocation: false$/m);
});

test("inline and block slots render, and empty block slots vanish", () => {
  const { output, errors } = renderWith(
    "# {{title}}\n\n{{extra}}\n\n## Rules\n\n- run {{invoke}}review\n",
    "<!-- slot: title -->\nFILE.md\n<!-- slot: extra -->\n\n<!-- slot: invoke -->\n$\n"
  );
  assert.deepEqual(errors, []);
  assert.equal(output, `${generatedNotice}\n\n# FILE.md\n\n## Rules\n\n- run $review\n`);
});

test("blank-line runs outside removed slots are preserved", () => {
  const { output, errors } = renderWith(
    "a\n\n{{gone}}\n\nb\n\n\nc\n",
    "<!-- slot: gone -->\n"
  );
  assert.deepEqual(errors, []);
  assert.equal(output, `${generatedNotice}\n\na\n\nb\n\n\nc\n`);
});

test("missing, unused, and multi-line inline slots are errors", () => {
  const missing = renderWith("{{a}} {{b}}\n", "<!-- slot: a -->\nx\n");
  assert.ok(missing.errors.some((error) => error.includes("missing slot b")));

  const unused = renderWith("{{a}}\n", "<!-- slot: a -->\nx\n<!-- slot: b -->\ny\n");
  assert.ok(unused.errors.some((error) => error.includes("slot b is not used")));

  const inline = renderWith("see {{a}}\n", "<!-- slot: a -->\nx\ny\n");
  assert.ok(inline.errors.some((error) => error.includes("multi-line slot a used inline")));
});

test("overlay content outside a slot and duplicate slots are errors", () => {
  const stray = parseOverlay("stray\n<!-- slot: a -->\nx\n", "overlay.md");
  assert.ok(stray.errors.some((error) => error.includes("content before the first slot")));

  const duplicate = parseOverlay("<!-- slot: a -->\nx\n<!-- slot: a -->\ny\n", "overlay.md");
  assert.ok(duplicate.errors.some((error) => error.includes("duplicate slot a")));
});
