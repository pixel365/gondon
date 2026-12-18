# Network audit

Network audit saves HTTP(S) traffic handled by GONDON's intercepting proxy.
Use it to inspect requests and responses during an agent session. Audit can
run on its own or together with a [network policy](./policy.md).

## Enable audit

Add an audit section to your
[project configuration](../configuration/index.md#minimal-project-configuration):

```yaml
network:
  audit:
    log_directory: ./logs/network
    retention:
      max_runs: 10
      max_age: 168h
    redact:
      headers:
        - Authorization
        - X-API-Key
      query_parameters:
        - access_token
        - api_key
```

Then validate the settings and start a provider:

```sh
gondon check
gondon claude
```

The audit applies to whichever provider you start. It does not impose an
allowlist by itself; an effective `network.policy`, including an inherited
one, continues to apply.

`log_directory` is required. Relative paths are resolved from the directory of
the configuration file that supplied the value. The path supports `${NAME}`
expansion using nonempty host environment variables. GONDON creates the
directory and a separate timestamped subdirectory for each audited run.

Audit uses the same proxy setup and HTTPS trust configuration as
[network policy](./policy.md#proxy-behavior-and-scope). A missing pinned
mitmproxy image is downloaded automatically when the proxy starts. Audit settings
do not change the prepared provider image reference.

## Output files

Each run directory contains traffic files and proxy diagnostics:

| File | Contents |
| --- | --- |
| `flows.mitm` | Native mitmproxy flow capture, written incrementally. |
| `flows.har` | HTTP archive exported when the proxy shuts down. |
| `proxy.log` | Proxy diagnostic output collected during shutdown. |

Exit the provider normally to let GONDON stop the proxy and finalize its output.
An interrupted or failed shutdown can leave output incomplete. Normal per-flow
console output is disabled, so `proxy.log` is intended for diagnostics.

Use mitmproxy tools to inspect `flows.mitm`, or a HAR viewer to inspect
`flows.har`. Captures include request and response data, including bodies.
Keep the audit directory out of version control; add its project-relative path
to your `.gitignore`.

## Redact selected request fields

The `redact` settings replace configured values with `[REDACTED]` before flows
are persisted:

| Setting | Matches |
| --- | --- |
| `redact.headers` | Request-header names, case-insensitively. |
| `redact.query_parameters` | Request query-parameter names, with exact case. |

Redaction happens after the request is sent, so it does not change credentials
or other values delivered to the remote service. Empty or duplicate names
within a list are rejected; header duplicates are compared case-insensitively.

Only the configured request fields are redacted. Request bodies, response
headers, response bodies, and unlisted request fields remain in the capture.
With no redaction settings, no request fields are automatically redacted.

## Retention

Retention runs when an audited session starts or finishes. Active sessions are excluded from both limits.

| Setting | Behavior |
| --- | --- |
| `retention.max_runs` | Keep at most this many completed runs. Omitted or `0` disables the count limit. |
| `retention.max_age` | Remove runs older than this duration, based on the timestamp in their directory name. Omitted, empty, or `0s` disables the age limit. |

`max_runs` must be nonnegative. `max_age` must be a nonnegative Go duration,
such as `24h` or `168h`; use hours rather than a day suffix such as `7d`.
When both limits are enabled, GONDON removes expired runs first, then the oldest
remaining runs beyond the count limit.

Cleanup considers only direct child directories whose names match GONDON's
timestamp-and-identifier format. It leaves other files and directories alone.
All audited runs sharing the same log directory share these retention limits,
including runs from different providers or projects. If GONDON is killed or cannot
confirm proxy removal, it leaves an empty sibling directory named `<run>.active`.
After confirming that the corresponding proxy has stopped, remove that empty
marker to make the logs eligible for retention again.

If limits are inherited from the user configuration, omitting them locally
keeps them. Set `max_runs: 0` and `max_age: ""` to disable both inherited limits.
See [nested setting inheritance](../configuration/inheritance.md#merge-nested-settings).

## Certificate and saved state

GONDON stores the proxy CA under
`${XDG_STATE_HOME:-~/.local/state}/gondon/network` with private permissions.
The CA private key is mounted into the proxy container; the agent receives the
public certificate and trusts it inside the container. GONDON does not install
this CA into the host's trust store.

Audit captures stay in `log_directory` after the session ends, subject to
retention on later runs. Removing prepared images with `gondon cache prune`
does not delete these logs.

To disable inherited audit settings for a project, set:

```yaml
network:
  audit: null
```

This leaves an effective network policy active, if configured. Inspect the
result with `gondon config --verbose`.

## Example and next steps

The [task-api network configuration](https://github.com/pixel365/gondon/blob/main/examples/task-api/.gondon.network.yaml)
combines audit, redaction, retention, and a policy. Its
[README](https://github.com/pixel365/gondon/tree/main/examples/task-api#try-the-network-configuration)
includes launch commands.

To generate an allowlist suggestion without keeping a persistent capture, use
[destination discovery](./discover-destinations.md). It uses temporary audit
storage and preserves configured redaction rules.
