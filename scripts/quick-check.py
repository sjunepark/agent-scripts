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
    parser.add_argument("--consumer", action="append", default=[], type=Path,
                        help="also check this consumer sjskills.toml against the local registry (repeatable)")
    args = parser.parse_args()
    run("go", "test", "-count=1", "-run", "^TestConsumer", "./internal/sjskills", "-args",
        *(f"-consumer-manifest={path.absolute()}" for path in args.consumer))
    run("node", "--test", *sorted((ROOT / "scripts/skill-docs").glob("*.test.js")),
        "scripts/lib/skill-registry.test.js", "scripts/audit-global-skills.test.js",
        "scripts/sjskills-hook.test.js", "scripts/plugin-hooks.test.js")
    run("node", "scripts/validate-skills", "--sizes", args.base)
    run(sys.executable, "-I", "-B", "-X", "utf8", "skills/cleanup-branches/evals/git-smoke.py")
    for skill in ("github-pr", "pdf-to-markdown", "storage-cleanup"):
        run(sys.executable, "-B", "-X", "utf8", "-m", "unittest", "discover",
            "-s", f"skills/{skill}/evals", "-p", "test_*.py")
