package site

import (
	"html"
	"html/template"
	"regexp"
	"strings"
)

// Section is one H2 of a long page, for its outline.
type Section struct {
	ID, Title string
}

var h2Open = regexp.MustCompile(`<h2>(.*?)</h2>`)
var tagRe = regexp.MustCompile(`<[^>]+>`)
var notSlug = regexp.MustCompile(`[^a-z0-9]+`)

// outline gives every H2 in body an id ("s-" and its words) and lists them in
// order, for the page's side column.
func outline(body template.HTML) (template.HTML, []Section) {
	var out []Section
	seen := map[string]int{}
	res := h2Open.ReplaceAllStringFunc(string(body), func(m string) string {
		inner := h2Open.FindStringSubmatch(m)[1]
		text := strings.TrimSpace(tagRe.ReplaceAllString(inner, ""))
		id := "s-" + strings.Trim(notSlug.ReplaceAllString(strings.ToLower(strings.ReplaceAll(text, "'", "")), "-"), "-")
		if seen[id]++; seen[id] > 1 {
			id += "-" + string(rune('0'+seen[id]))
		}
		out = append(out, Section{ID: id, Title: html.UnescapeString(text)})
		return `<h2 id="` + id + `">` + inner + `</h2>`
	})
	return template.HTML(res), out //nolint:gosec // our own rendered content
}
