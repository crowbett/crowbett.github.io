package site

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

const (
	goodHub = "---\ntitle: A long case\nproject:\nsummary: One sentence.\nrole: Only engineer\ntimeline: 2026-01 to 2026-02\nstack: Go\nstatus: Shipped\norder: 1\nfigure: The whole system.\n---\n" +
		"## The story\n\nIt began. [1]\n\n::figure\n\n## Chapters\n\n::chapters\n\n## After\n\nThen. [2]\n\n## Sources\n\n1. `repo` a — what, 2026-01-01\n2. `repo` b — what, 2026-01-02\n"
	goodFig = `<svg viewBox="0 0 100 40" role="img" aria-labelledby="fig-t"><title id="fig-t">Boxes</title><defs><marker id="fig-a"><path d="M0 0L4 2L0 4z" fill="currentColor"/></marker></defs><rect class="f-acc" width="10" height="10"/><line class="s-ink" x1="0" y1="0" x2="9" y2="9" marker-end="url(#fig-a)"/><text x="1" y="30">A <tspan class="t-dim">b</tspan></text></svg>`
)

func goodChapter(title string) string {
	return "---\ntitle: " + title + "\nsummary: What this chapter covers.\n---\n## Part\n\nA fact. [1]\n\n## Sources\n\n1. `repo` c — what, 2026-01-03\n"
}

func hubFS() fstest.MapFS {
	return fstest.MapFS{
		"content/cases/long.md":                {Data: []byte(goodHub)},
		"content/cases/long/fig/index.svg":     {Data: []byte(goodFig)},
		"content/cases/long/01-first-steps.md": {Data: []byte(goodChapter("First steps"))},
		"content/cases/long/02-second.md":      {Data: []byte(strings.Replace(goodChapter("Second"), "---\n## Part", "figure: A flow.\n---\n## Part\n\n::figure", 1))},
		"content/cases/long/fig/second.svg":    {Data: []byte(goodFig)},
		"content/cases/long/03-third.md":       {Data: []byte(goodChapter("Third"))},
	}
}

func TestLoadChapters(t *testing.T) {
	cs, err := LoadCases(hubFS(), nil)
	if err != nil {
		t.Fatal(err)
	}
	c := cs[0]
	if !c.Hub() || len(c.Chapters) != 3 || c.Chapters[0].Slug != "first-steps" || c.Chapters[2].N != 3 {
		t.Fatalf("chapters: %+v", c.Chapters)
	}
	if c.Chapter(0) != nil || c.Chapter(4) != nil || c.Chapter(2).Title != "Second" {
		t.Fatal("Chapter(n) is wrong at the edges")
	}
	if got := c.Chapters[1].URL(); got != "/cases/long/second/" {
		t.Fatalf("URL %q", got)
	}
	if !strings.Contains(string(c.Body), `<div class="fig-scroll" tabindex="0" role="group" aria-label="Diagram; scrolls sideways on a narrow screen"><svg`) || !strings.Contains(string(c.Body), "<figcaption>The whole system.</figcaption>") {
		t.Fatalf("hub figure not placed: %s", c.Body)
	}
	if strings.Contains(string(c.Body), "::chapters") || !strings.Contains(string(c.BodyRest), "Then.") {
		t.Fatalf("hub body not split at the index: %s | %s", c.Body, c.BodyRest)
	}
	if !strings.Contains(string(c.Chapters[1].Body), "<figcaption>A flow.</figcaption>") {
		t.Fatal("chapter figure not placed")
	}
	if bad := CheckCases(cs); bad != nil {
		t.Fatal(bad)
	}
}

func TestLoadChaptersRejects(t *testing.T) {
	cases := map[string]func(fstest.MapFS){
		"gap in numbering": func(f fstest.MapFS) { f["content/cases/long/05-five.md"] = f["content/cases/long/03-third.md"] },
		"bad file name":    func(f fstest.MapFS) { f["content/cases/long/four.md"] = f["content/cases/long/03-third.md"] },
		"no title": func(f fstest.MapFS) {
			f["content/cases/long/03-third.md"] = &fstest.MapFile{Data: []byte(strings.Replace(goodChapter("x"), "title: x\n", "", 1))}
		},
		"unknown key": func(f fstest.MapFS) {
			f["content/cases/long/03-third.md"] = &fstest.MapFile{Data: []byte(strings.Replace(goodChapter("x"), "title: x\n", "title: x\norder: 3\n", 1))}
		},
		"caption without svg": func(f fstest.MapFS) { delete(f, "content/cases/long/fig/second.svg") },
		"svg without caption": func(f fstest.MapFS) { f["content/cases/long/fig/third.svg"] = &fstest.MapFile{Data: []byte(goodFig)} },
		"figure on a standalone case": func(f fstest.MapFS) {
			f["content/cases/solo.md"] = &fstest.MapFile{Data: []byte(strings.Replace(goodCase(), "order: 2", "order: 2\nfigure: x", 1))}
		},
	}
	for name, mutate := range cases {
		f := hubFS()
		mutate(f)
		if _, err := LoadCases(f, []Project{{Slug: "demo"}}); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestCheckChapters(t *testing.T) {
	bad := map[string]struct {
		file, from, to, want string
	}{
		"hub without index":      {"content/cases/long.md", "::chapters\n", "", "::chapters line"},
		"hub figure unplaced":    {"content/cases/long.md", "::figure\n", "", "placed once"},
		"chapter cites nothing":  {"content/cases/long/03-third.md", "A fact. [1]", "A fact. [2]", "chapter 03 third: [2] cites no Sources item"},
		"chapter sources first":  {"content/cases/long/01-first-steps.md", "2026-01-03\n", "2026-01-03\n\n## Later\n\nMore.\n", `last section must be "## Sources"`},
		"chapter surname":        {"content/cases/long/03-third.md", "A fact.", "Jouett wrote it.", "must not publish"},
		"stray figure mark":      {"content/cases/long/03-third.md", "A fact.", "\n::figure\n\nA fact.", "::figure with no fig"},
		"chapter store hostname": {"content/cases/long/01-first-steps.md", "A fact.", "See shop-x.myshopify.com.", "must not publish"},
	}
	for name, b := range bad {
		f := hubFS()
		f[b.file] = &fstest.MapFile{Data: []byte(strings.Replace(string(f[b.file].Data), b.from, b.to, 1))}
		cs, err := LoadCases(f, nil)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got := ""
		if err := CheckCases(cs); err != nil {
			got = err.Error()
		}
		if !strings.Contains(got, b.want) {
			t.Errorf("%s: got %q, want %q", name, got, b.want)
		}
	}
}

func TestCheckSVG(t *testing.T) {
	if err := checkSVG(goodFig); err != nil {
		t.Fatal(err)
	}
	bad := map[string]string{
		"script":         strings.Replace(goodFig, "<defs>", "<script>alert(1)</script><defs>", 1),
		"style element":  strings.Replace(goodFig, "<defs>", "<style>rect{fill:red}</style><defs>", 1),
		"style attr":     strings.Replace(goodFig, `<rect class`, `<rect style="fill:red" class`, 1),
		"handler":        strings.Replace(goodFig, `<rect class`, `<rect onclick="x()" class`, 1),
		"literal fill":   strings.Replace(goodFig, `<rect class`, `<rect fill="#ff0000" class`, 1),
		"literal stroke": strings.Replace(goodFig, `<line class`, `<line stroke="black" class`, 1),
		"external use":   strings.Replace(goodFig, "<defs>", `<use href="https://x.co/a.svg#b"/><defs>`, 1),
		"foreignObject":  strings.Replace(goodFig, "<defs>", "<foreignObject></foreignObject><defs>", 1),
		"image":          strings.Replace(goodFig, "<defs>", `<image href="#fig-a"/><defs>`, 1),
		"no title":       strings.Replace(goodFig, `<title id="fig-t">Boxes</title>`, "", 1),
		"no role":        strings.Replace(goodFig, ` role="img"`, "", 1),
		"no viewBox":     strings.Replace(goodFig, ` viewBox="0 0 100 40"`, "", 1),
		"bare id":        strings.Replace(goodFig, `id="fig-a"`, `id="arrow"`, 1),
		"two roots":      goodFig + goodFig,
		"doctype":        `<!DOCTYPE svg>` + goodFig,
		"not xml":        strings.Replace(goodFig, "</svg>", "", 1),
		"email":          strings.Replace(goodFig, ">Boxes<", ">a@b.co<", 1),
		"too big":        strings.Replace(goodFig, ">Boxes<", ">"+strings.Repeat("x", FigureCap)+"<", 1),
	}
	for name, svg := range bad {
		if err := checkSVG(svg); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestBuildChapters(t *testing.T) {
	src := caseFS(goodCase())
	for k, v := range hubFS() {
		src[k] = v
	}
	src["templates/cases.html"] = &fstest.MapFile{Data: []byte(string(src["templates/cases.html"].Data) + `
{{define "chapter"}}<html lang="en"><title>t</title><meta name="description"><meta name="viewport"><a href="/cases/{{.Case.Slug}}/">hub</a>{{.Chapter.Body}}{{with .ChPrev}}<a rel="prev" href="{{.URL}}">{{.Label}}</a>{{end}}{{with .ChNext}}<a rel="next" href="{{.URL}}">{{.Label}}</a>{{end}}{{.Chapter.Sources}}{{end}}`)}
	out := t.TempDir()
	if err := Build(Config{Src: src, Out: out, Owner: DefaultOwner, Now: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := Check(out); err != nil {
		t.Fatal(err)
	}
	read := func(p string) string {
		b, err := os.ReadFile(filepath.Join(out, p))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	first, mid, last := read("cases/long/first-steps/index.html"), read("cases/long/second/index.html"), read("cases/long/third/index.html")
	if !strings.Contains(first, `<a rel="prev" href="/cases/long/">Overview</a>`) || !strings.Contains(first, `<a rel="next" href="/cases/long/second/">Chapter 2</a>`) {
		t.Errorf("chapter 1 pager: %s", first)
	}
	if !strings.Contains(mid, `rel="prev" href="/cases/long/first-steps/"`) || !strings.Contains(mid, `rel="next" href="/cases/long/third/"`) {
		t.Errorf("chapter 2 pager: %s", mid)
	}
	if strings.Contains(last, `rel="next"`) {
		t.Errorf("last chapter links onward: %s", last)
	}
	if sm := read("sitemap.xml"); !strings.Contains(sm, "/cases/long/second/</loc>") {
		t.Errorf("sitemap lacks chapters: %s", sm)
	}
}

func TestChapterPageBudget(t *testing.T) {
	src := hubFS()
	src["content/cases/long/03-third.md"] = &fstest.MapFile{Data: []byte(strings.Replace(goodChapter("Third"), "A fact.", strings.Repeat("word ", Budgets.PageHTML/4), 1))}
	all := caseFS(goodCase())
	for k, v := range src {
		all[k] = v
	}
	all["templates/cases.html"] = &fstest.MapFile{Data: []byte(string(all["templates/cases.html"].Data) + `
{{define "chapter"}}<html lang="en"><title>t</title><meta name="description"><meta name="viewport"><a href="/cases/">i</a>{{.Chapter.Body}}{{.Chapter.Sources}}{{end}}`)}
	out := t.TempDir()
	if err := Build(Config{Src: all, Out: out, Owner: DefaultOwner, Now: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := Check(out); err == nil || !strings.Contains(err.Error(), filepath.FromSlash("cases/long/third/index.html")) && !strings.Contains(err.Error(), "cases/long/third/index.html") {
		t.Fatalf("oversized chapter passed Check: %v", err)
	}
}

func TestCaseTablesRender(t *testing.T) {
	h, err := renderMarkdown("| A | B |\n|---|---|\n| 1 | 2 |\n\n<b>raw</b>\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(h), "<table>") || !strings.Contains(string(h), "<td>2</td>") {
		t.Fatalf("table not rendered: %s", h)
	}
	if strings.Contains(string(h), "<b>raw</b>") {
		t.Fatalf("raw HTML passed through: %s", h)
	}
}

func TestTableMarks(t *testing.T) {
	body, _, err := renderLong("::stats\n\n| a | b |\n|---|---|\n| x | 1 |\n\n::timeline\n\n| d | e |\n|---|---|\n| 2026 | y |\n\n| f | g |\n|---|---|\n| z | 2 |\n", nil)
	if err != nil {
		t.Fatal(err)
	}
	h := string(body)
	if !strings.Contains(h, `<table class="stats">`) || !strings.Contains(h, `<table class="timeline">`) || strings.Count(h, "<table>") != 1 || strings.Contains(h, "::") {
		t.Fatalf("marks: %s", h)
	}
	if bad := checkLong("::stats\n\nNot a table.\n\n## Sources\n", "", nil); !strings.Contains(strings.Join(bad, ";"), "::stats line must sit directly above a table") {
		t.Fatalf("stray ::stats accepted: %v", bad)
	}
}

// TestFurtherFigures covers figure-<name>: placed by ::figure <name>, each
// captioned, each file captioned, each mark matched to a file.
func TestFurtherFigures(t *testing.T) {
	withPeak := func() fstest.MapFS {
		f := hubFS()
		f["content/cases/long/02-second.md"] = &fstest.MapFile{Data: []byte(strings.Replace(string(f["content/cases/long/02-second.md"].Data), "figure: A flow.\n", "figure: A flow.\nfigure-peak: The busiest day.\n", 1) + "")}
		f["content/cases/long/02-second.md"].Data = []byte(strings.Replace(string(f["content/cases/long/02-second.md"].Data), "A fact. [1]", "A fact. [1]\n\n::figure peak\n", 1))
		f["content/cases/long/fig/second/peak.svg"] = &fstest.MapFile{Data: []byte(goodFig)}
		return f
	}
	cs, err := LoadCases(withPeak(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if body := string(cs[0].Chapters[1].Body); !strings.Contains(body, "<figcaption>A flow.</figcaption>") || !strings.Contains(body, "<figcaption>The busiest day.</figcaption>") || strings.Contains(body, "::figure") {
		t.Fatalf("figures not both placed: %s", body)
	}
	if bad := CheckCases(cs); bad != nil {
		t.Fatal(bad)
	}

	f := withPeak()
	delete(f, "content/cases/long/fig/second/peak.svg")
	if _, err := LoadCases(f, nil); err == nil || !strings.Contains(err.Error(), "fig/second/peak.svg is missing") {
		t.Errorf("caption without file: %v", err)
	}
	f = withPeak()
	f["content/cases/long/fig/second/extra.svg"] = &fstest.MapFile{Data: []byte(goodFig)}
	if _, err := LoadCases(f, nil); err == nil || !strings.Contains(err.Error(), "figure-extra: caption") {
		t.Errorf("file without caption: %v", err)
	}
	f = withPeak()
	f["content/cases/long/02-second.md"].Data = []byte(strings.Replace(string(f["content/cases/long/02-second.md"].Data), "::figure peak\n", "::figure peak\n\n::figure peak\n\n::figure other\n", 1))
	cs, err = LoadCases(f, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprint(CheckCases(cs))
	if !strings.Contains(got, "::figure peak line, found 2") || !strings.Contains(got, "::figure other with no fig") {
		t.Errorf("placement: %s", got)
	}
}

func TestHighlightCode(t *testing.T) {
	got := highlightCode("<pre><code class=\"language-go\">\t\tif x {\n\t\t\treturn &quot;a&lt;b&quot; // why\n\t\t}\n</code></pre>")
	for _, want := range []string{`<pre class="code" tabindex="0" data-lang="go"><code>`, `<span class="tk">if</span> x {` + "\n\t", `<span class="ts">&#34;a&lt;b&#34;</span>`, `<span class="tc">// why</span>`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	if plain := highlightCode("<pre><code>a &lt; b\n</code></pre>"); plain != `<pre class="code" tabindex="0"><code>a &lt; b`+"\n"+`</code></pre>` {
		t.Errorf("plain block: %s", plain)
	}
}
