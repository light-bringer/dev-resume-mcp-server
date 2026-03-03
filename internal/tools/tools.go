package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/light-bringer/resume.dev/models"
	"github.com/light-bringer/dev-resume-mcp-server/internal/search"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Handler holds the resume data used by all tool handlers.
type Handler struct {
	Resume *models.Resume
}

// Register adds all resume tools to the server.
func (h *Handler) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_resume",
		Description: "Returns the complete resume as JSON.",
	}, h.getResume)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_experience",
		Description: "Returns work experience history. Optionally filter by company name.",
	}, h.getExperience)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_skills",
		Description: "Returns technical skills. Optionally filter by category (languages, databases, cloudInfra, specializations, versionControl).",
	}, h.getSkills)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_education",
		Description: "Returns education details.",
	}, h.getEducation)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_projects",
		Description: "Returns projects. Optionally filter by name or status (completed, ongoing, archived).",
	}, h.getProjects)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_summary",
		Description: "Returns the professional summary.",
	}, h.getSummary)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_contact_info",
		Description: "Returns personal and contact information.",
	}, h.getContactInfo)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "search_resume",
		Description: "Full-text search across all resume sections. Returns matching entries with section and field context.",
	}, h.searchResume)
}

func textResult(v any) (*mcp.CallToolResult, any, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("marshal: %w", err)
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(b)}},
	}, nil, nil
}

// --- Tool handlers ---

type noArgs struct{}

func (h *Handler) getResume(_ context.Context, _ *mcp.CallToolRequest, _ noArgs) (*mcp.CallToolResult, any, error) {
	return textResult(h.Resume)
}

type experienceArgs struct {
	Company string `json:"company,omitempty" jsonschema:"optional company name filter (case-insensitive substring match)"`
}

func (h *Handler) getExperience(_ context.Context, _ *mcp.CallToolRequest, args experienceArgs) (*mcp.CallToolResult, any, error) {
	if args.Company == "" {
		return textResult(h.Resume.Experience)
	}
	filter := strings.ToLower(args.Company)
	var result []models.Experience
	for _, e := range h.Resume.Experience {
		if strings.Contains(strings.ToLower(e.Company), filter) {
			result = append(result, e)
		}
	}
	return textResult(result)
}

type skillsArgs struct {
	Category string `json:"category,omitempty" jsonschema:"optional category: languages, databases, cloudInfra, specializations, versionControl"`
}

func (h *Handler) getSkills(_ context.Context, _ *mcp.CallToolRequest, args skillsArgs) (*mcp.CallToolResult, any, error) {
	skills := h.Resume.TechnicalSkills
	switch strings.ToLower(args.Category) {
	case "languages":
		return textResult(map[string][]string{"languages": skills.Languages})
	case "databases":
		return textResult(map[string][]string{"databases": skills.Databases})
	case "cloudinfra", "cloud_infra", "cloud":
		return textResult(map[string][]string{"cloudInfra": skills.CloudInfra})
	case "specializations":
		return textResult(map[string][]string{"specializations": skills.Specializations})
	case "versioncontrol", "version_control", "vcs":
		return textResult(map[string][]string{"versionControl": skills.VersionControl})
	default:
		return textResult(skills)
	}
}

func (h *Handler) getEducation(_ context.Context, _ *mcp.CallToolRequest, _ noArgs) (*mcp.CallToolResult, any, error) {
	return textResult(h.Resume.Education)
}

type projectsArgs struct {
	Name   string `json:"name,omitempty"   jsonschema:"optional project name filter (case-insensitive substring match)"`
	Status string `json:"status,omitempty" jsonschema:"optional status filter: completed, ongoing, archived"`
}

func (h *Handler) getProjects(_ context.Context, _ *mcp.CallToolRequest, args projectsArgs) (*mcp.CallToolResult, any, error) {
	var result []models.Project
	namef := strings.ToLower(args.Name)
	statusf := strings.ToLower(args.Status)
	for _, project := range h.Resume.Projects {
		if namef != "" && !strings.Contains(strings.ToLower(project.Name), namef) {
			continue
		}
		if statusf != "" && strings.ToLower(project.Status) != statusf {
			continue
		}
		result = append(result, project)
	}
	return textResult(result)
}

func (h *Handler) getSummary(_ context.Context, _ *mcp.CallToolRequest, _ noArgs) (*mcp.CallToolResult, any, error) {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: h.Resume.Summary}},
	}, nil, nil
}

func (h *Handler) getContactInfo(_ context.Context, _ *mcp.CallToolRequest, _ noArgs) (*mcp.CallToolResult, any, error) {
	return textResult(h.Resume.PersonalInfo)
}

type searchArgs struct {
	Query string `json:"query" jsonschema:"required search query (case-insensitive)"`
}

func (h *Handler) searchResume(_ context.Context, _ *mcp.CallToolRequest, args searchArgs) (*mcp.CallToolResult, any, error) {
	if args.Query == "" {
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: "query is required"}},
			IsError: true,
		}, nil, nil
	}
	results := search.Search(h.Resume, args.Query)
	return textResult(results)
}
