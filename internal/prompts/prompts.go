package prompts

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/light-bringer/resume.dev/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Handler holds the resume data used by all prompt handlers.
type Handler struct {
	Resume *models.Resume
}

// Register adds all resume prompts to the server.
func (h *Handler) Register(s *mcp.Server) {
	s.AddPrompt(&mcp.Prompt{
		Name:        "cover_letter",
		Description: "Generate a tailored cover letter for a specific job and company using the resume.",
		Arguments: []*mcp.PromptArgument{
			{Name: "job_description", Description: "The full job description text", Required: true},
			{Name: "company_name", Description: "The name of the company", Required: true},
		},
	}, h.coverLetter)

	s.AddPrompt(&mcp.Prompt{
		Name:        "tailor_resume",
		Description: "Reorder and emphasize resume sections to best match a job description.",
		Arguments: []*mcp.PromptArgument{
			{Name: "job_description", Description: "The full job description text", Required: true},
		},
	}, h.tailorResume)

	s.AddPrompt(&mcp.Prompt{
		Name:        "summarize_for_role",
		Description: "Generate a 2-3 paragraph summary highlighting the most relevant experience for a given role.",
		Arguments: []*mcp.PromptArgument{
			{Name: "role", Description: "The target role or job title", Required: true},
		},
	}, h.summarizeForRole)

	s.AddPrompt(&mcp.Prompt{
		Name:        "interview_prep",
		Description: "Generate interview talking points and STAR-format examples for a specific company and role.",
		Arguments: []*mcp.PromptArgument{
			{Name: "company", Description: "The company name", Required: true},
			{Name: "role", Description: "The target role or job title", Required: true},
		},
	}, h.interviewPrep)
}

func (h *Handler) resumeJSON() string {
	b, _ := json.MarshalIndent(h.Resume, "", "  ")
	return string(b)
}

func (h *Handler) coverLetter(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	jobDesc := req.Params.Arguments["job_description"]
	company := req.Params.Arguments["company_name"]
	if jobDesc == "" || company == "" {
		return nil, fmt.Errorf("job_description and company_name are required")
	}
	return &mcp.GetPromptResult{
		Description: fmt.Sprintf("Cover letter for %s", company),
		Messages: []*mcp.PromptMessage{
			{
				Role: "user",
				Content: &mcp.TextContent{Text: fmt.Sprintf(`You are an expert career coach. Using the resume data below, write a compelling, personalized cover letter for the position at %s.

Resume Data:
%s

Job Description:
%s

Write a professional cover letter that:
- Opens with a strong hook connecting the candidate's experience to the role
- Highlights 2-3 most relevant achievements with quantifiable impact
- Shows genuine enthusiasm for %s and the specific role
- Closes with a confident call to action
- Is concise (3-4 paragraphs, under 400 words)`, company, h.resumeJSON(), jobDesc, company)},
			},
		},
	}, nil
}

func (h *Handler) tailorResume(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	jobDesc := req.Params.Arguments["job_description"]
	if jobDesc == "" {
		return nil, fmt.Errorf("job_description is required")
	}
	return &mcp.GetPromptResult{
		Description: "Tailored resume for job description",
		Messages: []*mcp.PromptMessage{
			{
				Role: "user",
				Content: &mcp.TextContent{Text: fmt.Sprintf(`You are an expert resume writer. Analyze the job description and resume data below, then produce a tailored version of the resume that best matches the role.

Resume Data:
%s

Job Description:
%s

Produce a tailored resume that:
- Reorders experience bullets to lead with the most relevant achievements
- Emphasizes technical skills that directly match the job requirements
- Highlights projects and open-source work most relevant to the role
- Uses keywords from the job description naturally throughout
- Keeps all information truthful — do not fabricate or exaggerate anything`, h.resumeJSON(), jobDesc)},
			},
		},
	}, nil
}

func (h *Handler) summarizeForRole(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	role := req.Params.Arguments["role"]
	if role == "" {
		return nil, fmt.Errorf("role is required")
	}
	return &mcp.GetPromptResult{
		Description: fmt.Sprintf("Summary for %s role", role),
		Messages: []*mcp.PromptMessage{
			{
				Role: "user",
				Content: &mcp.TextContent{Text: fmt.Sprintf(`You are a career coach. Using the resume data below, write a 2-3 paragraph professional summary that positions the candidate as a strong fit for the role of "%s".

Resume Data:
%s

The summary should:
- Open with years of experience and core expertise most relevant to %s
- Highlight 2-3 specific accomplishments with measurable impact
- Close with what the candidate brings uniquely to this type of role
- Be written in first person, confident and concise`, role, h.resumeJSON(), role)},
			},
		},
	}, nil
}

func (h *Handler) interviewPrep(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	company := req.Params.Arguments["company"]
	role := req.Params.Arguments["role"]
	if company == "" || role == "" {
		return nil, fmt.Errorf("company and role are required")
	}
	return &mcp.GetPromptResult{
		Description: fmt.Sprintf("Interview prep for %s at %s", role, company),
		Messages: []*mcp.PromptMessage{
			{
				Role: "user",
				Content: &mcp.TextContent{Text: fmt.Sprintf(`You are an interview coach preparing a candidate for a "%s" role at "%s". Using the resume data below, create comprehensive interview preparation materials.

Resume Data:
%s

Provide:
1. **Key Talking Points** (5-7 bullet points) — the candidate's strongest selling points for this role at %s
2. **STAR Examples** (3-4) — Situation, Task, Action, Result stories drawn from actual experience in the resume
3. **Technical Depth Questions** — 3-5 likely technical questions with suggested answer frameworks based on the candidate's stack
4. **Questions to Ask** — 3-5 insightful questions the candidate should ask the interviewer at %s
5. **Potential Weaknesses** — 1-2 gaps to be aware of and how to address them positively`, role, company, h.resumeJSON(), company, company)},
			},
		},
	}, nil
}
