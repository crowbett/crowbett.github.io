package site

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
)

// Case is one entry in content/cases/<slug>.md: front matter, then Markdown.
//
// Keys: title, project (a project slug, or empty), summary, role, timeline,
// stack, status (all required) and order (int >= 1; lower first). The body
// holds the CaseSections as H2 headings, in that order. A number is cited
// with a literal [n] that points at item n of the numbered Sources list.
type Case struct {
	Slug     string
	Title    string
	Project  string
	Summary  string
	Role     string
	Timeline string
	Stack    string
	Status   string
	Order    int
	Body     template.HTML // everything before Sources, citations linked
	Sources  template.HTML // the Sources section, items anchored #src-n
	src      string        // the whole file
	md       string        // the Markdown after the front matter
}

// CaseSections are the H2 headings every case carries, in order.
var CaseSections = []string{
	"At a glance", "The problem", "Constraints", "What I built", "Decisions",
	"When it broke", "Results", "What I'd do differently", "How I worked", "Sources",
}

var (
	citation = regexp.MustCompile(`\[(\d+)\]`)
	listItem = regexp.MustCompile(`<li>`)
)

// LoadCases parses every content/cases/*.md in fsys, sorted by Order then
// Slug. A case's project, when set, must be one of projects.
func LoadCases(fsys fs.FS, projects []Project) ([]Case, error) {
	files, err := fs.Glob(fsys, "content/cases/*.md")
	if err != nil {
		return nil, err
	}
	var out []Case
	for _, f := range files {
		b, err := fs.ReadFile(fsys, f)
		if err != nil {
			return nil, err
		}
		c, err := parseCase(strings.TrimSuffix(path.Base(f), ".md"), b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		if c.Project != "" && !slices.ContainsFunc(projects, func(p Project) bool { return p.Slug == c.Project }) {
			return nil, fmt.Errorf("%s: project %q is not a project slug", f, c.Project)
		}
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b Case) int {
		if a.Order != b.Order {
			return a.Order - b.Order
		}
		return strings.Compare(a.Slug, b.Slug)
	})
	return out, nil
}

func parseCase(slug string, src []byte) (Case, error) {
	c := Case{Slug: slug}
	src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
	c.src = string(src)
	meta, body, err := splitFrontMatter(src)
	if err != nil {
		return c, err
	}
	c.md = string(body)
	for k, v := range meta {
		switch k {
		case "title":
			c.Title = v
		case "project":
			c.Project = v
		case "summary":
			c.Summary = v
		case "role":
			c.Role = v
		case "timeline":
			c.Timeline = v
		case "stack":
			c.Stack = v
		case "status":
			c.Status = v
		case "order":
			if c.Order, err = strconv.Atoi(v); err != nil {
				return c, fmt.Errorf("order %q: %w", v, err)
			}
		default:
			return c, fmt.Errorf("unknown front matter key %q", k)
		}
	}
	for k, v := range map[string]string{"title": c.Title, "summary": c.Summary, "role": c.Role, "timeline": c.Timeline, "stack": c.Stack, "status": c.Status} {
		if v == "" {
			return c, fmt.Errorf("%s is required", k)
		}
	}
	if c.Order < 1 {
		return c, fmt.Errorf("order is required and must be 1 or more")
	}
	main, sources := c.md, ""
	if i := slices.IndexFunc(h2s(c.md), func(h heading) bool { return h.name == "Sources" }); i >= 0 {
		at := h2s(c.md)[i].at
		main, sources = c.md[:at], c.md[at:]
	}
	if c.Body, err = renderMarkdown(main); err != nil {
		return c, err
	}
	c.Body = template.HTML(citation.ReplaceAllString(string(c.Body), `<a class="cite" href="#src-$1">[$1]</a>`)) //nolint:gosec // our own content files
	if sources != "" {
		h, err := renderMarkdown(sources)
		if err != nil {
			return c, err
		}
		n := 0
		h = template.HTML(strings.Replace(string(h), "<h2>Sources</h2>", `<h2 id="sources">Sources</h2>`, 1)) //nolint:gosec // our own content files
		c.Sources = template.HTML(listItem.ReplaceAllStringFunc(string(h), func(string) string {              //nolint:gosec // our own content files
			n++
			return `<li id="src-` + strconv.Itoa(n) + `">`
		}))
	}
	return c, nil
}

func renderMarkdown(md string) (template.HTML, error) {
	var html bytes.Buffer
	if err := goldmark.Convert([]byte(md), &html); err != nil {
		return "", err
	}
	return template.HTML(html.String()), nil //nolint:gosec // our own content files, not user input
}

// heading is one H2 in a case body and the byte offset where its line starts.
type heading struct {
	name string
	at   int
}

// h2s lists the "## " headings of md outside fenced code.
func h2s(md string) []heading {
	var out []heading
	fenced := false
	at := 0
	for _, line := range strings.SplitAfter(md, "\n") {
		switch {
		case strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~"):
			fenced = !fenced
		case !fenced && strings.HasPrefix(line, "## "):
			out = append(out, heading{strings.TrimSpace(line[3:]), at})
		}
		at += len(line)
	}
	return out
}
