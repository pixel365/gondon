# Global configuration and inheritance

Use the optional global configuration to share personal defaults across
projects. GONDON loads those defaults first, then applies the selected project
file. Project settings take precedence according to the merge rules below.

The examples show relevant YAML sections before path expansion. Combine them
with the [minimal project configuration](./index.md#minimal-project-configuration)
when trying them in a project.

## Global configuration location

GONDON reads `gondon/config.yaml` inside the operating system's user
configuration directory:

| Operating system | Location |
| --- | --- |
| Linux | `${XDG_CONFIG_HOME:-~/.config}/gondon/config.yaml` |
| macOS | `~/Library/Application Support/gondon/config.yaml` |
| Windows | `%AppData%\gondon\config.yaml` |

If the global file is absent, GONDON uses only the project file. An existing
global file must be readable and contain valid YAML. It can contain just the
settings you want to share, such as mounts or provider environment variable
names.

A project file is always required, even when all required settings are provided
globally. In that case, the project file can contain `{}`. Selecting a project
file with `--config` still applies the global defaults:

```sh
gondon --config /path/to/project/.gondon.yaml config
```

See the [loading flowchart](./index.md#loading-order) for the overall sequence.

## Merge rules at a glance

| Local setting | Result |
| --- | --- |
| A field is omitted | Keep the inherited value. |
| A scalar is provided | Replace the global value, including explicit `false`, `0`, or an empty string, where valid. |
| A mapping is provided | Merge its fields recursively. An empty mapping `{}` keeps inherited fields. |
| A regular list is provided | Replace the entire inherited list. |
| A nonempty `mounts` list is provided | Keep inherited mounts with other targets, then append local mounts. Replace matching targets with the entire local mount. |
| An `image` mapping is provided | Replace the entire inherited image section. |
| An empty list `[]` is provided | Clear the inherited list at that location. |
| `null` is provided | Clear the inherited value or section at that location. |

The effective configuration must still pass validation. For example, clearing
the required `image` section does not produce a usable configuration.

## Merge nested settings

Mappings merge recursively, including settings under the same provider name.
Fields omitted locally keep their inherited values.

::: code-group

```yaml [Global]
network:
  audit:
    log_directory: ./logs
    retention:
      max_runs: 10
      max_age: 24h
```

```yaml [Project]
network:
  audit:
    retention:
      max_runs: 0
```

```yaml [Merged settings]
network:
  audit:
    log_directory: ./logs
    retention:
      max_runs: 0
      max_age: 24h
```

:::

The explicit `0` disables the count limit. The age limit and log directory stay
inherited. The directory is resolved relative to the global file that supplied
it. An explicit empty `max_age: ""` would disable the age limit.

## Replace regular lists

Lists such as provider `env`, Dockerfile fragments, and network allow/deny rules
replace their inherited lists. Include every entry you want to keep locally.

::: code-group

```yaml [Global]
providers:
  claude:
    env:
      - API_KEY
      - API_BASE_URL
```

```yaml [Project]
providers:
  claude:
    env:
      - PROJECT_API_KEY
```

```yaml [Merged settings]
providers:
  claude:
    env:
      - PROJECT_API_KEY
```

:::

This changes which host environment variable names are forwarded to Claude.
Variable values are read when the provider starts; they are not stored in these
lists.

With `env_file`, the resulting `env` list acts as a filter. An inherited filter
still applies when a project changes only `env_file`. Set `env: []` to forward
no user variables, or `env: null` to remove the filter and import all names from
the file. The scalar `env_file` path is replaced as a whole; `env_file: null` or
`env_file: ""` clears it. See [environment variables](./environment-variables.md)
for source precedence and examples.

## Combine mounts by target

Mounts are the exception to regular list replacement. Within the same section,
a local mount replaces an inherited mount with the same normalized container
`target`. Other inherited mounts remain, followed by local mounts in their
listed order.

::: code-group

```yaml [Global]
mounts:
  - source: ${HOME}/.agents/skills
    target: /gondon/.agents/skills
    read_only: true
  - source: ./CLAUDE.md
    target: /gondon/CLAUDE.md
    read_only: false
```

```yaml [Project]
mounts:
  - source: ./instructions/CLAUDE.md
    target: /gondon/CLAUDE.md
```

```yaml [Merged settings]
mounts:
  - source: ${HOME}/.agents/skills
    target: /gondon/.agents/skills
    read_only: true
  - source: ./instructions/CLAUDE.md
    target: /gondon/CLAUDE.md
```

:::

The local mount replaces the entire global mount. Since it omits `read_only`,
the default `true` applies; the global `false` is not inherited. Set
`read_only: false` on the local mount if it should be writable.

Targets such as `/gondon/./CLAUDE.md` and `/gondon/CLAUDE.md` identify the same
mount for replacement. A new target adds a mount instead of replacing one.
Duplicate or overlapping targets remain validation errors.

Top-level `mounts` and each `providers.<name>.mounts` list are merged separately.
A provider-specific mount does not replace a top-level mount. Both lists are
combined for that provider, and overlapping targets between them are rejected.

## Replace the image as a whole

A local `image` section must include both `name` and `tag`. It replaces the
global section, including any digest, so an unrelated digest cannot carry over.

::: code-group

```yaml [Global]
image:
  name: golang
  tag: 1.27.0-alpine3.24
  digest: sha256:4c9fe60190a2a3350ddc51de80d0224b8a6698d12bdfc999fee45ea9d6c46dbc
```

```yaml [Project]
image:
  name: golang
  tag: latest
```

```yaml [Merged settings]
image:
  name: golang
  tag: latest
```

:::

Overriding only `image.tag` fails validation because the local image does not
inherit `name`. Omitting the entire `image` section keeps the global image.

## Clear inherited settings

Use empty lists to remove inherited entries at a specific location:

```yaml
mounts: []
prepare:
  dockerfiles: []
providers:
  claude:
    mounts: []
    env: []
    dockerfiles: []
```

This clears shared mounts and shared Dockerfile fragments, and clears Claude's
inherited mounts, environment variable list, and Dockerfile fragments. Other
providers' settings remain inherited.

Use `null` to clear a whole section. For example, remove the inherited network
policy and audit settings, and clear all inherited Claude settings:

```yaml
network: null
providers:
  claude: null
```

This clears Claude's provider-specific settings; shared project settings still
apply when starting Claude. To clear all inherited provider-specific settings,
use `providers: null`.

An empty mapping such as `providers: {}` or `network: {}` does not clear inherited
fields, because mappings merge recursively.

## Resolve paths from their original files

Relative mount sources, Dockerfile fragment paths, `env_file` paths, and audit
log directories are resolved from the directory of the file that supplied each
value.

For example, consider this layout:

```text
user-config/gondon/
  config.yaml
  shared.Dockerfile
project/
  .gondon.yaml
  project.Dockerfile
```

A global `prepare.dockerfiles: [shared.Dockerfile]` resolves inside
`user-config/gondon/`. If the project replaces that list with
`prepare.dockerfiles: [project.Dockerfile]`, the remaining fragment resolves
inside `project/`.

Paths support `${NAME}` expansion using nonempty host environment variables.
Mount sources and Dockerfile fragments are checked for existence only after
merging. An overridden global mount source or Dockerfile fragment can be missing
without blocking the project configuration.
Environment files are opened only when their provider starts. An overridden
global `env_file` is not read.

## Inspect overrides

Print the effective YAML with a report of global settings replaced locally:

```sh
gondon config --verbose
```

The report appears as YAML comments before the configuration. Each reported
setting shows its original global and local values. Mount replacements are
identified by normalized target, for example
`mounts[target="/gondon/CLAUDE.md"]`.

The report includes settings cleared with `[]` or `null`. New project-only
settings and identical values are omitted. Paths are compared after environment
variable expansion and resolution relative to their original files, so the
same relative spelling in two directories can still count as an override.

If there are no overrides, the report says:

```yaml
# No global settings were overridden.
```

`gondon config` works without Docker, but still validates the effective
configuration and referenced paths. Run `gondon check` to also verify Docker
daemon availability.
