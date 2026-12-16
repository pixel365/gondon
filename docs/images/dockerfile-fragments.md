# Dockerfile fragments

Extend a prepared image with additional tools and build-time settings using
Dockerfile fragments. Each fragment contains Dockerfile instructions appended
to GONDON's built-in runtime and provider setup.

## Configure fragments

Add these sections to your [project configuration](../configuration/index.md):

```yaml
prepare:
  dockerfiles:
    - ./docker/tools.Dockerfile

providers:
  claude:
    dockerfiles:
      - ./docker/claude.Dockerfile
```

Create the referenced files before loading the configuration. Use the apt or
apk example below for `docker/tools.Dockerfile` and the npm example for
`docker/claude.Dockerfile`, or supply your own instructions.

`prepare.dockerfiles` applies to every provider. A list under
`providers.<name>.dockerfiles` applies only to that provider. In this example,
Claude receives both fragments; Codex and OpenCode receive only the shared one.

## Build order

![Build order: configured base image, shared runtime and toolbox, selected provider CLI, shared fragments in listed order, provider-specific fragments in listed order, and the prepared provider image.](./build-order.svg)

Each fragment list runs in its configured order. Omitted or empty lists add no
instructions. A fragment's `ENV`, `USER`, or `WORKDIR` instructions also affect
subsequent build instructions.

## Paths and inheritance

Fragment paths are resolved relative to the configuration file that supplied
them. They support `${NAME}` expansion using nonempty host environment
variables, for example:

```yaml
prepare:
  dockerfiles:
    - ${HOME}/.config/gondon/dockerfiles/tools.Dockerfile
```

An inherited path remains relative to the global configuration file's
directory. A fragment retained in the effective configuration must exist and
be a regular file. `gondon config` and `gondon check` validate these paths.

A local fragment list replaces the inherited list at the same location. See
[list inheritance](../configuration/inheritance.md#replace-regular-lists) for
replacement and clearing rules.

## Instructions and build context

Use instructions such as `RUN`, `ENV`, and `LABEL` to install tools and configure
the image. Fragments extend the existing build stage. Choose the base image
through `image` in the GONDON configuration; adding `FROM` starts another stage
and leaves the preceding runtime and provider setup behind.

GONDON sends only the generated Dockerfile as its build context. Project files,
fragment source directories, runtime mounts, and environment files are not
included. Local `COPY` and `ADD` sources therefore cannot reference files from
your project or other host directories. Install packages or download build
inputs using `RUN`, and use [mounts](../configuration/mounts.md) for files that
should be available when an agent runs.

`USER` and `WORKDIR` affect later build instructions. At runtime, GONDON starts
the provider in its managed project workspace.

## BuildKit cache mounts

Cache mounts retain package downloads in the Docker builder between builds.
They apply only to the `RUN` instruction that declares them, so add them
explicitly to installation commands in your fragments.

The examples below assume a root build user. If a previous instruction changes
`USER`, choose cache paths and ownership appropriate for that user and ensure
it can write to the installation directory.

### apt and apk

Use the example matching your base image for `docker/tools.Dockerfile`:

::: code-group

```dockerfile [Debian / Ubuntu]
RUN --mount=type=cache,id=gondon-apt-${BASE_IMAGE}-${TARGETARCH},target=/var/cache/apt,sharing=locked \
    --mount=type=cache,id=gondon-apt-lists-${BASE_IMAGE}-${TARGETARCH},target=/var/lib/apt/lists,sharing=locked \
    apt-get update && \
    apt-get install --yes --no-install-recommends tree
```

```dockerfile [Alpine]
RUN --mount=type=cache,id=gondon-apk-${BASE_IMAGE}-${TARGETARCH},target=/var/cache/apk,sharing=locked \
    apk --cache-dir /var/cache/apk --update-cache add tree
```

:::

These IDs reuse GONDON's package caches, separated by base-image reference and
architecture. `BASE_IMAGE` and `TARGETARCH` are already declared in the built-in
Dockerfile. `sharing=locked` serializes access to a shared cache during parallel
builds.

The runtime configures apt to retain downloaded packages. Keep that setting and
the mounted cache contents when extending the image. For apk, use the cache
directory shown above with `--update-cache` to retain reusable downloads.

### npm

For `docker/claude.Dockerfile`, install an additional tool for Claude:

```dockerfile
RUN --mount=type=cache,id=gondon-npm,target=/root/.npm \
    npm install --global --cache /root/.npm typescript@5.9.3
```

This reuses the same npm cache as GONDON's provider installation. Putting this
fragment under `prepare.dockerfiles` instead would install the tool for every
provider.

### uv

To add a Python tool, create a virtual environment and expose its executables
through the image's `PATH`:

```dockerfile
ENV PATH="/opt/project-tools/bin:${PATH}"

RUN --mount=type=cache,target=/root/.cache/uv \
    uv venv /opt/project-tools && \
    UV_LINK_MODE=copy uv pip install \
      --python /opt/project-tools/bin/python ruff==0.14.10
```

The virtual environment and installed tool remain in the image. The download
cache remains in the builder. `UV_LINK_MODE=copy` handles installation across
the cache and environment filesystems. See
[uv's Docker caching guide](https://docs.astral.sh/uv/guides/integration/docker/#caching)
and [Python environment selection](https://docs.astral.sh/uv/pip/environments/#using-arbitrary-python-environments).

## Prepare and rebuild

Build the configured fragments without starting an agent:

```sh
gondon prepare claude
```

Starting `gondon claude` also builds a missing prepared image automatically.
Changing fragment contents or execution order changes the prepared image's
identifier, so the next prepare or launch uses the new build inputs. Updating a
shared fragment affects every provider that uses it; updating a provider-specific
fragment affects that provider.

Docker can reuse unchanged preceding layers. When an installation instruction
runs again, its cache mounts can reduce downloads. Cached downloads stay in the
builder, and builds must also succeed when those caches are empty. Builder
garbage collection may remove them. See the
[Docker cache mount reference](https://docs.docker.com/reference/dockerfile/#run---mounttypecache).

To invoke a build for an already prepared image, use:

```sh
gondon prepare claude --force
```

Docker may still reuse its build cache. See the
[image cache guide](./cache.md) for prepared-image reuse, rebuild behavior, and
cleanup after changing fragments.
