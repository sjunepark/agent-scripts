"""Run portable source checks. Pass a Git base for a size diff, or omit for inventory."""

import argparse
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]


def run(*command):
    print("+", *command, flush=True)
    result = subprocess.run(command, cwd=ROOT)
    if result.returncode:
        sys.exit(result.returncode)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("base", nargs="?", default="")
    args = parser.parse_args()
    run("node", "--test", *sorted((ROOT / "scripts/skill-docs").glob("*.test.js")),
        "scripts/lib/skill-registry.test.js", "scripts/lib/global-instructions.test.js",
        "scripts/audit-global-skills.test.js", "scripts/sjskills-hook.test.js",
        "scripts/plugin-hooks.test.js")
    run("node", "scripts/validate-skills", "--sizes", args.base)
    for skill in ("github-pr", "pdf-to-markdown", "storage-cleanup"):
        run(sys.executable, "-B", "-X", "utf8", "-m", "unittest", "discover",
            "-s", f"skills/{skill}/evals", "-p", "test_*.py")
