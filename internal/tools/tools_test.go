package tools_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/light-bringer/resume.dev/data"
	"github.com/light-bringer/resume.dev/models"
	"github.com/light-bringer/dev-resume-mcp-server/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func setup(t *testing.T) *mcp.ClientSession {
	t.Helper()
	resume := data.GetResumeData()
	h := &tools.Handler{Resume: resume}
	s := mcp.NewServer(&mcp.Implementation{Name: "test"}, nil)
	h.Register(s)

	ct, st := mcp.NewInMemoryTransports()
	if _, err := s.Connect(context.Background(), st, nil); err != nil {
		t.Fatalf("server connect: %v", err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client"}, nil)
	cs, err := client.Connect(context.Background(), ct, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func callTool(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	result, err := cs.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      name,
		Arguments: args,
	})
	if err != nil {
		t.Fatalf("CallTool(%s): %v", name, err)
	}
	return result
}

func getText(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()
	if len(result.Content) == 0 {
		t.Fatal("expected content, got none")
	}
	tc, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("expected TextContent, got %T", result.Content[0])
	}
	return tc.Text
}

func TestGetResume(t *testing.T) {
	cs := setup(t)
	result := callTool(t, cs, "get_resume", nil)
	text := getText(t, result)
	var resume models.Resume
	if err := json.Unmarshal([]byte(text), &resume); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resume.PersonalInfo.Name == "" {
		t.Error("expected non-empty name")
	}
}

func TestGetExperience_NoFilter(t *testing.T) {
	cs := setup(t)
	result := callTool(t, cs, "get_experience", nil)
	text := getText(t, result)
	var exp []models.Experience
	if err := json.Unmarshal([]byte(text), &exp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(exp) == 0 {
		t.Error("expected at least one experience entry")
	}
}

func TestGetExperience_WithFilter(t *testing.T) {
	cs := setup(t)
	result := callTool(t, cs, "get_experience", map[string]any{"company": "twilio"})
	text := getText(t, result)
	var exp []models.Experience
	if err := json.Unmarshal([]byte(text), &exp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(exp) == 0 {
		t.Error("expected experience entries for twilio")
	}
	for _, e := range exp {
		if e.Company != "Twilio Segment" {
			t.Errorf("unexpected company: %s", e.Company)
		}
	}
}

func TestGetSkills_NoFilter(t *testing.T) {
	cs := setup(t)
	result := callTool(t, cs, "get_skills", nil)
	text := getText(t, result)
	var skills models.TechnicalSkills
	if err := json.Unmarshal([]byte(text), &skills); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(skills.Languages) == 0 {
		t.Error("expected languages")
	}
}

func TestGetSkills_WithCategory(t *testing.T) {
	cs := setup(t)
	result := callTool(t, cs, "get_skills", map[string]any{"category": "languages"})
	text := getText(t, result)
	var m map[string][]string
	if err := json.Unmarshal([]byte(text), &m); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, ok := m["languages"]; !ok {
		t.Error("expected 'languages' key in result")
	}
}

func TestGetEducation(t *testing.T) {
	cs := setup(t)
	result := callTool(t, cs, "get_education", nil)
	text := getText(t, result)
	var edu []models.Education
	if err := json.Unmarshal([]byte(text), &edu); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(edu) == 0 {
		t.Error("expected at least one education entry")
	}
}

func TestGetProjects_NoFilter(t *testing.T) {
	cs := setup(t)
	result := callTool(t, cs, "get_projects", nil)
	text := getText(t, result)
	var projects []models.Project
	if err := json.Unmarshal([]byte(text), &projects); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(projects) == 0 {
		t.Error("expected at least one project")
	}
}

func TestGetProjects_StatusFilter(t *testing.T) {
	cs := setup(t)
	result := callTool(t, cs, "get_projects", map[string]any{"status": "ongoing"})
	text := getText(t, result)
	var projects []models.Project
	if err := json.Unmarshal([]byte(text), &projects); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, p := range projects {
		if p.Status != "ongoing" {
			t.Errorf("expected status ongoing, got %s", p.Status)
		}
	}
}

func TestGetSummary(t *testing.T) {
	cs := setup(t)
	result := callTool(t, cs, "get_summary", nil)
	text := getText(t, result)
	if text == "" {
		t.Error("expected non-empty summary")
	}
}

func TestGetContactInfo(t *testing.T) {
	cs := setup(t)
	result := callTool(t, cs, "get_contact_info", nil)
	text := getText(t, result)
	var pi models.PersonalInfo
	if err := json.Unmarshal([]byte(text), &pi); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if pi.Name == "" {
		t.Error("expected non-empty name in contact info")
	}
}

func TestSearchResume(t *testing.T) {
	cs := setup(t)
	result := callTool(t, cs, "search_resume", map[string]any{"query": "golang"})
	text := getText(t, result)
	if text == "null" || text == "[]" {
		t.Error("expected search results for 'golang'")
	}
}

func TestSearchResume_EmptyQuery(t *testing.T) {
	cs := setup(t)
	result := callTool(t, cs, "search_resume", map[string]any{"query": ""})
	if !result.IsError {
		t.Error("expected error for empty query")
	}
}
