package archive

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderMarkdownHTMLEscapesUnsafeInput(t *testing.T) {
	in := "## 제목 <script>alert(1)</script>\n\n본문 **강조**와 `code` 그리고 [링크](https://go.dev).\n\n- 첫째\n- 둘째\n"
	got := RenderMarkdownHTML(in)
	if strings.Contains(got, "<script>") {
		t.Fatalf("expected raw script tag to be escaped, got: %s", got)
	}
	for _, want := range []string{
		"<h2>제목 &lt;script&gt;alert(1)&lt;/script&gt;</h2>",
		"<strong>강조</strong>",
		"<code>code</code>",
		`<a href="https://go.dev" target="_blank" rel="noopener noreferrer">링크</a>`,
		"<ul>",
		"<li>첫째</li>",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in rendered HTML:\n%s", want, got)
		}
	}
}

func TestBuildGeneratesStaticArchiveAndPosts(t *testing.T) {
	repoRoot := filepath.Join("..", "..")
	outDir := filepath.Join(t.TempDir(), "dist")

	if err := Build(repoRoot, filepath.Join(repoRoot, "data", "site.json"), outDir, ""); err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	requiredFiles := []string{
		"index.html",
		"404.html",
		".nojekyll",
		"robots.txt",
		"favicon.svg",
		"favicon-32x32.png",
		"apple-touch-icon.png",
		"favicon.ico",
		filepath.Join("posts", "2026-12-15", "index.html"),
		filepath.Join("posts", "2026-12-15", "images", "01_cover.png"),
		filepath.Join("posts", "2026-12-15", "images", "06_outro.png"),
	}
	for _, rel := range requiredFiles {
		p := filepath.Join(outDir, rel)
		info, err := os.Stat(p)
		if err != nil {
			t.Fatalf("expected %s to exist: %v", rel, err)
		}
		if rel != ".nojekyll" && info.Size() == 0 {
			t.Fatalf("expected %s to be non-empty", rel)
		}
	}

	homeHTML, err := os.ReadFile(filepath.Join(outDir, "index.html"))
	if err != nil {
		t.Fatalf("read home index.html: %v", err)
	}
	homeStr := string(homeHTML)
	for _, want := range []string{
		"GDG Golang Korea 아카이브",
		`href="./favicon.svg"`,
		"posts/2026-12-15/",
		"https://www.instagram.com/golang.korea/",
		"https://www.threads.com/@golang.korea?hl=ko",
		"https://x.com/GolangKorea",
		"https://www.facebook.com/gdggo",
		"https://www.youtube.com/@golangkorea8237",
		"https://www.linkedin.com/company/gdg-golang-korea/",
		"https://discord.gg/v75QvczKCh",
	} {
		if !strings.Contains(homeStr, want) {
			t.Fatalf("home index.html missing expected content %q", want)
		}
	}

	postHTML, err := os.ReadFile(filepath.Join(outDir, "posts", "2026-12-15", "index.html"))
	if err != nil {
		t.Fatalf("read post index.html: %v", err)
	}
	postStr := string(postHTML)
	for _, want := range []string{
		"LLM 시대의 Go 기여",
		"images/01_cover.png",
		"images/06_outro.png",
		"https://go.dev/blog/llm-era",
	} {
		if !strings.Contains(postStr, want) {
			t.Fatalf("post index.html missing expected content %q", want)
		}
	}
	for _, unwanted := range []string{"채널별 원고", "copy-section"} {
		if strings.Contains(postStr, unwanted) {
			t.Fatalf("post index.html should not contain %q", unwanted)
		}
	}
}

func TestLoadSiteRejectsInvalidURL(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "site.json")
	bad := `{
		"title": "Test",
		"brand": "GDG",
		"base_url": "javascript:alert(1)",
		"repo_url": "https://github.com/golangkorea/social-posts",
		"social_hub_url": "https://golangkorea.github.io/social/"
	}`
	if err := os.WriteFile(cfgPath, []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSite(cfgPath); err == nil {
		t.Fatal("expected LoadSite to reject non-http(s) URL")
	}
}

func TestBuildSupportsMultiplePostsOnSameDate(t *testing.T) {
	tmpRoot := t.TempDir()
	writeTestSiteConfig(t, tmpRoot)

	writeTestPost(t, tmpRoot, "2026-12-15", `{
		"date": "2026-12-15",
		"slug": "2026-12-15",
		"title": "기존 단건 글",
		"summary": "기존 요약",
		"source_url": "https://go.dev/blog/llm-era"
	}`)
	// Nested YYYY-MM-DD/<slug>/ folders omitting date and slug to verify defaults:
	// Date -> "2026-12-18", Slug -> "2026-12-18-<slug>".
	writeTestPost(t, tmpRoot, filepath.Join("2026-12-18", "go-256ecc-pqc"), `{
		"title": "첫 번째 글",
		"summary": "첫 번째 요약",
		"source_url": "https://go.dev/blog/go-256ecc-pqc"
	}`)
	writeTestPost(t, tmpRoot, filepath.Join("2026-12-18", "go-vs-rust"), `{
		"title": "두 번째 글",
		"summary": "두 번째 요약",
		"source_url": "https://planetscale.com/blog/go-vs-rust"
	}`)

	outDir := filepath.Join(t.TempDir(), "dist")
	if err := Build(tmpRoot, filepath.Join(tmpRoot, "data", "site.json"), outDir, ""); err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	for _, rel := range []string{
		filepath.Join("posts", "2026-12-15", "index.html"),
		filepath.Join("posts", "2026-12-18-go-256ecc-pqc", "index.html"),
		filepath.Join("posts", "2026-12-18-go-vs-rust", "index.html"),
	} {
		if _, err := os.Stat(filepath.Join(outDir, rel)); err != nil {
			t.Fatalf("expected %s to exist: %v", rel, err)
		}
	}

	homeHTML, err := os.ReadFile(filepath.Join(outDir, "index.html"))
	if err != nil {
		t.Fatalf("read home index.html: %v", err)
	}
	homeStr := string(homeHTML)
	for _, want := range []string{
		"posts/2026-12-15/",
		"posts/2026-12-18-go-256ecc-pqc/",
		"posts/2026-12-18-go-vs-rust/",
		`<time datetime="2026-12-18">2026-12-18</time>`,
	} {
		if !strings.Contains(homeStr, want) {
			t.Fatalf("home index.html missing %q", want)
		}
	}

	posts, err := DiscoverPosts(tmpRoot)
	if err != nil {
		t.Fatalf("DiscoverPosts failed: %v", err)
	}
	if len(posts) != 3 {
		t.Fatalf("expected 3 posts, got %d", len(posts))
	}
	if posts[0].Meta.Slug != "2026-12-18-go-vs-rust" || posts[0].Meta.Date != "2026-12-18" {
		t.Fatalf("unexpected first post metadata after deterministic tie-break: %+v", posts[0].Meta)
	}
	if posts[1].Meta.Slug != "2026-12-18-go-256ecc-pqc" || posts[1].Meta.Date != "2026-12-18" {
		t.Fatalf("unexpected second post metadata: %+v", posts[1].Meta)
	}
	if posts[2].Meta.Slug != "2026-12-15" {
		t.Fatalf("unexpected third post slug: %q", posts[2].Meta.Slug)
	}
}

func TestDiscoverPostsRejectsDuplicateOrInvalidSlug(t *testing.T) {
	t.Run("duplicate slug", func(t *testing.T) {
		tmpRoot := t.TempDir()
		writeTestSiteConfig(t, tmpRoot)
		writeTestPost(t, tmpRoot, "2026-12-18", `{
			"title": "첫 번째",
			"slug": "shared-slug",
			"source_url": "https://go.dev/blog/a"
		}`)
		writeTestPost(t, tmpRoot, "2026-12-18-second", `{
			"title": "두 번째",
			"slug": "shared-slug",
			"source_url": "https://go.dev/blog/b"
		}`)
		if _, err := DiscoverPosts(tmpRoot); err == nil {
			t.Fatal("expected DiscoverPosts to reject duplicate slug")
		}
	})

	t.Run("invalid slug", func(t *testing.T) {
		tmpRoot := t.TempDir()
		writeTestSiteConfig(t, tmpRoot)
		writeTestPost(t, tmpRoot, "2026-12-18-bad", `{
			"title": "잘못된 슬러그",
			"slug": "../bad",
			"source_url": "https://go.dev/blog/bad"
		}`)
		if _, err := DiscoverPosts(tmpRoot); err == nil {
			t.Fatal("expected DiscoverPosts to reject invalid slug")
		}
	})

	t.Run("mixed root and nested posts in same date dir", func(t *testing.T) {
		tmpRoot := t.TempDir()
		writeTestSiteConfig(t, tmpRoot)
		writeTestPost(t, tmpRoot, "2026-12-18", `{
			"title": "루트 글",
			"source_url": "https://go.dev/blog/root"
		}`)
		writeTestPost(t, tmpRoot, filepath.Join("2026-12-18", "sub"), `{
			"title": "하위 글",
			"source_url": "https://go.dev/blog/sub"
		}`)
		if _, err := DiscoverPosts(tmpRoot); err == nil {
			t.Fatal("expected DiscoverPosts to reject mixed root and nested posts")
		}
	})
}

func TestBuildCopiesAndRendersHighlights(t *testing.T) {
	tmpRoot := t.TempDir()
	writeTestSiteConfig(t, tmpRoot)
	writeTestPost(t, tmpRoot, "2026-12-19", `{
		"title": "하이라이트 테스트",
		"summary": "요약",
		"source_url": "https://go.dev/blog/llm-era"
	}`)
	hlDir := filepath.Join(tmpRoot, "2026-12-19", "highlights")
	if err := os.MkdirAll(hlDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hlDir, "01_excerpt.png"), []byte("pngdata"), 0o644); err != nil {
		t.Fatal(err)
	}

	outDir := filepath.Join(t.TempDir(), "dist")
	if err := Build(tmpRoot, filepath.Join(tmpRoot, "data", "site.json"), outDir, ""); err != nil {
		t.Fatalf("Build failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "posts", "2026-12-19", "highlights", "01_excerpt.png")); err != nil {
		t.Fatalf("expected highlight file to be copied: %v", err)
	}
	postHTML, err := os.ReadFile(filepath.Join(outDir, "posts", "2026-12-19", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(postHTML), "highlights/01_excerpt.png") {
		t.Fatalf("expected post HTML to reference highlight image, got:\n%s", string(postHTML))
	}
}

func writeTestSiteConfig(t *testing.T, rootDir string) {
	t.Helper()
	dataDir := filepath.Join(rootDir, "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	siteJSON := `{
		"title": "Test Archive",
		"brand": "GDG Golang Korea",
		"base_url": "https://golangkorea.github.io/social-posts/",
		"repo_url": "https://github.com/golangkorea/social-posts",
		"social_hub_url": "https://golangkorea.github.io/social/"
	}`
	if err := os.WriteFile(filepath.Join(dataDir, "site.json"), []byte(siteJSON), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeTestPost(t *testing.T, rootDir, dirName, postJSON string) {
	t.Helper()
	postDir := filepath.Join(rootDir, dirName)
	if err := os.MkdirAll(postDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(postDir, "post.json"), []byte(postJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(postDir, "README.md"), []byte("## 핵심 요약\n\n테스트 본문\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}
