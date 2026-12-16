#!/usr/bin/env python3
"""Unit tests for app.py.

Run from the example root:

    python3 src/test_app.py
"""

from __future__ import annotations

import os
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

import app


class TaskTests(unittest.TestCase):
    def setUp(self) -> None:
        self._temp_dir = tempfile.TemporaryDirectory()
        self.addCleanup(self._temp_dir.cleanup)
        environment = patch.dict(os.environ)
        environment.start()
        self.addCleanup(environment.stop)
        os.environ["TASKS_DB"] = os.path.join(self._temp_dir.name, "tasks.db")
        os.environ.pop(app.QUOTA_ENV, None)
        self.connection = app.connect()
        self.addCleanup(self.connection.close)

    def test_add_then_list_pending(self) -> None:
        task_id = app.add_task(self.connection, "write the example")
        self.assertEqual(task_id, 1)
        self.assertIn(
            "#1 [ ] write the example",
            app.render_tasks(self.connection, show_all=False),
        )

    def test_list_hides_completed_tasks_by_default(self) -> None:
        app.add_task(self.connection, "finish tests")
        app.complete_task(self.connection, 1)
        self.assertEqual(app.render_tasks(self.connection, show_all=False), "no pending tasks")
        self.assertIn("#1 [x] finish tests", app.render_tasks(self.connection, show_all=True))

    def test_complete_missing_task_fails(self) -> None:
        with self.assertRaises(app.TaskError):
            app.complete_task(self.connection, 42)

    def test_quota_blocks_extra_pending_tasks(self) -> None:
        os.environ[app.QUOTA_ENV] = "2"
        app.add_task(self.connection, "first")
        app.add_task(self.connection, "second")
        with self.assertRaises(app.TaskError):
            app.add_task(self.connection, "third")

    def test_invalid_quota_value_fails(self) -> None:
        os.environ[app.QUOTA_ENV] = "many"
        with self.assertRaises(app.TaskError):
            app.add_task(self.connection, "blocked")


if __name__ == "__main__":
    unittest.main()
