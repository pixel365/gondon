package config

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadRejectsUnknownFields(t *testing.T) {
	testCases := []struct {
		name     string
		contents string
		field    string
	}{
		{name: "root", contents: "imgae: null\n", field: "imgae"},
		{
			name: imageConfigField, contents: strings.Replace(validConfigYAML, "  tag: latest", "  taag: latest", 1),
			field: "image.taag",
		},
		{name: "prepare", contents: "prepare: {dockerfile: []}\n", field: "prepare.dockerfile"},
		{
			name: "mount", contents: "mounts: [{source: docs, target: /gondon/docs, read_ony: true}]\n",
			field: "mounts[0].read_ony",
		},
		{
			name: "provider", contents: "providers: {claude: {env_flie: .env}}\n",
			field: "providers.claude.env_flie",
		},
		{
			name: "provider mount", field: "providers.claude.mounts[0].read_ony",
			contents: "providers:\n  claude:\n    mounts:\n" +
				"      - {source: docs, target: /gondon/docs, read_ony: false}\n",
		},
		{
			name: "provider network", contents: "providers: {claude: {network: {default: allow}}}\n",
			field: "providers.claude.network.default",
		},
		{name: "network", contents: "network: {polciy: {}}\n", field: "network.polciy"},
		{name: "policy", contents: "network: {policy: {defaut: deny}}\n", field: "network.policy.defaut"},
		{
			name: "audit", contents: "network: {audit: {log_directroy: logs}}\n",
			field: "network.audit.log_directroy",
		},
		{
			name: "retention", contents: "network: {audit: {retention: {max_run: 10}}}\n",
			field: "network.audit.retention.max_run",
		},
		{
			name: "redaction", contents: "network: {audit: {redact: {header: [Authorization]}}}\n",
			field: "network.audit.redact.header",
		},
		{
			name: "merge key", field: "network.audit.dockerfiles",
			contents: "prepare: &shared {dockerfiles: []}\nnetwork:\n  audit:\n    <<: *shared\n",
		},
	}
	for _, layer := range []string{"standalone", "global", "local"} {
		for _, testCase := range testCases {
			t.Run(layer+"/"+testCase.name, func(t *testing.T) {
				globalPath, localPath := configLayerPaths(t)
				contents := testCase.contents
				if testCase.name != imageConfigField {
					contents = validConfigYAML + contents
				}
				errorPath := localPath
				switch layer {
				case "global":
					writeConfigLayer(t, globalPath, contents)
					writeConfigLayer(t, localPath, validConfigYAML)
					errorPath = globalPath
				case "local":
					writeConfigLayer(t, globalPath, validConfigYAML)
					writeConfigLayer(t, localPath, contents)
				default:
					writeConfigLayer(t, localPath, contents)
				}

				load := LoadWithGlobal
				if layer == "standalone" {
					load = Load
				}
				configuration, err := load(localPath)

				require.ErrorContains(t, err, "unknown config field \""+testCase.field+"\"")
				require.ErrorContains(t, err, errorPath)
				require.ErrorContains(t, err, "line ")
				require.ErrorContains(t, err, "column ")
				assert.Equal(t, Config{}, configuration)
			})
		}
	}
}

func TestLoadWithGlobalRejectsUnknownFieldsBeforeOverrides(t *testing.T) {
	globalPath, localPath := configLayerPaths(t)
	writeConfigLayer(t, globalPath, "providers: {claude: {env_flie: .env}}\n")
	writeConfigLayer(t, localPath, validConfigYAML+"providers: {claude: null}\n")

	_, _, err := LoadWithGlobalReport(localPath)

	require.ErrorContains(t, err, "providers.claude.env_flie")
	require.ErrorContains(t, err, globalPath)
}

func TestLoadWithGlobalAllowsOverriddenInvalidTypes(t *testing.T) {
	globalPath, localPath := configLayerPaths(t)
	writeConfigLayer(t, globalPath, "mounts: wrong\nprepare: {dockerfiles: false}\n")
	writeConfigLayer(t, localPath, validConfigYAML+"mounts: null\nprepare: null\n")

	configuration, err := LoadWithGlobal(localPath)

	require.NoError(t, err)
	assert.Equal(t, validConfig, configuration)
}

func TestLoadSupportsAliasesAndMergeKeys(t *testing.T) {
	_, localPath := configLayerPaths(t)
	writeConfigLayer(t, localPath, validConfigYAML+`prepare: &shared
  dockerfiles: []
providers:
  claude: &defaults
    env: [API_KEY]
  codex: *defaults
  opencode:
    <<: [*defaults, *shared]
    env: []
network:
  policy: null
  audit: null
`)

	configuration, err := Load(localPath)

	require.NoError(t, err)
	assert.Equal(t, []string{apiKeyEnvironment}, configuration.Providers[testProviderName].Env)
	assert.Equal(t, []string{apiKeyEnvironment}, configuration.Providers[otherProviderName].Env)
	assert.Equal(t, []string{}, configuration.Providers[thirdProviderName].Env)
	assert.Empty(t, configuration.Providers[thirdProviderName].Dockerfiles)
	assert.Nil(t, configuration.Network.Policy)
	assert.Nil(t, configuration.Network.Audit)
}

func TestLoadRejectsInvalidAliasesAndDuplicateKeys(t *testing.T) {
	for _, contents := range []string{
		"providers: &recursive {<<: *recursive}\n",
		"providers: {claude: *missing}\n",
		"providers: {claude: {env: [], env: []}}\n",
	} {
		t.Run(contents, func(t *testing.T) {
			globalPath, localPath := configLayerPaths(t)
			writeConfigLayer(t, localPath, validConfigYAML+contents)
			for _, load := range []func(string) (Config, error){Load, LoadWithGlobal} {
				configuration, err := load(localPath)

				require.ErrorContains(t, err, "parse config file")
				assert.Equal(t, Config{}, configuration)
			}
			writeConfigLayer(t, globalPath, contents)
			writeConfigLayer(t, localPath, validConfigYAML)

			configuration, err := LoadWithGlobal(localPath)

			require.ErrorContains(t, err, "parse config file")
			assert.Equal(t, Config{}, configuration)
		})
	}
}
