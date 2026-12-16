# Image cache

GONDON stores prepared provider images in the selected Docker daemon and reuses
them across sessions. Projects with the same build inputs can share an image.
Each provider has its own prepared image.

Run the commands below from your project directory with a valid configuration
and a reachable Docker daemon. To select another project file, use the global
`--config` flag:

```sh
gondon --config /path/to/project/.gondon.yaml cache list
```

The selected project configuration includes optional global defaults. See
[configuration loading](../configuration/index.md#select-a-configuration-file).

## When an image is reused

GONDON derives the prepared image reference from the provider, base image
reference, generated Dockerfile, and build arguments. If that image exists
locally, starting the provider reuses it. Otherwise, GONDON builds it first.

| Change | Effect |
| --- | --- |
| Base image name, tag, or digest | Select a new prepared image. |
| Built-in runtime or provider build definitions, including pinned tool versions | Select a new image for affected providers. |
| Shared Dockerfile fragment contents or execution order | Select a new image for providers using those fragments. |
| Provider-specific fragment contents or execution order | Select a new image for that provider. |
| Project source files, runtime mounts, forwarded environment values, or network settings | Keep the prepared image reference; apply runtime settings when starting the container. |

Renaming or moving a fragment without changing its contents or execution order
does not select a new image. A registry tag changing behind the same configured
name and tag does not invalidate an existing prepared image either. Set
`image.digest` to pin the base image explicitly.

Old images remain available after build inputs change. Restoring earlier build
inputs can reuse the corresponding image if it is still stored locally.

## Prepare and rebuild

Prepare an image without starting the provider:

```sh
gondon prepare claude
```

Replace `claude` with `codex` or `opencode` for another provider. If the matching
image already exists, the command reports that it is already prepared.
Starting `gondon claude` also builds a missing image automatically.

To invoke a build even when the matching image exists, run:

```sh
gondon prepare claude --force
```

With unchanged build inputs, `--force` builds under the same image reference.
Docker can still reuse cached layers and package downloads. This flag does not
disable the build cache or request a fresh pull of the base image.

To check whether each provider's current image is prepared without building it:

```sh
gondon check --verbose
```

## List prepared images

Inspect the selected project's images and other GONDON images in Docker:

```sh
gondon cache list
```

The output shows the selected configuration path and a table with provider,
state, creation date, size, and image reference. Only images present in Docker
are listed; use `gondon check --verbose` to identify missing current images.

| State or marker | Meaning |
| --- | --- |
| `current` | A tagged image matches the selected project's effective build configuration. |
| `historical` | An image was previously selected for this project and is not classified as current. |
| `unattributed` | An image neither matches the current configuration nor appears in this project's recorded history. It may belong to another project. |
| `legacy` | An image was recognized by its GONDON tag without the managed-image labels used by newer versions. |
| `untagged` | A labeled image no longer has its expected tag. Its Docker image ID is shown alongside the reference. |

The `legacy` and `untagged` markers can appear alongside a state. An existing
image can be recognized as current even before this project has recorded it.

GONDON records image selections when you prepare or run a provider. History is
associated with the resolved configuration file path, so selecting another
project file or moving a project changes which history is shown. Records are
stored under `${XDG_STATE_HOME:-~/.local/state}/gondon/projects` on the host.

## Remove historical images

Preview removal candidates first:

```sh
gondon cache prune
```

Without `--apply`, the command only lists candidates. To remove the eligible
images, run:

```sh
gondon cache prune --apply
```

Pruning considers recorded history from all known projects, including projects
other than the one selected for this command. An image is eligible only when
it appears in that history and is not protected as current. GONDON protects:

- Images matching the selected project's effective build configuration.
- Images recorded as current for any known project and provider.

Other projects are protected using their last recorded selections; their
configuration files are not reloaded during pruning. An image with no recorded
history is excluded. The `unattributed` section in `cache list` is relative to
the selected project: an image listed there can still have history in another
project and qualify for pruning.

Removal uses Docker's normal image-removal checks without forcing deletion.
If Docker refuses to remove an image, GONDON reports the error and continues
with the remaining candidates. Pruning prepared images does not remove project
files, provider authentication state, or BuildKit's package-download caches.

## Example: update tooling and clean up

1. Prepare and inspect the initial image:

   ```sh
   gondon prepare claude
   gondon cache list
   ```

2. Change an installation instruction in a configured
   [Dockerfile fragment](./dockerfile-fragments.md), then prepare again:

   ```sh
   gondon prepare claude
   gondon cache list
   ```

   The new image is current; the previous image appears as historical. The
   build can reuse unchanged layers and downloads retained by cache mounts.

3. Review historical images and remove the eligible ones:

   ```sh
   gondon cache prune
   gondon cache prune --apply
   ```

   The previous image is retained if another known project still records it
   as current. The preview can also include historical images from other
   projects.

## Prepared images and build caches

| Storage | Purpose | Managed by |
| --- | --- | --- |
| Prepared provider images | Start agent sessions without building the environment again. | `gondon prepare`, provider commands, and `gondon cache list` / `prune`. |
| Docker build layers | Reuse unchanged build instructions when a build runs. | Docker's builder. |
| BuildKit cache mounts | Reuse package downloads when installation instructions run again. | The builder and explicit `RUN --mount=type=cache` instructions. |

A forced build may reuse both layers and cache mounts. Removing a prepared
image does not guarantee that all related builder storage is reclaimed. Cache
mounts can also be removed independently by builder garbage collection; builds
must work with empty caches. See
[BuildKit cache mounts](./dockerfile-fragments.md#buildkit-cache-mounts) for
fragment examples.
