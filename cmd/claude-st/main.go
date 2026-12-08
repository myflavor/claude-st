// claude-st starts Claude Code with a provider configuration from ~/.claude-st.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"claude-st/internal/provider"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "claude-st <provider> [claude args...]",
	Short: "Start Claude CLI with a provider configuration",
	Long: `Start Claude CLI with a provider configuration.

<provider> is required and selects ~/.claude-st/<provider>.json, which is
passed to claude via --settings. Multiple providers can run side by side in
different terminals without overwriting ~/.claude/settings.json.

If ~/.claude-st/*.mcp.json files exist (including .mcp.json), each is passed
as --mcp-config so every provider gets the same global MCP servers
(session-scoped; does not write project .mcp.json). Files load in name order;
a later file wins when two define a server with the same name.

If ~/.claude-st/*.env files exist (including .env), each KEY=VALUE is exported
into the environment before launching claude. Files load in name order and a
later file wins for duplicate keys, but variables already set in the shell are
never overridden, so common settings like CLAUDE_CODE_NO_FLICKER=1 apply to
every provider without repeating them in each settings file.

If ~/.claude-st/AGENTS.md exists, it is passed via --append-system-prompt-file
so its instructions reach every provider session without being written into a
project file.

Short flags (parsed by claude-st):
  -S    Skip permissions (adds --dangerously-skip-permissions)
  -H    Show help

All other arguments are passed directly to claude.

Examples:
  claude-st minimax                  # Start with minimax provider
  claude-st minimax -S               # ...and skip permissions
  claude-st minimax --model opus     # Pass args to claude
  claude-st minimax -S -c            # Skip permissions + continue
  claude-st -S deepseek              # Flags may precede the provider`,
	DisableFlagParsing: true,
	Run:                run,
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fatal("%v\n", err)
	}
}

func run(cmd *cobra.Command, args []string) {
	var providerName string
	skipPermissions := false
	claudeArgs := make([]string, 0, len(args))

	// Parse our short flags; the first non-flag token is the provider.
	// Everything else is passed through to claude.
	for _, arg := range args {
		switch arg {
		case "-S":
			skipPermissions = true
		case "-H", "--help":
			// Only claim -H/--help before the provider; afterwards forward to claude.
			if providerName == "" {
				cmd.Help()
				return
			}
			claudeArgs = append(claudeArgs, arg)
		default:
			if providerName == "" && !strings.HasPrefix(arg, "-") {
				providerName = arg
				continue
			}
			claudeArgs = append(claudeArgs, arg)
		}
	}

	if providerName == "" {
		fatal("Error: provider is required\nUsage: claude-st <provider> [claude args...]\n")
	}

	settingsPath, err := provider.Resolve(providerName)
	if err != nil {
		fatal("Error: %v\n", err)
	}

	// Optional global MCP configs shared by all providers.
	mcpPaths, err := provider.MCPFiles()
	if err != nil {
		fatal("Error: %v\n", err)
	}

	// claude rejects two appended prompts; the user's flags win.
	var agentsMdPath string
	if !hasFlag(claudeArgs, "--append-system-prompt") &&
		!hasFlag(claudeArgs, "--append-system-prompt-file") {
		agentsMdPath = existingFile(provider.AgentsMdFile())
	}

	finalArgs := make([]string, 0, len(claudeArgs)+3+2*len(mcpPaths))
	finalArgs = append(finalArgs, "--settings", settingsPath)
	for _, path := range mcpPaths {
		finalArgs = append(finalArgs, "--mcp-config", path)
	}
	if agentsMdPath != "" {
		finalArgs = append(finalArgs, "--append-system-prompt-file", agentsMdPath)
	}
	if skipPermissions {
		finalArgs = append(finalArgs, "--dangerously-skip-permissions")
	}
	finalArgs = append(finalArgs, claudeArgs...)

	// LookPath handles .exe/.cmd/.bat resolution on Windows.
	claudeBin, err := exec.LookPath("claude")
	if err != nil {
		fatal("Error: claude command not found in PATH: %v\n", err)
	}

	fmt.Printf("Using settings: %s\n", settingsPath)
	if len(mcpPaths) > 0 {
		fmt.Printf("Using mcp: %s\n", firstWithRest(mcpPaths, ".mcp.json"))
	}
	if agentsMdPath != "" {
		fmt.Printf("Using prompt: %s\n", agentsMdPath)
	}

	envPaths, err := provider.EnvFiles()
	if err != nil {
		fatal("Error: %v\n", err)
	}
	if err := provider.LoadEnvFiles(envPaths); err != nil {
		fatal("Error: invalid env file: %v\n", err)
	}
	if len(envPaths) > 0 {
		fmt.Printf("Using env: %s\n", firstWithRest(envPaths, ".env"))
	}

	// launch replaces this process (Unix) or spawns a child (Windows); see launch_*.go.
	launch(claudeBin, finalArgs)
}

// firstWithRest keeps the startup output short when many files share a
// directory: show one path and only count the rest. preferredName is always
// the one shown when present, since it is the file users think of as the main
// config.
func firstWithRest(paths []string, preferredName string) string {
	first := paths[0]
	for _, path := range paths {
		if filepath.Base(path) == preferredName {
			first = path
			break
		}
	}
	if len(paths) == 1 {
		return first
	}
	return fmt.Sprintf("%s +%d", first, len(paths)-1)
}

func hasFlag(args []string, flag string) bool {
	for _, arg := range args {
		if arg == flag || strings.HasPrefix(arg, flag+"=") {
			return true
		}
	}
	return false
}

func existingFile(path string, err error) string {
	if err != nil {
		return ""
	}
	if _, err := os.Stat(path); err != nil {
		return ""
	}
	return path
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format, args...)
	os.Exit(1)
}
