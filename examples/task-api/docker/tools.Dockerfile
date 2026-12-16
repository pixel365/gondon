# Shared Dockerfile fragment, listed under prepare.dockerfiles and applied
# to every provider. GONDON appends fragments after the runtime and provider
# Dockerfiles. Extend the existing stage; select the base image in the
# configuration instead of adding FROM. Local COPY and ADD sources are not
# available because custom files are not part of the build context.

# Add the sqlite CLI so an agent can inspect tasks.db during a session.
# The cache mount reuses downloaded packages across rebuilds; the built-in
# ids follow GONDON's apk/apt cache conventions (sharing=locked serializes
# concurrent installs).
RUN --mount=type=cache,id=gondon-apk-${BASE_IMAGE}-${TARGETARCH},target=/var/cache/apk,sharing=locked \
    apk --cache-dir /var/cache/apk --update-cache add sqlite
