package cvpdf

import (
	"bytes"
	"strings"
	"testing"

	"github.com/vbroendum/portfolio/api/internal/models"
)

func strPtr(s string) *string { return &s }

func TestGenerate(t *testing.T) {
	settings := map[string]map[string]any{
		"site": {
			"title":       "Victor Brøndum",
			"tagline":     "Frontend & Full-Stack Developer",
			"description": "Building **fast** web and mobile apps with [React](https://react.dev) and Go.",
			"location":    "Odense, Denmark",
			"email":       "vbroendum@gmail.com",
		},
		"socials": {
			"links": []any{
				map[string]any{"label": "GitHub", "url": "https://github.com/vbroendum"},
				map[string]any{"label": "LinkedIn", "url": "https://linkedin.com/in/vbroendum"},
			},
		},
	}

	entries := []models.CVEntry{
		{
			Kind:                models.CVExperience,
			Title:               "Frontend Developer",
			Organization:        "Social Vibes",
			Location:            "Denmark",
			StartDate:           strPtr("2025-01-01"),
			IsCurrent:           true,
			DescriptionMarkdown: "Led frontend modernisation with æøå and **reusable** components.",
			Highlights: []string{
				"Rewrote mobile app from Angular/Ionic to React Native.",
				"Built documentation site in MkDocs.",
			},
		},
		{
			Kind:         models.CVEducation,
			Title:        "PBA in Web Development",
			Organization: "UCL University College",
			Location:     "Odense, Denmark",
			StartDate:    strPtr("2025-08-01"),
			EndDate:      strPtr("2027-01-29"),
			IsCurrent:    true,
		},
		{
			Kind:       models.CVSkill,
			Title:      "Core stack",
			Highlights: []string{"TypeScript", "React", "Next.js", "Go", "PostgreSQL"},
		},
	}

	for _, loc := range []models.Locale{models.LocaleEN, models.LocaleDA} {
		data, err := Generate(loc, entries, settings, "https://vbroendum.com")
		if err != nil {
			t.Fatalf("Generate(%s) failed: %v", loc, err)
		}
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			t.Fatalf("Generate(%s) did not return a PDF header", loc)
		}
		if len(data) < 1000 {
			t.Fatalf("Generate(%s) output unexpectedly small: %d bytes", loc, len(data))
		}
	}
}

func TestFilename(t *testing.T) {
	settings := map[string]map[string]any{
		"site": {"title": "Victor Brøndum"},
	}
	if got := Filename(settings, models.LocaleEN); got != "victor-broendum-cv-en.pdf" {
		t.Fatalf("got %q", got)
	}
	if got := Filename(settings, models.LocaleDA); got != "victor-broendum-cv-da.pdf" {
		t.Fatalf("got %q", got)
	}
	if got := Filename(nil, models.LocaleEN); got != "cv-en.pdf" {
		t.Fatalf("got %q", got)
	}
}

func TestCleanMarkdown(t *testing.T) {
	in := "## Heading\nBuilt with **React**, *TypeScript*, `Go`, and [Next.js](https://nextjs.org)."
	got := cleanMarkdown(in)
	for _, bad := range []string{"##", "**", "`", "https://nextjs.org"} {
		if strings.Contains(got, bad) {
			t.Fatalf("cleanMarkdown left %q in %q", bad, got)
		}
	}
	for _, want := range []string{"Heading", "React", "TypeScript", "Go", "Next.js"} {
		if !strings.Contains(got, want) {
			t.Fatalf("cleanMarkdown dropped %q from %q", want, got)
		}
	}
}
