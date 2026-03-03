package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/light-bringer/resume.dev/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Handler holds the resume data used by all resource handlers.
type Handler struct {
	Resume *models.Resume
}

// Register adds all resume resources to the server.
func (h *Handler) Register(s *mcp.Server) {
	s.AddResource(&mcp.Resource{
		Name:     "Full Resume",
		URI:      "resume://full",
		MIMEType: "application/json",
	}, h.fullResume)

	s.AddResourceTemplate(&mcp.ResourceTemplate{
		Name:        "Resume Section",
		URITemplate: "resume://sections/{section}",
		MIMEType:    "application/json",
	}, h.resumeSection)
}

func (h *Handler) fullResume(_ context.Context, _ *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	b, err := json.MarshalIndent(h.Resume, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal resume: %w", err)
	}
	return &mcp.ReadResourceResult{
		Contents: []*mcp.ResourceContents{
			{URI: "resume://full", MIMEType: "application/json", Text: string(b)},
		},
	}, nil
}

func (h *Handler) resumeSection(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	uri := req.Params.URI
	// Extract section from URI: resume://sections/{section}
	section := strings.TrimPrefix(uri, "resume://sections/")

	var payload any
	switch strings.ToLower(section) {
	case "experience":
		payload = h.Resume.Experience
	case "skills", "technicalskills":
		payload = h.Resume.TechnicalSkills
	case "education":
		payload = h.Resume.Education
	case "projects":
		payload = h.Resume.Projects
	case "summary":
		payload = h.Resume.Summary
	case "contact", "personalinfo":
		payload = h.Resume.PersonalInfo
	case "opensource":
		payload = h.Resume.OpenSource
	case "certifications":
		payload = h.Resume.Certifications
	case "interests":
		payload = h.Resume.Interests
	case "awards":
		payload = h.Resume.Awards
	default:
		return nil, fmt.Errorf("unknown section %q; valid sections: experience, skills, education, projects, summary, contact, opensource, certifications, interests, awards", section)
	}

	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal section: %w", err)
	}
	return &mcp.ReadResourceResult{
		Contents: []*mcp.ResourceContents{
			{URI: uri, MIMEType: "application/json", Text: string(b)},
		},
	}, nil
}
