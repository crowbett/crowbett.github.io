package site

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Chapter is one page of a long case: content/cases/<case>/<NN>-<slug>.md.
// NN orders the chapters (1, 2, 3 with no gaps). Front matter keys: title,
// summary (both required) and figure, the caption of fig/<slug>.svg, which a
// line holding only ::figure places in the body. Further figures are
// figure-<name>, the caption of fig/<slug>/<name>.svg, placed by a line
// holding only ::figure <name>. A chapter carries no fixed sections beyond
// Sources, which must come last.
type Chapter struct {
	Case    string // the hub's slug
	Slug    string
	N       int
	Title   string
	Summary string
	Part    string // front matter part: the group the hub's index lists it under
	Body    template.HTML
	Sources template.HTML
	TOC     []Section
	src, md string
	figures []*diagram
}

// URL is the chapter's site-absolute path.
func (c Chapter) URL() string { return "/cases/" + c.Case + "/" + c.Slug + "/" }

// diagram is one inline SVG diagram and its caption, already checked. mark
// is the name its ::figure line carries: empty for a page's main figure.
type diagram struct {
	name, mark, caption, svg string
}

// figName is the name of a further figure: figure-<name> in front matter,
// ::figure <name> in the body.
var figName = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// figLine is a line that places a figure.
var figLine = regexp.MustCompile(`(?m)^::figure(?: (\S+))?$`)

// figureCaption takes front matter key k when it captions a figure: figure
// for the main one, figure-<name> for a further one.
func figureCaption(captions map[string]string, k, v string) bool {
	if k == "figure" {
		captions[""] = v
		return true
	}
	if name, ok := strings.CutPrefix(k, "figure-"); ok && figName.MatchString(name) {
		captions[name] = v
		return true
	}
	return false
}

// loadFigures reads a page's figures: base.svg for the main one and
// base/<name>.svg for each further one, every file captioned and every
// caption filed.
func loadFigures(fsys fs.FS, hub, base string, captions map[string]string) ([]*diagram, error) {
	var out []*diagram
	main, err := loadFigure(fsys, hub, base, captions[""])
	if err != nil {
		return nil, err
	}
	if main != nil {
		out = append(out, main)
	}
	files, err := fs.Glob(fsys, "content/cases/"+hub+"/fig/"+base+"/*.svg")
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		if name := strings.TrimSuffix(path.Base(f), ".svg"); captions[name] == "" {
			return nil, fmt.Errorf("%s needs a figure-%s: caption in front matter", f, name)
		}
	}
	names := make([]string, 0, len(captions))
	for name := range captions {
		if name != "" {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		d, err := loadFigure(fsys, hub, base+"/"+name, captions[name])
		if err != nil {
			return nil, err
		}
		if d == nil {
			return nil, fmt.Errorf("figure-%s caption set but fig/%s/%s.svg is missing", name, base, name)
		}
		d.mark = name
		out = append(out, d)
	}
	return out, nil
}

const (
	figureMark   = "<p>::figure</p>"
	chaptersMark = "<p>::chapters</p>"
	// FigureCap is the most bytes one inline diagram may take: it ships
	// inside the page, whose HTML budget is 60 KiB.
	FigureCap = 24 << 10
)

// tableMark is a ::stats or ::timeline line directly above a table: it
// becomes the table's class.
var tableMark = regexp.MustCompile(`<p>::(stats|timeline)</p>\n<table>`)

// briefMark is a ::brief line directly above a list: the page's at-a-glance
// card.
var briefMark = regexp.MustCompile(`<p>::brief</p>\n<ul>`)

var chapterFile = regexp.MustCompile(`^(\d\d)-([a-z0-9]+(?:-[a-z0-9]+)*)\.md$`)

// loadChapters reads content/cases/<slug>/*.md; a case with none is a
// standalone case.
func loadChapters(fsys fs.FS, slug string) ([]Chapter, error) {
	files, err := fs.Glob(fsys, "content/cases/"+slug+"/*.md")
	if err != nil {
		return nil, err
	}
	var out []Chapter
	for _, f := range files {
		m := chapterFile.FindStringSubmatch(path.Base(f))
		if m == nil {
			return nil, fmt.Errorf("%s: a chapter file is named NN-slug.md", f)
		}
		n, _ := strconv.Atoi(m[1])
		b, err := fs.ReadFile(fsys, f)
		if err != nil {
			return nil, err
		}
		ch, err := parseChapter(fsys, slug, m[2], n, b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		out = append(out, ch)
	}
	slices.SortFunc(out, func(a, b Chapter) int { return a.N - b.N })
	for i, ch := range out {
		if ch.N != i+1 {
			return nil, fmt.Errorf("content/cases/%s: chapters must be numbered 01, 02, 03 with no gaps; found %02d at position %d", slug, ch.N, i+1)
		}
	}
	return out, nil
}

func parseChapter(fsys fs.FS, hub, slug string, n int, src []byte) (Chapter, error) {
	ch := Chapter{Case: hub, Slug: slug, N: n}
	src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
	ch.src = string(src)
	meta, body, err := splitFrontMatter(src)
	if err != nil {
		return ch, err
	}
	ch.md = string(body)
	captions := map[string]string{}
	for k, v := range meta {
		switch k {
		case "title":
			ch.Title = v
		case "summary":
			ch.Summary = v
		case "part":
			ch.Part = v
		default:
			if !figureCaption(captions, k, v) {
				return ch, fmt.Errorf("unknown front matter key %q", k)
			}
		}
	}
	if ch.Title == "" || ch.Summary == "" {
		return ch, fmt.Errorf("title and summary are required")
	}
	if ch.figures, err = loadFigures(fsys, hub, slug, captions); err != nil {
		return ch, err
	}
	if ch.Body, ch.Sources, err = renderLong(ch.md, ch.figures); err != nil {
		return ch, err
	}
	ch.Body, ch.TOC = outline(ch.Body)
	return ch, nil
}

// renderLong renders a hub or chapter body: citations linked, each figure
// in place of its mark, and the Sources section split off and anchored.
func renderLong(md string, figs []*diagram) (body, sources template.HTML, err error) {
	main, src := md, ""
	heads := h2s(md)
	if i := slices.IndexFunc(heads, func(h heading) bool { return h.name == "Sources" }); i >= 0 {
		main, src = md[:heads[i].at], md[heads[i].at:]
	}
	if body, err = renderMarkdown(main); err != nil {
		return "", "", err
	}
	html := citation.ReplaceAllString(string(body), `<a class="cite" href="#src-$1">[$1]</a>`)
	for _, fig := range figs {
		mark := figureMark
		if fig.mark != "" {
			mark = "<p>::figure " + fig.mark + "</p>"
		}
		html = strings.Replace(html, mark, fig.html(), 1)
	}
	html = tableMark.ReplaceAllString(html, `<table class="$1">`)
	html = briefMark.ReplaceAllString(html, `<ul class="brief" aria-label="At a glance">`)
	html = briefLabels(html)
	html = highlightCode(html)
	body = template.HTML(html) //nolint:gosec // our own content files; figures pass checkSVG
	if src != "" {
		if sources, err = renderSources(src); err != nil {
			return "", "", err
		}
	}
	return body, sources, nil
}

func renderSources(md string) (template.HTML, error) {
	h, err := renderMarkdown(md)
	if err != nil {
		return "", err
	}
	n := 0
	s := strings.Replace(string(h), "<h2>Sources</h2>", `<h2 id="sources">Sources</h2>`, 1)
	return template.HTML(listItem.ReplaceAllStringFunc(s, func(string) string { //nolint:gosec // our own content files
		n++
		return `<li id="src-` + strconv.Itoa(n) + `">`
	})), nil
}

func (f *diagram) html() string {
	// Below 560 CSS px a diagram scrolls sideways instead of shrinking its
	// labels past reading; the wrapper is focusable so keys can scroll it.
	return `<figure class="case-fig"><div class="fig-scroll" tabindex="0" role="group" aria-label="Diagram; scrolls sideways on a narrow screen">` + f.svg + `</div><figcaption>` + template.HTMLEscapeString(f.caption) + `</figcaption></figure>`
}

// loadFigure reads content/cases/<hub>/fig/<name>.svg when it exists. A
// figure needs a caption and a caption needs a figure.
func loadFigure(fsys fs.FS, hub, name, caption string) (*diagram, error) {
	file := "content/cases/" + hub + "/fig/" + name + ".svg"
	b, err := fs.ReadFile(fsys, file)
	if errors.Is(err, fs.ErrNotExist) {
		if caption != "" {
			return nil, fmt.Errorf("figure caption set but %s is missing", file)
		}
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if caption == "" {
		return nil, fmt.Errorf("%s needs a figure: caption in front matter", file)
	}
	svg := strings.TrimSpace(strings.ReplaceAll(string(b), "\r\n", "\n"))
	if err := checkSVG(svg); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return &diagram{name: name, caption: caption, svg: svg}, nil
}

var (
	svgElements = []string{"svg", "title", "desc", "g", "defs", "marker", "path", "rect", "circle", "ellipse", "line", "polyline", "polygon", "text", "tspan", "use"}
	svgPaint    = []string{"none", "currentColor", "context-stroke"}
	svgID       = regexp.MustCompile(`^fig-[a-z0-9-]+$`)
)

// checkSVG refuses a diagram that could break the page's rules: it must be
// one <svg> with a viewBox, role="img" and a <title> first; no script,
// style, event handler or external reference (the CSP forbids inline style
// and anything off-site); no literal colour, so the theme's classes paint it
// in light and dark; ids start with fig- so they never meet the page's own.
func checkSVG(svg string) error {
	if len(svg) > FigureCap {
		return fmt.Errorf("figure is %d bytes, over the %d cap", len(svg), FigureCap)
	}
	if u := Unpublishable(svg); u != "" {
		return errors.New(u)
	}
	d := xml.NewDecoder(strings.NewReader(svg))
	d.Strict = true
	depth, elems := 0, 0
	sawTitle := false
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("not well-formed SVG: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := t.Name.Local
			if !slices.Contains(svgElements, name) {
				return fmt.Errorf("element <%s> is not allowed in a figure", name)
			}
			elems++
			if depth == 0 {
				if name != "svg" || elems != 1 {
					return fmt.Errorf("a figure is one <svg> element")
				}
				if attr(t, "viewBox") == "" || attr(t, "role") != "img" {
					return fmt.Errorf("<svg> needs a viewBox and role=\"img\"")
				}
			}
			if depth == 1 && elems == 2 {
				sawTitle = name == "title"
			}
			for _, a := range t.Attr {
				k := a.Name.Local
				switch {
				case k == "style" || strings.HasPrefix(strings.ToLower(k), "on"):
					return fmt.Errorf("attribute %s on <%s> is not allowed", k, name)
				case k == "href" && !strings.HasPrefix(a.Value, "#"):
					return fmt.Errorf("<%s> links outside the figure: %q", name, a.Value)
				case (k == "fill" || k == "stroke" || k == "color" || k == "stop-color") && !slices.Contains(svgPaint, a.Value):
					return fmt.Errorf("<%s> sets %s=%q; paint with a class so both themes work", name, k, a.Value)
				case k == "id" && !svgID.MatchString(a.Value):
					return fmt.Errorf("id %q must match fig-[a-z0-9-]+", a.Value)
				}
			}
			depth++
		case xml.EndElement:
			depth--
		case xml.ProcInst, xml.Directive:
			return fmt.Errorf("a figure has no XML declaration or doctype")
		}
	}
	if !sawTitle {
		return fmt.Errorf("<svg> must start with a <title>")
	}
	return nil
}

func attr(t xml.StartElement, name string) string {
	for _, a := range t.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

// checkLong checks a hub or chapter body: Sources present and last, every
// citation matched, every item cited, the figure placed exactly once when
// there is one, and nothing the identity guard refuses.
func checkLong(md, src string, figs []*diagram) []string {
	var bad []string
	heads := h2s(md)
	if len(heads) == 0 || heads[len(heads)-1].name != "Sources" {
		bad = append(bad, `the last section must be "## Sources"`)
	}
	bad = append(bad, checkCitations(md, heads)...)
	placed := map[string]int{}
	for _, m := range figLine.FindAllStringSubmatch(md, -1) {
		placed[m[1]]++
	}
	for _, fig := range figs {
		line := strings.TrimSpace("::figure " + fig.mark)
		if n := placed[fig.mark]; n != 1 {
			bad = append(bad, fmt.Sprintf("figure %s.svg must be placed once with a %s line, found %d", fig.name, line, n))
		}
		delete(placed, fig.mark)
	}
	for mark := range placed {
		if mark == "" {
			bad = append(bad, "::figure with no fig/<slug>.svg")
		} else {
			bad = append(bad, "::figure "+mark+" with no fig/<slug>/"+mark+".svg")
		}
	}
	for _, m := range []string{"::stats", "::timeline"} {
		if strings.Count(md, m+"\n") != strings.Count(md, m+"\n\n|") {
			bad = append(bad, "a "+m+" line must sit directly above a table, with one blank line between")
		}
	}
	if strings.Count(md, "::brief\n") != strings.Count(md, "::brief\n\n- ") {
		bad = append(bad, "a ::brief line must sit directly above a list, with one blank line between")
	}
	if u := Unpublishable(src); u != "" {
		bad = append(bad, u)
	}
	return bad
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// checkChapters checks a hub's chapters and the hub's own body.
func checkChapters(c Case) []string {
	var bad []string
	if strings.Count(c.md, "\n::chapters\n") != 1 {
		bad = append(bad, "a case with chapters places its index once with a ::chapters line")
	}
	seen := map[string]bool{}
	for _, ch := range c.Chapters {
		if seen[ch.Slug] {
			bad = append(bad, "two chapters share the slug "+ch.Slug)
		}
		seen[ch.Slug] = true
		for _, p := range checkLong(ch.md, ch.src, ch.figures) {
			bad = append(bad, fmt.Sprintf("chapter %02d %s: %s", ch.N, ch.Slug, p))
		}
	}
	return bad
}

// briefLabel is the bold label that opens an at-a-glance item; its closing
// full stop reads as a heading, so the card drops it.
var briefLabel = regexp.MustCompile(`<li><strong>([^<]+?).</strong>`)

// briefLabels drops the full stop from each label inside the at-a-glance card.
func briefLabels(h string) string {
	start := strings.Index(h, `<ul class="brief"`)
	if start < 0 {
		return h
	}
	end := start + strings.Index(h[start:], "</ul>")
	return h[:start] + briefLabel.ReplaceAllString(h[start:end], "<li><strong>$1</strong>") + h[end:]
}
