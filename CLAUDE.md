# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`dev-resume-mcp-server` is an MCP (Model Context Protocol) server written in **Go** that serves Debapriya Das's developer resume data to AI assistants. It exposes tools, resources, and prompts via the official `github.com/modelcontextprotocol/go-sdk`.

## Language & Tooling

- **Language**: Go 1.23+
- **SDK**: `github.com/modelcontextprotocol/go-sdk v1.4.0`
- **Transports**: stdio (local), SSE (HTTP/SSE), streamable HTTP

## Commands

```bash
# Build
make build          # compiles to ./bin/dev-resume-mcp-server

# Test
make test           # go test -race ./...

# Lint
make lint           # golangci-lint run ./...

# Format
make fmt            # gofmt -w .

# Run (stdio transport — for Claude Desktop)
make run-stdio

# Run (HTTP transport)
make run-http       # listens on :8080

# Run (SSE transport)
make run-sse        # listens on :8080

# Docker
make docker-build
```

## Project Structure

```
cmd/server/main.go              # CLI entry point, transport selection
internal/
  models/resume.go              # Resume structs
  data/resume_data.go           # Static resume data
  server/server.go              # Server factory
  tools/tools.go                # 8 MCP tool handlers
  resources/resources.go        # MCP resource handlers
  prompts/prompts.go            # 4 MCP prompt handlers
  search/search.go              # Full-text search
```

## MCP Capabilities

### Tools
- `get_resume` — full resume as JSON
- `get_experience` — work history (optional company filter)
- `get_skills` — technical skills (optional category filter)
- `get_education` — education details
- `get_projects` — projects (optional name/status filter)
- `get_summary` — professional summary
- `get_contact_info` — personal/contact info
- `search_resume` — full-text search across all sections

### Resources
- `resume://full` — complete resume as JSON
- `resume://sections/{section}` — individual sections (experience, skills, education, projects, summary, contact, opensource, certifications, interests, awards)

### Prompts
- `cover_letter` — tailored cover letter (args: job_description, company_name)
- `tailor_resume` — resume tailored for a role (arg: job_description)
- `summarize_for_role` — role-specific summary (arg: role)
- `interview_prep` — talking points + STAR examples (args: company, role)

## Connecting to Claude Desktop (stdio)

Add to `~/Library/Application Support/Claude/claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "resume": {
      "command": "/path/to/dev-resume-mcp-server",
      "args": ["--transport", "stdio"]
    }
  }
}
```
