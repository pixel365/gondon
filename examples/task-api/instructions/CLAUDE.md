# task-api project instructions

A small task tracker. The whole project is deliberately simple.

## Layout

- `src/app.py` — the CLI (Python 3, standard library only).
- `src/test_app.py` — unit tests; run them with `python3 src/test_app.py`.
- `docs/architecture.md` — storage schema and quota behavior. The same files
  are mounted read-only at `/gondon/docs` in this container.
- `tasks.db` — SQLite database at the project root, created on first use and
  gitignored. The `sqlite` CLI is installed in this image.

## Rules

- Never add third-party dependencies; the standard library is enough.
- Keep changes small and run the tests after every edit.
- The pending-task limit comes from `EXAMPLE_TASKS_QUOTA`, forwarded from
  `config/agent.env` on each launch. Do not hard-code quota values in `app.py`.
- Use the CLI (`python3 src/app.py add|list|done`) to exercise changes rather
  than editing the database by hand.
