//go:build e2e

package e2e

import (
	"context"
	_ "embed"
	"fmt"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
)

// axe-core 4.10.3 (MPL-2.0, testdata/axe/LICENSE), test-only: it is injected
// through DevTools and never shipped with the site.
//
//go:embed testdata/axe/axe.min.js
var axeSource string

// contrastPairs are the text/ground pairs from docs/design.md §Colour with
// their WCAG AA minimum: 4.5 for text, 3 for control boundaries.
var contrastPairs = []struct {
	fg, bg string
	min    float64
}{
	{"text", "bg", 4.5}, {"text", "surface", 4.5}, {"text", "sunken", 4.5},
	{"text-2", "bg", 4.5}, {"text-2", "surface", 4.5}, {"text-2", "sunken", 4.5},
	{"text-3", "bg", 4.5}, {"text-3", "surface", 4.5}, {"text-3", "sunken", 4.5},
	{"accent", "bg", 4.5}, {"accent", "surface", 4.5}, {"accent", "sunken", 4.5},
	{"signal", "bg", 4.5}, {"signal", "surface", 4.5}, {"signal", "sunken", 4.5},
	{"live", "bg", 4.5}, {"live", "surface", 4.5}, {"live", "sunken", 4.5},
	{"danger", "bg", 4.5}, {"danger", "surface", 4.5}, {"danger", "sunken", 4.5},
	{"accent-hover", "bg", 4.5}, {"accent-hover", "surface", 4.5}, {"accent", "accent-tint", 4.5},
	{"on-block", "block", 4.5}, {"on-block", "block-hover", 4.5}, {"block", "bg", 3},
	{"live", "live-tint", 4.5}, {"danger", "danger-tint", 4.5}, {"text", "danger-tint", 4.5},
	{"control-line", "bg", 3}, {"control-line", "surface", 3},
	{"screen-ink", "screen", 4.5}, {"screen-dim", "screen", 4.5}, {"screen-signal", "screen", 4.5}, {"screen-signal", "attack", 4.5},
	{"screen-ok", "screen", 3}, {"deny", "screen", 3}, {"deny", "attack", 3},
	{"band-ink", "band", 4.5}, {"band-dim", "band", 4.5}, {"band-signal", "band", 4.5},
}

// TestTokenContrast re-measures every pair in both schemes from the tokens in
// site.css, so a token change that breaks AA fails even if no page shows it yet.
func TestTokenContrast(t *testing.T) {
	css, err := os.ReadFile("../web/assets/site.css")
	if err != nil {
		t.Fatal(err)
	}
	light, dark := themeTokens(t, string(css))
	for name, tokens := range map[string]map[string]string{"light": light, "dark": dark} {
		for _, p := range contrastPairs {
			fg, bg := tokens[p.fg], tokens[p.bg]
			if fg == "" || bg == "" {
				t.Errorf("%s: token --%s or --%s missing", name, p.fg, p.bg)
				continue
			}
			if r := contrast(fg, bg); r < p.min {
				t.Errorf("%s: --%s %s on --%s %s is %.2f:1, want %.1f", name, p.fg, fg, p.bg, bg, r, p.min)
			}
		}
	}
}

var (
	tokenRE = regexp.MustCompile(`--([a-z0-9-]+):\s*(#[0-9a-fA-F]{6}|oklch\([0-9. ]+\))\s*;`)
	aliasRE = regexp.MustCompile(`--([a-z0-9-]+):\s*var\(--([a-z0-9-]+)\)\s*;`)
)

// themeTokens reads the first :root block (light) and the :root inside the
// prefers-color-scheme: dark query, which :root[data-theme=dark] repeats; dark inherits what it does not override,
// and an alias (--attack: var(--accent-tint)) takes its target's value in each scheme.
func themeTokens(t *testing.T, css string) (light, dark map[string]string) {
	block := func(s, head string) string {
		i := strings.Index(s, head)
		if i < 0 {
			t.Fatalf("site.css: no %s block", head)
		}
		return s[i : i+strings.Index(s[i:], "}")]
	}
	read := func(b string, into, alias map[string]string) {
		for _, m := range tokenRE.FindAllStringSubmatch(b, -1) {
			into[m[1]] = strings.ToLower(m[2])
			delete(alias, m[1])
		}
		for _, m := range aliasRE.FindAllStringSubmatch(b, -1) {
			alias[m[1]] = m[2]
		}
	}
	resolve := func(into, alias map[string]string) {
		for k, v := range alias {
			into[k] = into[v]
		}
	}
	light, dark = map[string]string{}, map[string]string{}
	la, da := map[string]string{}, map[string]string{}
	read(block(css, ":root {"), light, la)
	i := strings.Index(css, "@media (prefers-color-scheme: dark)")
	if i < 0 {
		t.Fatal("site.css: no dark scheme")
	}
	for k, v := range light {
		dark[k] = v
	}
	for k, v := range la {
		da[k] = v
	}
	read(block(css[i:], ":root:not([data-theme=light]) {"), dark, da)
	// The switch's copy of the dark tokens (:root[data-theme=dark]) must match.
	sys, chosen := map[string]string{}, map[string]string{}
	read(block(css[i:], ":root:not([data-theme=light]) {"), sys, map[string]string{})
	read(block(css, ":root[data-theme=dark] {"), chosen, map[string]string{})
	if !maps.Equal(sys, chosen) {
		t.Errorf("site.css: :root[data-theme=dark] tokens %v differ from the prefers-color-scheme ones %v", chosen, sys)
	}
	resolve(light, la)
	resolve(dark, da)
	return light, dark
}

func contrast(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

// luminance takes #rrggbb or oklch(L C H) and returns WCAG relative luminance.
func luminance(v string) float64 {
	var c [3]float64
	if strings.HasPrefix(v, "oklch(") {
		var l, ch, h float64
		if _, err := fmt.Sscanf(v, "oklch(%g %g %g)", &l, &ch, &h); err != nil {
			panic(v)
		}
		a, b := ch*math.Cos(h*math.Pi/180), ch*math.Sin(h*math.Pi/180)
		lc := math.Pow(l+0.3963377774*a+0.2158037573*b, 3)
		mc := math.Pow(l-0.1055613458*a-0.0638541728*b, 3)
		sc := math.Pow(l-0.0894841775*a-1.2914855480*b, 3)
		c = [3]float64{
			4.0767416621*lc - 3.3077115913*mc + 0.2309699292*sc,
			-1.2684380046*lc + 2.6097574011*mc - 0.3413193965*sc,
			-0.0041960863*lc - 0.7034186147*mc + 1.7076147010*sc,
		}
		for i := range c {
			c[i] = math.Min(1, math.Max(0, c[i]))
		}
	} else {
		for i := range c {
			n, _ := strconv.ParseUint(v[1+2*i:3+2*i], 16, 8)
			s := float64(n) / 255
			if s <= 0.04045 {
				c[i] = s / 12.92
			} else {
				c[i] = math.Pow((s+0.055)/1.055, 2.4)
			}
		}
	}
	return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2]
}

// pageQuality runs on every page, viewport and scheme: axe-core finds no WCAG
// A/AA violations, every request stayed on the origin, and the CSP is the
// strict one.
func pageQuality(t *testing.T, ctx context.Context) {
	type finding struct {
		ID, Impact, Help string
		Nodes            []string
	}
	// Finish entrance animations first: mid-fade text fails contrast. Looping
	// ones cannot finish and are left running; scroll-driven ones follow the
	// scroll position, and finishing one would fade the page head. axe runs
	// from the top: scrolled, the sheet covers the pinned head and axe would
	// measure the head's text against the sheet. A pinned head the sheet's
	// edge already peeks under starts its sink a little at the top; axe cannot
	// see the band's colour through that partly faded layer, so the sinks are
	// held at their start until axe is done.
	if _, err := chromedp.Run(ctx, chromedp.Evaluate[bool](`(async () => {
		scrollTo({ top: 0, behavior: "instant" });
		await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
		document.getAnimations().filter((a) => a.timeline === document.timeline).forEach((a) => { try { a.finish(); } catch {} });
		window.__held = document.getAnimations().filter((a) => a.animationName === "sink");
		window.__held.forEach((a) => { try { a.pause(); a.currentTime = CSS.percent(0); } catch {} });
		return true;
	})()`, chromedp.EvalAwaitPromise)); err != nil {
		t.Fatal(err)
	}
	if _, err := chromedp.Run(ctx, chromedp.Evaluate[bool](axeSource+";true")); err != nil {
		t.Fatalf("inject axe: %v", err)
	}
	found, err := chromedp.Run(ctx, chromedp.Evaluate[[]finding](`axe.run(document, {
		runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"] },
		resultTypes: ["violations"],
	}).then((r) => r.violations.map((v) => ({
		ID: v.id, Impact: v.impact || "", Help: v.help,
		Nodes: v.nodes.slice(0, 3).map((n) => n.target.join(" ")),
	}))).finally(() => window.__held.forEach((a) => { try { a.play(); } catch {} }))`, chromedp.EvalAwaitPromise))
	if err != nil {
		t.Fatalf("axe: %v", err)
	}
	for _, f := range found {
		t.Errorf("axe %s (%s): %s at %s", f.ID, f.Impact, f.Help, strings.Join(f.Nodes, ", "))
	}

	offOrigin, err := chromedp.Run(ctx, chromedp.Evaluate[[]string](`performance.getEntriesByType("resource").map((e) => e.name)
		.filter((u) => !u.startsWith("data:") && !u.startsWith("blob:") && new URL(u).origin !== location.origin)`))
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range offOrigin {
		t.Errorf("request left the origin: %s", u)
	}

	csp, err := chromedp.Run(ctx, chromedp.Evaluate[string](`document.querySelector('meta[http-equiv="Content-Security-Policy"]')?.content ?? ""`))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(csp, "default-src 'self'") || strings.ContainsAny(csp, "*") || strings.Contains(csp, "http") || strings.Contains(csp, "unsafe-inline") {
		t.Errorf("CSP is missing or loosened: %q", csp)
	}
}

// tabOrder presses Tab through the page: focus must visit every visible
// focusable element once, in document order, each with a visible ring,
// passing only those the page has since disabled or hidden.
func tabOrder(t *testing.T, ctx context.Context) {
	n, err := chromedp.Run(ctx, chromedp.Evaluate[int](`(() => {
		// Restart sequential focus at the top: a demo leaves focus in its mount.
		document.body.tabIndex = -1;
		document.body.focus();
		document.body.removeAttribute("tabindex");
		// A details element's first summary is focusable without a tabindex, and
		// the rest of a closed one is skipped content: it has boxes, but Tab
		// passes it by, and only checkVisibility() says so.
		window.__tab = [...document.querySelectorAll('a[href], button, input, select, textarea, details > summary:first-of-type, [tabindex]')]
			.filter((el) => !el.disabled && el.tabIndex >= 0 && el.getClientRects().length > 0 && el.checkVisibility());
		return window.__tab.length;
	})()`))
	if err != nil {
		t.Fatal(err)
	}
	type stop struct {
		Index   int
		Skipped bool
		Tag     string
		Ring    bool
		Want    int
	}
	var got []stop
	want := 0
	// Focusing a rail section opens its projects beside it: Tab walks them
	// before the next section, so stops inside an open flyout are extra.
	for tries := 0; want < int(n) && tries < int(n)+60; tries++ {
		err := chromedp.Do(ctx, chromedp.Func(func(ctx context.Context, tg *chromedp.Target) error {
			for _, typ := range []input.DispatchKeyEventType{input.DispatchKeyEventTypeRawKeyDown, input.DispatchKeyEventTypeKeyUp} {
				if _, err := cdp.Call(ctx, tg, input.DispatchKeyEvent, input.DispatchKeyEventParams{
					Type: typ, Key: "Tab", Code: "Tab", WindowsVirtualKeyCode: 9, NativeVirtualKeyCode: 9,
				}); err != nil {
					return err
				}
			}
			return nil
		}))
		if err != nil {
			t.Fatal(err)
		}
		// A control the page disabled or hid after the list was taken (a demo
		// that plays to its end disables its Next button) is rightly passed by.
		s, err := chromedp.Run(ctx, chromedp.Evaluate[stop](fmt.Sprintf(`((want) => {
			const el = document.activeElement, cs = getComputedStyle(el);
			const i = el.closest(".rail-fly") && !window.__tab.includes(el) ? -2 : window.__tab.indexOf(el);
			const gone = (e) => e.disabled || e.tabIndex < 0 || e.getClientRects().length === 0 || !e.checkVisibility();
			return {
				Index: i,
				Skipped: i > want && window.__tab.slice(want, i).every(gone),
				Tag: el.outerHTML.slice(0, 60),
				Ring: el.matches(":focus-visible") && cs.outlineStyle !== "none" && parseFloat(cs.outlineWidth) >= 2,
			};
		})(%d)`, want)))
		if err != nil {
			t.Fatal(err)
		}
		if s.Index == -2 {
			if !s.Ring {
				t.Errorf("rail stop %s has no visible focus ring", s.Tag)
				return
			}
			continue
		}
		s.Want = want
		if s.Skipped {
			s.Want = s.Index
		}
		want = s.Want + 1
		got = append(got, s)
	}
	if _, err := chromedp.Run(ctx, chromedp.Evaluate[bool](`(document.activeElement?.blur(), true)`)); err != nil {
		t.Fatal(err)
	}
	for i, s := range got {
		if s.Index != s.Want {
			t.Errorf("tab stop %d reached %s (index %d), want element %d in document order", i+1, s.Tag, s.Index, s.Want)
			return
		}
		if !s.Ring {
			t.Errorf("tab stop %d %s has no visible focus ring", i+1, s.Tag)
		}
	}
}

// TestSlowConnection loads pages from a server that answers like a slow
// mobile link (150 ms before the first byte, then 200 KB/s per response;
// Chrome's network emulation leaves the navigation itself unthrottled): the
// largest paint lands within 2.5 s and nothing shifts as fonts and styles arrive.
// It runs alone, not in parallel: a visitor loads one page, and on a 4-vCPU
// runner the page tabs' demos and clips pushed quorum's LCP past 2.5 s.
func TestSlowConnection(t *testing.T) {
	slow := httptest.NewServer(slowLink(srv.Config.Handler))
	defer slow.Close()
	for _, page := range []string{"/", "/projects/quorum/"} {
		ctx, cancel := newTab(t, 60*time.Second)
		err := chromedp.Do(ctx,
			chromedp.EmulateViewport(390, 844),
			chromedp.Navigate(slow.URL+page),
			chromedp.WaitReady(chromedp.CSS("body")),
		)
		if err != nil {
			t.Fatal(err)
		}
		type vitals struct {
			LCP, CLS, Nav float64
			El, Shifted   string
		}
		v, err := chromedp.Run(ctx, chromedp.Evaluate[vitals](`new Promise((resolve) => {
			const out = { El: "", Shifted: "", LCP: 0, CLS: 0, Nav: performance.getEntriesByType("navigation")[0].responseStart };
			new PerformanceObserver((l) => { for (const e of l.getEntries()) { out.LCP = e.startTime; out.El += "; " + Math.round(e.startTime) + " ms " + (e.element?.outerHTML?.slice(0, 60) ?? "") + (e.url ? " " + new URL(e.url).pathname : ""); } })
				.observe({ type: "largest-contentful-paint", buffered: true });
			new PerformanceObserver((l) => { for (const e of l.getEntries()) if (!e.hadRecentInput) { out.CLS += e.value; for (const src of e.sources ?? []) out.Shifted += "; " + Math.round(e.startTime) + " ms " + (src.node?.outerHTML?.slice(0, 80) ?? "?") + " " + JSON.stringify(src.previousRect) + " -> " + JSON.stringify(src.currentRect); } })
				.observe({ type: "layout-shift", buffered: true });
			// Read once the page has loaded and painted its largest element
			// (a loaded machine can paint after a fixed delay would end), and
			// after at least 1 s of layout-shift watching; give up at 5 s.
			const start = performance.now();
			const tick = () => {
				const t = performance.now() - start;
				if ((out.LCP > 0 && document.readyState === "complete" && t >= 1000) || t >= 5000) resolve(out);
				else setTimeout(tick, 100);
			};
			tick();
		})`, chromedp.EvalAwaitPromise))
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: LCP %.0f ms, CLS %.4f, first byte %.0f ms; candidates%s", page, v.LCP, v.CLS, v.Nav, v.El)
		if v.Nav < 150 {
			t.Errorf("%s: first byte at %.0f ms; the slow link is not in effect", page, v.Nav)
		}
		if v.LCP == 0 || v.LCP > 2500 {
			t.Errorf("%s: LCP %.0f ms on a slow link, budget 2500 ms", page, v.LCP)
		}
		if v.CLS != 0 {
			t.Errorf("%s: layout shift %.4f on a slow link, want 0; shifted%s", page, v.CLS, v.Shifted)
		}
	}
}

func slowLink(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(150 * time.Millisecond)
		h.ServeHTTP(&slowWriter{ResponseWriter: w}, r)
	})
}

// slowWriter paces a response at 200 KB/s in 4 KB writes.
type slowWriter struct{ http.ResponseWriter }

func (s *slowWriter) Write(b []byte) (int, error) {
	n := 0
	for len(b) > 0 {
		c := min(len(b), 4<<10)
		w, err := s.ResponseWriter.Write(b[:c])
		n += w
		if err != nil {
			return n, err
		}
		if f, ok := s.ResponseWriter.(http.Flusher); ok {
			f.Flush()
		}
		time.Sleep(time.Duration(c) * time.Second / (200 << 10))
		b = b[c:]
	}
	return n, nil
}

// xray opens X-ray on a page pageQuality already checked, checks its numbers
// and runs axe on its panel in the page's scheme, then closes it.
func xray(t *testing.T, ctx context.Context) {
	if ok, err := chromedp.Run(ctx, chromedp.Evaluate[bool](untilJS(xrayCheck), chromedp.EvalAwaitPromise)); err != nil || !ok {
		t.Errorf("X-ray check failed (err %v)", err)
		return
	}
	found, err := chromedp.Run(ctx, chromedp.Evaluate[[]string](`(async () => {
		document.getAnimations().forEach((a) => { try { a.finish(); } catch {} });
		const r = await axe.run(".xr", { runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa"] }, resultTypes: ["violations"] });
		return r.violations.map((v) => v.id + ": " + v.help);
	})()`, chromedp.EvalAwaitPromise))
	if err != nil {
		t.Errorf("axe on X-ray: %v", err)
	}
	for _, f := range found {
		t.Errorf("X-ray panel: axe %s", f)
	}
	if ok, err := chromedp.Run(ctx, chromedp.Evaluate[bool](untilJS(xrayClose), chromedp.EvalAwaitPromise)); err != nil || !ok {
		t.Errorf("X-ray did not close (err %v)", err)
	}
}
