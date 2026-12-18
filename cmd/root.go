package cmd

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/pixel365/gondon/cmd/internal/cache"
	"github.com/pixel365/gondon/cmd/internal/check"
	"github.com/pixel365/gondon/cmd/internal/commandconfig"
	"github.com/pixel365/gondon/cmd/internal/configcommand"
	"github.com/pixel365/gondon/cmd/internal/initcommand"
	"github.com/pixel365/gondon/cmd/internal/networklearn"
	"github.com/pixel365/gondon/cmd/internal/prepare"
	"github.com/pixel365/gondon/cmd/internal/run"
	"github.com/pixel365/gondon/cmd/internal/version"
	"github.com/pixel365/gondon/internal/config"
	"github.com/pixel365/gondon/internal/docker"
	"github.com/pixel365/gondon/internal/provider"
	"github.com/pixel365/gondon/internal/provider/claude"
	"github.com/pixel365/gondon/internal/provider/codex"
	"github.com/pixel365/gondon/internal/provider/opencode"
)

type dockerClient interface {
	cache.DockerClient
	check.DockerClient
	prepare.DockerClient
	run.DockerClient
}

type dockerClientFunc func() (dockerClient, error)

const (
	gettingStartedGroup       = "getting-started"
	providerEnvironmentsGroup = "provider-environments"
	networkGroup              = "network"
	providersGroup            = "providers"
	informationGroup          = "information"
)

func NewRootCommand() *cobra.Command {
	return newRootCommand(newDockerClient)
}

func newRootCommand(newDockerClient dockerClientFunc) *cobra.Command {
	var configFile string
	providers := mustProviderRegistry()

	cmd := &cobra.Command{
		TraverseChildren: true,
		Use:              "gondon",
		Short:            "Run coding agents in isolated project environments",
		Long: "GONDON prepares reproducible Docker environments for coding agents. It mounts the " +
			"current project into an isolated container and can control mounts, network access, " +
			"and provider state.",
		Example: "  gondon init\n" +
			"  gondon check --verbose\n" +
			"  gondon claude\n" +
			"  gondon --config /path/to/.gondon.yaml codex",
	}
	cmd.AddGroup(
		&cobra.Group{ID: gettingStartedGroup, Title: "Getting started:"},
		&cobra.Group{ID: providerEnvironmentsGroup, Title: "Provider environments:"},
		&cobra.Group{ID: networkGroup, Title: "Network access:"},
		&cobra.Group{ID: providersGroup, Title: "Providers:"},
		&cobra.Group{ID: informationGroup, Title: "Information:"},
	)

	cmd.PersistentFlags().StringVar(
		&configFile,
		"config",
		"",
		"Path to the configuration file",
	)
	cmd.Flags().StringArray("worktree", nil, "Create a worktree (use --worktree=NAME for a named task)")
	cmd.Flags().Lookup("worktree").NoOptDefVal = run.AutoName
	cmd.Flags().StringArray("resume-worktree", nil, "Resume an existing task by name")
	cmd.Args = func(c *cobra.Command, args []string) error {
		if len(args) > 0 {
			return fmt.Errorf("unknown command %q; for named worktrees use --worktree=NAME PROVIDER", args[0])
		}
		return nil
	}
	cmd.RunE = func(c *cobra.Command, args []string) error { return c.Help() }
	cmd.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
		if _, err := providers.Lookup(
			cmd.Name(),
		); err != nil &&
			(cmd.Root().Flags().Changed("worktree") || cmd.Root().Flags().Changed("resume-worktree")) {
			return fmt.Errorf("worktree flags require a provider; use --worktree=NAME PROVIDER")
		}
		if (cmd.Parent() != nil && cmd.Parent().Name() == "worktree") || cmd == cmd.Root() {
			return nil
		}
		switch cmd.Name() {
		case "init", "check", "config":
			return nil
		}
		if _, err := providers.Lookup(cmd.Name()); err == nil {
			return nil
		}

		_, err := commandconfig.Load(cmd, providers)
		if errors.Is(err, config.ErrNotFound) {
			return nil
		}

		return err
	}

	wt := worktreeCommand(newDockerClient)
	wt.GroupID = providerEnvironmentsGroup
	cmd.AddCommand(wt)
	initCommand := initcommand.NewInitCommand()
	initCommand.GroupID = gettingStartedGroup

	checkCommand := check.NewCheckCommand(func() (check.DockerClient, error) {
		return newDockerClient()
	}, providers)
	checkCommand.GroupID = gettingStartedGroup

	prepareCommand := prepare.NewPrepareCommand(func() (prepare.DockerClient, error) {
		return newDockerClient()
	}, providers)
	prepareCommand.GroupID = providerEnvironmentsGroup

	cacheCommand := cache.NewCacheCommand(func() (cache.DockerClient, error) {
		return newDockerClient()
	}, providers)
	cacheCommand.GroupID = providerEnvironmentsGroup

	networkCommand := networklearn.NewNetworkCommand(func() (run.DockerClient, error) {
		return newDockerClient()
	}, providers)
	networkCommand.GroupID = networkGroup

	versionCommand := version.NewVersionCommand()
	versionCommand.GroupID = informationGroup

	configCommand := configcommand.NewConfigCommand(providers)
	configCommand.GroupID = informationGroup

	cmd.AddCommand(
		initCommand,
		prepareCommand,
		versionCommand,
		configCommand,
		checkCommand,
		cacheCommand,
		networkCommand,
	)
	for _, registeredProvider := range providers.All() {
		providerCommand := run.NewProviderCommand(func() (run.DockerClient, error) {
			return newDockerClient()
		}, registeredProvider, providers)
		providerCommand.GroupID = providersGroup
		cmd.AddCommand(providerCommand)
	}

	return cmd
}

func newDockerClient() (dockerClient, error) {
	return docker.NewClient()
}

func mustProviderRegistry() *provider.Registry {
	providers := provider.NewRegistry()
	if err := providers.Register(claude.New()); err != nil {
		panic(err)
	}
	if err := providers.Register(codex.New()); err != nil {
		panic(err)
	}
	if err := providers.Register(opencode.New()); err != nil {
		panic(err)
	}

	return providers
}
