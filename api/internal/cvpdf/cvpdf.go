// Package cvpdf renders the public CV as a clean, recruiter-friendly A4 PDF
// directly from the live CV entries and site settings stored in Postgres.
package cvpdf

import (
	"bytes"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/go-pdf/fpdf"

	"github.com/vbroendum/portfolio/api/internal/models"
)

const (
	pageW      = 210.0 // A4 width in mm
	pageH      = 297.0 // A4 height in mm
	marginL    = 16.0
	marginR    = 16.0
	marginT    = 15.0
	marginB    = 15.0
	contentW   = pageW - marginL - marginR
	skillColW  = 38.0
	skillGapW  = 4.0
	dateColW   = 44.0
	headerGap  = 4.0
	sectionGap = 6.0
	entryGap   = 4.2
)

// Muted print-safe palette (reads cleanly on screen and in monochrome print).
type rgb struct{ r, g, b int }

var (
	colInk    = rgb{24, 28, 34}
	colMuted  = rgb{75, 85, 99}
	colFaint  = rgb{107, 114, 128}
	colAccent = rgb{67, 56, 150}
	colRule   = rgb{210, 214, 220}
)

type labels struct {
	experience    string
	education     string
	certification string
	skill         string
	other         string
	now           string
	page          string
	months        [12]string
}

var localeLabels = map[models.Locale]labels{
	models.LocaleEN: {
		experience:    "EXPERIENCE",
		education:     "EDUCATION",
		certification: "CERTIFICATIONS",
		skill:         "SKILLS",
		other:         "OTHER",
		now:           "Present",
		page:          "Page %d / %s",
		months:        [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
	},
	models.LocaleDA: {
		experience:    "ERFARING",
		education:     "UDDANNELSE",
		certification: "CERTIFICERINGER",
		skill:         "KOMPETENCER",
		other:         "ANDET",
		now:           "Nu",
		page:          "Side %d / %s",
		months:        [12]string{"jan.", "feb.", "mar.", "apr.", "maj", "jun.", "jul.", "aug.", "sep.", "okt.", "nov.", "dec."},
	},
}

var sectionOrder = []models.CVKind{
	models.CVExperience,
	models.CVEducation,
	models.CVCertification,
	models.CVSkill,
	models.CVOther,
}

func (l labels) sectionTitle(kind models.CVKind) string {
	switch kind {
	case models.CVExperience:
		return l.experience
	case models.CVEducation:
		return l.education
	case models.CVCertification:
		return l.certification
	case models.CVSkill:
		return l.skill
	default:
		return l.other
	}
}

type contactItem struct {
	text string
	href string // empty for plain text (e.g. location)
}

// Filename builds a clean ASCII download filename such as "name-cv-en.pdf".
func Filename(settings map[string]map[string]any, loc models.Locale) string {
	if !loc.Valid() {
		loc = models.DefaultLocale
	}
	name := stringField(settings["site"], "title")
	slug := slugify(name)
	if slug == "" || slug == "portfolio" {
		return fmt.Sprintf("cv-%s.pdf", loc)
	}
	return fmt.Sprintf("%s-cv-%s.pdf", slug, loc)
}

// Generate renders an A4 PDF CV using settings (name, tagline, bio, location,
// email, socials) and cv_entries already localized to loc.
func Generate(loc models.Locale, entries []models.CVEntry, settings map[string]map[string]any, siteURL string) ([]byte, error) {
	if !loc.Valid() {
		loc = models.DefaultLocale
	}
	lbl := localeLabels[loc]

	site := settings["site"]
	name := strings.TrimSpace(stringField(site, "title"))
	if name == "" {
		name = "Curriculum Vitae"
	}
	tagline := strings.TrimSpace(stringField(site, "tagline"))
	description := cleanMarkdown(stringField(site, "description"))
	location := strings.TrimSpace(stringField(site, "location"))
	email := strings.TrimSpace(stringField(site, "email"))
	siteHost := displayHost(siteURL)
	siteHref := ""
	if strings.TrimSpace(siteURL) != "" {
		siteHref = strings.TrimRight(strings.TrimSpace(siteURL), "/") + "/" + string(loc)
	}

	contacts := buildContacts(location, email, siteHost, siteHref, settings["socials"])

	pdf := fpdf.New("P", "mm", "A4", "")
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	t := func(s string) string {
		return tr(normalizeText(s))
	}

	pdf.SetMargins(marginL, marginT, marginR)
	pdf.SetAutoPageBreak(true, marginB)
	pdf.AliasNbPages("{nb}")

	pdf.SetTitle(name+" - CV", true)
	pdf.SetAuthor(name, true)
	if tagline != "" {
		pdf.SetSubject(tagline, true)
	}
	if siteHost != "" {
		pdf.SetCreator(siteHost, true)
	}

	pdf.SetFooterFunc(func() {
		pdf.SetY(-11)
		pdf.SetDrawColor(colRule.r, colRule.g, colRule.b)
		pdf.SetLineWidth(0.2)
		pdf.Line(marginL, pdf.GetY(), pageW-marginR, pdf.GetY())
		pdf.Ln(1.5)
		pdf.SetFont("Helvetica", "", 7.5)
		pdf.SetTextColor(colFaint.r, colFaint.g, colFaint.b)
		if siteHost != "" {
			pdf.CellFormat(contentW/2, 4, t(siteHost), "", 0, "L", false, 0, siteHref)
		} else {
			pdf.CellFormat(contentW/2, 4, "", "", 0, "L", false, 0, "")
		}
		pdf.CellFormat(contentW/2, 4, t(fmt.Sprintf(lbl.page, pdf.PageNo(), "{nb}")), "", 0, "R", false, 0, "")
	})

	pdf.AddPage()

	// ---- Header ---------------------------------------------------------
	pdf.SetFont("Helvetica", "B", 20)
	pdf.SetTextColor(colInk.r, colInk.g, colInk.b)
	pdf.MultiCell(contentW, 8.2, t(name), "", "L", false)

	if tagline != "" {
		pdf.Ln(0.8)
		pdf.SetFont("Helvetica", "", 10.5)
		pdf.SetTextColor(colMuted.r, colMuted.g, colMuted.b)
		pdf.MultiCell(contentW, 5.2, t(tagline), "", "L", false)
	}

	if len(contacts) > 0 {
		pdf.Ln(2.2)
		drawContacts(pdf, contacts, t)
	}

	pdf.Ln(3.2)
	y := pdf.GetY()
	pdf.SetDrawColor(colInk.r, colInk.g, colInk.b)
	pdf.SetLineWidth(0.45)
	pdf.Line(marginL, y, pageW-marginR, y)
	pdf.Ln(headerGap)

	if description != "" {
		pdf.SetFont("Helvetica", "", 9.5)
		pdf.SetTextColor(colInk.r, colInk.g, colInk.b)
		pdf.MultiCell(contentW, 4.6, t(description), "", "L", false)
		pdf.Ln(sectionGap - 1.5)
	}

	// ---- Group entries by kind -----------------------------------------
	byKind := make(map[models.CVKind][]models.CVEntry, len(sectionOrder))
	for _, e := range entries {
		byKind[e.Kind] = append(byKind[e.Kind], e)
	}

	firstSection := true
	for _, kind := range sectionOrder {
		items := byKind[kind]
		if len(items) == 0 {
			continue
		}
		if !firstSection {
			pdf.Ln(sectionGap)
		}
		firstSection = false

		// Keep section heading together with at least its first entry header.
		minStart := 22.0
		if kind == models.CVSkill {
			minStart = 16.0
		}
		ensureSpace(pdf, minStart)
		drawSectionHead(pdf, t(lbl.sectionTitle(kind)))

		if kind == models.CVSkill {
			drawSkills(pdf, items, t)
			continue
		}

		for i, e := range items {
			if i > 0 {
				pdf.Ln(entryGap)
			}
			drawEntry(pdf, e, lbl, t)
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func drawContacts(pdf *fpdf.Fpdf, items []contactItem, t func(string) string) {
	pdf.SetFont("Helvetica", "", 8.8)
	const sep = "  |  "
	const lineH = 4.6
	sepW := pdf.GetStringWidth(t(sep))
	x := marginL
	maxX := pageW - marginR

	for i, item := range items {
		label := t(item.text)
		w := pdf.GetStringWidth(label)
		need := w
		if x > marginL {
			need += sepW
		}
		if x > marginL && x+need > maxX {
			pdf.Ln(lineH)
			x = marginL
		}
		if x > marginL {
			pdf.SetTextColor(colFaint.r, colFaint.g, colFaint.b)
			pdf.SetX(x)
			pdf.CellFormat(sepW, lineH, t(sep), "", 0, "L", false, 0, "")
			x += sepW
		}
		pdf.SetX(x)
		if item.href != "" {
			pdf.SetTextColor(colAccent.r, colAccent.g, colAccent.b)
		} else {
			pdf.SetTextColor(colMuted.r, colMuted.g, colMuted.b)
		}
		pdf.CellFormat(w, lineH, label, "", 0, "L", false, 0, item.href)
		x += w
		if i == len(items)-1 {
			pdf.Ln(lineH)
		}
	}
}

func drawSectionHead(pdf *fpdf.Fpdf, title string) {
	pdf.SetFont("Helvetica", "B", 8.8)
	pdf.SetTextColor(colAccent.r, colAccent.g, colAccent.b)
	pdf.CellFormat(contentW, 4.5, title, "", 1, "L", false, 0, "")
	y := pdf.GetY() + 0.4
	pdf.SetDrawColor(colRule.r, colRule.g, colRule.b)
	pdf.SetLineWidth(0.25)
	pdf.Line(marginL, y, pageW-marginR, y)
	pdf.Ln(2.8)
}

func drawSkills(pdf *fpdf.Fpdf, items []models.CVEntry, t func(string) string) {
	const lineH = 4.6
	listW := contentW - skillColW - skillGapW

	for i, e := range items {
		skills := make([]string, 0, len(e.Highlights))
		for _, s := range e.Highlights {
			if s = strings.TrimSpace(s); s != "" {
				skills = append(skills, s)
			}
		}
		if len(skills) == 0 && strings.TrimSpace(e.Title) == "" {
			continue
		}
		joined := t(strings.Join(skills, ", "))
		pdf.SetFont("Helvetica", "", 9.2)
		lines := pdf.SplitLines([]byte(joined), listW)
		rowH := float64(max(1, len(lines))) * lineH
		ensureSpace(pdf, rowH)

		if i > 0 {
			pdf.Ln(1.2)
		}
		y := pdf.GetY()

		// Category label on the left
		pdf.SetFont("Helvetica", "B", 9.0)
		pdf.SetTextColor(colInk.r, colInk.g, colInk.b)
		pdf.SetXY(marginL, y)
		pdf.MultiCell(skillColW, lineH, t(strings.TrimSpace(e.Title)), "", "L", false)
		leftEnd := pdf.GetY()

		// Skill list on the right
		pdf.SetFont("Helvetica", "", 9.2)
		pdf.SetTextColor(colMuted.r, colMuted.g, colMuted.b)
		pdf.SetXY(marginL+skillColW+skillGapW, y)
		pdf.MultiCell(listW, lineH, joined, "", "L", false)
		rightEnd := pdf.GetY()

		pdf.SetY(max(leftEnd, rightEnd))
	}
}

func drawEntry(pdf *fpdf.Fpdf, e models.CVEntry, lbl labels, t func(string) string) {
	// Estimate enough height to keep the title, date, location, and first line
	// of body/highlights together on the same page.
	ensureSpace(pdf, 16.0)

	titleColW := contentW - dateColW - 4.0
	startY := pdf.GetY()

	dateRange := formatRange(e, lbl)

	// Right-aligned date range first (same top baseline as title).
	if dateRange != "" {
		pdf.SetFont("Helvetica", "", 8.6)
		pdf.SetTextColor(colFaint.r, colFaint.g, colFaint.b)
		pdf.SetXY(marginL+titleColW+4.0, startY+0.4)
		pdf.CellFormat(dateColW, 4.5, t(dateRange), "", 0, "R", false, 0, "")
	}

	// Title and organization on the left.
	pdf.SetXY(marginL, startY)
	title := strings.TrimSpace(e.Title)
	org := strings.TrimSpace(e.Organization)
	head := title
	if org != "" {
		if head != "" {
			head += " - " + org
		} else {
			head = org
		}
	}
	pdf.SetFont("Helvetica", "B", 10.2)
	pdf.SetTextColor(colInk.r, colInk.g, colInk.b)
	if dateRange == "" {
		pdf.MultiCell(contentW, 4.8, t(head), "", "L", false)
	} else {
		pdf.MultiCell(titleColW, 4.8, t(head), "", "L", false)
	}

	if loc := strings.TrimSpace(e.Location); loc != "" {
		pdf.SetFont("Helvetica", "I", 8.6)
		pdf.SetTextColor(colFaint.r, colFaint.g, colFaint.b)
		pdf.CellFormat(contentW, 4.0, t(loc), "", 1, "L", false, 0, "")
	}

	if desc := cleanMarkdown(e.DescriptionMarkdown); desc != "" {
		pdf.Ln(0.9)
		pdf.SetFont("Helvetica", "", 9.2)
		pdf.SetTextColor(colInk.r, colInk.g, colInk.b)
		pdf.MultiCell(contentW, 4.4, t(desc), "", "L", false)
	}

	if len(e.Highlights) > 0 {
		pdf.Ln(0.9)
		pdf.SetFont("Helvetica", "", 9.0)
		const bulletIndent = 4.2
		const lineH = 4.3
		for _, h := range e.Highlights {
			h = strings.TrimSpace(h)
			if h == "" {
				continue
			}
			bulletW := contentW - bulletIndent
			text := t(cleanMarkdown(h))
			lines := pdf.SplitLines([]byte(text), bulletW)
			ensureSpace(pdf, float64(max(1, len(lines)))*lineH)

			y := pdf.GetY()
			pdf.SetTextColor(colFaint.r, colFaint.g, colFaint.b)
			pdf.SetXY(marginL+1.0, y)
			pdf.CellFormat(bulletIndent-1.0, lineH, "-", "", 0, "L", false, 0, "")

			pdf.SetTextColor(colMuted.r, colMuted.g, colMuted.b)
			pdf.SetXY(marginL+bulletIndent, y)
			pdf.MultiCell(bulletW, lineH, text, "", "L", false)
		}
	}
}

func ensureSpace(pdf *fpdf.Fpdf, needed float64) {
	if pdf.GetY()+needed > pageH-marginB {
		pdf.AddPage()
	}
}

func buildContacts(location, email, siteHost, siteHref string, socials map[string]any) []contactItem {
	var out []contactItem
	if location != "" {
		out = append(out, contactItem{text: location})
	}
	if email != "" {
		out = append(out, contactItem{text: email, href: "mailto:" + email})
	}
	if siteHost != "" && siteHref != "" {
		out = append(out, contactItem{text: siteHost, href: siteHref})
	}

	// Include configured social links (LinkedIn, GitHub, etc.).
	rawLinks, ok := socials["links"].([]any)
	if !ok {
		return out
	}
	for _, raw := range rawLinks {
		m, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		href := strings.TrimSpace(stringField(m, "url"))
		if !isSafeLink(href) {
			continue
		}
		label := strings.TrimSpace(stringField(m, "label"))
		if label == "" {
			label = displayHost(href)
		}
		if label == "" {
			continue
		}
		out = append(out, contactItem{text: label, href: href})
	}
	return out
}

func isSafeLink(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false
	}
	return u.Scheme == "https" || u.Scheme == "http"
}

func displayHost(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return strings.TrimRight(raw, "/")
	}
	host := strings.TrimPrefix(u.Host, "www.")
	return host
}

func formatRange(e models.CVEntry, lbl labels) string {
	start := formatMonth(e.StartDate, lbl)
	end := ""
	if e.IsCurrent {
		end = lbl.now
	} else {
		end = formatMonth(e.EndDate, lbl)
	}
	if start == "" && end == "" {
		return ""
	}
	if start == "" {
		return end
	}
	if end == "" {
		return start
	}
	return start + " - " + end
}

func formatMonth(value *string, lbl labels) string {
	if value == nil || *value == "" {
		return ""
	}
	t, err := time.Parse("2006-01-02", *value)
	if err != nil {
		return *value
	}
	return fmt.Sprintf("%s %d", lbl.months[t.Month()-1], t.Year())
}

func stringField(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	s, _ := m[key].(string)
	return s
}

func slugify(s string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case r == 'æ':
			b.WriteString("ae")
			lastDash = false
		case r == 'ø':
			b.WriteString("oe")
			lastDash = false
		case r == 'å':
			b.WriteString("aa")
			lastDash = false
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		case unicode.IsSpace(r) || r == '-' || r == '_':
			if b.Len() > 0 && !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.TrimRight(b.String(), "-")
}

var (
	mdLinkRe    = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	mdBoldRe    = regexp.MustCompile(`\*\*([^*]+)\*\*|__([^_]+)__`)
	mdItalicRe  = regexp.MustCompile(`\*([^*\n]+)\*|_([^_\n]+)_`)
	mdCodeRe    = regexp.MustCompile("`([^`]+)`")
	mdHeadingRe = regexp.MustCompile(`(?m)^#{1,6}\s+`)
	mdBlankRe   = regexp.MustCompile(`\n{3,}`)
)

// cleanMarkdown turns lightweight markdown into clean plain text for PDF output.
func cleanMarkdown(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	s = mdLinkRe.ReplaceAllString(s, "$1")
	s = mdHeadingRe.ReplaceAllString(s, "")
	s = mdBoldRe.ReplaceAllString(s, "$1$2")
	s = mdItalicRe.ReplaceAllString(s, "$1$2")
	s = mdCodeRe.ReplaceAllString(s, "$1")
	s = mdBlankRe.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

// normalizeText replaces a few common non-cp1252 characters and dash variants
// so the standard PDF font never prints garbled glyphs.
var textReplacer = strings.NewReplacer(
	"\u2014", "-", // em dash
	"\u2013", "-", // en dash
	"\u2018", "'",
	"\u2019", "'",
	"\u201c", `"`,
	"\u201d", `"`,
	"\u2026", "...",
	"\u2192", "->",
	"\u2190", "<-",
	"\u00a0", " ",
)

func normalizeText(s string) string {
	return textReplacer.Replace(s)
}
