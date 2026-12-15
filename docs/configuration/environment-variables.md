# Environment variables

Use `providers.<name>.env` to forward named host environment variables to a
provider's container. Their values are read from the environment that starts
GONDON and are available to the provider and commands it runs.

## Configure variable names

Add an `env` list to the selected provider in your project configuration:

```yaml
providers:
  claude:
    env:
      - PROJECT_API_KEY
      - PROJECT_API_URL
```

This example shows a section to add to a
[minimal project configuration](./index.md#minimal-project-configuration).
List variable names supported by your provider or project tools. Each name must
match `[A-Za-z_][A-Za-z0-9_]*` and appear only once in the provider's list.
Entries such as `KEY=value` or `${KEY}` are invalid.

Export the values in the shell that starts GONDON, then launch the provider:

```sh
export PROJECT_API_KEY='example-token'
export PROJECT_API_URL='https://api.example.com'
gondon claude
```

The names and values above are illustrative. Replace them with those required
by your provider or project tools.

Use `providers.codex.env` or `providers.opencode.env` for the other providers.
GONDON forwards the selected provider's listed variables; variables listed for
other providers do not need to be set for this launch.

## Values are read at launch

GONDON reads each listed variable every time you start the provider. Changing a
forwarded value alone does not require rebuilding the prepared image. Start a
new session to use the updated value; an existing session keeps the environment
it received at startup.

GONDON passes the values to Docker as the container's runtime environment. It
does not write them into the GONDON configuration file or bake them into the
prepared image.

GONDON reads the process environment. A `.env` file is not loaded automatically;
export the required variables before running the provider.

## Missing and empty values

| Host variable state | Behavior |
| --- | --- |
| Set to a nonempty value | Forward the current value. |
| Set to an empty string | Forward the empty string. |
| Not set | Fail before connecting to Docker or starting the provider. |

For example, launching Claude with `PROJECT_API_KEY` listed but unset produces:

```text
get environment for provider "claude": environment variable "PROJECT_API_KEY" is not set
```

An exported empty value is different from an unset variable. GONDON preserves
spaces, equals signs, and newlines in values without shell interpolation.

## Variables managed by GONDON

GONDON sets some variables itself. Forwarding a managed name is rejected when
the container environment is created.

| Variables | Managed when |
| --- | --- |
| `HOME` | Always. The provider uses GONDON's persistent container home. |
| `ALL_PROXY`, `HTTP_PROXY`, `HTTPS_PROXY`, `NO_PROXY` | GONDON's network proxy is active. |
| `all_proxy`, `http_proxy`, `https_proxy`, `no_proxy` | GONDON's network proxy is active. |
| `GONDON_PROXY_CA_CERTIFICATE` | GONDON's network proxy is active. |
| `NODE_EXTRA_CA_CERTS`, `NODE_USE_ENV_PROXY` | GONDON's network proxy is active. |

The network proxy is active when a network policy or audit is configured.
For example, trying to forward `HOME` results in an error containing:

```text
environment variable "HOME" is managed by gondon
```

When GONDON's network proxy is inactive, custom proxy variables such as
`HTTPS_PROXY` can be forwarded through the provider's `env` list.

## Inheritance

An `env` list in the project configuration replaces the inherited list for that
provider. Include every variable name you want to keep. Use `env: []` to clear
that provider's inherited list.

See [global configuration and inheritance](./inheritance.md#replace-regular-lists)
for examples of list replacement.

## Forwarding versus path expansion

Forwarding variables and expanding paths serve different purposes:

| Configuration | When the host value is read | Result |
| --- | --- | --- |
| `providers.claude.env: [PROJECT_API_KEY]` | When starting Claude | Pass `PROJECT_API_KEY` and its value into the container. An empty value is allowed. |
| A mount `source: ${HOME}/.agents/skills` | When loading the configuration | Resolve a host path. The referenced variable must be set and nonempty. |

Using `${HOME}` in a mount source resolves the host path while loading the
configuration. The container still uses the `HOME` managed by GONDON.
See [mounts](./mounts.md#resolve-host-paths) for path expansion details.

## Inspect and validate configuration

Print the effective configuration with:

```sh
gondon config
gondon config --verbose
```

The provider `env` lists contain names only. The verbose report also shows
names when a list is overridden. Path substitutions are expanded in the
effective configuration output.

Run `gondon check` to validate the configuration and check Docker daemon
availability. For `env` lists, both `config` and `check` validate the names and
reject duplicates. Host values and conflicts with managed variables are checked
when the provider starts, so these commands can succeed even when a listed
variable is unset or managed by GONDON.
