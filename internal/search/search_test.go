package search_test

import (
	"testing"

	"github.com/light-bringer/resume.dev/data"
	"github.com/light-bringer/dev-resume-mcp-server/internal/search"
)

func TestSearch_EmptyQuery(t *testing.T) {
	resume := data.GetResumeData()
	results := search.Search(resume, "")
	if len(results) != 0 {
		t.Errorf("expected 0 results for empty query, got %d", len(results))
	}
}

func TestSearch_Name(t *testing.T) {
	resume := data.GetResumeData()
	results := search.Search(resume, "Debapriya")
	if len(results) == 0 {
		t.Error("expected results for name search, got none")
	}
	for _, r := range results {
		if r.Section != "personal_info" {
			t.Errorf("expected section personal_info, got %s", r.Section)
		}
	}
}

func TestSearch_CaseInsensitive(t *testing.T) {
	resume := data.GetResumeData()
	resultsLower := search.Search(resume, "golang")
	resultsUpper := search.Search(resume, "Golang")
	if len(resultsLower) == 0 {
		t.Error("expected results for 'golang', got none")
	}
	if len(resultsLower) != len(resultsUpper) {
		t.Errorf("case-insensitive search mismatch: lower=%d, upper=%d", len(resultsLower), len(resultsUpper))
	}
}

func TestSearch_Company(t *testing.T) {
	resume := data.GetResumeData()
	results := search.Search(resume, "twilio")
	if len(results) == 0 {
		t.Error("expected results for 'twilio', got none")
	}
	found := false
	for _, r := range results {
		if r.Section == "experience:Twilio Segment" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to find experience:Twilio Segment section")
	}
}

func TestSearch_TechStack(t *testing.T) {
	resume := data.GetResumeData()
	results := search.Search(resume, "kafka")
	if len(results) == 0 {
		t.Error("expected results for 'kafka', got none")
	}
}

func TestSearch_NoMatch(t *testing.T) {
	resume := data.GetResumeData()
	results := search.Search(resume, "xyznotfound12345")
	if len(results) != 0 {
		t.Errorf("expected 0 results for non-existent query, got %d", len(results))
	}
}

func TestSearch_Project(t *testing.T) {
	resume := data.GetResumeData()
	results := search.Search(resume, "convoy")
	if len(results) == 0 {
		t.Error("expected results for 'convoy', got none")
	}
}
