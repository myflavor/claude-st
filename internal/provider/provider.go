// Package provider resolves provider configuration paths under ~/.claude-st.
package provider

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const configDirName = ".claude-st"
const mcpFileSuffix = ".mcp.json"
const envFileSuffix = ".env"
const agentsMdFileName = "AGENTS.md"

// Dir returns the provider config directory.
func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, configDirName), nil
}

// File returns the path to a provider's settings file.
func File(name string) (string, error) {
	return fileInDir(name + ".json")
}

// Resolve returns the provider config path, erroring if it is not accessible.
func Resolve(name string) (string, error) {
	path, err := File(name)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("provider configuration not accessible: %s: %w", path, err)
	}
	return path, nil
}

// MCPFiles returns every global MCP config in lexical order. The suffix
// matches ".mcp.json" itself and any named fragments such as
// "github.mcp.json". Later files take precedence for servers with the same
// name.
func MCPFiles() ([]string, error) {
	return matchingFiles(mcpFileSuffix)
}

// EnvFiles returns every global env file in lexical order. The suffix matches
// ".env" itself and any named fragments such as "network.env". Later files
// take precedence for duplicate keys.
func EnvFiles() ([]string, error) {
	return matchingFiles(envFileSuffix)
}

// AgentsMdFile returns the path to the global instructions file.
func AgentsMdFile() (string, error) {
	return fileInDir(agentsMdFileName)
}

func fileInDir(name string) (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

func matchingFiles(suffix string) ([]string, error) {
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	return filesWithSuffix(dir, suffix)
}

func filesWithSuffix(dir, suffix string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), suffix) {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	return files, nil
}
