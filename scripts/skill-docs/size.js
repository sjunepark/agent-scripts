"use strict";

const fs = require("node:fs");
const path = require("node:path");
const { execFileSync } = require("node:child_process");

const excluded = new Set([".git", "__pycache__", "node_modules", "agents", "assets", "evals", "fixtures", "tests"]);

function isRuntimeDoc(file) {
  const parts = file.split("/");
  return parts[0] === "skills" && parts.length >= 3 && /\.md$/i.test(file)
    && !parts.slice(2, -1).some(p => excluded.has(p));
}

function splitEntry(text) {
  const match = /^---[ \t]*\n([\s\S]*?)^---[ \t]*(?:\n|$)([\s\S]*)/m.exec(text.replaceAll("\r\n", "\n"));
  return match?.index === 0 ? { header: match[1], body: match[2] } : null;
}

function lines(text) {
  if (!text) return 0;
  return text.split("\n").length - Number(text.endsWith("\n"));
}

let encoding;
function measure(file, text) {
  const entry = /^skills\/[^/]+\/SKILL\.md$/.test(file);
  const parts = entry ? splitEntry(text) : null;
  const body = parts?.body ?? text.replaceAll("\r\n", "\n");
  encoding ??= require("js-tiktoken").getEncoding("o200k_base");
  return { entry, lines: lines(body), tokens: encoding.encode(body, [], []).length };
}

function assess(now, old) {
  const warnings = [];
  if (now.entry && now.lines >= 500 && now.lines > (old?.lines ?? 0)) {
    warnings.push("500-line entry threshold");
  }
  if (now.tokens >= 5000 && now.tokens > (old?.tokens ?? 0)) {
    warnings.push("5,000-token " + (now.entry ? "entry" : "reference") + " threshold");
  }
  return { warnings, navigation: !now.entry && now.lines > 100 };
}

function report(base, root = path.resolve(__dirname, "../..")) {
  const git = (...args) => execFileSync("git", args, { cwd: root, encoding: "utf8", maxBuffer: 16 * 1024 * 1024 });
  const list = (...args) => git(...args, "--", "skills/").split("\0").filter(isRuntimeDoc);
  const ref = base && !/^0+$/.test(base)
    ? git("rev-parse", "--verify", "--end-of-options", base + "^{commit}").trim() : null;
  const previous = new Set(ref ? list("ls-tree", "-rz", "--name-only", ref) : []);
  const current = list("ls-files", "-z", "--cached", "--others", "--exclude-standard");
  const summary = ["### Skill documentation (entry bodies and supporting Markdown, o200k_base)", "",
    "| Document | Lines | Tokens | Review |", "| --- | ---: | ---: | --- |"];
  let count = 0;
  for (const file of new Set([...current, ...previous])) {
    const target = path.join(root, file);
    const before = previous.has(file) ? git("show", ref + ":" + file) : null;
    const after = fs.lstatSync(target, { throwIfNoEntry: false })?.isFile() ? fs.readFileSync(target, "utf8") : null;
    if (before?.replaceAll("\r\n", "\n") === after?.replaceAll("\r\n", "\n")) continue;
    const now = after === null ? null : measure(file, after);
    const old = before === null ? null : measure(file, before);
    const { warnings, navigation } = now ? assess(now, old) : { warnings: [] };
    const notes = [...warnings];
    if (navigation) notes.push("Check contents or section links");
    const value = key => ref ? (old?.[key] ?? "new") + " → " + (now?.[key] ?? "deleted") : now[key];
    const name = file.split("/").map(encodeURIComponent).join("/");
    const row = "| `" + name + "` | " + value("lines") + " | " + value("tokens") + " | " + notes.join(", ") + " |";
    summary.push(row);
    count++;
    if (warnings.length && process.env.GITHUB_ACTIONS) {
      console.warn("::warning::" + name.replaceAll("%", "%25") + " — " + warnings.join(", ")
        + " (" + value("lines") + " lines, " + value("tokens") + " tokens)");
    }
  }
  if (!count) summary.splice(2, 2, "No runtime Markdown changes.");
  console.log(summary.join("\n"));
  if (process.env.GITHUB_STEP_SUMMARY) fs.appendFileSync(process.env.GITHUB_STEP_SUMMARY, summary.join("\n") + "\n");
}

module.exports = { assess, isRuntimeDoc, lines, measure, report, splitEntry };
if (require.main === module) report(process.argv[2]);
