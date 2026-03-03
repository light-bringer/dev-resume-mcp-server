package resources_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/light-bringer/resume.dev/data"
	"github.com/light-bringer/resume.dev/models"
	"github.com/light-bringer/dev-resume-mcp-server/internal/resources"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/suite"
)

type ResourcesSuite struct {
	suite.Suite
	cs *mcp.ClientSession
}

func (s *ResourcesSuite) SetupSuite() {
	resume := data.GetResumeData()
	h := &resources.Handler{Resume: resume}
	srv := mcp.NewServer(&mcp.Implementation{Name: "test"}, nil)
	h.Register(srv)

	ct, st := mcp.NewInMemoryTransports()
	_, err := srv.Connect(context.Background(), st, nil)
	s.Require().NoError(err, "server connect")

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client"}, nil)
	s.cs, err = client.Connect(context.Background(), ct, nil)
	s.Require().NoError(err, "client connect")
}

func (s *ResourcesSuite) TearDownSuite() {
	if s.cs != nil {
		_ = s.cs.Close()
	}
}

func (s *ResourcesSuite) readResource(uri string) string {
	result, err := s.cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: uri})
	s.Require().NoError(err, "ReadResource(%s)", uri)
	s.Require().NotEmpty(result.Contents)
	return result.Contents[0].Text
}

func (s *ResourcesSuite) unmarshal(text string, v any) {
	s.Require().NoError(json.Unmarshal([]byte(text), v))
}

// --- resume://full ---

func (s *ResourcesSuite) TestFullResume() {
	text := s.readResource("resume://full")
	var resume models.Resume
	s.unmarshal(text, &resume)
	s.NotEmpty(resume.PersonalInfo.Name)
	s.NotEmpty(resume.Experience)
	s.NotEmpty(resume.TechnicalSkills.Languages)
}

// --- resume://sections/{section} ---

func (s *ResourcesSuite) TestSection_Experience() {
	text := s.readResource("resume://sections/experience")
	var exp []models.Experience
	s.unmarshal(text, &exp)
	s.NotEmpty(exp)
}

func (s *ResourcesSuite) TestSection_Skills() {
	text := s.readResource("resume://sections/skills")
	var skills models.TechnicalSkills
	s.unmarshal(text, &skills)
	s.NotEmpty(skills.Languages)
}

func (s *ResourcesSuite) TestSection_Education() {
	text := s.readResource("resume://sections/education")
	var edu []models.Education
	s.unmarshal(text, &edu)
	s.NotEmpty(edu)
}

func (s *ResourcesSuite) TestSection_Projects() {
	text := s.readResource("resume://sections/projects")
	var projects []models.Project
	s.unmarshal(text, &projects)
	s.NotEmpty(projects)
}

func (s *ResourcesSuite) TestSection_Summary() {
	text := s.readResource("resume://sections/summary")
	s.NotEmpty(text)
	s.NotEqual(`""`, text)
}

func (s *ResourcesSuite) TestSection_Contact() {
	text := s.readResource("resume://sections/contact")
	var pi models.PersonalInfo
	s.unmarshal(text, &pi)
	s.NotEmpty(pi.Name)
	s.NotEmpty(pi.Emails)
}

func (s *ResourcesSuite) TestSection_OpenSource() {
	text := s.readResource("resume://sections/opensource")
	var os []models.OpenSource
	s.unmarshal(text, &os)
	s.NotEmpty(os)
}

func (s *ResourcesSuite) TestSection_Interests() {
	text := s.readResource("resume://sections/interests")
	var interests []string
	s.unmarshal(text, &interests)
	s.NotEmpty(interests)
}

func (s *ResourcesSuite) TestSection_InvalidReturnsError() {
	_, err := s.cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: "resume://sections/nonexistent"})
	s.Error(err)
}

func TestResourcesSuite(t *testing.T) {
	suite.Run(t, new(ResourcesSuite))
}
