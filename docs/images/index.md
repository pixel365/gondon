# Images and tooling overview

GONDON prepares a Docker image for the provider you select. It starts with your
project's base image, adds a shared command-line toolbox, installs the provider,
and applies any configured Dockerfile fragments. The resulting image is reused
on later launches when its build configuration has not changed.

## Choose a base image

Use the `image` section of your project configuration to select the environment
that provides your project's language runtime or SDK:

```yaml
version: 1
image:
  name: golang
  tag: 1.27.0-alpine3.24
```

| Field | Required | Purpose |
| --- | --- | --- |
| `image.name` | Yes | Docker image name, including a registry or namespace when needed. |
| `image.tag` | Yes | Image tag. Required even when a digest is provided. |
| `image.digest` | No | Pin the base image to a specific digest. |

Without a digest, the base image reference is `name:tag`. With a digest, it is
`name:tag@digest`. Pinning a digest fixes which base image is selected.

Choose a Linux image using `apt-get` or `apk`, such as a Debian-based or
Alpine-based image. Preparation installs system packages and writes to
`/usr/local/bin`, so the base image must allow those operations during the build.

Image preparation requires BuildKit in the selected Docker Engine. GONDON uses
the Engine API; a separate Buildx installation is not required.

The base image is shared by all providers in a project. When overriding an
inherited `image`, specify the complete section with both `name` and `tag`.
See [image inheritance](../configuration/inheritance.md#replace-the-image-as-a-whole).

## Built-in tools

Every prepared provider image includes the shared toolbox in addition to the
tools supplied by the base image:

| Task | Tools |
| --- | --- |
| Search files and text | `rg`, `fd` |
| Work with Git and GitHub | `git`, GitHub CLI (`gh`) |
| Process JSON and YAML | `jq`, `yq` |
| Run Python tools | Python 3, `uv`, `uvx` |
| Run JavaScript tools | Node.js, npm |
| Work with shell scripts and builds | Bash, `make`, `shellcheck` |
| Inspect network connections | `curl`, `ip`, `ss`, `lsof`, `nc` |
| Transfer and archive files | `rsync`, `tar`, `zip`, `unzip` |
| Reduce command output | RTK |

GONDON pins the provider CLI versions and selected standalone tools, including
`gh`, `uv`, `yq`, and RTK, in its build definitions. A GONDON update that changes
those definitions produces a new prepared image on the next launch or prepare.

Use [Dockerfile fragments](./dockerfile-fragments.md) when your project needs
additional tooling. Shared fragments are configured under `prepare.dockerfiles`;
provider-specific fragments go under `providers.<name>.dockerfiles`.

## First launch

Start a provider from your project directory, for example:

```sh
gondon claude
```

GONDON checks whether the matching prepared image exists locally. If it is
missing, GONDON builds it, downloading the base image and installation packages
as needed. It then starts the provider in a container using that image.

Each provider has its own prepared image. Starting Codex or OpenCode prepares
that provider's image if needed, even when Claude's image is already available.
See the [quick start](../quick-start.md) for running your first session.

## Prepare before starting an agent

Build the environment ahead of your next session:

```sh
gondon prepare claude
```

Replace `claude` with `codex` or `opencode` for another provider. This command
prepares the image without starting the agent or its authentication flow. If
the matching image already exists, GONDON reports that it is already prepared.

To inspect the prepared-image status of every supported provider, run:

```sh
gondon check --verbose
```

The output includes each provider's image reference and a status of `prepared`
or `not prepared`. This command checks the configuration and Docker daemon and
inspects images without building them.

## Reuse and rebuilding

GONDON identifies prepared images from their build inputs. Projects with the
same build inputs can reuse the same local image.

| Change | Effect |
| --- | --- |
| Base image name, tag, or digest | Select a new prepared image. |
| Shared runtime or provider build definitions, including pinned tool versions | Select a new prepared image for affected providers. |
| Dockerfile fragment contents or execution order | Select a new prepared image for affected providers. |
| Runtime mounts or forwarded environment variables, including `env_file` values | Reuse the prepared image and apply the settings when starting the container. |

A registry tag changing behind the same configured name and tag does not
automatically invalidate an existing prepared image. Use a digest to pin the
base image explicitly.

To invoke a build even when the matching prepared image already exists, run:

```sh
gondon prepare claude --force
```

Docker can still reuse its build cache during this build.

See [image cache](./cache.md) to inspect current and historical images with
`gondon cache list`, preview cleanup candidates, and remove eligible images
with `gondon cache prune --apply`.

Project files, additional mounts, and provider state are attached at runtime.
See [mounts](../configuration/mounts.md) and
[environment variables](../configuration/environment-variables.md) for their
configuration.
