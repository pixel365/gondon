# Run an agent in a Git worktree

Use a worktree when you want an agent to work on a separate task while you keep editing your project. The agent starts from your latest commit in its own directory. Your uncommitted changes stay where they are, and the agent's files stay available after the session ends.

## Start a task

From the root of your main checkout, give the task a name and a prompt:

```sh
gondon --worktree=auth codex exec "Add tests for token expiry"
```

This creates the branch `gondon/auth`. To let GONDON choose a name, use `gondon --worktree codex`. In both cases the worktree flag goes before the provider name.

## Review or continue

List your tasks, then look at what changed in `auth`:

```sh
gondon worktree list
gondon worktree diff auth
```

The diff includes changes since the task started, even after a commit. New, untracked files appear by name. To read them, open the task directory in your editor. This command prints its path:

```sh
gondon worktree path auth
```

To continue, run the following from the root of your main checkout. You can use a different provider and pick up the same files:

```sh
gondon --resume-worktree=auth claude -p "Review the token-expiry tests"
```

## Bring the changes back

Commit the files you want on the host. For example, if the agent created `auth_test.go`, stage it and check what the commit will contain:

```sh
wt="$(gondon worktree path auth)"
git -C "$wt" add -- auth_test.go
git -C "$wt" diff --cached
git -C "$wt" commit -m "Cover token expiry"
```

When you're ready, run these commands in the checkout that should receive the commit:

```sh
git branch --show-current
git merge --ff-only gondon/auth
```

Uncommitted files stay in the task directory. If the branches have diverged, the fast-forward merge stops and your task commits remain on `gondon/auth`.

## Remove a finished worktree

Close the agent and any editors using the task directory. From your main checkout, preview removal first:

```sh
gondon worktree remove auth --dry-run
```

If the preview reports leftover files, inspect them with `git -C "$wt" status --short --ignored`. Once the worktree is clean, remove it:

```sh
gondon worktree remove auth
```

GONDON keeps the branch and its commits. Use a new name for your next task. Worktree removal currently requires Linux.
