package archive

import (
	"cmp"
	"errors"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	newsFilePattern = regexp.MustCompile(`^(\d{4})-(\d{2})\.md$`)
	mdLinkTitleRe   = regexp.MustCompile(`\[([^\]]+)\]\((https?://[^)\s]+)\)`)
)

// NewsSection represents a category heading (##) inside a Golang News issue.
type NewsSection struct {
	ID        string
	Title     string
	ItemCount int
}

// NewsIssue represents one parsed monthly Golang News markdown issue.
type NewsIssue struct {
	Slug         string
	Year         string
	Month        string
	DisplayTitle string
	ShortMonth   string
	SeasonBadge  string
	Summary      string
	Highlights   []string
	ItemCount    int
	Sections     []NewsSection
	LeadHTML     template.HTML
	BodyHTML     template.HTML
	FooterHTML   template.HTML
	SourceFile   string
	GitHubURL    string
}

// NewsYearGroup groups monthly issues under a calendar year and season label.
type NewsYearGroup struct {
	Year   string
	Label  string
	Issues []NewsIssue
}

// ResolveNewsDir resolves the golang-news issues directory.
// When explicitNewsDir is non-empty, it must exist and be a directory.
// Otherwise it probes .golang-news/issues and ../golang-news/issues relative to rootDir.
func ResolveNewsDir(rootDir, explicitNewsDir string) (string, error) {
	if strings.TrimSpace(explicitNewsDir) != "" {
		info, err := os.Stat(explicitNewsDir)
		if err != nil {
			return "", fmt.Errorf("news dir %s: %w", explicitNewsDir, err)
		}
		if !info.IsDir() {
			return "", fmt.Errorf("news dir %s is not a directory", explicitNewsDir)
		}
		return explicitNewsDir, nil
	}

	candidates := []string{
		filepath.Join(rootDir, ".golang-news", "issues"),
		filepath.Join(rootDir, "..", "golang-news", "issues"),
	}
	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err == nil && info.IsDir() {
			return candidate, nil
		}
	}
	return "", nil
}

// DiscoverNews reads YYYY-MM.md files from newsDir and returns parsed issues sorted newest first.
func DiscoverNews(newsDir, newsRepoURL string) ([]NewsIssue, error) {
	if strings.TrimSpace(newsDir) == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(newsDir)
	if err != nil {
		return nil, fmt.Errorf("read news dir %s: %w", newsDir, err)
	}

	var issues []NewsIssue
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		m := newsFilePattern.FindStringSubmatch(entry.Name())
		if len(m) != 3 {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(newsDir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read news issue %s: %w", entry.Name(), err)
		}
		issue, err := parseNewsIssue(entry.Name(), m[1], m[2], string(raw), newsRepoURL)
		if err != nil {
			return nil, fmt.Errorf("parse news issue %s: %w", entry.Name(), err)
		}
		issues = append(issues, issue)
	}

	slices.SortFunc(issues, func(a, b NewsIssue) int {
		return cmp.Compare(b.Slug, a.Slug)
	})
	return issues, nil
}

// GroupNewsByYear groups sorted news issues by year while preserving descending year order.
func GroupNewsByYear(issues []NewsIssue) []NewsYearGroup {
	var groups []NewsYearGroup
	for _, issue := range issues {
		if len(groups) == 0 || groups[len(groups)-1].Year != issue.Year {
			label := issue.Year + " · Season 1"
			if issue.Year >= "2026" {
				label = issue.Year + " · Season 2 (리부트)"
			}
			groups = append(groups, NewsYearGroup{
				Year:  issue.Year,
				Label: label,
			})
		}
		groups[len(groups)-1].Issues = append(groups[len(groups)-1].Issues, issue)
	}
	return groups
}

func parseNewsIssue(filename, year, month, raw, newsRepoURL string) (NewsIssue, error) {
	slug := year + "-" + month
	monthNum, err := strconv.Atoi(month)
	if err != nil || monthNum < 1 || monthNum > 12 {
		return NewsIssue{}, errors.New("invalid month in filename")
	}

	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")

	// Skip leading H1 (# YYYY-MM)
	idx := 0
	for idx < len(lines) && strings.TrimSpace(lines[idx]) == "" {
		idx++
	}
	if idx < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[idx]), "# ") {
		idx++
	}

	// Collect optional leading blockquote lines before the first ## heading.
	var leadLines []string
	seenFirstH2 := false
	var afterLead []string
	for ; idx < len(lines); idx++ {
		trimmed := strings.TrimSpace(lines[idx])
		if !seenFirstH2 {
			if strings.HasPrefix(trimmed, "## ") {
				seenFirstH2 = true
				afterLead = append(afterLead, lines[idx])
				continue
			}
			if trimmed == "" {
				if len(leadLines) > 0 {
					leadLines = append(leadLines, "")
				}
				continue
			}
			if trimmed == ">" || strings.HasPrefix(trimmed, ">") {
				leadLines = append(leadLines, stripBlockquotePrefix(trimmed))
				continue
			}
			// Non-blockquote content before first heading falls through to body.
			seenFirstH2 = true
		}
		afterLead = append(afterLead, lines[idx])
	}

	// Remove trailing attribution block (`---` followed only by blank lines and `>` lines until EOF).
	bodyAll, footerLines := splitTrailingFooter(afterLead)

	// Filter out the `## 목차` section and extract section/item metadata.
	var bodyLines []string
	var sections []NewsSection
	var primaryHighlights []string
	var fallbackHighlights []string
	inTOC := false
	inCodeFence := false
	totalItems := 0
	inCardNewsSection := false

	for _, line := range bodyAll {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inCodeFence = !inCodeFence
			if !inTOC {
				bodyLines = append(bodyLines, line)
			}
			continue
		}
		if !inCodeFence {
			if title, ok := strings.CutPrefix(trimmed, "## "); ok {
				if title == "목차" {
					inTOC = true
					continue
				}
				inTOC = false
				secID := "sec-" + strconv.Itoa(len(sections)+1)
				sections = append(sections, NewsSection{
					ID:    secID,
					Title: title,
				})
				inCardNewsSection = strings.Contains(title, "카드뉴스")
				bodyLines = append(bodyLines, line)
				continue
			}
			if inTOC {
				continue
			}
			if itemHeading, ok := strings.CutPrefix(trimmed, "### "); ok {
				totalItems++
				if len(sections) > 0 {
					sections[len(sections)-1].ItemCount++
				}
				plainTitle := extractPlainItemTitle(itemHeading)
				if plainTitle != "" {
					if inCardNewsSection {
						fallbackHighlights = append(fallbackHighlights, plainTitle)
					} else {
						primaryHighlights = append(primaryHighlights, plainTitle)
					}
				}
			}
		}
		if !inTOC {
			bodyLines = append(bodyLines, line)
		}
	}

	highlights := make([]string, 0, 3)
	for _, h := range primaryHighlights {
		if len(highlights) >= 3 {
			break
		}
		highlights = append(highlights, h)
	}
	for _, h := range fallbackHighlights {
		if len(highlights) >= 3 {
			break
		}
		highlights = append(highlights, h)
	}

	leadText := strings.TrimSpace(strings.Join(leadLines, "\n"))
	seasonBadge := "Season 1"
	if strings.Contains(leadText, "리부트호") || slug == "2026-12" {
		seasonBadge = "리부트호"
	} else if year >= "2026" {
		seasonBadge = "Season 2"
	}

	shortMonth := fmt.Sprintf("%s년 %d월", year, monthNum)
	displayTitle := fmt.Sprintf("Golang News %s호", shortMonth)

	var githubURL string
	if base := strings.TrimRight(strings.TrimSpace(newsRepoURL), "/"); base != "" {
		githubURL = base + "/blob/master/issues/" + filename
	}

	summary := buildNewsSummary(totalItems, highlights)

	return NewsIssue{
		Slug:         slug,
		Year:         year,
		Month:        month,
		DisplayTitle: displayTitle,
		ShortMonth:   shortMonth,
		SeasonBadge:  seasonBadge,
		Summary:      summary,
		Highlights:   highlights,
		ItemCount:    totalItems,
		Sections:     sections,
		LeadHTML:     template.HTML(RenderMarkdownHTML(leadText)),                                      //nolint:gosec // RenderMarkdownHTML escapes all HTML
		BodyHTML:     template.HTML(RenderNewsMarkdownHTML(strings.TrimSpace(strings.Join(bodyLines, "\n")))), //nolint:gosec // RenderNewsMarkdownHTML escapes all HTML
		FooterHTML:   template.HTML(RenderMarkdownHTML(strings.TrimSpace(strings.Join(footerLines, "\n")))),   //nolint:gosec // RenderMarkdownHTML escapes all HTML
		SourceFile:   "issues/" + filename,
		GitHubURL:    githubURL,
	}, nil
}

func stripBlockquotePrefix(trimmed string) string {
	rest := strings.TrimPrefix(trimmed, ">")
	return strings.TrimPrefix(rest, " ")
}

func splitTrailingFooter(lines []string) (body []string, footer []string) {
	lastRule := -1
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) == "---" {
			lastRule = i
			break
		}
	}
	if lastRule == -1 {
		return lines, nil
	}

	var quoteLines []string
	for _, line := range lines[lastRule+1:] {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if trimmed == ">" || strings.HasPrefix(trimmed, ">") {
			quoteLines = append(quoteLines, stripBlockquotePrefix(trimmed))
			continue
		}
		// Non-blockquote content after the final --- means it's not a footer attribution block.
		return lines, nil
	}
	if len(quoteLines) == 0 {
		return lines, nil
	}
	return lines[:lastRule], quoteLines
}

func extractPlainItemTitle(heading string) string {
	plain := mdLinkTitleRe.ReplaceAllString(strings.TrimSpace(heading), "$1")
	plain = strings.ReplaceAll(plain, "`", "")
	plain = strings.ReplaceAll(plain, "**", "")
	return strings.TrimSpace(plain)
}

func buildNewsSummary(totalItems int, highlights []string) string {
	if totalItems == 0 {
		return "월간 Go 생태계 기술 소식 큐레이션"
	}
	if len(highlights) == 0 {
		return fmt.Sprintf("총 %d개 소식", totalItems)
	}
	if totalItems > 1 {
		return fmt.Sprintf("총 %d개 소식 · %s 외", totalItems, highlights[0])
	}
	return fmt.Sprintf("총 %d개 소식 · %s", totalItems, highlights[0])
}
