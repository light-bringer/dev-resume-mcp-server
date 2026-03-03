package prompts_test

import (
	"context"
	"testing"

	"github.com/light-bringer/resume.dev/data"
	"github.com/light-bringer/dev-resume-mcp-server/internal/prompts"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/suite"
)

type PromptsSuite struct {
	suite.Suite
	cs *mcp.ClientSession
}

func (s *PromptsSuite) SetupSuite() {
	resume := data.GetResumeData()
	h := &prompts.Handler{Resume: resume}
	srv := mcp.NewServer(&mcp.Implementation{Name: "test"}, nil)
	h.Register(srv)

	ct, st := mcp.NewInMemoryTransports()
	_, err := srv.Connect(context.Background(), st, nil)
	s.Require().NoError(err, "server connect")

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client"}, nil)
	s.cs, err = client.Connect(context.Background(), ct, nil)
	s.Require().NoError(err, "client connect")
}

func (s *PromptsSuite) TearDownSuite() {
	if s.cs != nil {
		_ = s.cs.Close()
	}
}

func (s *PromptsSuite) getPrompt(name string, args map[string]string) *mcp.GetPromptResult {
	result, err := s.cs.GetPrompt(context.Background(), &mcp.GetPromptParams{
		Name:      name,
		Arguments: args,
	})
	s.Require().NoError(err, "GetPrompt(%s)", name)
	return result
}

func (s *PromptsSuite) promptText(result *mcp.GetPromptResult) string {
	s.Require().NotEmpty(result.Messages)
	tc, ok := result.Messages[0].Content.(*mcp.TextContent)
	s.Require().True(ok)
	return tc.Text
}

// --- cover_letter ---

func (s *PromptsSuite) TestCoverLetter_ContainsCompanyAndResume() {
	result := s.getPrompt("cover_letter", map[string]string{
		"job_description": "Senior Go engineer role focused on distributed systems",
		"company_name":    "Stripe",
	})
	text := s.promptText(result)
	s.Contains(text, "Stripe")
	s.Contains(text, "resume")
}

func (s *PromptsSuite) TestCoverLetter_MissingArgs() {
	_, err := s.cs.GetPrompt(context.Background(), &mcp.GetPromptParams{
		Name:      "cover_letter",
		Arguments: map[string]string{},
	})
	s.Error(err)
}

// --- tailor_resume ---

func (s *PromptsSuite) TestTailorResume_ContainsResumeData() {
	result := s.getPrompt("tailor_resume", map[string]string{
		"job_description": "Staff engineer specializing in Go and Kafka-based event streaming",
	})
	text := s.promptText(result)
	s.Contains(text, "resume")
}

func (s *PromptsSuite) TestTailorResume_MissingJobDescription() {
	_, err := s.cs.GetPrompt(context.Background(), &mcp.GetPromptParams{
		Name:      "tailor_resume",
		Arguments: map[string]string{},
	})
	s.Error(err)
}

// --- summarize_for_role ---

func (s *PromptsSuite) TestSummarizeForRole_ContainsRole() {
	result := s.getPrompt("summarize_for_role", map[string]string{
		"role": "Principal Backend Engineer",
	})
	text := s.promptText(result)
	s.Contains(text, "Principal Backend Engineer")
}

func (s *PromptsSuite) TestSummarizeForRole_MissingRole() {
	_, err := s.cs.GetPrompt(context.Background(), &mcp.GetPromptParams{
		Name:      "summarize_for_role",
		Arguments: map[string]string{},
	})
	s.Error(err)
}

// --- interview_prep ---

func (s *PromptsSuite) TestInterviewPrep_ContainsCompanyAndRole() {
	result := s.getPrompt("interview_prep", map[string]string{
		"company": "Google",
		"role":    "Staff Software Engineer",
	})
	text := s.promptText(result)
	s.Contains(text, "Google")
	s.Contains(text, "Staff Software Engineer")
}

func (s *PromptsSuite) TestInterviewPrep_MissingRole() {
	_, err := s.cs.GetPrompt(context.Background(), &mcp.GetPromptParams{
		Name:      "interview_prep",
		Arguments: map[string]string{"company": "Google"},
	})
	s.Error(err)
}

func (s *PromptsSuite) TestInterviewPrep_MissingCompany() {
	_, err := s.cs.GetPrompt(context.Background(), &mcp.GetPromptParams{
		Name:      "interview_prep",
		Arguments: map[string]string{"role": "Engineer"},
	})
	s.Error(err)
}

func TestPromptsSuite(t *testing.T) {
	suite.Run(t, new(PromptsSuite))
}
