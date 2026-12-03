//go:build e2e

package e2e

import (
	"os"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/crowbett/crowbett.github.io/internal/site"
)

// casesJS checks a case page: the fact strip (a hub or single case) or the
// chapter pager, every citation landing on its Sources item, each inline
// diagram titled and painted by class, the strict CSP meta, and no inline
// script or style.
const casesJS = `(() => {
	const need = (c, m) => { if (!c) throw new Error(m); };
	if (document.querySelector("article.chapter")) {
		const rels = [...document.querySelectorAll(".ch-pager a")].map((a) => a.rel);
		need(rels[0] === "prev" && rels.length >= 1 && rels.length <= 2, "chapter pager: " + rels);
	} else {
		const facts = [...document.querySelectorAll(".case-facts dt")].map((e) => e.textContent);
		need(facts.join() === "role,timeline,stack,status", "fact strip: " + facts);
	}
	for (const s of document.querySelectorAll(".case-fig svg")) {
		need(s.getAttribute("role") === "img" && s.querySelector(":scope > title"), "figure needs role=img and a title");
		const r = s.getBoundingClientRect();
		need(r.width > 0 && r.height > 0, "figure has no size");
		const box = s.closest(".fig-scroll").getBoundingClientRect();
		need(box.right <= document.documentElement.clientWidth + 1, "figure overflows the page");
		need(r.width >= 559, "figure narrower than its 560px floor: " + r.width);
	}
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
	var urls []string
	for _, c := range cases {
		urls = append(urls, "/cases/"+c.Slug+"/")
		for _, ch := range c.Chapters {
			urls = append(urls, ch.URL())
		}
	}
	for _, u := range urls {
		if err := chromedp.Do(ctx, chromedp.Navigate(srv.URL+u), chromedp.WaitReady(chromedp.CSS("body"))); err != nil {
			t.Fatal(err)
		}
		if ok, err := chromedp.Run(ctx, chromedp.Evaluate[bool](casesJS)); err != nil || !ok {
			t.Fatalf("%s: %v", u, err)
		}
	}
}
