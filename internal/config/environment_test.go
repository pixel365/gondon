package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"
)

const (
	environmentFileName = ".env"
	envFileFirstKey     = "GONDON_TEST_ENV_FILE_FIRST"
	envFileSecondKey    = "GONDON_TEST_ENV_FILE_SECOND"
	envFileHostKey      = "GONDON_TEST_ENV_FILE_HOST"
	envFileFirstValue   = "file-first"
	envFileSecondValue  = "file-second"
	envFileHostValue    = "host-value"
	envFileDirectoryKey = "GONDON_TEST_ENV_FILE_DIRECTORY"
	providerEnvFileYAML = "providers:\n  claude:\n    env_file: %q\n"
)

func TestProviderEnvironmentSources(t *testing.T) {
	testCases := []struct {
		name    string
		names   []string
		host    map[string]string
		want    []string
		useFile bool
	}{
		{
			name: "host only", names: []string{envFileHostKey},
			host: map[string]string{envFileHostKey: envFileHostValue},
			want: []string{envFileHostKey + "=" + envFileHostValue},
		},
		{
			name: "file only", useFile: true,
			want: []string{envFileFirstKey + "=" + envFileFirstValue, envFileSecondKey + "=" + envFileSecondValue},
		},
		{
			name: "filtered file", useFile: true, names: []string{envFileSecondKey},
			want: []string{envFileSecondKey + "=" + envFileSecondValue},
		},
		{
			name: "host overrides file without importing other host names", useFile: true,
			host: map[string]string{envFileFirstKey: envFileHostValue, envFileHostKey: "unlisted"},
			want: []string{envFileFirstKey + "=" + envFileHostValue, envFileSecondKey + "=" + envFileSecondValue},
		},
		{
			name: "empty host value overrides file", useFile: true,
			host: map[string]string{envFileFirstKey: ""},
			want: []string{envFileFirstKey + "=", envFileSecondKey + "=" + envFileSecondValue},
		},
		{
			name: "filter includes host-only name", useFile: true, names: []string{envFileHostKey, envFileSecondKey},
			host: map[string]string{envFileHostKey: envFileHostValue},
			want: []string{envFileHostKey + "=" + envFileHostValue, envFileSecondKey + "=" + envFileSecondValue},
		},
		{name: "empty filter", useFile: true, names: []string{}},
		{name: "no sources", host: map[string]string{envFileHostKey: "unlisted"}},
		{
			name: "empty host value without file", names: []string{envFileHostKey},
			host: map[string]string{envFileHostKey: ""}, want: []string{envFileHostKey + "="},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			for _, name := range []string{envFileFirstKey, envFileSecondKey, envFileHostKey} {
				t.Setenv(name, "")
				require.NoError(t, os.Unsetenv(name))
			}
			for name, value := range testCase.host {
				t.Setenv(name, value)
			}
			configuration := ProviderConfig{Env: testCase.names}
			if testCase.useFile {
				configuration.EnvFile = filepath.Join(t.TempDir(), environmentFileName)
				contents := envFileFirstKey + "=" + envFileFirstValue + "\n" +
					envFileSecondKey + "=" + envFileSecondValue + "\n"
				require.NoError(t, os.WriteFile(configuration.EnvFile, []byte(contents), 0o600))
			}

			environment, err := configuration.Environment()

			require.NoError(t, err)
			assert.Equal(t, testCase.want, environment)
		})
	}
}

func TestProviderEnvironmentRejectsMissingVariable(t *testing.T) {
	t.Setenv(envFileHostKey, "")
	require.NoError(t, os.Unsetenv(envFileHostKey))
	filePath := filepath.Join(t.TempDir(), environmentFileName)
	require.NoError(t, os.WriteFile(filePath, nil, 0o600))
	configuration := ProviderConfig{EnvFile: filePath, Env: []string{envFileHostKey}}

	environment, err := configuration.Environment()

	require.EqualError(t, err, fmt.Sprintf("environment variable %q is not set", envFileHostKey))
	assert.Nil(t, environment)
}

func TestProviderEnvironmentRequiresConfiguredFileEvenWithEmptyFilter(t *testing.T) {
	configuration := ProviderConfig{EnvFile: filepath.Join(t.TempDir(), environmentFileName), Env: []string{}}

	environment, err := configuration.Environment()

	require.ErrorContains(t, err, "read env file")
	assert.Nil(t, environment)
}

func TestReadEnvFileSyntax(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), environmentFileName)
	contents := "\ufeff# Header\r\n\r\n" +
		"PLAIN = a=b # comment\r\n" +
		"export SINGLE = 'literal # ${NAME} $(id) \\n'\r\n" +
		"DOUBLE=\"line\\n\\\"quoted\\\"\\\\end\" # comment\r\n" +
		"EMPTY=\r\nCOMMENT= # comment\r\n" +
		"URL=https://example.com/#fragment\r\n"
	require.NoError(t, os.WriteFile(filePath, []byte(contents), 0o600))

	values, err := readEnvFile(filePath)

	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"PLAIN": "a=b", "SINGLE": "literal # ${NAME} $(id) \\n",
		"DOUBLE": "line\n\"quoted\"\\end", "EMPTY": "", "COMMENT": "",
		"URL": "https://example.com/#fragment",
	}, values)
}

func TestReadEnvFileEmptyAndLongValues(t *testing.T) {
	for _, value := range []string{"", strings.Repeat("x", 70000)} {
		t.Run(fmt.Sprintf("length %d", len(value)), func(t *testing.T) {
			filePath := filepath.Join(t.TempDir(), environmentFileName)
			require.NoError(t, os.WriteFile(filePath, []byte("VALUE="+value+"\n"), 0o600))

			values, err := readEnvFile(filePath)

			require.NoError(t, err)
			assert.Equal(t, value, values["VALUE"])
		})
	}
}

func TestReadEnvFileRejectsInvalidInputWithoutValues(t *testing.T) {
	testCases := []struct {
		name     string
		contents string
		want     string
	}{
		{name: "missing assignment", contents: "secret", want: "expected NAME=value"},
		{name: "invalid name", contents: "BAD-NAME=secret", want: "expected NAME=value"},
		{name: "duplicate", contents: "KEY=secret\nKEY=secret", want: "line 2: duplicate variable"},
		{name: "single quote", contents: "KEY='secret", want: "unterminated quoted value"},
		{name: "double quote", contents: "KEY=\"secret", want: "unterminated quoted value"},
		{name: "escape", contents: "KEY=\"secret\\q\"", want: "invalid double-quoted value"},
		{name: "trailing text", contents: "KEY=\"secret\" text", want: "unexpected characters after quoted value"},
		{name: "raw nul", contents: "KEY=secret\x00", want: "nul byte in value"},
		{name: "escaped nul", contents: "KEY=\"secret\\x00\"", want: "nul byte in value"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			filePath := filepath.Join(t.TempDir(), environmentFileName)
			require.NoError(t, os.WriteFile(filePath, []byte(testCase.contents), 0o600))

			values, err := readEnvFile(filePath)

			require.ErrorContains(t, err, testCase.want)
			require.ErrorContains(t, err, filePath)
			require.ErrorContains(t, err, "line ")
			assert.NotContains(t, err.Error(), "secret")
			assert.Nil(t, values)
		})
	}
}

func TestProviderConfigPreservesEnvironmentFilterInYAML(t *testing.T) {
	for _, names := range [][]string{nil, {}, {apiKeyEnvironment}} {
		t.Run(fmt.Sprintf("%#v", names), func(t *testing.T) {
			original := ProviderConfig{EnvFile: environmentFileName, Env: names}

			contents, err := yaml.Marshal(original)

			require.NoError(t, err)
			var restored ProviderConfig
			require.NoError(t, yaml.Unmarshal(contents, &restored))
			assert.Equal(t, original, restored)
			if names != nil && len(names) == 0 {
				assert.Contains(t, string(contents), "env: []")
			}
		})
	}
}

func TestLoadResolvesEnvFileWithoutReadingIt(t *testing.T) {
	for _, source := range []string{environmentFileName, "${" + envFileDirectoryKey + "}/" + environmentFileName} {
		t.Run(source, func(t *testing.T) {
			directory := t.TempDir()
			envDirectory := filepath.Join(directory, "secrets")
			t.Setenv(envFileDirectoryKey, envDirectory)
			contents := validConfigYAML + fmt.Sprintf(providerEnvFileYAML, source) + "    env: []\n"
			filePath := filepath.Join(directory, defaultYAMLFileName)
			require.NoError(t, os.WriteFile(filePath, []byte(contents), 0o600))

			configuration, err := Load(filePath)

			require.NoError(t, err)
			wantDirectory := directory
			if source != environmentFileName {
				wantDirectory = envDirectory
			}
			provider := configuration.Providers[testProviderName]
			assert.Equal(t, filepath.Join(wantDirectory, environmentFileName), provider.EnvFile)
			assert.Equal(t, []string{}, provider.Env)
		})
	}
}
