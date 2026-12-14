# GONDON

Run coding agents in isolated, reproducible Docker project environments with
controlled mounts and observable HTTP(S) egress.

GONDON prepares a container for your project and runs Claude Code, Codex, or
OpenCode inside it. Your project configuration defines the base image,
additional tooling, mounts, and network settings.

## Getting started

Follow the [installation guide](./installation.md) to install GONDON and check
that Docker is available to your user.

From your project directory, create a configuration and start an agent:

```sh
gondon init
gondon check
gondon claude
```

Use `gondon codex` or `gondon opencode` to start another provider.

## Learn more

The documentation site is under development. For configuration details, commands,
and the security model, see the
[project README](https://github.com/pixel365/gondon#readme).

Report problems and suggest improvements in
[GitHub Issues](https://github.com/pixel365/gondon/issues).
