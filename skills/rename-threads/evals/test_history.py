import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


SCRIPT = Path(__file__).resolve().parents[1] / "scripts" / "history.py"


class HistoryTest(unittest.TestCase):
    def setUp(self):
        home = tempfile.TemporaryDirectory()
        self.addCleanup(home.cleanup)
        self.home = Path(home.name)
        self.row = dict(threadId="t1", link="[Notes](t3-thread://v2/env/t1)",
                        title="Private title", latestRunId="r1", itemCount=7, updatedAt="now")

    def call(self, rows, *args):
        return subprocess.run(
            [sys.executable, str(SCRIPT), *args], text=True, input=json.dumps(rows),
            env=dict(os.environ, HOME=str(self.home), USERPROFILE=str(self.home)),
            capture_output=True)

    def run_ok(self, rows, *args):
        result = self.call(rows, *args)
        self.assertEqual(result.returncode, 0, result.stderr)
        return json.loads(result.stdout)

    def test_selection(self):
        a = self.row
        b = dict(a, threadId="t2", link="[Other](t3-thread://v2/env/t2)")
        self.assertEqual(self.run_ok([a], "changed", "--preview"), ["t1"])
        self.assertFalse(list(self.home.rglob("*.sqlite3")))
        self.run_ok([a], "changed", "--record")
        for mode in ("review", "rewrite"):
            self.assertEqual(self.run_ok([a, b], mode, "--preview"), ["t1", "t2"])
        self.assertEqual(self.run_ok([a, b], "changed"), ["t2"])
        self.assertNotEqual(self.call([b], "review", "--preview", "--record").returncode, 0)
        for edit in [dict(title="Other"), dict(latestRunId="r2"), dict(itemCount=8),
                     dict(updatedAt="later"), dict(link="[Notes](t3-thread://v2/else/t1)"),
                     dict(link=None)]:
            self.assertEqual(self.run_ok([dict(a, **edit)], "changed"), ["t1"])
        self.run_ok([b], "review", "--record")
        renamed = dict(a, title="New title", updatedAt="later")
        self.run_ok([renamed], "rewrite", "--record")
        self.assertEqual(self.run_ok([renamed, b], "changed"), [])
        data = next(self.home.rglob("*.sqlite3")).read_bytes()
        for value in (b"Private title", b"New title", b"t3-thread://"):
            self.assertNotIn(value, data)


if __name__ == "__main__":
    unittest.main()
