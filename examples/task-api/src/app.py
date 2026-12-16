#!/usr/bin/env python3
"""task-api: a small task tracker backed by SQLite.

Standard library only: the GONDON prepared image already ships Python 3, so
this project installs nothing to run or test. See docs/architecture.md for
the storage schema and the pending-task quota.
"""

from __future__ import annotations

import argparse
import os
import sqlite3
import sys
from datetime import datetime, timezone

QUOTA_ENV = "EXAMPLE_TASKS_QUOTA"
DEFAULT_QUOTA = 5


class TaskError(ValueError):
    """Raised for user-facing command errors."""


def database_path() -> str:
    """Return the SQLite database path, overridable with TASKS_DB."""
    default = os.path.join(os.path.dirname(os.path.abspath(__file__)), os.pardir, "tasks.db")
    return os.environ.get("TASKS_DB", default)


def connect() -> sqlite3.Connection:
    connection = sqlite3.connect(database_path())
    connection.execute(
        """
        CREATE TABLE IF NOT EXISTS tasks (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            title TEXT NOT NULL,
            done INTEGER NOT NULL DEFAULT 0,
            created_at TEXT NOT NULL
        )
        """
    )
    return connection


def quota() -> int:
    """Return the pending-task limit forwarded through EXAMPLE_TASKS_QUOTA."""
    raw = os.environ.get(QUOTA_ENV, "").strip()
    if not raw:
        return DEFAULT_QUOTA
    try:
        value = int(raw)
    except ValueError as error:
        raise TaskError(f"{QUOTA_ENV} must be a positive integer, got {raw!r}") from error
    if value < 1:
        raise TaskError(f"{QUOTA_ENV} must be a positive integer, got {raw!r}")
    return value


def pending_count(connection: sqlite3.Connection) -> int:
    row = connection.execute("SELECT COUNT(*) FROM tasks WHERE done = 0").fetchone()
    return int(row[0])


def add_task(connection: sqlite3.Connection, title: str) -> int:
    limit = quota()
    if pending_count(connection) >= limit:
        raise TaskError(
            f"pending task limit reached ({limit}); complete one first "
            f"or raise {QUOTA_ENV} in the environment"
        )
    created_at = datetime.now(timezone.utc).isoformat(timespec="seconds")
    cursor = connection.execute(
        "INSERT INTO tasks (title, created_at) VALUES (?, ?)", (title, created_at)
    )
    connection.commit()
    return int(cursor.lastrowid)


def complete_task(connection: sqlite3.Connection, task_id: int) -> None:
    cursor = connection.execute("UPDATE tasks SET done = 1 WHERE id = ?", (task_id,))
    connection.commit()
    if cursor.rowcount == 0:
        raise TaskError(f"no task with id {task_id}")


def format_task(row: tuple[int, int, str]) -> str:
    task_id, done, title = row
    return f"#{task_id} [{'x' if done else ' '}] {title}"


def render_tasks(connection: sqlite3.Connection, show_all: bool) -> str:
    query = "SELECT id, done, title FROM tasks"
    if not show_all:
        query += " WHERE done = 0"
    rows = connection.execute(query + " ORDER BY id").fetchall()
    if not rows:
        return "no tasks" if show_all else "no pending tasks"
    return "\n".join(format_task(row) for row in rows)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="A small task tracker for the GONDON example.")
    subcommands = parser.add_subparsers(dest="command", required=True)

    add_parser = subcommands.add_parser("add", help="add a pending task")
    add_parser.add_argument("title")

    list_parser = subcommands.add_parser("list", help="list pending tasks")
    list_parser.add_argument("--all", action="store_true", help="include completed tasks")

    done_parser = subcommands.add_parser("done", help="mark a task as completed")
    done_parser.add_argument("task_id", type=int)

    arguments = parser.parse_args(argv)
    connection = connect()
    try:
        if arguments.command == "add":
            task_id = add_task(connection, arguments.title)
            print(f"added task #{task_id}")
        elif arguments.command == "list":
            print(render_tasks(connection, show_all=arguments.all))
        elif arguments.command == "done":
            complete_task(connection, arguments.task_id)
            print(f"completed task #{arguments.task_id}")
    except TaskError as error:
        print(f"task-api: {error}", file=sys.stderr)
        return 1
    finally:
        connection.close()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
