# task-api: a complete GONDON example

A small, runnable project demonstrating GONDON's core configuration
features: base-image selection, Dockerfile fragments, shared and
provider-specific mounts, dotenv environment forwarding, network policy, and
HTTP(S) audit. Every host path in the configuration is relative to this
directory, so you can run or copy the example anywhere.

## What the project is

`task-api` is a task tracker CLI backed by SQLite and written with the
Python standard library only. The prepared GONDON image already provides
`python3`, so the application needs no extra Python packages. Run these commands
from `examples/task-api/` with Python 3 available, or inside an agent session:

```sh
python3 src/app.py add "try gondon"
python3 src/app.py list
python3 src/app.py done 1
python3 src/test_app.py
```

The `EXAMPLE_TASKS_QUOTA` variable limits pending tasks; it demonstrates how
forwarded environment values reach the agent's commands. Direct Python launches
outside GONDON read the shell environment, so `config/agent.env` is used only
when a provider is started through GONDON.

## What this example demonstrates

| Feature | Where to look |
| --- | --- |
| Base image selection (`image`) | `.gondon.yaml` |
| Shared Dockerfile fragments (`prepare.dockerfiles`) | `.gondon.yaml`, `docker/tools.Dockerfile` |
| Provider fragments (`providers.<name>.dockerfiles`) | `.gondon.yaml`, `docker/claude.Dockerfile` |
| Shared mounts (`mounts`) | `.gondon.yaml`, `docs/` |
| Provider mounts (instructions, OpenCode config) | `.gondon.yaml`, `instructions/`, `config/opencode.json` |
| Dotenv import and name filter (`env_file`, `env`) | `.gondon.yaml`, `config/agent.env` |
| Network policy (`network.policy`, provider `network`) | `.gondon.network.yaml` |
| HTTP(S) audit with redaction and retention (`network.audit`) | `.gondon.network.yaml` |
| Selecting another file with `--config` | the network commands below |
| Discovering hostnames with `gondon network learn` | the network commands below |

## Layout

```text
examples/task-api/
├── .gondon.yaml            # everyday configuration, adds no network controls
├── .gondon.network.yaml    # same project + policy + audit, use with --config
├── .gitignore              # local logs, SQLite files, and Python bytecode
├── docker/                 # Dockerfile fragments (shared and provider)
├── instructions/           # CLAUDE.md / AGENTS.md mounted for the agent
├── config/
│   ├── agent.env           # fake dotenv values forwarded to the container
│   └── opencode.json       # external OpenCode configuration mount
├── src/                    # the example application and its tests
├── docs/architecture.md    # mounted read-only at /gondon/docs
└── logs/                   # audit run logs, created and gitignored
```

## Try the everyday configuration

Requires the `gondon` binary and a reachable Docker daemon. Provider sign-in
is only needed when you start a provider; `check`, `config`, and `prepare`
work without it.

```sh
cd examples/task-api

gondon check            # validate the configuration and the Docker daemon
gondon config           # print effective settings with resolved paths
gondon prepare claude   # build the prepared image without starting the agent
gondon claude           # or codex, or opencode
```

Both configurations inherit your optional global GONDON defaults. Inherited
mounts, fragments, and network settings can still apply to this example. Use
`gondon config --verbose` to inspect the effective settings.

Inside a session, try the suggested tasks from `docs/architecture.md`, for
example: *Read docs/architecture.md and add a priority column with tests.*

## Try the network configuration

The network file is a complete standalone project configuration; select it
with the global `--config` flag. It is not merged with `.gondon.yaml`; keep
common project settings aligned in both files when editing the example:

```sh
gondon --config .gondon.network.yaml check
gondon --config .gondon.network.yaml claude
```

Notes:

- `default: deny` blocks all proxied HTTP(S)/WebSocket egress except the
  allow rules. The provider allowlists are illustrative starting points;
  sign-in, API calls, or a custom gateway may require additional hostnames.
  The policy applies to traffic handled by the proxy, rather than all network
  protocols.
- To discover what your provider actually contacts, run:

  ```sh
  gondon --config .gondon.network.yaml network learn claude
  ```

  It ignores the policy while observing, then prints a suggested provider
  allowlist snippet. Merge what you need into `.gondon.network.yaml`; GONDON
  never edits the file itself.
- Audited runs create timestamped subdirectories under `./logs` with
  `flows.mitm`, `flows.har`, and `proxy.log`. The first audited or
  policy-controlled run also pulls GONDON's pinned mitmproxy image. `redact`
  replaces only the configured request-header and query-parameter values
  before flows are saved; request bodies and response data are retained.
  `retention` prunes old runs when a new audit starts.

## Editing the example

- After any change, run `gondon check` here; it validates the configuration,
  mount sources, and fragments without building images.
- `gondon config --verbose` shows what a project file overrides in your own
  global configuration, if present.
- Changing a base-image setting or a Dockerfile fragment produces a new
  prepared image on the next launch; mount and environment changes apply at
  container start without a rebuild.
