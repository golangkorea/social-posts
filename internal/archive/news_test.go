package archive

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderNewsMarkdownHTML(t *testing.T) {
	in := strings.Join([]string{
		"## Go 새소식",
		"",
		"### [`go:embed`와 AST 가이드](https://example.com/path?a=1&b=2*3)",
		"",
		"*기준일 안내* 및 **중요** 공지 <script>alert(1)</script>",
		"",
		"![샘플 이미지](https://miro.medium.com/max/1400/1*ezBq6BtUkN96-TOJI5VciQ.png)",
		"",
		"![Credits: [unsplash.com](http://unsplash.com/)](https://miro.medium.com/max/1400/1*J0vyCcdeeTk1OJMcmlOcTg.jpeg)",
		"",
		"![위험 이미지](javascript:alert(1))",
		"",
		"[위험 링크](javascript:alert(2))",
		"",
		"> 인용문 첫째 줄",
		">",
		"> 인용문 둘째 줄",
		"",
		"```sql",
		"-- comment <tag>",
		"SELECT count(*) FROM commits;",
		"```",
		"",
		"---",
	}, "\n")

	got := RenderNewsMarkdownHTML(in)

	for _, unwanted := range []string{
		"<script>",
		`src="javascript:`,
		`href="javascript:`,
		"<em>ezBq6BtUkN96",
	} {
		if strings.Contains(got, unwanted) {
			t.Fatalf("unexpected content %q in rendered HTML:\n%s", unwanted, got)
		}
	}

	for _, want := range []string{
		`<h2 id="sec-1">Go 새소식</h2>`,
		`<a href="https://example.com/path?a=1&amp;b=2*3" target="_blank" rel="noopener noreferrer"><code>go:embed</code>와 AST 가이드</a>`,
		`<em>기준일 안내</em> 및 <strong>중요</strong> 공지 &lt;script&gt;alert(1)&lt;/script&gt;`,
		`<figure class="news-figure"><img src="https://miro.medium.com/max/1400/1*ezBq6BtUkN96-TOJI5VciQ.png" alt="샘플 이미지" loading="lazy" decoding="async" /></figure>`,
		`<figure class="news-figure"><img src="https://miro.medium.com/max/1400/1*J0vyCcdeeTk1OJMcmlOcTg.jpeg" alt="Credits: unsplash.com" loading="lazy" decoding="async" /></figure>`,
		"<blockquote>\n<p>인용문 첫째 줄</p>\n<p>인용문 둘째 줄</p>\n</blockquote>",
		"<pre><code>-- comment &lt;tag&gt;\nSELECT count(*) FROM commits;</code></pre>",
		"<hr />",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in rendered HTML:\n%s", want, got)
		}
	}
}

func TestDiscoverNewsAndGrouping(t *testing.T) {
	newsDir := t.TempDir()

	writeFile := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(newsDir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	writeFile("README.md", "# Ignore me\n")
	writeFile("notes.txt", "ignore\n")

	writeFile("2026-12.md", `# 2026-12

> **Golang News 리부트호 (Season 2)**
>
> *기준일 안내: 2026년 12월 18일 기준*

## 목차

- [GDG Golang Korea 카드뉴스 연계](#gdg-golang-korea-카드뉴스-연계)
- [Go 새소식](#go-새소식)

## GDG Golang Korea 카드뉴스 연계

### [카드뉴스: LLM 시대의 Go 기여](https://golangkorea.github.io/social-posts/posts/2026-12-15/)

카드뉴스 설명입니다.

## Go 새소식

### [Go 1.27.5 보안 패치](https://go.dev/blog/pqc)

패치 설명입니다.

### [Go 1.28 릴리스 노트 초안](https://tip.golang.org/doc/go1.28)

초안 설명입니다.

---

> 이 호는 GDG Golang Korea 운영진이 큐레이션했습니다.
`)

	writeFile("2020-05.md", `# 2020-05

## 목차

- [Go 릴리스 관련](#go-릴리스-관련)

## Go 릴리스 관련

### [Go 1.15 기능편](https://go.dev/blog/go1.15)

릴리스 요약입니다.
`)

	issues, err := DiscoverNews(newsDir, "https://github.com/golangkorea/golang-news")
	if err != nil {
		t.Fatalf("DiscoverNews failed: %v", err)
	}
	if len(issues) != 2 {
		t.Fatalf("expected 2 issues, got %d", len(issues))
	}

	// Sorted newest first
	if issues[0].Slug != "2026-12" || issues[1].Slug != "2020-05" {
		t.Fatalf("unexpected issue order: %q, %q", issues[0].Slug, issues[1].Slug)
	}

	latest := issues[0]
	if latest.SeasonBadge != "리부트호" {
		t.Fatalf("expected 리부트호 badge, got %q", latest.SeasonBadge)
	}
	if latest.ItemCount != 3 {
		t.Fatalf("expected 3 items, got %d", latest.ItemCount)
	}
	if len(latest.Sections) != 2 {
		t.Fatalf("expected 2 sections (TOC skipped), got %d", len(latest.Sections))
	}
	if latest.Sections[0].ID != "sec-1" || latest.Sections[0].Title != "GDG Golang Korea 카드뉴스 연계" || latest.Sections[0].ItemCount != 1 {
		t.Fatalf("unexpected first section: %+v", latest.Sections[0])
	}
	if latest.Sections[1].ID != "sec-2" || latest.Sections[1].Title != "Go 새소식" || latest.Sections[1].ItemCount != 2 {
		t.Fatalf("unexpected second section: %+v", latest.Sections[1])
	}
	if len(latest.Highlights) != 3 || latest.Highlights[0] != "Go 1.27.5 보안 패치" {
		t.Fatalf("expected non-card-news highlights first, got %+v", latest.Highlights)
	}
	if !strings.Contains(string(latest.LeadHTML), "Golang News 리부트호") {
		t.Fatalf("expected LeadHTML to contain callout, got %s", latest.LeadHTML)
	}
	if !strings.Contains(string(latest.FooterHTML), "큐레이션했습니다") {
		t.Fatalf("expected FooterHTML to contain attribution, got %s", latest.FooterHTML)
	}
	if strings.Contains(string(latest.BodyHTML), "목차") || strings.Contains(string(latest.BodyHTML), "큐레이션했습니다") {
		t.Fatalf("BodyHTML should exclude TOC and trailing footer:\n%s", latest.BodyHTML)
	}
	if latest.GitHubURL != "https://github.com/golangkorea/golang-news/blob/master/issues/2026-12.md" {
		t.Fatalf("unexpected GitHubURL: %q", latest.GitHubURL)
	}

	groups := GroupNewsByYear(issues)
	if len(groups) != 2 {
		t.Fatalf("expected 2 year groups, got %d", len(groups))
	}
	if groups[0].Year != "2026" || !strings.Contains(groups[0].Label, "Season 2") {
		t.Fatalf("unexpected first year group: %+v", groups[0])
	}
	if groups[1].Year != "2020" || !strings.Contains(groups[1].Label, "Season 1") {
		t.Fatalf("unexpected second year group: %+v", groups[1])
	}
}

func TestBuildWithNewsGeneratesNewsPages(t *testing.T) {
	tmpRoot := t.TempDir()
	writeTestSiteConfig(t, tmpRoot)
	writeTestPost(t, tmpRoot, "2026-12-15", `{
		"title": "테스트 포스트",
		"summary": "테스트 요약",
		"source_url": "https://go.dev/blog/llm-era"
	}`)

	newsDir := filepath.Join(tmpRoot, "custom-news", "issues")
	if err := os.MkdirAll(newsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(newsDir, "2026-12.md"), []byte("# 2026-12\n\n## Go 새소식\n\n### [최신 소식](https://go.dev/blog/new)\n\n내용\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(newsDir, "2020-05.md"), []byte("# 2020-05\n\n## Go 릴리스 관련\n\n### [초기 소식](https://go.dev/blog/old)\n\n내용\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	outDir := filepath.Join(t.TempDir(), "dist")
	err := BuildWithOptions(BuildOptions{
		RootDir:    tmpRoot,
		ConfigPath: filepath.Join(tmpRoot, "data", "site.json"),
		OutDir:     outDir,
		NewsDir:    newsDir,
	})
	if err != nil {
		t.Fatalf("BuildWithOptions failed: %v", err)
	}

	for _, rel := range []string{
		"index.html",
		filepath.Join("news", "index.html"),
		filepath.Join("news", "2026-12", "index.html"),
		filepath.Join("news", "2020-05", "index.html"),
	} {
		if _, err := os.Stat(filepath.Join(outDir, rel)); err != nil {
			t.Fatalf("expected %s to exist: %v", rel, err)
		}
	}

	homeHTML, err := os.ReadFile(filepath.Join(outDir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`href="./news/"`, `href="news/2026-12/"`, "Golang News 주간 · 월간 큐레이션"} {
		if !strings.Contains(string(homeHTML), want) {
			t.Fatalf("home index.html missing %q", want)
		}
	}

	issue2026HTML, err := os.ReadFile(filepath.Join(outDir, "news", "2026-12", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`href="../../news/"`, `href="../2020-05/"`, `href="#sec-1"`, `<h2 id="sec-1">Go 새소식</h2>`} {
		if !strings.Contains(string(issue2026HTML), want) {
			t.Fatalf("2026-12 issue page missing %q", want)
		}
	}

	issue2020HTML, err := os.ReadFile(filepath.Join(outDir, "news", "2020-05", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(issue2020HTML), `href="../2026-12/"`) {
		t.Fatalf("2020-05 issue page missing next-issue pager link to 2026-12")
	}

	// Missing explicit NewsDir should fail fast.
	err = BuildWithOptions(BuildOptions{
		RootDir:    tmpRoot,
		ConfigPath: filepath.Join(tmpRoot, "data", "site.json"),
		OutDir:     filepath.Join(t.TempDir(), "dist-missing"),
		NewsDir:    filepath.Join(tmpRoot, "does-not-exist"),
	})
	if err == nil {
		t.Fatal("expected BuildWithOptions to fail when explicit NewsDir does not exist")
	}
}

func TestDiscoverWeeklyAndMonthlyNews(t *testing.T) {
	newsRoot := t.TempDir()
	issuesDir := filepath.Join(newsRoot, "issues")
	weeklyDir := filepath.Join(newsRoot, "weekly")
	if err := os.MkdirAll(issuesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(weeklyDir, 0o755); err != nil {
		t.Fatal(err)
	}

	write := func(dir, name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write(weeklyDir, "TEMPLATE.md", "# YYYY-MM-DD (Golang Weekly #NNN)\n")
	write(weeklyDir, "2026-12-18.md", "# 2026-12-18 (Golang Weekly #629)\n\n> 주간호 안내\n\n## 이번 주 Go 새소식\n\n### [Go 1.28 RC1](https://go.dev/doc/go1.28)\n\n요약입니다.\n")
	write(weeklyDir, "2026-11-28.md", "# 2026-11-28 (Golang Weekly #626)\n\n## 이번 주 Go 새소식\n\n### [이전 주간 소식](https://go.dev/blog/prev)\n\n요약입니다.\n")
	write(issuesDir, "2026-12.md", "# 2026-12\n\n## Go 새소식\n\n### [월간 소식](https://go.dev/blog/monthly)\n\n요약입니다.\n")
	write(issuesDir, "2020-05.md", "# 2020-05\n\n## Go 릴리스 관련\n\n### [2020 소식](https://go.dev/blog/2020)\n\n요약입니다.\n")

	got, err := DiscoverNews(newsRoot, "https://github.com/golangkorea/golang-news")
	if err != nil {
		t.Fatalf("DiscoverNews(repo root) failed: %v", err)
	}
	if len(got) != 4 {
		t.Fatalf("expected 4 issues (TEMPLATE.md ignored), got %d", len(got))
	}

	wantOrder := []string{"2026-12-18", "2026-12", "2026-11-28", "2020-05"}
	for i, wantSlug := range wantOrder {
		if got[i].Slug != wantSlug {
			t.Fatalf("issue[%d].Slug = %q, want %q", i, got[i].Slug, wantSlug)
		}
	}

	w := got[0]
	if w.Kind != "weekly" || w.KindLabel != "주간" {
		t.Fatalf("unexpected weekly kind: %q / %q", w.Kind, w.KindLabel)
	}
	if w.IssueRef != "Golang Weekly #629" {
		t.Fatalf("unexpected IssueRef: %q", w.IssueRef)
	}
	if w.DisplayTitle != "Golang News 주간호 · 2026년 12월 18일" {
		t.Fatalf("unexpected DisplayTitle: %q", w.DisplayTitle)
	}
	if w.SourceFile != "weekly/2026-12-18.md" {
		t.Fatalf("unexpected SourceFile: %q", w.SourceFile)
	}
	if w.GitHubURL != "https://github.com/golangkorea/golang-news/blob/master/weekly/2026-12-18.md" {
		t.Fatalf("unexpected GitHubURL: %q", w.GitHubURL)
	}

	// Passing issues/ directly should also discover sibling weekly/.
	gotFromIssues, err := DiscoverNews(issuesDir, "https://github.com/golangkorea/golang-news")
	if err != nil {
		t.Fatalf("DiscoverNews(issuesDir) failed: %v", err)
	}
	if len(gotFromIssues) != 4 {
		t.Fatalf("expected 4 issues from issuesDir+sibling weekly, got %d", len(gotFromIssues))
	}
}

func TestBuildWithWeeklyAndMonthlyNewsPages(t *testing.T) {
	tmpRoot := t.TempDir()
	writeTestSiteConfig(t, tmpRoot)
	writeTestPost(t, tmpRoot, "2026-12-15", `{
		"title": "테스트 포스트",
		"summary": "테스트 요약",
		"source_url": "https://go.dev/blog/llm-era"
	}`)

	newsRoot := filepath.Join(tmpRoot, ".golang-news")
	if err := os.MkdirAll(filepath.Join(newsRoot, "issues"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(newsRoot, "weekly"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(newsRoot, "issues", "2026-12.md"), []byte("# 2026-12\n\n## Go 새소식\n\n### [월간 소식](https://go.dev/blog/m)\n\n내용\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(newsRoot, "weekly", "2026-12-18.md"), []byte("# 2026-12-18 (Golang Weekly #629)\n\n## 이번 주 Go 새소식\n\n### [주간 소식](https://go.dev/blog/w)\n\n내용\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	outDir := filepath.Join(t.TempDir(), "dist")
	if err := Build(tmpRoot, filepath.Join(tmpRoot, "data", "site.json"), outDir, ""); err != nil {
		t.Fatalf("Build auto-detecting .golang-news failed: %v", err)
	}

	newsIndexHTML, err := os.ReadFile(filepath.Join(outDir, "news", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"전체 (2)",
		"주간 (1)",
		"월간 (1)",
		`data-kind="weekly"`,
		`data-kind="monthly"`,
		`href="2026-12-18/"`,
		"Golang Weekly #629",
	} {
		if !strings.Contains(string(newsIndexHTML), want) {
			t.Fatalf("news/index.html missing %q", want)
		}
	}

	weeklyHTML, err := os.ReadFile(filepath.Join(outDir, "news", "2026-12-18", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Golang News 주간호 · 2026년 12월 18일",
		"Golang Weekly #629",
		`href="../2026-12/"`,
	} {
		if !strings.Contains(string(weeklyHTML), want) {
			t.Fatalf("news/2026-12-18/index.html missing %q", want)
		}
	}
}
