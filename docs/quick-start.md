# Quick start

This guide takes you from an installed GONDON binary to an interactive coding
agent session in your project. Complete the [installation guide](./installation.md)
first.

## 1. Open your project

Run GONDON from the root of the project you want the agent to work on:

```sh
cd /path/to/your/project
```

GONDON mounts the current directory into the agent container as its workspace.

## 2. Create a configuration

```sh
gondon init
```

Confirm creation of the configuration file, then choose a base Docker image.
The wizard can select an image already available locally, search Docker Hub,
or accept an image reference manually.

Choose a Linux image that provides the toolchain your project needs and uses
`apt-get` or `apk`, such as a Debian-based or Alpine-based image. GONDON adds
the selected agent and its built-in tools when preparing the environment.

The wizard writes `.gondon.yaml` in the current directory. If your project
already has a `.gondon.yaml` or `.gondon.yml`, use that file and skip this step.

## 3. Check the configuration

```sh
gondon check
```

A successful check prints:

```text
Configuration is valid.
Docker daemon is available.
```

This validates the effective configuration, including optional user-level
defaults, and checks that the Docker daemon is reachable. Image preparation
happens when you start an agent.

## 4. Start an agent

Choose one provider:

| Provider | Command |
| --- | --- |
| Claude Code | `gondon claude` |
| Codex | `gondon codex` |
| OpenCode | `gondon opencode` |

For example:

```sh
gondon claude
```

On the first launch, GONDON builds a prepared image from your configured base
image, installs the provider and built-in tools, then starts the provider
interactively. This requires downloading the base image if needed and the
packages installed during the build.

Complete the provider's authentication flow if prompted. For Codex, GONDON
starts device authentication when you are not signed in: open the displayed
link on your host and enter the one-time code. For OpenCode account sign-in,
you can run:

```sh
gondon opencode auth login
```

Then run `gondon opencode` to start a session.

Once the agent is ready, ask it to describe the project or perform a task.

## Your workspace and saved state

Inside the container, your project is available at a stable path under
`/workspace`. The provider starts in that directory. The project is mounted
read-write, so changes the agent makes to project files are saved directly
on your host and remain after the session ends.

Provider authentication and other home-directory state are stored on the host
under `${XDG_DATA_HOME:-~/.local/share}/gondon/providers/<provider>`. This state
is shared across projects for the same provider, allowing later sessions to
reuse saved authentication.

## Start another session

Exit using the provider's normal exit command, then run the same GONDON command
from your project directory whenever you want to return:

```sh
gondon claude
```

GONDON reuses the prepared image when its build configuration has not changed.
Changing the base-image configuration or provider setup creates a new prepared
image automatically on the next launch.

## Exit codes

A provider run reports the exit code the agent returned inside its container, so
a script can react to the result of a session:

```sh
gondon codex exec "Fix the failing test"
echo "agent exit code: $?"
```

GONDON reports `1` for its own errors, such as an invalid configuration or a
failed image build, and `130` when a run is cancelled and no nonzero provider
exit status was reported.

## Next steps

Try the [task-api example](https://github.com/pixel365/gondon/tree/main/examples/task-api)
to explore a complete project with Dockerfile fragments, mounts, environment
variables, and an optional network policy and audit configuration. Its README
includes commands for running the example and suggested tasks for an agent.

Read the [configuration overview](./configuration/index.md) to customize your
project environment and inspect the settings GONDON applies.
