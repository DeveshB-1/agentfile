package main

import (
	"fmt"
	"os"

	"github.com/DeveshB-1/agentfile/internal/parser"
	"github.com/DeveshB-1/agentfile/internal/registry"
	"github.com/DeveshB-1/agentfile/internal/runtime"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{
		Use:   "agentfile",
		Short: "Define and run AI agents as code",
		Long:  "agentfile — Dockerfile for AI agents. Define tools, memory, and prompts in a single file.",
	}

	root.AddCommand(
		runCmd(),
		validateCmd(),
		initCmd(),
		inspectCmd(),
		pushCmd(),
		pullCmd(),
		searchCmd(),
	)

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func runCmd() *cobra.Command {
	var file string
	var dryRun bool
	var name string

	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run an agent from an Agentfile",
		RunE: func(cmd *cobra.Command, args []string) error {
			af, err := parser.Parse(file)
			if err != nil {
				return err
			}

			issues := runtime.Validate(af)
			for _, issue := range issues {
				color.Yellow("warn: %s", issue)
			}

			color.Cyan("Starting agent...")
			return runtime.Run(af, runtime.RunOptions{DryRun: dryRun, Name: name})
		},
	}

	cmd.Flags().StringVarP(&file, "file", "f", "Agentfile", "path to Agentfile")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print config without applying")
	cmd.Flags().StringVar(&name, "name", "", "agent name override")
	return cmd
}

func validateCmd() *cobra.Command {
	var file string

	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate an Agentfile without running it",
		RunE: func(cmd *cobra.Command, args []string) error {
			af, err := parser.Parse(file)
			if err != nil {
				color.Red("Parse error: %v", err)
				return err
			}

			issues := runtime.Validate(af)
			if len(issues) == 0 {
				color.Green("Agentfile is valid.")
				printSummary(af)
				return nil
			}

			for _, issue := range issues {
				color.Yellow("  warn: %s", issue)
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&file, "file", "f", "Agentfile", "path to Agentfile")
	return cmd
}

func initCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Generate a starter Agentfile in the current directory",
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := os.Stat("Agentfile"); err == nil {
				return fmt.Errorf("Agentfile already exists")
			}
			return os.WriteFile("Agentfile", []byte(starterAgentfile), 0644)
		},
	}
}

func inspectCmd() *cobra.Command {
	var file string

	cmd := &cobra.Command{
		Use:   "inspect",
		Short: "Show parsed Agentfile details",
		RunE: func(cmd *cobra.Command, args []string) error {
			af, err := parser.Parse(file)
			if err != nil {
				return err
			}
			printSummary(af)
			return nil
		},
	}

	cmd.Flags().StringVarP(&file, "file", "f", "Agentfile", "path to Agentfile")
	return cmd
}

func printSummary(af *parser.Agentfile) {
	fmt.Printf("\n  FROM    %s\n", af.From)
	if af.System != "" {
		preview := af.System
		if len(preview) > 60 {
			preview = preview[:60] + "..."
		}
		fmt.Printf("  SYSTEM  %q\n", preview)
	}
	for _, t := range af.Tools {
		fmt.Printf("  TOOL    %s  (%s)\n", t.Name, t.Source)
	}
	if af.Memory != "" {
		fmt.Printf("  MEMORY  %s\n", af.Memory)
	}
	if af.MaxTurns > 0 {
		fmt.Printf("  MAX_TURNS %d\n", af.MaxTurns)
	}
	fmt.Println()
}

func pushCmd() *cobra.Command {
	var file string
	var name string
	var description string

	cmd := &cobra.Command{
		Use:   "push",
		Short: "Publish an agent to GitHub (github.com/<you>/<name>)",
		RunE: func(cmd *cobra.Command, args []string) error {
			af, err := parser.Parse(file)
			if err != nil {
				return err
			}

			// Derive repo name from label or flag
			repoName := name
			if repoName == "" {
				repoName = af.Labels["name"]
			}
			if repoName == "" {
				return fmt.Errorf("specify a name with --name or add LABEL name=... to your Agentfile")
			}

			desc := description
			if desc == "" {
				desc = fmt.Sprintf("AI agent — powered by %s", af.From)
			}

			client, err := registry.NewClient()
			if err != nil {
				return err
			}

			color.Cyan("Publishing %s...", repoName)
			repoURL, err := client.Push(file, repoName, desc)
			if err != nil {
				return err
			}
			color.Green("Published: %s", repoURL)
			fmt.Printf("\nShare it:\n  agentfile pull %s\n\n", repoURL[len("https://github.com/"):])
			return nil
		},
	}

	cmd.Flags().StringVarP(&file, "file", "f", "Agentfile", "path to Agentfile")
	cmd.Flags().StringVar(&name, "name", "", "repo name (default: LABEL name)")
	cmd.Flags().StringVar(&description, "description", "", "repo description")
	return cmd
}

func pullCmd() *cobra.Command {
	var outFile string
	var run bool

	cmd := &cobra.Command{
		Use:   "pull <username/agent-name>",
		Short: "Download an agent from GitHub and optionally run it",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := registry.NewClient()
			if err != nil {
				return err
			}

			color.Cyan("Pulling %s...", args[0])
			data, err := client.Pull(args[0])
			if err != nil {
				return err
			}

			if err := os.WriteFile(outFile, data, 0644); err != nil {
				return fmt.Errorf("writing %s: %w", outFile, err)
			}
			color.Green("Saved to %s", outFile)

			if run {
				af, err := parser.Parse(outFile)
				if err != nil {
					return err
				}
				color.Cyan("Starting agent...")
				return runtime.Run(af, runtime.RunOptions{})
			}
			fmt.Printf("\nRun it:\n  agentfile run -f %s\n\n", outFile)
			return nil
		},
	}

	cmd.Flags().StringVarP(&outFile, "output", "o", "Agentfile", "where to save the pulled Agentfile")
	cmd.Flags().BoolVar(&run, "run", false, "run immediately after pulling")
	return cmd
}

func searchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search published agents on GitHub",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := registry.NewClient()
			if err != nil {
				return err
			}

			results, err := client.Search(args[0])
			if err != nil {
				return err
			}
			if len(results) == 0 {
				fmt.Println("No agents found.")
				return nil
			}

			fmt.Printf("\n  %-35s %-45s %s\n", "AGENT", "DESCRIPTION", "STARS")
			fmt.Printf("  %-35s %-45s %s\n", "-----", "-----------", "-----")
			for _, r := range results {
				desc := r.Description
				if len(desc) > 43 {
					desc = desc[:40] + "..."
				}
				fmt.Printf("  %-35s %-45s %d\n", r.FullName, desc, r.Stars)
			}
			fmt.Println()
			fmt.Println("  Pull any agent:")
			fmt.Printf("  agentfile pull %s\n\n", results[0].FullName)
			return nil
		},
	}

	return cmd
}

const starterAgentfile = `# Agentfile — define your AI agent as code
# Run with: agentfile run

FROM claude-sonnet

SYSTEM "You are a helpful assistant with access to files and the web."

TOOL ghcr.io/modelcontextprotocol/server-filesystem:latest filesystem
TOOL ghcr.io/modelcontextprotocol/server-brave-search:latest brave-search

ENV BRAVE_API_KEY=your_key_here

LABEL name="my-agent"
LABEL version="0.1.0"
`
