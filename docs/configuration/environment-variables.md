# Environment variables

Use `providers.<name>.env_file` to import a dotenv file, and `env` to choose
which variables to forward. Values are available to the provider and commands
it runs. Without a file, `env` selects variables from the host environment.

## Choose an import mode

| Configuration | Behavior |
| --- | --- |
| Only `env_file` | Import all variable names from the file, using host values when set. |
| `env_file` and a nonempty `env` list | Forward only the listed names, using the host environment first and the file as a fallback. |
| `env_file` and `env: []` | Forward no user variables. |
| Only `env` | Forward the listed names from the host environment. |
| Neither setting | Forward no user variables. |

GONDON still sets its own managed environment in every mode.

## Import a file

Add `env_file` to the provider's configuration:

```yaml
providers:
  claude:
    env_file: ./.env
```

For example, the file can contain:

```dotenv
PROJECT_API_KEY=example-token
PROJECT_API_URL=https://api.example.com
```

GONDON imports both names. For each name, a value already set on the host takes
precedence over the file, including an explicitly empty host value. Other host
variables are not automatically added in this mode.

The path is resolved from the directory of the configuration file that supplied
it and supports `${NAME}` expansion. The referenced path variable must be set
and nonempty. The file is opened on each launch of that provider. A missing,
unreadable, or malformed file causes an error, even with `env: []` or when host
values are available for every selected name.

GONDON does not search for `.env` files automatically. A file is used only when
selected with `env_file`.

## Configure variable names

Add an `env` list to filter names from the file and host environment:

```yaml
providers:
  claude:
    env_file: ./.env
    env:
      - PROJECT_API_KEY
      - PROJECT_API_URL
```

This example shows a section to add to a
[minimal project configuration](./index.md#minimal-project-configuration).
List variable names supported by your provider or project tools. Each name must
match `[A-Za-z_][A-Za-z0-9_]*` and appear only once in the provider's list.
Entries such as `KEY=value` or `${KEY}` are invalid.

Listed names may exist only on the host, only in the file, or in both. Omit
`env_file` to use only host values. To supply host values, export them in the
shell that starts GONDON:

```sh
export PROJECT_API_KEY='example-token'
export PROJECT_API_URL='https://api.example.com'
gondon claude
```

The names and values above are illustrative. Replace them with those required
by your provider or project tools.

Use `providers.codex.env` or `providers.opencode.env` for the other providers.
GONDON resolves values and reads the file only for the selected provider. Values
listed in other providers' `env` lists and their file contents are not read
for this launch. Path variables in `env_file` are expanded when loading the
configuration.

## Supported file syntax

The file supports one `NAME=value` assignment per line, blank lines, comments,
and an optional `export` prefix:

```dotenv
# A comment
PROJECT_MODE=development # An inline comment
PROJECT_LABEL='literal # text'
PROJECT_MESSAGE="first line\nsecond line"
export PROJECT_EMPTY=
```

Names follow the same rules as names in `env`; duplicate assignments are
rejected. Unquoted values are trimmed, and `#` starts an inline comment when
preceded by a space or tab, or when it begins the value. Quotes preserve spaces
and `#` characters. Single-quoted values are literal. Double-quoted values
support Go string escapes such as `\n`, `\r`, `\t`, `\"`, and `\\`.

UTF-8 BOM and CRLF line endings are supported. A value must fit on one physical
line; use `\n` in double quotes for an embedded newline. Nul bytes are rejected.
Variable references such as `${OTHER}` and command expressions such as
`$(command)` remain literal text and are never evaluated.

## Values are read at launch

GONDON reads the file and resolves each selected variable every time you start
the provider. Changing a forwarded value alone does not require rebuilding the
prepared image. Start a new session to use the updated value; an existing
session keeps the environment it received at startup.

GONDON passes the values to Docker as the container's runtime environment. It
does not write them into the GONDON configuration file or bake them into the
prepared image.

## Missing and empty values

| Value source | Behavior |
| --- | --- |
| Host variable is set | Forward the host value, including an empty string. |
| Host variable is unset, but the file defines it | Forward the file value, including an empty string. |
| A name in `env` is absent from both sources | Fail before connecting to Docker or starting the provider. |

For example, launching Claude with `PROJECT_API_KEY` listed but absent from both
sources produces:

```text
get environment for provider "claude": environment variable "PROJECT_API_KEY" is not set
```

An exported empty value is different from an unset variable. GONDON preserves
spaces, equals signs, and newlines in values without shell interpolation.

## Variables managed by GONDON

GONDON sets some variables itself. Forwarding a managed name from either source
is rejected when the container environment is created. This check applies to
the final selected set, so a file entry excluded by `env` is not forwarded.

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

The scalar `env_file` path is replaced by a local value and remains relative to
the configuration file that supplied it. Set `env_file: null` or `env_file: ""`
to clear an inherited file.

An `env` list in the project configuration replaces the inherited list for that
provider. Include every variable name you want to keep. A project that changes
only `env_file` still uses an inherited filter.

Omitting `env` keeps the inherited setting. Use `env: []` for an empty filter,
which forwards no user variables. Use `env: null` to remove an inherited filter;
with a file configured, this imports all names from the file.

See [global configuration and inheritance](./inheritance.md#replace-regular-lists)
for examples of list replacement.

## Forwarding versus path expansion

Forwarding variables and expanding paths serve different purposes:

| Configuration | When the host value is read | Result |
| --- | --- | --- |
| `providers.claude.env: [PROJECT_API_KEY]` | When starting Claude | Select a value from the host or configured file. An empty value is allowed. |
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

The provider `env` lists contain names only, and `env_file` contains its resolved
path. File contents are not read by these commands. The verbose report also
shows names or file paths when overridden. Path substitutions are expanded in
the effective configuration output.

An explicit `env: []` is preserved in the YAML output. Saving and loading that
output keeps the empty filter, rather than switching to full file import.

Run `gondon check` to validate the configuration and check Docker daemon
availability. For `env` lists, both `config` and `check` validate the names and
reject duplicates. File access, file contents, value availability, and conflicts
with managed variables are checked when the provider starts. These commands can
therefore succeed even when an environment file is missing or a selected
variable is unset or managed by GONDON.
