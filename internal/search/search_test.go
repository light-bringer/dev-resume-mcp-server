package search_test

import (
	"testing"

	"github.com/light-bringer/resume.dev/data"
	"github.com/light-bringer/resume.dev/models"
	"github.com/light-bringer/dev-resume-mcp-server/internal/search"
	"github.com/stretchr/testify/suite"
)

type SearchSuite struct {
	suite.Suite
	resume *models.Resume
}

func (s *SearchSuite) SetupSuite() {
	s.resume = data.GetResumeData()
}

func (s *SearchSuite) TestEmptyQuery() {
	results := search.Search(s.resume, "")
	s.Empty(results)
}

func (s *SearchSuite) TestNoMatch() {
	results := search.Search(s.resume, "xyznotfound12345")
	s.Empty(results)
}

func (s *SearchSuite) TestNameMatch() {
	results := search.Search(s.resume, "Debapriya")
	s.NotEmpty(results)
	for _, r := range results {
		s.Equal("personal_info", r.Section)
	}
}

func (s *SearchSuite) TestCaseInsensitive() {
	lower := search.Search(s.resume, "golang")
	upper := search.Search(s.resume, "Golang")
	s.NotEmpty(lower)
	s.Equal(len(lower), len(upper))
}

func (s *SearchSuite) TestCompanyMatch() {
	results := search.Search(s.resume, "twilio")
	s.NotEmpty(results)
	s.True(func() bool {
		for _, r := range results {
			if r.Section == "experience:Twilio Segment" {
				return true
			}
		}
		return false
	}(), "expected experience:Twilio Segment in results")
}

func (s *SearchSuite) TestTechStackMatch() {
	results := search.Search(s.resume, "kafka")
	s.NotEmpty(results)
}

func (s *SearchSuite) TestProjectMatch() {
	results := search.Search(s.resume, "convoy")
	s.NotEmpty(results)
}

func TestSearchSuite(t *testing.T) {
	suite.Run(t, new(SearchSuite))
}
