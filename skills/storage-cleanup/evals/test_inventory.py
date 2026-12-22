"""Exercise scripts/inventory.sh on a synthetic projects root."""

import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import time
import unittest

SCRIPT = Path(__file__).resolve().parents[1] / "scripts" / "inventory.sh"
OLD = time.time() - 30 * 86400


def find_bash():
    if os.name != "nt":
        # macOS ships bash 3.2 here, the oldest version the script supports.
        return "/bin/bash" if Path("/bin/bash").exists() else shutil.which("bash")
    # Plain "bash" on Windows can resolve to WSL. Use the one beside Git.
    git = shutil.which("git")
    bash = Path(git).resolve().parents[1] / "bin" / "bash.exe" if git else None
    return str(bash) if bash and bash.exists() else None


BASH = find_bash()


def write(path, size=10):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(b"x" * size)


def cargo_target(path, size=10):
    """Mimic a target directory that Cargo created."""
    write(path / "CACHEDIR.TAG")
    write(path / "debug/build/pkg/hash/out/lib", size)


def age(path):
    for item in [path, *path.rglob("*")]:
        os.utime(item, (OLD, OLD))


@unittest.skipUnless(BASH and shutil.which("git"), "needs bash and Git")
class InventoryTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        base = Path(temp.name)
        self.root = base / "projects root"
        self.root.mkdir()
        home = base / "home"
        home.mkdir()
        self.env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
        self.env.update(
            HOME=str(home), GIT_CONFIG_NOSYSTEM="1", TMPDIR=str(base),
            GIT_AUTHOR_NAME="t", GIT_AUTHOR_EMAIL="t@example.com",
            GIT_COMMITTER_NAME="t", GIT_COMMITTER_EMAIL="t@example.com")

    def git(self, repo, *args):
        subprocess.run(["git", "-C", str(repo), *args], env=self.env, check=True,
                       stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)

    def repo(self, name, files=("src.txt",)):
        repo = self.root / name
        write(repo / ".gitignore")
        (repo / ".gitignore").write_text("target/\nnode_modules/\nout-*/\n")
        for file in files:
            write(repo / file)
        self.git(repo, "init", "-q")
        self.git(repo, "add", "-A", "-f")
        self.git(repo, "commit", "-qm", "init")
        return repo

    def run_script(self, *args):
        result = subprocess.run([BASH, str(SCRIPT), str(self.root), *args], env=self.env,
                                check=True, capture_output=True, text=True, encoding="utf-8")
        self.assertEqual(result.stderr, "")
        return [line.split("\t") for line in result.stdout.splitlines()]

    def artifacts(self, *args):
        rows = self.run_script(*args)
        self.assertTrue(all(row[0] == "ARTIFACT" and len(row) == 5 for row in rows), rows)
        return {row[4]: (row[2], row[3]) for row in rows}

    def test_ranks_by_size(self):
        app = self.repo("app", ["Cargo.toml"])
        cargo_target(app / "target", 5_000_000)
        write(app / "node_modules/a/index.js", 2_000_000)
        write(app / "web/node_modules/a.js")
        rows = self.run_script()
        self.assertEqual([row[4] for row in rows],
                         ["./app/target", "./app/node_modules", "./app/web/node_modules"])
        self.assertGreaterEqual(int(rows[0][1]), 5)

    def test_kinds_and_review_rows(self):
        app = self.repo("app", ["Cargo.toml", "fixtures/node_modules/pkg/index.js", "bin/tool"])
        cargo_target(app / "target")
        write(app / "backup/node_modules/a.js")
        write(app / "docs/target/page.html")
        write(app / "copied/target/.rustc_info.json")
        write(app / "crate/Cargo.toml")
        write(app / "crate/target/notes.txt")
        kinds = {path: kind for path, (kind, _) in self.artifacts().items()}
        self.assertEqual(kinds, {
            "./app/target": "rust-target",
            "./app/copied/target": "rust-target",
            "./app/fixtures/node_modules": "review:tracked-files",
            "./app/backup": "review:preserved-copy",
            "./app/docs/target": "review:target-unverified",
            # A neighboring Cargo.toml does not prove that Cargo made the folder.
            "./app/crate/target": "review:target-unverified",
        })

    def test_cargo_target_with_another_name(self):
        app = self.repo("app")
        for name in ("out-cargo", "out-unproven"):
            write(app / name / ".rustc_info.json")
            write(app / name / "debug/build/target/x")
        write(app / "out-cargo/CACHEDIR.TAG")
        kinds = {path: kind for path, (kind, _) in self.artifacts().items()}
        self.assertEqual(kinds["./app/out-cargo"], "rust-target")
        self.assertEqual(kinds["./app/out-unproven"], "review:target-unverified")
        self.assertEqual(kinds["./app/out-unproven/debug/build/target"],
                         "review:target-unverified")
        # Reported once, as part of the folder that contains it.
        self.assertNotIn("./app/out-cargo/debug/build/target", kinds)

    def test_recent_use(self):
        for name in ("idle", "built", "edited", "committed"):
            repo = self.repo(name, ["Cargo.toml", "src.rs"])
            cargo_target(repo / "target")
            age(repo)
        write(self.root / "built/target/debug/build/pkg/hash/out/lib")
        write(self.root / "edited/src.rs", 20)
        self.git(self.root / "committed", "commit", "-qm", "more", "--allow-empty")
        use = {path.split("/")[1]: use for path, (_, use) in self.artifacts().items()}
        self.assertEqual(use, {"idle": "idle", "built": "recent-output",
                               "edited": "recent-project", "committed": "recent-project"})
        wide = self.artifacts("--recent-days", "60")
        self.assertEqual({use for _, use in wide.values()}, {"recent-output"})

    def test_paths_with_spaces_and_no_repository(self):
        write(self.root / "my app/node_modules/a.js")
        self.assertEqual(self.artifacts(),
                         {"./my app/node_modules": ("node-modules", "recent-output")})

    def test_broken_git_metadata_needs_review(self):
        write(self.root / "broken/node_modules/a.js")
        write(self.root / "broken/.git")
        self.assertEqual(self.artifacts()["./broken/node_modules"][0], "review:git-unreadable")

    @unittest.skipIf(os.name == "nt", "symlinks need extra rights on Windows")
    def test_symlinked_output_is_not_listed(self):
        write(self.root / "elsewhere/a.js")
        (self.root / "app").mkdir()
        (self.root / "app/node_modules").symlink_to(self.root / "elsewhere")
        self.assertEqual(self.artifacts(), {})

    def test_project_rows_are_separate(self):
        app = self.repo("app", ["Cargo.toml"])
        cargo_target(app / "target")
        write(self.root / "backup.bundle", 11_000_000)
        rows = self.run_script("--projects")
        self.assertEqual([row[0] for row in rows], ["PROJECT", "LOOSE"])
        self.assertEqual(rows[0][1:3], ["app", "no-remote"])
        # Verified build output is not counted as ignored local data.
        self.assertEqual(rows[0][6], "0")
        self.assertEqual(self.run_script("--only", "app"), rows[:1])

    def test_leaves_the_root_unchanged(self):
        app = self.repo("app", ["Cargo.toml"])
        cargo_target(app / "target")
        def snapshot():
            return {str(p): p.stat().st_mtime_ns for p in self.root.rglob("*")}
        before = snapshot()
        self.run_script()
        self.run_script("--projects")
        self.assertEqual(snapshot(), before)


if __name__ == "__main__":
    unittest.main()
