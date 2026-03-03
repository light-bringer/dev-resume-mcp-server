package prompts_test

import (
	"context"
	"strings"
	"testing"

	"github.com/light-bringer/resume.dev/data"
	"github.com/light-bringer/dev-resume-mcp-server/internal/prompts"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func setup(t *testing.T) *mcp.ClientSession {
	t.Helper()
	resume := data.GetResumeData()
	h := &prompts.Handler{Resume: resume}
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

func getPrompt(t *testing.T, cs *mcp.ClientSession, name string, args map[string]string) *mcp.GetPromptResult {
	t.Helper()
	result, err := cs.GetPrompt(context.Background(), &mcp.GetPromptParams{
		Name:      name,
		Arguments: args,
	})
	if err != nil {
		t.Fatalf("GetPrompt(%s): %v", name, err)
	}
	return result
}

func TestCoverLetter(t *testing.T) {
	cs := setup(t)
	result := getPrompt(t, cs, "cover_letter", map[string]string{
		"job_description": "Senior Go engineer role focused on distributed systems",
		"company_name":    "Stripe",
	})
	if len(result.Messages) == 0 {
		t.Fatal("expected prompt messages")
	}
	text := result.Messages[0].Content.(*mcp.TextContent).Text
	if !strings.Contains(text, "Stripe") {
		t.Error("expected company name in prompt")
	}
	if !strings.Contains(text, "resume") {
		t.Error("expected resume reference in prompt")
	}
}

func TestCoverLetter_MissingArgs(t *testing.T) {
	cs := setup(t)
	_, err := cs.GetPrompt(context.Background(), &mcp.GetPromptParams{
		Name:      "cover_letter",
		Arguments: map[string]string{},
	})
	if err == nil {
		t.Error("expected error for missing required args")
	}
}

func TestTailorResume(t *testing.T) {
	cs := setup(t)
	result := getPrompt(t, cs, "tailor_resume", map[string]string{
		"job_description": "Staff engineer specializing in Go and Kafka-based event streaming",
	})
	if len(result.Messages) == 0 {
		t.Fatal("expected prompt messages")
	}
	text := result.Messages[0].Content.(*mcp.TextContent).Text
	if !strings.Contains(text, "resume") {
		t.Error("expected resume data in prompt")
	}
}

func TestSummarizeForRole(t *testing.T) {
	cs := setup(t)
	result := getPrompt(t, cs, "summarize_for_role", map[string]string{
		"role": "Principal Backend Engineer",
	})
	if len(result.Messages) == 0 {
		t.Fatal("expected prompt messages")
	}
	text := result.Messages[0].Content.(*mcp.TextContent).Text
	if !strings.Contains(text, "Principal Backend Engineer") {
		t.Error("expected role in prompt")
	}
}

func TestInterviewPrep(t *testing.T) {
	cs := setup(t)
	result := getPrompt(t, cs, "interview_prep", map[string]string{
		"company": "Google",
		"role":    "Staff Software Engineer",
	})
	if len(result.Messages) == 0 {
		t.Fatal("expected prompt messages")
	}
	text := result.Messages[0].Content.(*mcp.TextContent).Text
	if !strings.Contains(text, "Google") {
		t.Error("expected company in prompt")
	}
	if !strings.Contains(text, "Staff Software Engineer") {
		t.Error("expected role in prompt")
	}
}

func TestInterviewPrep_MissingArgs(t *testing.T) {
	cs := setup(t)
	_, err := cs.GetPrompt(context.Background(), &mcp.GetPromptParams{
		Name:      "interview_prep",
		Arguments: map[string]string{"company": "Google"},
	})
	if err == nil {
		t.Error("expected error for missing role")
	}
}
