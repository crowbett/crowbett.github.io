package site

import (
	"html"
	"regexp"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// codeBlock is a fenced block in a case body as goldmark renders it, with
// its language when the fence names one.
var codeBlock = regexp.MustCompile(`(?s)<pre><code(?: class="language-([a-z]+)")?>(.*?)</code></pre>`)

// highlightCode gives every fenced block in a case body the token classes
// the project pages' excerpts use (tk, tt, ts, tn, tf, ta, tc), so the
// stylesheet paints them; the CSP allows no inline style. A block scrolls
// sideways on a narrow screen, so it is focusable for keys.
func highlightCode(h string) string {
	return codeBlock.ReplaceAllStringFunc(h, func(m string) string {
		sub := codeBlock.FindStringSubmatch(m)
		lang, body := sub[1], html.EscapeString(dedent(html.UnescapeString(sub[2])))
		if lx := lexers.Get(lang); lang != "" && lx != nil {
			if it, err := chroma.Coalesce(lx).Tokenise(nil, html.UnescapeString(body)); err == nil {
				var b strings.Builder
				for _, t := range it.Tokens() {
					if cls := tokenClass(t.Type); cls != "" {
						b.WriteString(`<span class="` + cls + `">` + html.EscapeString(t.Value) + `</span>`)
					} else {
						b.WriteString(html.EscapeString(t.Value))
					}
				}
				body = b.String()
			}
		}
		attr := ""
		if lang != "" {
			attr = ` data-lang="` + lang + `"`
		}
		return `<pre class="code" tabindex="0"` + attr + `><code>` + body + `</code></pre>`
	})
}

// tokenClass matches cmd/code's classes, so one set of colours serves both.
func tokenClass(t chroma.TokenType) string {
	switch {
	case t.InCategory(chroma.Comment):
		return "tc"
	case t == chroma.KeywordType || t == chroma.NameClass || t == chroma.NameBuiltin:
		return "tt"
	case t.InCategory(chroma.Keyword):
		return "tk"
	case t.InSubCategory(chroma.LiteralString):
		return "ts"
	case t.InSubCategory(chroma.LiteralNumber):
		return "tn"
	case t == chroma.NameFunction || t == chroma.NameFunctionMagic:
		return "tf"
	case t == chroma.NameAttribute || t == chroma.NameDecorator || t == chroma.NameLabel:
		return "ta"
	}
	return ""
}

// dedent drops the indent every non-blank line shares, so an excerpt from
// inside a function starts at the left edge.
func dedent(s string) string {
	lines := strings.Split(s, "\n")
	cut := -1
	for _, l := range lines {
		if strings.TrimSpace(l) == "" {
			continue
		}
		n := len(l) - len(strings.TrimLeft(l, "\t"))
		if cut < 0 || n < cut {
			cut = n
		}
	}
	if cut <= 0 {
		return s
	}
	for i, l := range lines {
		if len(l) >= cut && strings.TrimLeft(l[:cut], "\t") == "" {
			lines[i] = l[cut:]
		}
	}
	return strings.Join(lines, "\n")
}
