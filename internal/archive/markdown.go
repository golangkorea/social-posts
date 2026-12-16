package archive

import (
	"html"
	"regexp"
	"strconv"
	"strings"
)

var (
	inlineCodeRe = regexp.MustCompile("`([^`]+)`")
	inlineBoldRe = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	inlineLinkRe = regexp.MustCompile(`\[([^\]]+)\]\((https?://[^)]+)\)`)
	orderedRe    = regexp.MustCompile(`^\d+\.\s+(.+)$`)
)

// ExtractSummarySection returns the "## 핵심 요약" section from a post README.md.
func ExtractSummarySection(md string) string {
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	var out []string
	inSummary := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") {
			if inSummary {
				break
			}
			if strings.Contains(trimmed, "핵심 요약") {
				inSummary = true
			}
			continue
		}
		if inSummary {
			if trimmed == "---" {
				break
			}
			out = append(out, line)
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// ExtractChannelCopy extracts clean copy-pasteable post body text from a channel *.md file.
func ExtractChannelCopy(md string) string {
	norm := strings.ReplaceAll(md, "\r\n", "\n")
	if _, rest, ok := strings.Cut(norm, "\n---\n"); ok {
		norm = rest
	}
	norm = strings.TrimSpace(norm)
	norm = strings.TrimPrefix(norm, "## 복붙용 피드 본문")
	norm = strings.TrimPrefix(norm, "## 복붙용 본문")
	return strings.TrimSpace(norm)
}

// RenderMarkdownHTML renders a safe subset of Markdown (headings, lists, paragraphs,
// inline code, bold, and http/https links) to HTML with full input escaping.
func RenderMarkdownHTML(md string) string {
	if strings.TrimSpace(md) == "" {
		return ""
	}
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	var b strings.Builder
	var listMode string // "", "ul", "ol"

	closeList := func() {
		if listMode != "" {
			b.WriteString("</" + listMode + ">\n")
			listMode = ""
		}
	}

	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			closeList()
			continue
		}
		if heading, ok := strings.CutPrefix(line, "### "); ok {
			closeList()
			b.WriteString("<h3>")
			b.WriteString(formatInline(heading))
			b.WriteString("</h3>\n")
			continue
		}
		if heading, ok := strings.CutPrefix(line, "## "); ok {
			closeList()
			b.WriteString("<h2>")
			b.WriteString(formatInline(heading))
			b.WriteString("</h2>\n")
			continue
		}
		if item, ok := strings.CutPrefix(line, "- "); ok {
			if listMode != "ul" {
				closeList()
				listMode = "ul"
				b.WriteString("<ul>\n")
			}
			b.WriteString("<li>")
			b.WriteString(formatInline(item))
			b.WriteString("</li>\n")
			continue
		}
		if m := orderedRe.FindStringSubmatch(line); len(m) == 2 {
			if listMode != "ol" {
				closeList()
				listMode = "ol"
				b.WriteString("<ol>\n")
			}
			b.WriteString("<li>")
			b.WriteString(formatInline(m[1]))
			b.WriteString("</li>\n")
			continue
		}

		closeList()
		b.WriteString("<p>")
		b.WriteString(formatInline(line))
		b.WriteString("</p>\n")
	}
	closeList()
	return b.String()
}

func formatInline(s string) string {
	// Protect inline code spans before escaping or formatting bold/links.
	var codeTokens []string
	withPlaceholders := inlineCodeRe.ReplaceAllStringFunc(s, func(match string) string {
		inner := strings.TrimSuffix(strings.TrimPrefix(match, "`"), "`")
		token := "\x00CODE" + strconv.Itoa(len(codeTokens)) + "\x00"
		codeTokens = append(codeTokens, "<code>"+html.EscapeString(inner)+"</code>")
		return token
	})

	escaped := html.EscapeString(withPlaceholders)
	escaped = inlineLinkRe.ReplaceAllString(escaped, `<a href="$2" target="_blank" rel="noopener noreferrer">$1</a>`)
	escaped = inlineBoldRe.ReplaceAllString(escaped, "<strong>$1</strong>")

	for i, codeHTML := range codeTokens {
		escaped = strings.ReplaceAll(escaped, "\x00CODE"+strconv.Itoa(i)+"\x00", codeHTML)
	}
	return escaped
}
