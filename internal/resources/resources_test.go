package resources_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/light-bringer/resume.dev/data"
	"github.com/light-bringer/resume.dev/models"
	"github.com/light-bringer/dev-resume-mcp-server/internal/resources"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func setup(t *testing.T) *mcp.ClientSession {
	t.Helper()
	resume := data.GetResumeData()
	h := &resources.Handler{Resume: resume}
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

func readResource(t *testing.T, cs *mcp.ClientSession, uri string) string {
	t.Helper()
	result, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: uri})
	if err != nil {
		t.Fatalf("ReadResource(%s): %v", uri, err)
	}
	if len(result.Contents) == 0 {
		t.Fatalf("expected resource contents for %s", uri)
	}
	return result.Contents[0].Text
}

func TestFullResume(t *testing.T) {
	cs := setup(t)
	text := readResource(t, cs, "resume://full")
	var resume models.Resume
	if err := json.Unmarshal([]byte(text), &resume); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resume.PersonalInfo.Name == "" {
		t.Error("expected non-empty name")
	}
}

func TestSection_Experience(t *testing.T) {
	cs := setup(t)
	text := readResource(t, cs, "resume://sections/experience")
	var exp []models.Experience
	if err := json.Unmarshal([]byte(text), &exp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(exp) == 0 {
		t.Error("expected experience entries")
	}
}

func TestSection_Skills(t *testing.T) {
	cs := setup(t)
	text := readResource(t, cs, "resume://sections/skills")
	var skills models.TechnicalSkills
	if err := json.Unmarshal([]byte(text), &skills); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(skills.Languages) == 0 {
		t.Error("expected languages")
	}
}

func TestSection_Education(t *testing.T) {
	cs := setup(t)
	text := readResource(t, cs, "resume://sections/education")
	var edu []models.Education
	if err := json.Unmarshal([]byte(text), &edu); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(edu) == 0 {
		t.Error("expected education entries")
	}
}

func TestSection_Projects(t *testing.T) {
	cs := setup(t)
	text := readResource(t, cs, "resume://sections/projects")
	var projects []models.Project
	if err := json.Unmarshal([]byte(text), &projects); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(projects) == 0 {
		t.Error("expected projects")
	}
}

func TestSection_Summary(t *testing.T) {
	cs := setup(t)
	text := readResource(t, cs, "resume://sections/summary")
	if text == `""` || text == "" {
		t.Error("expected non-empty summary")
	}
}

func TestSection_Contact(t *testing.T) {
	cs := setup(t)
	text := readResource(t, cs, "resume://sections/contact")
	var pi models.PersonalInfo
	if err := json.Unmarshal([]byte(text), &pi); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if pi.Name == "" {
		t.Error("expected non-empty name")
	}
}

func TestSection_Invalid(t *testing.T) {
	cs := setup(t)
	_, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: "resume://sections/nonexistent"})
	if err == nil {
		t.Error("expected error for invalid section")
	}
}
