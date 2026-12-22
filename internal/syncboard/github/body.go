package github

import (
	"html"
	"regexp"
	"strings"
)

var imgTagRE = regexp.MustCompile(`(?is)<img\b([^>]*)/?>`)

var imgAttrRE = regexp.MustCompile(`(?i)\b([a-z][a-z0-9-]*)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'>]+))`)

// NormalizeIssueBody turns GitHub issue HTML image tags into Markdown images so
// the ticket view can render them instead of showing raw HTML blocks.
func NormalizeIssueBody(body string) string {
	if body == "" || !strings.Contains(strings.ToLower(body), "<img") {
		return body
	}
	return imgTagRE.ReplaceAllStringFunc(body, func(raw string) string {
		attrs := imgTagRE.FindStringSubmatch(raw)
		if len(attrs) < 2 {
			return raw
		}
		src := imgAttr(attrs[1], "src")
		if src == "" {
			return raw
		}
		alt := imgAttr(attrs[1], "alt")
		if alt == "" {
			alt = "image"
		}
		return "\n\n!" + markdownImageAlt(alt) + "(" + src + ")\n\n"
	})
}

func imgAttr(attrs, name string) string {
	low := strings.ToLower(name)
	for _, m := range imgAttrRE.FindAllStringSubmatch(attrs, -1) {
		if len(m) < 5 || strings.ToLower(m[1]) != low {
			continue
		}
		for i := 2; i <= 4; i++ {
			if m[i] != "" {
				return html.UnescapeString(m[i])
			}
		}
	}
	return ""
}

func markdownImageAlt(alt string) string {
	var b strings.Builder
	b.WriteByte('[')
	for _, r := range alt {
		switch r {
		case '\\', '[', ']':
			b.WriteByte('\\')
			b.WriteRune(r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteString("]")
	return b.String()
}