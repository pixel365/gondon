# Discover destinations

Use `gondon network learn` to observe destinations during a provider session
and generate a provider allowlist suggestion. This helps establish a
[network policy](./policy.md) or investigate a provider that needs additional
hostnames.

## Run a learning session

From a project with a valid GONDON configuration and an available Docker daemon:

```sh
gondon network learn claude
```

Replace `claude` with `codex` or `opencode` for another provider. Arguments after
the provider name are passed through to that provider, including flags:

```sh
gondon network learn claude -p "Describe this project"
gondon network learn codex "Review this repository"
gondon network learn opencode run "Describe this project"
```

To select an alternate project configuration, put the global flag before the
command:

```sh
gondon --config .gondon.network.yaml network learn claude
```

The selected project file still inherits optional user defaults. Image
preparation, runtime mounts, forwarded environment variables, and provider
authentication work as in a normal provider session. You do not need an audit
section or policy to start learning.

## What changes during learning

GONDON starts the provider with temporary audit logging and ignores the
configured network policy for that run, including top-level and provider
denials. This allows it to observe destinations that the policy would block.
The configuration is still loaded and validated before the session starts.

The temporary audit uses the effective `network.audit.redact` rules, if
configured. It replaces the regular audit output directory and retention
settings for this run, so learning does not write to or prune your configured
audit directory. Temporary captures are created under GONDON's network state
directory and removed during command cleanup. Cleanup errors are reported.

Learning shares the audit's [redaction limits](./audit.md#redact-selected-request-fields)
and the proxy's [traffic scope](./policy.md#proxy-behavior-and-scope). It
observes traffic handled by the proxy during the session, rather than image
build downloads or every network protocol.

## Exercise the operations you need

During an interactive learning session, use the provider's normal sign-in,
model calls, repository access, and any tools that need external services.
Exit the provider to generate the suggestion.

The output contains the observed hostnames followed by YAML, for example:

```text
Observed network destinations:
- api.example.com
- github.com

Suggested provider policy:
providers:
  claude:
    network:
      allow:
        - api.example.com
        - github.com
```

Hostnames are normalized to lowercase, deduplicated, and sorted. The suggestion
uses exact hostnames, not wildcard patterns. Literal IP destinations and
invalid hostnames are omitted. It does not include URL paths, ports, request
contents, or a judgment about whether each destination is necessary.

A learning session covers only the operations and destinations observed in
that session. An observed hostname may belong to optional telemetry, and other
sign-in paths, models, or tools may need destinations that were not observed.

## Review and apply the suggestion

GONDON never edits the configuration automatically. Review the hostnames and
merge the ones you need into the existing provider section. Preserve other
provider settings such as mounts and environment variables.

Provider additions require a top-level policy. If you are creating a new
allowlist policy, combine the reviewed entries with:

```yaml
network:
  policy:
    default: deny

providers:
  claude:
    network:
      allow:
        - api.example.com
        - github.com
```

These are illustrative hostnames; use the destinations needed by your own
session. A matching deny rule still wins over an allow entry. Allow additions
cannot permit literal IP destinations or ports other than `80` and `443`.
When editing a project list, remember that it replaces the inherited list at
the same location; see [policy inheritance](./policy.md#provider-additions-and-inheritance).

Validate the edited configuration, then test a normal session with the policy
enforced:

```sh
gondon check
gondon claude
```

Use the same `--config` selection for learning, validation, and normal launches
when working with an alternate file. To keep traffic for later investigation
while the policy is enforced, enable [network audit](./audit.md).

## Empty results and errors

If the capture contains no eligible hostnames, the command prints
`No network destinations were observed.` If the provider exits with an error
after producing readable flows, GONDON still prints the suggestion and returns
the provider error. A suggestion therefore does not imply the session succeeded.

Failures to read or parse the capture are reported as errors. Temporary capture
cleanup is attempted even when the provider or suggestion generation fails.

For a complete project to try, see the
[task-api example](https://github.com/pixel365/gondon/tree/main/examples/task-api#try-the-network-configuration).
