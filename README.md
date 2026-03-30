<div align="center">

# Agentfile

**Dockerfile for AI agents.**

Define your agent's model, tools, memory, and system prompt in a single file. Run it anywhere.

```dockerfile
FROM claude-sonnet

SYSTEM "You are an expert software engineer."

TOOL ghcr.io/modelcontextprotocol/server-filesystem:latest  filesystem
TOOL ghcr.io/modelcontextprotocol/server-github:latest      github

MEMORY sqlite://./memory.db
```

```bash
agentfile run
```

That's it.

<br />

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Stars](https://img.shields.io/github/stars/DeveshB-1/agentfile?style=flat)](https://github.com/DeveshB-1/agentfile/stargazers)

</div>

---

## Why

Every AI agent project today is a mess of scattered config, hardcoded prompts, and manual setup steps. There's no standard way to define what an agent is.

Docker solved this for containers with a single `Dockerfile`. Agentfile does the same for AI agents.

- **Reproducible** — the same Agentfile produces the same agent every time
- **Portable** — runs on any machine with Docker or Podman
- **Versionable** — commit your Agentfile, track how your agent evolves
- **Shareable** — share your agent like you share a Dockerfile

---

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/DeveshB-1/agentfile/main/install.sh | sh
```

Or with Go:

```bash
go install github.com/DeveshB-1/agentfile/cmd/agentfile@latest
```

---

## Syntax

```dockerfile
# Base model
FROM claude-sonnet

# System prompt (single line)
SYSTEM "You are a helpful assistant."

# System prompt (multi-line)
SYSTEM """
You are an expert software engineer.
You write clean, idiomatic code.
You ask clarifying questions when requirements are unclear.
"""

# MCP tools — any container image
TOOL ghcr.io/modelcontextprotocol/server-filesystem:latest  filesystem
TOOL ghcr.io/modelcontextprotocol/server-github:latest      github
TOOL ghcr.io/modelcontextprotocol/server-brave-search:latest brave-search

# Memory backend
MEMORY sqlite://./memory.db

# Environment variables
ENV GITHUB_TOKEN=your_token
ENV BRAVE_API_KEY=your_key

# Metadata
LABEL name="my-agent"
LABEL version="1.0.0"

# Max conversation turns (0 = unlimited)
MAX_TURNS 20
```

---

## Commands

```bash
# scaffold a new Agentfile
agentfile init

# validate without running
agentfile validate

# run the agent (applies config to Claude Desktop)
agentfile run

# dry run — show what would be configured
agentfile run --dry-run

# run a specific file
agentfile run -f ./agents/coder/Agentfile

# inspect parsed config
agentfile inspect
```

---

## Examples

**Coding agent**
```dockerfile
FROM claude-sonnet
SYSTEM "You are an expert software engineer with access to files and GitHub."
TOOL ghcr.io/modelcontextprotocol/server-filesystem:latest filesystem
TOOL ghcr.io/modelcontextprotocol/server-github:latest     github
MEMORY sqlite://./memory.db
ENV GITHUB_TOKEN=your_token
```

**Research agent**
```dockerfile
FROM claude-sonnet
SYSTEM "Search the web, synthesize findings, save to memory."
TOOL ghcr.io/modelcontextprotocol/server-brave-search:latest brave-search
TOOL ghcr.io/modelcontextprotocol/server-filesystem:latest   filesystem
MEMORY sqlite://./research.db
MAX_TURNS 20
```

**Finance agent**
```dockerfile
FROM claude-sonnet
SYSTEM "You are a financial analyst with access to market data."
TOOL ghcr.io/deveshb-1/polymarket-mcp:latest polymarket
TOOL ghcr.io/modelcontextprotocol/server-brave-search:latest brave-search
ENV POLYMARKET_API_KEY=your_key
```

---

## How it works

`agentfile run` does three things:

1. Pulls each TOOL container image
2. Writes the MCP server entries to `claude_desktop_config.json`
3. Prompts you to restart Claude Desktop

Your agent is now live. Change the Agentfile, run again, restart — updated.

---

## Roadmap

- [ ] `agentfile push` — publish agents to a registry
- [ ] `agentfile pull username/agent-name` — pull a shared agent
- [ ] Multi-model support (Gemini, GPT-4o, local Ollama)
- [ ] `agentfile test` — run agent against test cases
- [ ] Web UI for browsing published agents

---

## Contributing

PRs welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).

---

<div align="center">
Made by <a href="https://github.com/DeveshB-1">DeveshB-1</a> · MIT License
</div>
