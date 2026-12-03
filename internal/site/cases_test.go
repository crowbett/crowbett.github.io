package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func goodCase() string {
	var b strings.Builder
	b.WriteString("---\ntitle: A case\nproject: demo\nsummary: One sentence.\nrole: Only engineer\ntimeline: 2026-01 to 2026-02\nstack: Go, SQL\nstatus: Shipped\norder: 2\n---\n")
	for _, s := range CaseSections {
		b.WriteString("## " + s + "\n\n")
		switch s {
		case "At a glance":
			b.WriteString("A measured fact. [1] And another. [2]\n\n")
		case "Decisions":
			b.WriteString("### One\n\nChose X. [1]\n\n")
		case "Sources":
			b.WriteString("1. `repo` a.md — what, 2026-01-01\n2. `repo` b.md — what, 2026-01-02\n\nSource is private; available on request.\n")
		default:
			b.WriteString("Text.\n\n")
		}
	}
	return b.String()
}

func mustCase(t *testing.T, src string) Case {
	t.Helper()
	c, err := parseCase("c", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestParseCase(t *testing.T) {
	c := mustCase(t, goodCase())
	if c.Title != "A case" || c.Project != "demo" || c.Order != 2 || c.Stack != "Go, SQL" {
		t.Fatalf("parsed wrong: %+v", c)
	}
	if !strings.Contains(string(c.Body), `<a class="cite" href="#src-1">[1]</a>`) || strings.Contains(string(c.Body), "Sources") {
		t.Fatalf("body: %s", c.Body)
	}
	if !strings.Contains(string(c.Sources), `<li id="src-2">`) || !strings.Contains(string(c.Sources), `id="sources"`) {
		t.Fatalf("sources: %s", c.Sources)
	}
}

func TestParseCaseRejects(t *testing.T) {
	good := goodCase()
	cases := map[string]string{
		"no front matter":  "just text",
		"missing title":    strings.Replace(good, "title: A case\n", "", 1),
		"missing summary":  strings.Replace(good, "summary: One sentence.\n", "", 1),
		"missing role":     strings.Replace(good, "role: Only engineer\n", "", 1),
		"missing timeline": strings.Replace(good, "timeline: 2026-01 to 2026-02\n", "", 1),
		"missing stack":    strings.Replace(good, "stack: Go, SQL\n", "", 1),
		"missing status":   strings.Replace(good, "status: Shipped\n", "", 1),
		"missing order":    strings.Replace(good, "order: 2\n", "", 1),
		"bad order":        strings.Replace(good, "order: 2", "order: two", 1),
		"unknown key":      strings.Replace(good, "order: 2", "order: 2\ncolour: red", 1),
	}
	for name, src := range cases {
		if _, err := parseCase("c", []byte(src)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestCheckCase(t *testing.T) {
	good := goodCase()
	if bad := checkCase(mustCase(t, good)); len(bad) != 0 {
		t.Fatalf("good case failed: %v", bad)
	}
	moved := strings.Replace(strings.Replace(good, "## Constraints", "## TMP", 1), "## The problem", "## Constraints", 1)
	moved = strings.Replace(moved, "## TMP", "## The problem", 1)
	bad := map[string]struct{ src, want string }{
		"missing section":       {strings.Replace(good, "## Results", "## Outcomes", 1), `missing section "Results"`},
		"sections out of order": {moved, "out of order"},
		"citation no item":      {strings.Replace(good, "Chose X. [1]", "Chose X. [3]", 1), "[3] cites no Sources item"},
		"unnumbered sources":    {strings.Replace(good, "2. `repo` b.md", "3. `repo` b.md", 1), "numbered 1, 2, 3"},
		"surname":               {strings.Replace(good, "Text.", "Text by Jouett.", 1), "must not publish"},
		"email":                 {strings.Replace(good, "Text.", "Mail a@b.co.", 1), "must not publish"},
	}
	bad["item never cited"] = struct{ src, want string }{strings.Replace(strings.Replace(good, " And another. [2]", "", 1), "Chose X. [1]", "Chose X. [1]", 1), "Sources item 2 is never cited"}
	for name, b := range bad {
		got := strings.Join(checkCase(mustCase(t, b.src)), "; ")
		if !strings.Contains(got, b.want) {
			t.Errorf("%s: got %q, want %q", name, got, b.want)
		}
	}
	if got := checkCase(mustCase(t, strings.Replace(good, "Text.", "See [the doc](http://x.co/a).", 1))); len(got) != 0 {
		t.Errorf("a link counted as a citation: %v", got)
	}
}

func TestLoadCasesProject(t *testing.T) {
	src := fstest.MapFS{"content/cases/c.md": {Data: []byte(goodCase())}}
	if _, err := LoadCases(src, []Project{{Slug: "demo"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCases(src, []Project{{Slug: "other"}}); err == nil || !strings.Contains(err.Error(), "not a project slug") {
		t.Fatalf("unknown project accepted: %v", err)
	}
}

func caseFS(c string) fstest.MapFS {
	src := testFS(goodProject)
	src["content/cases/c.md"] = &fstest.MapFile{Data: []byte(c)}
	src["templates/cases.html"] = &fstest.MapFile{Data: []byte(`
{{define "cases"}}<html lang="en"><title>t</title><meta name="description"><meta name="viewport">{{range .Cases}}<a href="/cases/{{.Slug}}/">{{.Title}}</a>{{end}}{{end}}
{{define "case"}}<html lang="en"><title>t</title><meta name="description"><meta name="viewport">{{with .Case}}<a href="/cases/">i</a>{{.Body}}{{.Sources}}{{end}}{{end}}`)}
	src["templates/all.html"] = &fstest.MapFile{Data: []byte(strings.Replace(string(src["templates/all.html"].Data), `{{define "project"}}`, `{{define "project"}}{{with caseFor .Project.Slug}}<a href="/cases/{{.Slug}}/">Read the case study</a>{{end}}`, 1))}
	return src
}

func TestBuildCases(t *testing.T) {
	out := t.TempDir()
	if err := Build(Config{Src: caseFS(goodCase()), Out: out, Owner: DefaultOwner, Now: time.Now()}); err != nil {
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
	if !strings.Contains(read("cases/index.html"), `href="/cases/c/"`) || !strings.Contains(read("cases/c/index.html"), `href="#src-1"`) {
		t.Error("case pages not rendered")
	}
	if !strings.Contains(read("projects/demo/index.html"), "Read the case study") {
		t.Error("project page has no case link")
	}
	if sm := read("sitemap.xml"); !strings.Contains(sm, "/cases/</loc>") || !strings.Contains(sm, "/cases/c/</loc>") {
		t.Errorf("sitemap lacks cases: %s", sm)
	}
}

func TestBuildCasesFailOnBadCase(t *testing.T) {
	err := Build(Config{Src: caseFS(strings.Replace(goodCase(), "Chose X. [1]", "Chose X. [9]", 1)), Out: t.TempDir(), Owner: DefaultOwner, Now: time.Now()})
	if err == nil || !strings.Contains(err.Error(), "[9] cites no Sources item") {
		t.Fatalf("build accepted a bad case: %v", err)
	}
}

func TestCasePageBudget(t *testing.T) {
	out := t.TempDir()
	big := strings.Replace(goodCase(), "Text.", strings.Repeat("word ", Budgets.PageHTML/4), 1)
	if err := Build(Config{Src: caseFS(big), Out: out, Owner: DefaultOwner, Now: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := Check(out); err == nil || !strings.Contains(err.Error(), "cases/c/index.html") {
		t.Fatalf("oversized case page passed Check: %v", err)
	}
}
