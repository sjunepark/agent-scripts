"use strict";

const assert = require("node:assert/strict");
const test = require("node:test");
const { assess, isRuntimeDoc, lines, measure, splitEntry } = require("./size");

test("count body lines consistently across frontmatter styles and line endings", () => {
  const header = "---\nname: test\ndescription: >-\n  한글\n---\n";
  const file = "skills/test/SKILL.md";
  for (const ending of ["", "\n"]) {
    const text = header + "\n안녕하세요" + ending;
    assert.equal(measure(file, text).lines, 2);
    assert.deepEqual(measure(file, text), measure(file, text.replaceAll("\n", "\r\n")));
  }
  assert.equal(measure(file, header + "안녕하세요").tokens, 2);
  assert.equal(measure(file, header).lines, 0);
  assert.equal(lines("a\n\n"), 2);
  assert.equal(splitEntry("other\n" + header), null);
  assert.equal(measure("skills/test/model/ENTRY.md", header).lines, 5);
});

test("measure only source runtime documents, including nested procedures", () => {
  for (const file of ["SKILL.md", "report/ENTRY.md", "model/references/guide.md", "writing.md"]) {
    assert.ok(isRuntimeDoc("skills/test/" + file));
  }
  for (const dir of ["tests", "evals", "agents", "assets", "fixtures", "node_modules"]) {
    assert.ok(!isRuntimeDoc("skills/test/model/" + dir + "/test.md"));
  }
  for (const file of [".agents/skills/test/SKILL.md", ".claude/skills/test/SKILL.md",
    ".sjskills/quarantine/test/SKILL.md", "skills/test/a.py", "skills/README.md"]) {
    assert.ok(!isRuntimeDoc(file));
  }
});

test("warn only on a new or growing metric at its threshold", () => {
  const below = { entry: true, lines: 499, tokens: 4999 };
  const at = { entry: true, lines: 500, tokens: 5000 };
  assert.deepEqual(assess(below).warnings, []);
  assert.equal(assess(at).warnings.length, 2);
  assert.equal(assess(at, below).warnings.length, 2);
  assert.deepEqual(assess(at, at).warnings, []);
  assert.deepEqual(assess(at, { lines: 600, tokens: 5500 }).warnings, []);
  assert.equal(assess(at, { lines: 510, tokens: 4900 }).warnings.length, 1);
  assert.equal(assess({ ...at, entry: false }).warnings.length, 1);
  assert.equal(assess({ entry: false, lines: 100, tokens: 10 }).navigation, false);
  assert.deepEqual(assess({ entry: false, lines: 101, tokens: 10 }), { warnings: [], navigation: true });
});

test("compare a base commit with working edits, new and deleted documents", t => {
  const fs = require("node:fs");
  const path = require("node:path");
  const { execFileSync } = require("node:child_process");
  const tmp = path.resolve(".tmp");
  fs.mkdirSync(tmp, { recursive: true });
  const cwd = fs.mkdtempSync(path.join(tmp, "skill-size-"));
  t.after(() => fs.rmSync(cwd, { recursive: true, force: true }));
  const git = (...args) => execFileSync("git", args, { cwd });
  git("init", "-q");
  const dir = path.join(cwd, "skills/sample");
  fs.mkdirSync(dir, { recursive: true });
  const write = (file, text) => fs.writeFileSync(path.join(dir, file), text);
  const header = "---\nname: sample\ndescription: sample\n---\n";
  write("SKILL.md", header + "row\n".repeat(499));
  write("remove.md", "old\n");
  write("same.md", "stable\n");
  git("add", "skills");
  git("-c", "user.name=Test", "-c", "user.email=test@example.org", "-c", "commit.gpgsign=false",
      "-c", "core.hooksPath=" + path.join(cwd, "no-hooks"), "commit", "-qm", "fixture");
  write("SKILL.md", header + "row\n".repeat(500));
  write("same.md", "stable\r\n");
  write("new.md", "text\n".repeat(101));
  fs.unlinkSync(path.join(dir, "remove.md"));
  const summary = path.join(cwd, "summary");
  const program = 'require(' + JSON.stringify(require.resolve("./size")) + ').report("HEAD", process.cwd())';
  const stdout = execFileSync(process.execPath, ["-e", program], {
    cwd, encoding: "utf8", env: { ...process.env, GITHUB_ACTIONS: "", GITHUB_STEP_SUMMARY: summary },
  });
  assert.equal(fs.readFileSync(summary, "utf8"), stdout);
  assert.match(stdout, /SKILL.md.*499 → 500.*500-line entry/);
  assert.match(stdout, /new.md.*new → 101.*contents/);
  assert.match(stdout, /remove.md.*1 → deleted/);
  assert.doesNotMatch(stdout, /same.md/);
});
