# task-api architecture

This document is the project reference for agents and contributors. GONDON
mounts this directory read-only at `/gondon/docs` in every provider container.

## Components

- `src/app.py` — a single-module CLI with three commands:
  - `add <title>` — insert a pending task,
  - `list [--all]` — show pending tasks, or all tasks with `--all`,
  - `done <id>` — mark a task completed.
- `src/test_app.py` — standard-library `unittest` tests. Run them with
  `python3 src/test_app.py`.

The code uses only the Python standard library. The prepared GONDON image
provides `python3` out of the box, and the shared Dockerfile fragment adds
the `sqlite` CLI for manual inspection.

## Storage

SQLite database `tasks.db` at the project root (gitignored, created on first
use, overridable with the `TASKS_DB` environment variable):

```sql
CREATE TABLE tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    done INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL -- ISO 8601, UTC
);
```

## Quota

`add` refuses to create more than `EXAMPLE_TASKS_QUOTA` pending tasks. The
variable is listed in `.gondon.yaml` and forwarded from `config/agent.env`
each time a provider starts, unless an exported host value overrides it.
Changing the selected value applies to the next session without rebuilding the
image. Without the variable, or with an empty value, the default limit is 5.

## Possible improvements

Good first tasks for an agent session:

- Add a `priority` column (0-9, default 5) with `list` sorted by priority.
- Add a `prune` command that deletes completed tasks.
- Add a `--json` flag to `list` for machine-readable output.
