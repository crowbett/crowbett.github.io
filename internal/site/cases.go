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
	"github.com/yuin/goldmark/extension"
)

// Case is one entry in content/cases/<slug>.md: front matter, then Markdown.
//
// Keys: title, project (a project slug, or empty), summary, role, timeline,
// stack, status (all required) and order (int >= 1; lower first). The body
// holds the CaseSections as H2 headings, in that order, unless the case has
// chapters (content/cases/<slug>/): then it is a hub, its body needs only a
// closing Sources section and a ::chapters line where the chapter index goes,
// and front matter figure captions fig/index.svg, placed by a ::figure line.
// A number is cited with a literal [n] that points at item n of the numbered
// Sources list.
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
	BodyRest template.HTML // a case with chapters: the body after its index
	Sources  template.HTML // the Sources section, items anchored #src-n
	TOC      []Section     // a case with chapters: its H2s, for the side column
	Chapters []Chapter     // content/cases/<slug>/NN-*.md, in order
	src      string        // the whole file
	md       string        // the Markdown after the front matter
	figures  []*diagram
	captions map[string]string // front matter figure and figure-<name>: captions of fig/index.svg and fig/index/<name>.svg
}

// Hub reports whether the case is a hub over chapters rather than one page.
func (c Case) Hub() bool { return len(c.Chapters) > 0 }

// Chapter returns chapter n (from 1), or nil.
func (c Case) Chapter(n int) *Chapter {
	if n < 1 || n > len(c.Chapters) {
		return nil
	}
	return &c.Chapters[n-1]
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
		if c.Chapters, err = loadChapters(fsys, c.Slug); err != nil {
			return nil, err
		}
		if err := c.renderHub(fsys); err != nil {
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
			if c.captions == nil {
				c.captions = map[string]string{}
			}
			if !figureCaption(c.captions, k, v) {
				return c, fmt.Errorf("unknown front matter key %q", k)
			}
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

// renderHub re-renders a case that has chapters: its figure in place and its
// body split at the chapter index.
func (c *Case) renderHub(fsys fs.FS) error {
	if !c.Hub() {
		if len(c.captions) > 0 {
			return fmt.Errorf("only a case with chapters carries a figure")
		}
		return nil
	}
	var err error
	if c.figures, err = loadFigures(fsys, c.Slug, "index", c.captions); err != nil {
		return err
	}
	body, sources, err := renderLong(c.md, c.figures)
	if err != nil {
		return err
	}
	body, c.TOC = outline(body)
	before, after, _ := strings.Cut(string(body), chaptersMark)
	c.Body, c.BodyRest, c.Sources = template.HTML(before), template.HTML(after), sources //nolint:gosec // rendered from our own content
	return nil
}

// caseMarkdown is goldmark with GFM tables: cases carry tables of numbers.
// Raw HTML stays escaped.
var caseMarkdown = goldmark.New(goldmark.WithExtensions(extension.Table))

func renderMarkdown(md string) (template.HTML, error) {
	var html bytes.Buffer
	if err := caseMarkdown.Convert([]byte(md), &html); err != nil {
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

// Part is a run of a hub's chapters that share a front matter part.
type Part struct {
	N        int // 1-based
	Name     string
	Chapters []Chapter
}

// Parts groups the chapters into their parts, in order. Chapters with no
// part form one unnamed part.
func (c Case) Parts() []Part {
	var out []Part
	for _, ch := range c.Chapters {
		if len(out) == 0 || out[len(out)-1].Name != ch.Part {
			out = append(out, Part{N: len(out) + 1, Name: ch.Part})
		}
		out[len(out)-1].Chapters = append(out[len(out)-1].Chapters, ch)
	}
	return out
}
