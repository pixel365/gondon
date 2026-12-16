# GONDON

Run coding agents in isolated, reproducible Docker project environments with
controlled mounts and observable HTTP(S) egress.

GONDON prepares a container for your project and runs Claude Code, Codex, or
OpenCode inside it. Your project configuration defines the base image,
additional tooling, mounts, and network settings.

## Getting started

1. Follow the [installation guide](./installation.md) to install GONDON and check
   that Docker is available to your user.
2. Follow the [quick start](./quick-start.md) to configure your project and run
   your first agent session.

For a ready-to-run project, try the
[task-api example](https://github.com/pixel365/gondon/tree/main/examples/task-api).
It includes Dockerfile fragments, shared and provider-specific mounts,
environment variables, and a separate configuration for network policy and audit.

## Learn more

Read the [configuration overview](./configuration/index.md) to learn how to
select a configuration file, inspect effective settings, and validate changes.

Read the [images and tooling overview](./images/index.md) to choose a base image,
see the built-in tools, and prepare an environment before starting an agent.

Use [network policy](./networking/policy.md) to control proxied destinations,
[network audit](./networking/audit.md) to inspect traffic, and
[destination discovery](./networking/discover-destinations.md) to build an
allowlist from an observed session.

The documentation site is under development. For detailed configuration examples,
the command reference, and the security model, see the
[project README](https://github.com/pixel365/gondon#readme).

Report problems and suggest improvements in
[GitHub Issues](https://github.com/pixel365/gondon/issues).
