# Installation

Install GONDON using a prebuilt release, with Go, or by building from source.

## Requirements

- A Docker daemon accessible to your user, with BuildKit support for preparing
  agent images.
- On Windows, Docker Desktop configured to run Linux containers.
- Go 1.27.5 or later when installing with Go or building from source.

Check that your Docker daemon is running and accessible:

```sh
docker info
```

GONDON prepares agent images through the Docker Engine API. A separate Buildx
installation is not required.

## Prebuilt releases

Download an archive from
[GitHub Releases](https://github.com/pixel365/gondon/releases/latest) for your
operating system and processor architecture:

| Operating system | Archive platform | Format |
| --- | --- | --- |
| Linux | `linux` | `.tar.gz` |
| macOS | `darwin` | `.tar.gz` |
| Windows | `windows` | `.zip` |

Choose `amd64` for an x86-64 processor or `arm64` for an ARM64 processor,
including Apple silicon. Archive names follow the pattern
`gondon_<version>_<platform>_<architecture>.tar.gz`, or `.zip` on Windows.

Extract the archive and place the `gondon` binary (`gondon.exe` on Windows) in a
directory included in your `PATH`.

Releases include SHA-256 checksums, detached GPG signatures, and SPDX SBOMs.
See [release verification](https://github.com/pixel365/gondon/blob/main/.github/SECURITY.md#verifying-a-release)
for verification instructions.

## Install with Go

Install the latest released version:

```sh
go install github.com/pixel365/gondon@latest
```

Go installs the binary in `GOBIN` when set, or in the `bin` directory under
`GOPATH` otherwise. Make sure that directory is included in your `PATH`.
You can inspect these settings with:

```sh
go env GOBIN GOPATH
```

## Build from source

Building from source requires Git and Make in addition to Go.

```sh
git clone https://github.com/pixel365/gondon.git
cd gondon
make build
```

The resulting binary is `./bin/gondon`. Place it in a directory included in your
`PATH`, or run it directly from the repository:

```sh
./bin/gondon version
```

## Verify the installation

After installing GONDON and adding its binary directory to your `PATH`, run:

```sh
gondon version
```

For version metadata, including the commit, Go version, and platform, run:

```sh
gondon version --verbose
```

If your shell reports that `gondon` cannot be found, check that its binary
directory is included in `PATH`.
