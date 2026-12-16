# Provider-specific fragment, listed under providers.claude.dockerfiles.
# It runs when preparing Claude Code's image, after the shared fragment
# docker/tools.Dockerfile, and can use RUN, ENV, LABEL, USER, and WORKDIR.

# Example provider-specific tooling: git-lfs for large fixture files.
RUN --mount=type=cache,id=gondon-apk-${BASE_IMAGE}-${TARGETARCH},target=/var/cache/apk,sharing=locked \
    apk --cache-dir /var/cache/apk --update-cache add git-lfs
