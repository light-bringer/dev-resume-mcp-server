# dev-resume-mcp-server

An MCP (Model Context Protocol) server written in Go that serves Debapriya Das's developer resume to AI assistants via tools, resources, and prompts.

## Features

- **8 tools** — query resume sections, filter by company/status, full-text search
- **Resource templates** — access any resume section via `resume://sections/{section}`
- **4 prompts** — cover letters, tailored resumes, role summaries, interview prep
- **3 transports** — stdio (Claude Desktop), SSE, streamable HTTP

## Quick Start

### Build

```bash
make build
```

### Run with Claude Desktop (stdio)

```bash
make run-stdio
```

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

### Run as HTTP server

```bash
make run-http    # streamable HTTP on :8080
make run-sse     # SSE on :8080
```

### Docker

```bash
make docker-build
docker run -p 8080:8080 dev-resume-mcp-server
```

## Usage Examples

### Tools

```
get_resume                          → full resume JSON
get_experience company=twilio       → Twilio Segment experience only
get_skills category=languages       → programming languages
get_projects status=ongoing         → active projects
search_resume query=kafka           → search for "kafka" across all sections
```

### Resources

```
resume://full                       → complete resume
resume://sections/experience        → work history
resume://sections/skills            → technical skills
resume://sections/projects          → projects
resume://sections/contact           → personal info
```

### Prompts

```
cover_letter(job_description=..., company_name=Stripe)
tailor_resume(job_description=...)
summarize_for_role(role=Staff Engineer)
interview_prep(company=Google, role=Staff Software Engineer)
```

## Development

```bash
make test    # run tests with race detector
make lint    # golangci-lint
make fmt     # gofmt
```

## License

MIT
