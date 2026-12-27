"""Check the personal agent links. Pass --install to create them."""
import argparse
from pathlib import Path
from tempfile import TemporaryDirectory

SOURCE = Path(__file__).resolve().parents[1] / "global-agent-instructions"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--install", action="store_true")
    args = parser.parse_args()
    home = Path.home()
    instructions = SOURCE / "instructions.md"
    links = {
        home / ".codex/AGENTS.md": instructions,
        home / ".claude/CLAUDE.md": instructions,
        home / ".claude/statusline-command.sh": SOURCE / "statusline-command.sh",
    }
    pending = {}
    for dest, src in links.items():
        if not src.is_file():
            raise SystemExit(f"Missing source: {src}")
        if dest.is_symlink():
            if dest.resolve() == src:
                continue
            raise SystemExit(f"Unexpected link: {dest}")
        if dest.exists() and (not dest.is_file() or dest.read_bytes() != src.read_bytes()):
            raise SystemExit(f"Preserving different local content: {dest}")
        pending[dest] = src
        print(f"Link {dest} -> {src}")

    if pending and not args.install:
        raise SystemExit("Review the links above, then run again with --install.")
    for dest, src in pending.items():
        dest.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        if dest.exists():
            # Migrate a matching regular file without a gap at the live path.
            with TemporaryDirectory(dir=dest.parent) as temp:
                link = Path(temp) / dest.name
                link.symlink_to(src)
                if dest.is_symlink() or dest.read_bytes() != src.read_bytes():
                    raise SystemExit(f"Local file changed: {dest}")
                link.replace(dest)
        else:
            dest.symlink_to(src)
    print("Codex and Claude Code instruction links and Claude status line are ready.")


if __name__ == "__main__":
    main()
