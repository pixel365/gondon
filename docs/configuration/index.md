# Configuration overview

GONDON uses YAML configuration to describe your project's agent environment.
The project file selects a base image and can add tooling, mounts, provider
settings, and network controls. An optional user configuration supplies defaults
shared across projects.

For IDE completion and configuration diagnostics, associate the
[GONDON JSON Schema](./editor-support.md) with your YAML files.

## Select a configuration file

By default, GONDON looks for `.gondon.yaml`, then `.gondon.yml`, in the current
directory. If both exist, `.gondon.yaml` is selected. GONDON does not search
parent directories.

Create a project file interactively with `gondon init`, as described in the
[quick start](../quick-start.md), or write it manually.

To select another file, place the global `--config` flag before the command:

```sh
gondon --config /path/to/project/.gondon.yaml check
gondon --config /path/to/project/.gondon.yaml config
gondon --config /path/to/project/.gondon.yaml claude
```

`gondon init` always creates its configuration in the current directory and
does not accept `--config`.

## Minimal project configuration

Save the following as `.gondon.yaml`:

```yaml
version: 1
image:
  name: golang
  tag: 1.27.0-alpine3.24
```

`version` is the configuration format version; the supported value is `1`.
`image.name` and `image.tag` select the base Docker image used to prepare the
agent environment. Choose an image that provides your project's toolchain and
uses `apt-get` or `apk`. GONDON adds the selected provider and its built-in tools.

You can optionally set `image.digest` to pin a specific image digest. Without a
digest, GONDON references the image by name and tag.

## Configuration sections

| Setting | Purpose |
| --- | --- |
| `version` | Select the configuration format version. |
| `image` | Set the [base image](../images/index.md#choose-a-base-image) name, tag, and optional digest. |
| `prepare.dockerfiles` | Add [Dockerfile fragments](../images/dockerfile-fragments.md) for every provider. |
| `mounts` | Mount additional host files or directories for every provider. |
| `providers.<name>` | Configure a provider's mounts, [environment file and variable filter](./environment-variables.md), Dockerfile fragments, and network additions. |
| `network.policy` | Define the [default HTTP(S) egress action and hostname allow/deny rules](../networking/policy.md). |
| `network.audit` | Configure [HTTP(S) audit logs, redaction, and retention](../networking/audit.md). |

Provider names are `claude`, `codex`, and `opencode`. Each provider uses the
shared project settings together with its own settings under `providers`. Any
other name is rejected, and the error lists the supported providers.

The current project directory is mounted automatically as the agent workspace.
See [mounts](./mounts.md) to connect additional host files and directories under
`/gondon`, including shared skills and provider instructions.

## Optional user defaults

GONDON looks for `gondon/config.yaml` inside the operating system's user
configuration directory. On Linux, this is
`${XDG_CONFIG_HOME:-~/.config}/gondon/config.yaml`.

When that file exists, GONDON loads it first and applies the project
configuration afterwards. When it is absent, only the project configuration is
used. An existing user file must be readable and contain valid YAML.

Unknown YAML fields are rejected in both files before inheritance is applied,
including fields in sections that the project later overrides. Errors identify
the source file, field path, line, and column. YAML anchors and merge keys are
supported, but helper sections with unknown names are not; attach anchors to
existing configuration fields instead.

A project file is always required. Selecting a project file with `--config`
still applies the optional user defaults. Merge behavior depends on the setting;
see [global configuration and inheritance](./inheritance.md) for merge rules and
examples, and inspect the effective configuration to see the result.

### Loading order

![Loading order: select the required project file, load global defaults if present, apply project settings, then validate the configuration and resolve paths.](./loading-order.svg)

The project file is required on both branches. A loading or validation error
stops the command.

## Paths in configuration files

Relative mount sources, Dockerfile fragment paths, `env_file` paths, and audit
log directories are resolved from the directory containing the file that
supplied them. An inherited path remains relative to the user configuration
file's directory.

These paths support `${NAME}` environment variable expansion. Referenced
variables must be set and nonempty. Mount sources and Dockerfile fragments used
by the effective configuration must exist.

## Inspect the effective configuration

Print the configuration after applying user defaults and project settings:

```sh
gondon config
```

The command writes YAML to standard output with resolved absolute paths and
does not connect to Docker. Provider `env` lists contain variable names; their
values are not printed. The resulting configuration must pass validation,
including checks for referenced mount sources and Dockerfile fragments.
Environment files are read only when starting the selected provider. An explicit
`env: []` is retained in the output to preserve its filtering behavior.

To see which global settings were overridden by the project, run:

```sh
gondon config --verbose
```

The output starts with YAML comments showing the original global and local
values, followed by the effective YAML. New project-only settings and unchanged
values are not reported as overrides. If nothing was overridden, the comments
say so explicitly.

## Validate changes

After editing a configuration file, run:

```sh
gondon check
```

This validates the effective configuration and checks Docker daemon availability.
Use `gondon check --verbose` to also see whether each provider's image is
prepared. The check command does not build images or start an agent.
