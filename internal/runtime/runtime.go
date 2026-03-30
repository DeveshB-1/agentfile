package runtime

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/DeveshB-1/agentfile/internal/parser"
)

// ClaudeConfig mirrors the Claude Desktop config schema.
type ClaudeConfig struct {
	MCPServers map[string]MCPEntry `json:"mcpServers"`
}

type MCPEntry struct {
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env,omitempty"`
}

// Run starts an agent defined by an Agentfile.
func Run(af *parser.Agentfile, opts RunOptions) error {
	fmt.Printf("  model   : %s\n", af.From)
	fmt.Printf("  tools   : %d\n", len(af.Tools))
	if af.Memory != "" {
		fmt.Printf("  memory  : %s\n", af.Memory)
	}
	fmt.Println()

	// Pull tool containers
	for _, tool := range af.Tools {
		if isContainerImage(tool.Source) {
			fmt.Printf("Pulling tool %s...\n", tool.Name)
			cmd := exec.Command(containerRuntime(), "pull", tool.Source)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("pulling %s: %w", tool.Source, err)
			}
		}
	}

	// Write Claude Desktop config
	if !opts.DryRun {
		if err := writeClaudeConfig(af); err != nil {
			return fmt.Errorf("writing Claude config: %w", err)
		}
		fmt.Println("Claude Desktop config updated.")
		fmt.Println("Restart Claude Desktop to apply changes.")
	} else {
		fmt.Println("Dry run — no config written.")
		printConfig(af)
	}
	return nil
}

// Validate checks an Agentfile for common errors without running anything.
func Validate(af *parser.Agentfile) []string {
	var issues []string
	if af.From == "" {
		issues = append(issues, "missing FROM directive")
	}
	if af.System == "" {
		issues = append(issues, "no SYSTEM prompt defined — agent may behave unpredictably")
	}
	if len(af.Tools) == 0 {
		issues = append(issues, "no TOOLs defined — agent cannot take actions")
	}
	return issues
}

type RunOptions struct {
	DryRun bool
	Name   string
}

func writeClaudeConfig(af *parser.Agentfile) error {
	path := claudeConfigPath()
	cfg := &ClaudeConfig{MCPServers: map[string]MCPEntry{}}
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, cfg)
	}
	if cfg.MCPServers == nil {
		cfg.MCPServers = map[string]MCPEntry{}
	}

	rt := containerRuntime()
	for _, tool := range af.Tools {
		if isContainerImage(tool.Source) {
			args := []string{"run", "--rm", "-i"}
			// pass through env
			for k, v := range af.Env {
				args = append(args, "-e", k+"="+v)
			}
			args = append(args, tool.Source)
			cfg.MCPServers[tool.Name] = MCPEntry{
				Command: rt,
				Args:    args,
			}
		}
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func printConfig(af *parser.Agentfile) {
	fmt.Println("\nGenerated Claude config:")
	fmt.Println("  mcpServers:")
	rt := containerRuntime()
	for _, tool := range af.Tools {
		if isContainerImage(tool.Source) {
			fmt.Printf("    %s:\n", tool.Name)
			fmt.Printf("      command: %s run --rm -i %s\n", rt, tool.Source)
		}
	}
}

func isContainerImage(source string) bool {
	return !strings.HasPrefix(source, "./") &&
		!strings.HasPrefix(source, "/") &&
		!strings.HasSuffix(source, ".py") &&
		!strings.HasSuffix(source, ".js")
}

func containerRuntime() string {
	if _, err := exec.LookPath("docker"); err == nil {
		return "docker"
	}
	return "podman"
}

func claudeConfigPath() string {
	home := os.Getenv("HOME")
	switch {
	case fileExists("/Applications/Claude.app"):
		return filepath.Join(home, "Library", "Application Support", "Claude", "claude_desktop_config.json")
	default:
		return filepath.Join(home, ".config", "Claude", "claude_desktop_config.json")
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
