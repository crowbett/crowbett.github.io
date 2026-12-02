//go:build e2e

package e2e

import (
	"os"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/crowbett/crowbett.github.io/internal/site"
)

// casesJS checks a case page: the fact strip, every citation landing on its
// Sources item, the strict CSP meta, and no inline script or style.
const casesJS = `(() => {
	const need = (c, m) => { if (!c) throw new Error(m); };
	const facts = [...document.querySelectorAll(".case-facts dt")].map((e) => e.textContent);
	need(facts.join() === "role,timeline,stack,status", "fact strip: " + facts);
	const cites = [...document.querySelectorAll("a.cite")];
	need(cites.length > 0, "no citations");
	for (const a of cites) need(document.querySelector("li" + a.getAttribute("href")), "citation " + a.textContent + " has no Sources item");
	need(document.querySelector("h1") && document.querySelectorAll("h1").length === 1, "one h1");
	need(document.querySelector("section.case-sources h2#sources"), "sources heading");
	const csp = document.querySelector('meta[http-equiv="Content-Security-Policy"]')?.content ?? "";
	need(csp.includes("script-src 'self' 'wasm-unsafe-eval'") && !csp.includes("unsafe-inline"), "CSP: " + csp);
	need(![...document.scripts].some((s) => !s.src), "inline script");
	need(!document.querySelector("[style]"), "style attribute");
	need(document.querySelector('meta[property="og:image"]')?.content.endsWith(".png"), "og:image");
	return true;
})()`

func TestCases(t *testing.T) {
	t.Parallel()
	projects, err := site.LoadProjects(os.DirFS(root))
	if err != nil {
		t.Fatal(err)
	}
	cases, err := site.LoadCases(os.DirFS(root), projects)
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Skip("no cases")
	}
	ctx, cancel := newTab(t, 60*time.Second)
	defer cancel()
	for _, c := range cases {
		if err := chromedp.Do(ctx, chromedp.Navigate(srv.URL+"/cases/"+c.Slug+"/"), chromedp.WaitReady(chromedp.CSS("body"))); err != nil {
			t.Fatal(err)
		}
		if ok, err := chromedp.Run(ctx, chromedp.Evaluate[bool](casesJS)); err != nil || !ok {
			t.Fatalf("%s: %v", c.Slug, err)
		}
	}
}
