package config

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Environment resolves runtime values without modifying the host environment.
func (configuration ProviderConfig) Environment() ([]string, error) {
	var fileValues map[string]string
	if configuration.EnvFile != "" {
		var err error
		fileValues, err = readEnvFile(configuration.EnvFile)
		if err != nil {
			return nil, err
		}
	}
	names := configuration.Env
	if names == nil && configuration.EnvFile != "" {
		names = make([]string, 0, len(fileValues))
		for name := range fileValues {
			names = append(names, name)
		}
		sort.Strings(names)
	}
	var environment []string
	for _, name := range names {
		value, found := os.LookupEnv(name)
		if !found {
			value, found = fileValues[name]
		}
		if !found {
			return nil, fmt.Errorf("environment variable %q is not set", name)
		}
		environment = append(environment, name+"="+value)
	}

	return environment, nil
}

func readEnvFile(filePath string) (map[string]string, error) {
	// #nosec G304 -- The env file is explicitly selected in the provider configuration.
	contents, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read env file %q: %w", filePath, err)
	}
	values := make(map[string]string)
	lineNumber := 0
	for line := range strings.SplitSeq(strings.TrimPrefix(string(contents), "\ufeff"), "\n") {
		lineNumber++
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "export ") || strings.HasPrefix(line, "export\t") {
			line = strings.TrimSpace(line[len("export"):])
		}
		name, value, assigned := strings.Cut(line, "=")
		name = strings.TrimSpace(name)
		if !assigned || !isEnvironmentVariableName(name) {
			return nil, fmt.Errorf("parse env file %q line %d: expected NAME=value", filePath, lineNumber)
		}
		if _, exists := values[name]; exists {
			return nil, fmt.Errorf("parse env file %q line %d: duplicate variable %q", filePath, lineNumber, name)
		}
		parsed, err := parseEnvFileValue(strings.TrimSpace(value))
		if err != nil {
			return nil, fmt.Errorf("parse env file %q line %d: %w", filePath, lineNumber, err)
		}
		if strings.IndexByte(parsed, 0) >= 0 {
			return nil, fmt.Errorf("parse env file %q line %d: nul byte in value", filePath, lineNumber)
		}
		values[name] = parsed
	}

	return values, nil
}

func parseEnvFileValue(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	if value[0] == '\'' || value[0] == '"' {
		return parseQuotedEnvFileValue(value)
	}
	for index, character := range value {
		if character == '#' && (index == 0 || value[index-1] == ' ' || value[index-1] == '\t') {
			return strings.TrimSpace(value[:index]), nil
		}
	}

	return value, nil
}

func parseQuotedEnvFileValue(value string) (string, error) {
	for index := 1; index < len(value); index++ {
		if value[0] == '"' && value[index] == '\\' {
			index++

			continue
		}
		if value[index] != value[0] {
			continue
		}
		remaining := strings.TrimSpace(value[index+1:])
		if remaining != "" && !strings.HasPrefix(remaining, "#") {
			return "", errors.New("unexpected characters after quoted value")
		}
		if value[0] == '\'' {
			return value[1:index], nil
		}
		parsed, err := strconv.Unquote(value[:index+1])
		if err != nil {
			return "", errors.New("invalid double-quoted value")
		}

		return parsed, nil
	}

	return "", errors.New("unterminated quoted value")
}
