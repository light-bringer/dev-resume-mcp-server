package server

import (
	"github.com/light-bringer/resume.dev/data"
	"github.com/light-bringer/dev-resume-mcp-server/internal/prompts"
	"github.com/light-bringer/dev-resume-mcp-server/internal/resources"
	"github.com/light-bringer/dev-resume-mcp-server/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// New creates and configures the MCP server with all tools, resources, and prompts.
func New() *mcp.Server {
	resume := data.GetResumeData()

	s := mcp.NewServer(&mcp.Implementation{
		Name:       "dev-resume-mcp-server",
		Version:    "1.0.0",
		WebsiteURL: "https://github.com/light-bringer/dev-resume-mcp-server",
	}, &mcp.ServerOptions{
		Instructions: "This MCP server provides access to Debapriya Das's developer resume. Use the tools to query specific sections, search the resume, or use the prompts to generate cover letters and interview prep materials.",
	})

	th := &tools.Handler{Resume: resume}
	th.Register(s)

	rh := &resources.Handler{Resume: resume}
	rh.Register(s)

	ph := &prompts.Handler{Resume: resume}
	ph.Register(s)

	return s
}
