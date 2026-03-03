package search

import (
	"strings"

	"github.com/light-bringer/resume.dev/models"
)

// Result represents a single search match.
type Result struct {
	Section   string `json:"section"`
	Field     string `json:"field"`
	Value     string `json:"value"`
	Relevance int    `json:"relevance"`
}

// Search performs a case-insensitive substring search across all resume sections.
// Relevance is incremented for each match within a result.
func Search(resume *models.Resume, query string) []Result {
	if query == "" {
		return nil
	}
	q := strings.ToLower(query)
	var results []Result

	// Personal info
	pi := resume.PersonalInfo
	results = append(results, matchStrings(q, "personal_info", "name", pi.Name)...)
	results = append(results, matchStrings(q, "personal_info", "title", pi.Title)...)
	results = append(results, matchStrings(q, "personal_info", "location", pi.Location)...)
	results = append(results, matchSlice(q, "personal_info", "emails", pi.Emails)...)
	results = append(results, matchSlice(q, "personal_info", "phones", pi.Phones)...)
	results = append(results, matchSlice(q, "personal_info", "github", pi.GitHub)...)
	results = append(results, matchStrings(q, "personal_info", "linkedin", pi.LinkedIn)...)

	// Summary
	results = append(results, matchStrings(q, "summary", "summary", resume.Summary)...)

	// Experience
	for _, e := range resume.Experience {
		prefix := "experience:" + e.Company
		results = append(results, matchStrings(q, prefix, "title", e.Title)...)
		results = append(results, matchStrings(q, prefix, "company", e.Company)...)
		results = append(results, matchStrings(q, prefix, "location", e.Location)...)
		results = append(results, matchStrings(q, prefix, "team", e.Team)...)
		results = append(results, matchSlice(q, prefix, "techStack", e.TechStack)...)
		results = append(results, matchSlice(q, prefix, "achievements", e.Achievements)...)
	}

	// Education
	for _, ed := range resume.Education {
		prefix := "education:" + ed.Institution
		results = append(results, matchStrings(q, prefix, "degree", ed.Degree)...)
		results = append(results, matchStrings(q, prefix, "field", ed.Field)...)
		results = append(results, matchStrings(q, prefix, "institution", ed.Institution)...)
		results = append(results, matchStrings(q, prefix, "grade", ed.Grade)...)
	}

	// Skills
	skills := resume.TechnicalSkills
	results = append(results, matchSlice(q, "skills", "languages", skills.Languages)...)
	results = append(results, matchSlice(q, "skills", "databases", skills.Databases)...)
	results = append(results, matchSlice(q, "skills", "cloudInfra", skills.CloudInfra)...)
	results = append(results, matchSlice(q, "skills", "specializations", skills.Specializations)...)
	results = append(results, matchSlice(q, "skills", "versionControl", skills.VersionControl)...)

	// Projects
	for _, p := range resume.Projects {
		prefix := "projects:" + p.Name
		results = append(results, matchStrings(q, prefix, "name", p.Name)...)
		results = append(results, matchStrings(q, prefix, "description", p.Description)...)
		results = append(results, matchStrings(q, prefix, "role", p.Role)...)
		results = append(results, matchStrings(q, prefix, "status", p.Status)...)
		results = append(results, matchSlice(q, prefix, "techStack", p.TechStack)...)
		results = append(results, matchSlice(q, prefix, "highlights", p.Highlights)...)
	}

	// Open Source
	for _, os := range resume.OpenSource {
		prefix := "opensource:" + os.Name
		results = append(results, matchStrings(q, prefix, "name", os.Name)...)
		results = append(results, matchStrings(q, prefix, "description", os.Description)...)
		results = append(results, matchStrings(q, prefix, "language", os.Language)...)
		results = append(results, matchSlice(q, prefix, "highlights", os.Highlights)...)
	}

	// Certifications
	for _, c := range resume.Certifications {
		prefix := "certifications:" + c.Name
		results = append(results, matchStrings(q, prefix, "name", c.Name)...)
		results = append(results, matchStrings(q, prefix, "issuer", c.Issuer)...)
	}

	// Awards
	for _, a := range resume.Awards {
		prefix := "awards:" + a.Title
		results = append(results, matchStrings(q, prefix, "title", a.Title)...)
		results = append(results, matchStrings(q, prefix, "issuer", a.Issuer)...)
		results = append(results, matchStrings(q, prefix, "description", a.Description)...)
	}

	// Interests
	results = append(results, matchSlice(q, "interests", "interests", resume.Interests)...)

	return results
}

func matchStrings(query, section, field, value string) []Result {
	if value == "" {
		return nil
	}
	if strings.Contains(strings.ToLower(value), query) {
		return []Result{{Section: section, Field: field, Value: value, Relevance: 1}}
	}
	return nil
}

func matchSlice(query, section, field string, values []string) []Result {
	var results []Result
	for _, v := range values {
		if strings.Contains(strings.ToLower(v), query) {
			results = append(results, Result{Section: section, Field: field, Value: v, Relevance: 1})
		}
	}
	return results
}
