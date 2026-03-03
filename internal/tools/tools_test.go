package tools_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/light-bringer/resume.dev/data"
	"github.com/light-bringer/resume.dev/models"
	"github.com/light-bringer/dev-resume-mcp-server/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/suite"
)

type ToolsSuite struct {
	suite.Suite
	cs *mcp.ClientSession
}

func (s *ToolsSuite) SetupSuite() {
	resume := data.GetResumeData()
	h := &tools.Handler{Resume: resume}
	srv := mcp.NewServer(&mcp.Implementation{Name: "test"}, nil)
	h.Register(srv)

	ct, st := mcp.NewInMemoryTransports()
	_, err := srv.Connect(context.Background(), st, nil)
	s.Require().NoError(err, "server connect")

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client"}, nil)
	s.cs, err = client.Connect(context.Background(), ct, nil)
	s.Require().NoError(err, "client connect")
}

func (s *ToolsSuite) TearDownSuite() {
	if s.cs != nil {
		_ = s.cs.Close()
	}
}

func (s *ToolsSuite) callTool(name string, args map[string]any) *mcp.CallToolResult {
	result, err := s.cs.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      name,
		Arguments: args,
	})
	s.Require().NoError(err, "CallTool(%s)", name)
	return result
}

func (s *ToolsSuite) getText(result *mcp.CallToolResult) string {
	s.Require().NotEmpty(result.Content)
	tc, ok := result.Content[0].(*mcp.TextContent)
	s.Require().True(ok, "expected TextContent, got %T", result.Content[0])
	return tc.Text
}

func (s *ToolsSuite) unmarshal(text string, v any) {
	s.Require().NoError(json.Unmarshal([]byte(text), v))
}

// --- get_resume ---

func (s *ToolsSuite) TestGetResume() {
	text := s.getText(s.callTool("get_resume", nil))
	var resume models.Resume
	s.unmarshal(text, &resume)
	s.NotEmpty(resume.PersonalInfo.Name)
	s.NotEmpty(resume.Experience)
	s.NotEmpty(resume.TechnicalSkills.Languages)
}

// --- get_experience ---

func (s *ToolsSuite) TestGetExperience_NoFilter() {
	text := s.getText(s.callTool("get_experience", nil))
	var exp []models.Experience
	s.unmarshal(text, &exp)
	s.NotEmpty(exp)
}

func (s *ToolsSuite) TestGetExperience_CompanyFilter() {
	text := s.getText(s.callTool("get_experience", map[string]any{"company": "twilio"}))
	var exp []models.Experience
	s.unmarshal(text, &exp)
	s.NotEmpty(exp)
	for _, e := range exp {
		s.Equal("Twilio Segment", e.Company)
	}
}

func (s *ToolsSuite) TestGetExperience_NoResults() {
	text := s.getText(s.callTool("get_experience", map[string]any{"company": "xyznonexistent"}))
	var exp []models.Experience
	s.unmarshal(text, &exp)
	s.Empty(exp)
}

// --- get_skills ---

func (s *ToolsSuite) TestGetSkills_NoFilter() {
	text := s.getText(s.callTool("get_skills", nil))
	var skills models.TechnicalSkills
	s.unmarshal(text, &skills)
	s.NotEmpty(skills.Languages)
	s.NotEmpty(skills.Databases)
}

func (s *ToolsSuite) TestGetSkills_LanguagesCategory() {
	text := s.getText(s.callTool("get_skills", map[string]any{"category": "languages"}))
	var m map[string][]string
	s.unmarshal(text, &m)
	s.Contains(m, "languages")
	s.NotEmpty(m["languages"])
}

func (s *ToolsSuite) TestGetSkills_DatabasesCategory() {
	text := s.getText(s.callTool("get_skills", map[string]any{"category": "databases"}))
	var m map[string][]string
	s.unmarshal(text, &m)
	s.Contains(m, "databases")
}

// --- get_education ---

func (s *ToolsSuite) TestGetEducation() {
	text := s.getText(s.callTool("get_education", nil))
	var edu []models.Education
	s.unmarshal(text, &edu)
	s.NotEmpty(edu)
	s.NotEmpty(edu[0].Institution)
}

// --- get_projects ---

func (s *ToolsSuite) TestGetProjects_NoFilter() {
	text := s.getText(s.callTool("get_projects", nil))
	var projects []models.Project
	s.unmarshal(text, &projects)
	s.NotEmpty(projects)
}

func (s *ToolsSuite) TestGetProjects_StatusOngoing() {
	text := s.getText(s.callTool("get_projects", map[string]any{"status": "ongoing"}))
	var projects []models.Project
	s.unmarshal(text, &projects)
	s.NotEmpty(projects)
	for _, p := range projects {
		s.Equal("ongoing", p.Status)
	}
}

func (s *ToolsSuite) TestGetProjects_StatusCompleted() {
	text := s.getText(s.callTool("get_projects", map[string]any{"status": "completed"}))
	var projects []models.Project
	s.unmarshal(text, &projects)
	s.NotEmpty(projects)
	for _, p := range projects {
		s.Equal("completed", p.Status)
	}
}

func (s *ToolsSuite) TestGetProjects_NameFilter() {
	text := s.getText(s.callTool("get_projects", map[string]any{"name": "convoy"}))
	var projects []models.Project
	s.unmarshal(text, &projects)
	s.NotEmpty(projects)
	s.Contains(projects[0].Name, "Convoy")
}

// --- get_summary ---

func (s *ToolsSuite) TestGetSummary() {
	text := s.getText(s.callTool("get_summary", nil))
	s.NotEmpty(text)
	s.Contains(text, "Engineer")
}

// --- get_contact_info ---

func (s *ToolsSuite) TestGetContactInfo() {
	text := s.getText(s.callTool("get_contact_info", nil))
	var pi models.PersonalInfo
	s.unmarshal(text, &pi)
	s.NotEmpty(pi.Name)
	s.NotEmpty(pi.Emails)
}

// --- search_resume ---

func (s *ToolsSuite) TestSearchResume_Golang() {
	text := s.getText(s.callTool("search_resume", map[string]any{"query": "golang"}))
	s.NotEqual("null", text)
	s.NotEqual("[]", text)
}

func (s *ToolsSuite) TestSearchResume_EmptyQuery() {
	result := s.callTool("search_resume", map[string]any{"query": ""})
	s.True(result.IsError)
}

func TestToolsSuite(t *testing.T) {
	suite.Run(t, new(ToolsSuite))
}
