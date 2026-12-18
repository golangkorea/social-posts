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
	newsFilePattern   = regexp.MustCompile(`^(\d{4})-(\d{2})\.md$`)
	weeklyFilePattern = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})\.md$`)
	h1IssueRefPattern = regexp.MustCompile(`^#\s+\S+\s+\(([^)]+)\)\s*$`)
	mdLinkTitleRe     = regexp.MustCompile(`\[([^\]]+)\]\((https?://[^)\s]+)\)`)
)

// NewsSection represents a category heading (##) inside a Golang News issue.
type NewsSection struct {
	ID        string
	Title     string
	ItemCount int
}

// NewsIssue represents one parsed weekly or monthly Golang News markdown issue.
type NewsIssue struct {
	Kind         string // "weekly" or "monthly"
	KindLabel    string // "주간" or "월간"
	Slug         string
	SortKey      string
	Year         string
	Month        string
	Day          string
	IssueRef     string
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

// NewsYearGroup groups monthly and weekly issues under a calendar year and season label.
type NewsYearGroup struct {
	Year   string
	Label  string
	Issues []NewsIssue
}

// ResolveNewsDir resolves the golang-news root or issues directory.
// When explicitNewsDir is non-empty, it must exist and be a directory.
// Otherwise it probes .golang-news, ../golang-news, .golang-news/issues, and ../golang-news/issues relative to rootDir.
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

	repoRoots := []string{
		filepath.Join(rootDir, ".golang-news"),
		filepath.Join(rootDir, "..", "golang-news"),
	}
	for _, repoRoot := range repoRoots {
		if hasDir(filepath.Join(repoRoot, "issues")) || hasDir(filepath.Join(repoRoot, "weekly")) {
			return repoRoot, nil
		}
	}

	fallbackIssueDirs := []string{
		filepath.Join(rootDir, ".golang-news", "issues"),
		filepath.Join(rootDir, "..", "golang-news", "issues"),
	}
	for _, candidate := range fallbackIssueDirs {
		if hasDir(candidate) {
			return candidate, nil
		}
	}
	return "", nil
}

func hasDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

type newsScanTarget struct {
	dir          string
	sourcePrefix string
}

// DiscoverNews reads monthly (YYYY-MM.md) and weekly (YYYY-MM-DD.md) files from newsDir
// (supporting either a golang-news repo root with issues/ and weekly/ subdirs, or a direct directory)
// and returns parsed issues sorted newest first.
func DiscoverNews(newsDir, newsRepoURL string) ([]NewsIssue, error) {
	if strings.TrimSpace(newsDir) == "" {
		return nil, nil
	}

	var targets []newsScanTarget
	issuesSub := filepath.Join(newsDir, "issues")
	weeklySub := filepath.Join(newsDir, "weekly")
	if hasDir(issuesSub) || hasDir(weeklySub) {
		if hasDir(issuesSub) {
			targets = append(targets, newsScanTarget{dir: issuesSub, sourcePrefix: "issues/"})
		}
		if hasDir(weeklySub) {
			targets = append(targets, newsScanTarget{dir: weeklySub, sourcePrefix: "weekly/"})
		}
	} else {
		defaultPrefix := "issues/"
		if filepath.Base(newsDir) == "weekly" {
			defaultPrefix = "weekly/"
		}
		targets = append(targets, newsScanTarget{dir: newsDir, sourcePrefix: defaultPrefix})
		if filepath.Base(newsDir) == "issues" {
			siblingWeekly := filepath.Join(filepath.Dir(newsDir), "weekly")
			if hasDir(siblingWeekly) {
				targets = append(targets, newsScanTarget{dir: siblingWeekly, sourcePrefix: "weekly/"})
			}
		}
	}

	var issues []NewsIssue
	seenSlugs := make(map[string]string)

	for _, target := range targets {
		entries, err := os.ReadDir(target.dir)
		if err != nil {
			return nil, fmt.Errorf("read news dir %s: %w", target.dir, err)
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			kind, year, month, day, matched := matchNewsFilename(entry.Name())
			if !matched {
				continue
			}
			raw, err := os.ReadFile(filepath.Join(target.dir, entry.Name()))
			if err != nil {
				return nil, fmt.Errorf("read news issue %s: %w", entry.Name(), err)
			}
			prefix := target.sourcePrefix
			if kind == "weekly" && prefix == "issues/" && !hasDir(weeklySub) && filepath.Base(target.dir) != "issues" {
				prefix = "weekly/"
			}
			issue, err := parseNewsIssue(entry.Name(), prefix, kind, year, month, day, string(raw), newsRepoURL)
			if err != nil {
				return nil, fmt.Errorf("parse news issue %s: %w", entry.Name(), err)
			}
			if prev, dup := seenSlugs[issue.Slug]; dup {
				return nil, fmt.Errorf("duplicate news slug %q (%s and %s)", issue.Slug, prev, issue.SourceFile)
			}
			seenSlugs[issue.Slug] = issue.SourceFile
			issues = append(issues, issue)
		}
	}

	slices.SortFunc(issues, func(a, b NewsIssue) int {
		return cmp.Or(
			cmp.Compare(b.SortKey, a.SortKey),
			cmp.Compare(b.Slug, a.Slug),
		)
	})
	return issues, nil
}

func matchNewsFilename(name string) (kind, year, month, day string, ok bool) {
	if m := weeklyFilePattern.FindStringSubmatch(name); len(m) == 4 {
		return "weekly", m[1], m[2], m[3], true
	}
	if m := newsFilePattern.FindStringSubmatch(name); len(m) == 3 {
		return "monthly", m[1], m[2], "", true
	}
	return "", "", "", "", false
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

func parseNewsIssue(filename, sourcePrefix, kind, year, month, day, raw, newsRepoURL string) (NewsIssue, error) {
	monthNum, err := strconv.Atoi(month)
	if err != nil || monthNum < 1 || monthNum > 12 {
		return NewsIssue{}, errors.New("invalid month in filename")
	}

	slug := year + "-" + month
	sortKey := slug + "-00"
	var dayNum int
	if kind == "weekly" {
		dayNum, err = strconv.Atoi(day)
		if err != nil || dayNum < 1 || dayNum > 31 {
			return NewsIssue{}, errors.New("invalid day in filename")
		}
		slug = year + "-" + month + "-" + day
		sortKey = slug
	}

	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")

	// Skip leading H1 (# YYYY-MM or # YYYY-MM-DD (Golang Weekly #NNN))
	idx := 0
	for idx < len(lines) && strings.TrimSpace(lines[idx]) == "" {
		idx++
	}
	var issueRef string
	if idx < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[idx]), "# ") {
		h1 := strings.TrimSpace(lines[idx])
		if m := h1IssueRefPattern.FindStringSubmatch(h1); len(m) == 2 {
			issueRef = strings.TrimSpace(m[1])
		}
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
	kindLabel := "월간"
	var seasonBadge, shortMonth, displayTitle string
	if kind == "weekly" {
		kindLabel = "주간"
		shortMonth = fmt.Sprintf("%s년 %d월 %d일", year, monthNum, dayNum)
		displayTitle = fmt.Sprintf("Golang News 주간호 · %s", shortMonth)
	} else {
		seasonBadge = "Season 1"
		if strings.Contains(leadText, "리부트호") || slug == "2026-12" {
			seasonBadge = "리부트호"
		} else if year >= "2026" {
			seasonBadge = "Season 2"
		}
		shortMonth = fmt.Sprintf("%s년 %d월", year, monthNum)
		displayTitle = fmt.Sprintf("Golang News %s호", shortMonth)
	}

	sourceFile := sourcePrefix + filename
	var githubURL string
	if base := strings.TrimRight(strings.TrimSpace(newsRepoURL), "/"); base != "" {
		githubURL = base + "/blob/master/" + sourceFile
	}

	summary := buildNewsSummary(totalItems, highlights)

	return NewsIssue{
		Kind:         kind,
		KindLabel:    kindLabel,
		Slug:         slug,
		SortKey:      sortKey,
		Year:         year,
		Month:        month,
		Day:          day,
		IssueRef:     issueRef,
		DisplayTitle: displayTitle,
		ShortMonth:   shortMonth,
		SeasonBadge:  seasonBadge,
		Summary:      summary,
		Highlights:   highlights,
		ItemCount:    totalItems,
		Sections:     sections,
		LeadHTML:     template.HTML(RenderMarkdownHTML(leadText)),                                              //nolint:gosec // RenderMarkdownHTML escapes all HTML
		BodyHTML:     template.HTML(RenderNewsMarkdownHTML(strings.TrimSpace(strings.Join(bodyLines, "\n")))),   //nolint:gosec // RenderNewsMarkdownHTML escapes all HTML
		FooterHTML:   template.HTML(RenderMarkdownHTML(strings.TrimSpace(strings.Join(footerLines, "\n")))),     //nolint:gosec // RenderNewsMarkdownHTML escapes all HTML
		SourceFile:   sourceFile,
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
		return "Go 생태계 기술 소식 큐레이션"
	}
	if len(highlights) == 0 {
		return fmt.Sprintf("총 %d개 소식", totalItems)
	}
	if totalItems > 1 {
		return fmt.Sprintf("총 %d개 소식 · %s 외", totalItems, highlights[0])
	}
	return fmt.Sprintf("총 %d개 소식 · %s", totalItems, highlights[0])
}
