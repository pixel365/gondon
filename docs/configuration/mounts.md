# Mounts

Mounts make existing host files and directories available to agents at runtime.
Use them to share instructions, skills, reference documents, or provider
configuration with your containerized environment.

The examples below show sections to add to your project configuration. Start
with the [minimal configuration](./index.md#minimal-project-configuration) or a
file created with `gondon init`, and make sure the example sources exist before
using them.

## The project workspace

GONDON automatically mounts the directory from which you launch the provider
read-write at a stable path under `/workspace`. The provider starts in that
directory, and edits to project files are saved directly on the host.

Use additional `mounts` for paths you want to expose under `/gondon`. GONDON
manages the project workspace separately, so it does not need an entry in the
mount list. Selecting a configuration with `--config` still mounts your current
working directory as the workspace.

## Mount fields

Each mount has the following fields:

| Field | Required | Meaning |
| --- | --- | --- |
| `source` | Yes | An existing path on the host. Relative paths are resolved from the configuration file's directory. |
| `target` | Yes | An absolute Linux container path at `/gondon` or inside it. |
| `read_only` | No | Defaults to `true`. Set `false` to allow changes through the mount, subject to filesystem permissions. |

With `read_only: false`, changes made through the mount affect the original host
files and remain after the session ends. The setting applies to that additional
mount; the automatically mounted project workspace remains read-write.

## Shared mounts

Place mounts at the top level to make them available to every provider. For
example, share an existing skills directory:

```yaml
mounts:
  - source: ${HOME}/.agents/skills
    target: /gondon/.agents/skills
    read_only: true
```

The directory is available inside the container at `/gondon/.agents/skills`
when you launch Claude, Codex, or OpenCode.

To expose project reference documents, add an entry such as:

```yaml
mounts:
  - source: ./docs
    target: /gondon/docs
    read_only: true
```

When using several shared mounts, put their entries in the same `mounts` list.

## Provider-specific mounts

Use `providers.<name>.mounts` for files needed only by that provider. For example,
keep instructions in your project and mount them for Claude and Codex:

```yaml
providers:
  claude:
    mounts:
      - source: ./instructions/CLAUDE.md
        target: /gondon/CLAUDE.md
        read_only: true
  codex:
    mounts:
      - source: ./instructions/AGENTS.md
        target: /gondon/AGENTS.md
        read_only: true
```

On a Claude launch, shared mounts and `providers.claude.mounts` are combined.
On a Codex launch, shared mounts and `providers.codex.mounts` are combined.
GONDON passes `/gondon` through `--add-dir` for Claude and Codex sessions when
additional mounts are configured.

Provider-specific mounts do not replace shared mounts. Their combined targets
must not overlap. For overriding mounts inherited from a global configuration,
see [global configuration and inheritance](./inheritance.md#combine-mounts-by-target).

## Resolve host paths

A relative `source` is resolved from the directory of the file that supplied
it. For example, `./instructions/CLAUDE.md` in a project's `.gondon.yaml` refers
to the `instructions` directory beside that file. An inherited source remains
relative to the global configuration file's directory.

Use `${NAME}` to expand a host environment variable in a source path:

```yaml
mounts:
  - source: ${HOME}/.claude/skills
    target: /gondon/.claude/skills
    read_only: true
```

The variable must be set and nonempty in the environment that starts GONDON.
Use `${HOME}` for a home-relative path; GONDON does not expand `~` or `$HOME`
in configuration paths. Targets use Linux container paths on every supported
host operating system.

## Validation rules

GONDON validates mounts before starting a provider:

- Every source must exist. GONDON does not create missing mount sources.
- Every target must be absolute and normalize to `/gondon` or one of its
  descendants.
- Targets must not be duplicated or overlap, including between shared mounts
  and the selected provider's mounts.

Examples of invalid targets:

| Targets | Reason |
| --- | --- |
| `docs` | A relative target is not allowed. |
| `/workspace/docs` | Additional mounts must be inside `/gondon`. |
| `/gondon/docs` and `/gondon/./docs` | Both normalize to the same target. |
| `/gondon/docs` and `/gondon/docs/api` | One target is inside the other. |

You can mount sibling paths such as `/gondon/docs` and `/gondon/instructions`.
Validation covers shared mounts and every configured provider's mounts.

## Inspect and check mounts

Print the effective configuration to see resolved absolute source paths:

```sh
gondon config
```

This command checks the configuration and referenced paths without connecting
to Docker. Use `gondon config --verbose` to also see mounts overridden locally.

To validate the configuration and check Docker daemon availability, run:

```sh
gondon check
```
