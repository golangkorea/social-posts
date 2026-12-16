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
