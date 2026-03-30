package parser

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Agentfile represents a parsed Agentfile definition.
type Agentfile struct {
	From    string            // base model: claude-sonnet, gpt-4o, llama3, etc.
	System  string            // system prompt
	Tools   []Tool            // MCP tools / functions
	Memory  string            // memory backend DSN
	Env     map[string]string // environment variables
	Labels  map[string]string // metadata labels
	Expose  []string          // ports to expose (for HTTP agents)
	Run     []string          // commands to run on startup
	MaxTurns int              // max conversation turns (0 = unlimited)
}

type Tool struct {
	Name    string // tool name / alias
	Source  string // path, image, or URL
	Command string // override command
}

// Parse reads an Agentfile from the given path.
func Parse(path string) (*Agentfile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}
	defer f.Close()

	af := &Agentfile{
		Env:    make(map[string]string),
		Labels: make(map[string]string),
	}

	scanner := bufio.NewScanner(f)
	var systemLines []string
	inSystem := false

	for scanner.Scan() {
		line := scanner.Text()

		// Skip comments and blank lines
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		// Multi-line SYSTEM block
		if inSystem {
			if trimmed == `"""` {
				inSystem = false
				af.System = strings.Join(systemLines, "\n")
				systemLines = nil
			} else {
				systemLines = append(systemLines, line)
			}
			continue
		}

		parts := strings.SplitN(trimmed, " ", 2)
		if len(parts) < 2 {
			continue
		}
		directive := strings.ToUpper(parts[0])
		value := strings.TrimSpace(parts[1])

		switch directive {
		case "FROM":
			af.From = value
		case "SYSTEM":
			if value == `"""` {
				inSystem = true
			} else {
				af.System = strings.Trim(value, `"`)
			}
		case "TOOL":
			t := parseTool(value)
			af.Tools = append(af.Tools, t)
		case "MEMORY":
			af.Memory = value
		case "ENV":
			k, v, _ := strings.Cut(value, "=")
			af.Env[strings.TrimSpace(k)] = strings.TrimSpace(v)
		case "LABEL":
			k, v, _ := strings.Cut(value, "=")
			af.Labels[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"`)
		case "EXPOSE":
			af.Expose = append(af.Expose, strings.Fields(value)...)
		case "RUN":
			af.Run = append(af.Run, value)
		case "MAX_TURNS":
			fmt.Sscanf(value, "%d", &af.MaxTurns)
		}
	}

	if af.From == "" {
		return nil, fmt.Errorf("Agentfile must have a FROM directive")
	}
	return af, scanner.Err()
}

func parseTool(value string) Tool {
	parts := strings.Fields(value)
	t := Tool{}
	if len(parts) >= 1 {
		t.Source = parts[0]
		t.Name = toolName(parts[0])
	}
	if len(parts) >= 2 {
		t.Name = parts[1]
	}
	return t
}

func toolName(source string) string {
	// ghcr.io/org/tool:tag -> tool
	// ./tools/fs.py -> fs
	parts := strings.Split(source, "/")
	last := parts[len(parts)-1]
	last = strings.Split(last, ":")[0]
	last = strings.TrimSuffix(last, ".py")
	last = strings.TrimSuffix(last, ".js")
	return last
}
