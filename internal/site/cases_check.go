package site

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var sourceItem = regexp.MustCompile(`(?m)^(\d+)\.\s+\S`)

// CheckCases fails when a case breaks the structure the site promises: every
// section present and in order, every [n] citation matched by Sources item n,
// every Sources item cited, and nothing the identity guard refuses.
func CheckCases(cases []Case) error {
	var problems []string
	for _, c := range cases {
		for _, p := range checkCase(c) {
			problems = append(problems, c.Slug+": "+p)
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("case check failed:\n  %s", strings.Join(problems, "\n  "))
	}
	return nil
}

func checkCase(c Case) []string {
	if c.Hub() {
		return append(checkLong(c.md, c.src, c.figures), checkChapters(c)...)
	}
	var bad []string
	heads := h2s(c.md)
	var seen []string
	for _, h := range heads {
		if slices.Contains(CaseSections, h.name) {
			seen = append(seen, h.name)
		}
	}
	for _, want := range CaseSections {
		if !slices.Contains(seen, want) {
			bad = append(bad, fmt.Sprintf("missing section %q", want))
		}
	}
	if want := slices.DeleteFunc(slices.Clone(CaseSections), func(s string) bool { return !slices.Contains(seen, s) }); !slices.Equal(seen, want) {
		bad = append(bad, fmt.Sprintf("sections out of order: found %s, want %s", strings.Join(seen, " > "), strings.Join(want, " > ")))
	}
	bad = append(bad, checkCitations(c.md, heads)...)
	if u := Unpublishable(c.src); u != "" {
		bad = append(bad, u)
	}
	return bad
}

// checkCitations matches every [n] in the body to Sources item n and every
// item to a citation; items must run 1, 2, 3.
func checkCitations(md string, heads []heading) []string {
	var bad []string
	body, sources := md, ""
	if i := slices.IndexFunc(heads, func(h heading) bool { return h.name == "Sources" }); i >= 0 {
		body, sources = md[:heads[i].at], md[heads[i].at:]
	}
	items := map[int]bool{}
	var order []int
	for _, m := range sourceItem.FindAllStringSubmatch(sources, -1) {
		n, _ := strconv.Atoi(m[1])
		items[n] = true
		order = append(order, n)
	}
	for i, n := range order {
		if n != i+1 {
			bad = append(bad, "Sources items must be numbered 1, 2, 3 in order")
			break
		}
	}
	cited := map[int]bool{}
	for _, m := range citation.FindAllStringSubmatchIndex(body, -1) {
		if m[1] < len(body) && body[m[1]] == '(' {
			continue // a link's text, not a citation
		}
		n, _ := strconv.Atoi(body[m[2]:m[3]])
		cited[n] = true
	}
	for _, n := range sortedKeys(cited) {
		if !items[n] {
			bad = append(bad, fmt.Sprintf("[%d] cites no Sources item", n))
		}
	}
	for _, n := range sortedKeys(items) {
		if !cited[n] {
			bad = append(bad, fmt.Sprintf("Sources item %d is never cited", n))
		}
	}
	return bad
}

func sortedKeys(m map[int]bool) []int {
	var out []int
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
