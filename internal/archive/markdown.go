package archive

import (
	"html"
	"regexp"
	"strconv"
	"strings"
)

var (
	inlineCodeRe   = regexp.MustCompile("`([^`]+)`")
	inlineBoldRe   = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	inlineItalicRe = regexp.MustCompile(`\*([^*\n]+)\*`)
	inlineLinkRe   = regexp.MustCompile(`\[([^\]]+)\]\((https?://[^)\s]+)\)`)
	orderedRe      = regexp.MustCompile(`^\d+\.\s+(.+)$`)
)

// ExtractSummarySection returns the "## 핵심 요약" section from a post README.md.
func ExtractSummarySection(md string) string {
	normalized := strings.ReplaceAll(md, "\r\n", "\n")
	var out []string
	inSummary := false
	for line := range strings.SplitSeq(normalized, "\n") {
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

// RenderMarkdownHTML renders a safe subset of Markdown (headings, lists, paragraphs,
// inline code, bold, italic, and http/https links) to HTML with full input escaping.
func RenderMarkdownHTML(md string) string {
	return renderMarkdown(md, false)
}

// RenderNewsMarkdownHTML renders curated Golang News Markdown with deterministic
// section IDs (id="sec-N" on h2 headings), fenced code blocks, blockquotes, images, and rules.
func RenderNewsMarkdownHTML(md string) string {
	return renderMarkdown(md, true)
}

func renderMarkdown(md string, addSectionIDs bool) string {
	if strings.TrimSpace(md) == "" {
		return ""
	}
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	var b strings.Builder
	var listMode string // "", "ul", "ol"
	sectionIdx := 0

	closeList := func() {
		if listMode != "" {
			b.WriteString("</" + listMode + ">\n")
			listMode = ""
		}
	}

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			closeList()
			continue
		}

		// Fenced code block (```lang ... ```)
		if strings.HasPrefix(line, "```") {
			closeList()
			var codeLines []string
			for i++; i < len(lines); i++ {
				if strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
					break
				}
				codeLines = append(codeLines, lines[i])
			}
			b.WriteString("<pre><code>")
			b.WriteString(html.EscapeString(strings.Join(codeLines, "\n")))
			b.WriteString("</code></pre>\n")
			continue
		}

		// Blockquote (> ...)
		if line == ">" || strings.HasPrefix(line, "> ") || strings.HasPrefix(line, ">") {
			closeList()
			var quoteLines []string
			for ; i < len(lines); i++ {
				trimmed := strings.TrimSpace(lines[i])
				if trimmed != ">" && !strings.HasPrefix(trimmed, ">") {
					i--
					break
				}
				rest := strings.TrimPrefix(trimmed, ">")
				rest = strings.TrimPrefix(rest, " ")
				quoteLines = append(quoteLines, rest)
			}
			renderBlockquote(&b, quoteLines)
			continue
		}

		if line == "---" {
			closeList()
			b.WriteString("<hr />\n")
			continue
		}

		if alt, src, ok := parseImageLine(line); ok {
			closeList()
			b.WriteString(`<figure class="news-figure"><img src="`)
			b.WriteString(html.EscapeString(src))
			b.WriteString(`" alt="`)
			b.WriteString(html.EscapeString(alt))
			b.WriteString(`" loading="lazy" decoding="async" /></figure>` + "\n")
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
			if addSectionIDs {
				sectionIdx++
				b.WriteString(`<h2 id="sec-`)
				b.WriteString(strconv.Itoa(sectionIdx))
				b.WriteString(`">`)
			} else {
				b.WriteString("<h2>")
			}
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

func renderBlockquote(b *strings.Builder, quoteLines []string) {
	b.WriteString("<blockquote>\n")
	var para []string
	flushPara := func() {
		if len(para) == 0 {
			return
		}
		b.WriteString("<p>")
		b.WriteString(formatInline(strings.Join(para, " ")))
		b.WriteString("</p>\n")
		para = nil
	}
	for _, ql := range quoteLines {
		trimmed := strings.TrimSpace(ql)
		if trimmed == "" {
			flushPara()
			continue
		}
		para = append(para, trimmed)
	}
	flushPara()
	b.WriteString("</blockquote>\n")
}

func formatInline(s string) string {
	// Step 1: Protect inline code spans before escaping or formatting links/bold/italic.
	var codeTokens []string
	withPlaceholders := inlineCodeRe.ReplaceAllStringFunc(s, func(match string) string {
		inner := strings.TrimSuffix(strings.TrimPrefix(match, "`"), "`")
		token := "\x00CODE" + strconv.Itoa(len(codeTokens)) + "\x00"
		codeTokens = append(codeTokens, "<code>"+html.EscapeString(inner)+"</code>")
		return token
	})

	// Step 2: Escape all raw HTML before introducing markup tokens.
	escaped := html.EscapeString(withPlaceholders)

	// Step 3: Extract links so URL characters like '*' or '&' are never touched by emphasis formatting.
	var linkTokens []string
	withLinkPlaceholders := inlineLinkRe.ReplaceAllStringFunc(escaped, func(match string) string {
		m := inlineLinkRe.FindStringSubmatch(match)
		if len(m) != 3 {
			return match
		}
		label := formatEmphasis(m[1])
		token := "\x00LINK" + strconv.Itoa(len(linkTokens)) + "\x00"
		linkTokens = append(linkTokens, `<a href="`+m[2]+`" target="_blank" rel="noopener noreferrer">`+label+`</a>`)
		return token
	})

	// Step 4: Format bold and italic on remaining non-link text.
	out := formatEmphasis(withLinkPlaceholders)

	// Step 5: Restore link tokens first, then inline code tokens (allowing code inside link labels).
	for i, linkHTML := range linkTokens {
		out = strings.ReplaceAll(out, "\x00LINK"+strconv.Itoa(i)+"\x00", linkHTML)
	}
	for i, codeHTML := range codeTokens {
		out = strings.ReplaceAll(out, "\x00CODE"+strconv.Itoa(i)+"\x00", codeHTML)
	}
	return out
}

func parseImageLine(line string) (alt, src string, ok bool) {
	body, hasPrefix := strings.CutPrefix(line, "![")
	if !hasPrefix {
		return "", "", false
	}
	body, hasSuffix := strings.CutSuffix(body, ")")
	if !hasSuffix {
		return "", "", false
	}
	rawAlt, rawSrc, found := strings.CutLast(body, "](")
	if !found {
		return "", "", false
	}
	src = strings.TrimSpace(rawSrc)
	if src == "" || strings.ContainsAny(src, " \t\r\n)") {
		return "", "", false
	}
	if err := validateHTTPURL(src); err != nil {
		return "", "", false
	}
	alt = mdLinkTitleRe.ReplaceAllString(rawAlt, "$1")
	return alt, src, true
}

func formatEmphasis(s string) string {
	s = inlineBoldRe.ReplaceAllString(s, "<strong>$1</strong>")
	return inlineItalicRe.ReplaceAllString(s, "<em>$1</em>")
}
