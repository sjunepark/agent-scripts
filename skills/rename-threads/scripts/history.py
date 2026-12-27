"""Select or record T3 list snapshots without persisting titles or messages."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import sqlite3
import sys


def digest(fields):
    return hashlib.sha256(json.dumps(fields, separators=(",", ":")).encode()).hexdigest()


def snapshot(row):
    # Include the environment even if two linked machines use the same thread ID.
    link = row.get("link") or ""
    _, sep, target = link.rpartition("](t3-thread://")
    if not sep or not target.endswith(")"):
        return None
    identity = digest([target[:-1], row["threadId"]])
    revision = digest([row.get("latestRunId"), row["title"], row["itemCount"], row["updatedAt"]])
    return identity, revision


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("changed", "review", "rewrite"))
    action = parser.add_mutually_exclusive_group()
    action.add_argument("--preview", action="store_true")
    action.add_argument("--record", action="store_true")
    args = parser.parse_args()
    rows = json.load(sys.stdin)
    ids = [row["threadId"] for row in rows]
    db = Path.home() / ".local" / "state" / "t3-rename-threads" / "reviews.sqlite3"
    if args.record:
        entries = [entry for row in rows if (entry := snapshot(row))]
        if entries:
            os.umask(0o077)
            db.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
            with sqlite3.connect(db) as conn:
                conn.execute("CREATE TABLE IF NOT EXISTS reviews (id TEXT PRIMARY KEY, revision TEXT)")
                conn.executemany("INSERT OR REPLACE INTO reviews VALUES (?, ?)", entries)
        print(json.dumps({"recorded": len(entries)}))
        return

    if args.mode == "changed" and db.exists():
        with sqlite3.connect(db.as_uri() + "?mode=ro", uri=True) as conn:
            ids = [row["threadId"] for row in rows
                   if not (key := snapshot(row)) or not conn.execute(
                       "SELECT 1 FROM reviews WHERE id=? AND revision=?", key
                   ).fetchone()]
    print(json.dumps(ids))


if __name__ == "__main__":
    main()
