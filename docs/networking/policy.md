# Network policy

Use a network policy to allow or deny HTTP(S) and WebSocket destinations by
hostname. GONDON applies the policy through an intercepting proxy when starting
a provider. You can enforce a policy without saving traffic, enable
[network audit](./audit.md) alongside it, or
[discover destinations](./discover-destinations.md) before writing an allowlist.

## Configure a policy

Add these sections to your
[project configuration](../configuration/index.md#minimal-project-configuration):

```yaml
network:
  policy:
    default: deny
    allow:
      - github.com
    deny:
      - telemetry.example.com

providers:
  claude:
    network:
      allow:
        - api.anthropic.com
```

This example permits Claude's proxied connections to `github.com` and
`api.anthropic.com` on ports `80` and `443`, and denies other destinations.
The hostnames illustrate the rules; sign-in, model providers, and custom
gateways may require additional destinations.

The top-level `network.policy` applies to every provider. Its `default` is
required and must be `allow` or `deny`. The `allow` and `deny` lists are optional.
With `default: allow`, unmatched hostnames are allowed, but denied hostnames,
literal IP destinations, and ports other than `80` and `443` remain blocked.

Inspect and validate the effective settings before starting a session:

```sh
gondon config --verbose
gondon check
gondon claude
```

`config` does not connect to Docker. `check` validates the configuration and
checks Docker availability; it does not test whether a provider's required
destinations are allowed.

## How rules are evaluated

![Policy evaluation for a proxied destination: reject unsupported ports and literal IP addresses, check deny rules before allow rules, then use the default action.](./policy-evaluation.svg)

Rules use the combined top-level and selected-provider lists. A matching deny
rule wins even if an allow rule is more specific. For example, allowing
`api.example.com` cannot override a denial of `"*.example.com"`.

The proxy returns HTTP `403` for a denied request, with a message such as:

```text
Network policy denied telemetry.example.com:443
```

Provider error messages may wrap or summarize this response.

## Hostname patterns

| Pattern | Matches | Does not match |
| --- | --- | --- |
| `example.com` | `example.com` | `api.example.com` |
| `"*.example.com"` | `api.example.com`, `a.b.example.com` | `example.com` |

Matching is case-insensitive. Include both the exact hostname and its wildcard
pattern when you want to allow the root domain and its subdomains.

Patterns must be hostnames, without a scheme, port, path, or trailing dot.
Literal IP addresses, partial wildcards such as `api.*.example.com`, and
duplicate entries within the same list are rejected. Quote patterns beginning
with `*` so YAML treats them as strings rather than aliases.

## Provider additions and inheritance

A provider may add `allow` and `deny` rules under
`providers.<name>.network`. It cannot change the top-level default action or
override a top-level denial. Provider network rules require an effective
top-level `network.policy`.

Two distinct steps determine the final rules:

1. The optional user configuration and selected project file are merged.
   Network lists follow [regular list inheritance](../configuration/inheritance.md#replace-regular-lists):
   a local list replaces the inherited list at the same location.
2. The selected provider's resulting lists are added to the resulting top-level
   policy lists. Denials from either location take precedence.

For example, `providers.claude.network.allow: []` clears inherited Claude
allow additions, while the top-level allow rules still apply.

To remove an inherited policy, set `network.policy: null`. Also clear any
remaining provider network additions, since additions without a policy fail
validation. Removing a policy leaves any configured audit active; see
[clearing inherited settings](../configuration/inheritance.md#clear-inherited-settings).

## Proxy behavior and scope

With a policy or audit enabled, GONDON starts a proxy container connected to
the agent through a private Docker network. It configures proxy environment
variables and installs trust for the proxy's local CA inside the agent
container. The first such run pulls GONDON's pinned mitmproxy image if missing.
The matching prepared provider image is reused or built as needed.

The rules govern traffic handled by the HTTP(S) proxy, including WebSocket
connections. They do not define a general-purpose firewall for DNS, QUIC, or
arbitrary non-proxy protocols. The policy also does not govern downloads during
Docker image preparation. Tools must support the configured proxy and trust
settings to use intercepted HTTPS successfully.

With neither policy nor audit in the effective configuration, GONDON does not
start the network proxy. Optional user defaults can enable either feature even
when the project file omits it.

## Try the example

The [task-api example](https://github.com/pixel365/gondon/tree/main/examples/task-api)
includes a complete configuration with shared and provider-specific rules,
audit settings, and instructions for learning destinations. From its directory:

```sh
gondon --config .gondon.network.yaml check
gondon --config .gondon.network.yaml claude
```

The alternate file is a complete project configuration, selected instead of
`.gondon.yaml`; optional global defaults still apply. Use
[destination discovery](./discover-destinations.md) to adapt its illustrative
allowlists to your provider and account.
