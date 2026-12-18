package archive

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed assets/*
var assetFS embed.FS

// BuildOptions configures static archive generation.
type BuildOptions struct {
	RootDir    string
	ConfigPath string
	OutDir     string
	BaseURL    string
	NewsDir    string
}

type pageData struct {
	Site         SiteConfig
	PageTitle    string
	Description  string
	Canonical    string
	RootRel      string
	BasePath     string
	IsHome       bool
	ActiveNav    string
	Latest       *Post
	Posts        []Post
	Post         *Post
	NewsIssues   []NewsIssue
	FeaturedNews []NewsIssue
	NewsGroups   []NewsYearGroup
	LatestNews   *NewsIssue
	News         *NewsIssue
	PrevNews     *NewsIssue
	NextNews     *NewsIssue
	WeeklyCount  int
	MonthlyCount int
}

// Build loads site configuration and posts from rootDir, then writes the static archive into outDir.
func Build(rootDir, configPath, outDir, baseURLOverride string) error {
	return BuildWithOptions(BuildOptions{
		RootDir:    rootDir,
		ConfigPath: configPath,
		OutDir:     outDir,
		BaseURL:    baseURLOverride,
	})
}

// BuildWithOptions loads site configuration, posts, and Golang News issues, then writes the static archive into opts.OutDir.
func BuildWithOptions(opts BuildOptions) error {
	site, err := LoadSite(opts.ConfigPath)
	if err != nil {
		return err
	}
	if opts.BaseURL != "" {
		if err := validateHTTPURL(opts.BaseURL); err != nil {
			return fmt.Errorf("invalid base-url override: %w", err)
		}
		site.BaseURL = opts.BaseURL
		if site.BaseURL[len(site.BaseURL)-1] != '/' {
			site.BaseURL += "/"
		}
	}

	posts, err := DiscoverPosts(opts.RootDir)
	if err != nil {
		return err
	}

	resolvedNewsDir, err := ResolveNewsDir(opts.RootDir, opts.NewsDir)
	if err != nil {
		return err
	}
	newsIssues, err := DiscoverNews(resolvedNewsDir, site.NewsRepoURL)
	if err != nil {
		return err
	}
	newsGroups := GroupNewsByYear(newsIssues)
	var weeklyCount, monthlyCount int
	for _, issue := range newsIssues {
		if issue.Kind == "weekly" {
			weeklyCount++
		} else {
			monthlyCount++
		}
	}

	if err := os.RemoveAll(opts.OutDir); err != nil {
		return fmt.Errorf("clean output dir: %w", err)
	}
	if err := os.MkdirAll(opts.OutDir, 0o755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}

	funcs := template.FuncMap{
		"icon": IconSVG,
		"add":  func(a, b int) int { return a + b },
	}

	homeTmpl, err := template.New("layout.html").Funcs(funcs).ParseFS(templateFS, "templates/layout.html", "templates/home.html")
	if err != nil {
		return fmt.Errorf("parse home template: %w", err)
	}
	postTmpl, err := template.New("layout.html").Funcs(funcs).ParseFS(templateFS, "templates/layout.html", "templates/post.html")
	if err != nil {
		return fmt.Errorf("parse post template: %w", err)
	}
	newsIndexTmpl, err := template.New("layout.html").Funcs(funcs).ParseFS(templateFS, "templates/layout.html", "templates/news_index.html")
	if err != nil {
		return fmt.Errorf("parse news index template: %w", err)
	}
	newsIssueTmpl, err := template.New("layout.html").Funcs(funcs).ParseFS(templateFS, "templates/layout.html", "templates/news_issue.html")
	if err != nil {
		return fmt.Errorf("parse news issue template: %w", err)
	}
	notFoundTmpl, err := template.New("layout.html").Funcs(funcs).ParseFS(templateFS, "templates/layout.html", "templates/404.html")
	if err != nil {
		return fmt.Errorf("parse 404 template: %w", err)
	}

	var latest *Post
	if len(posts) > 0 {
		latest = &posts[0]
	}
	var latestNews *NewsIssue
	if len(newsIssues) > 0 {
		latestNews = &newsIssues[0]
	}
	featuredNews := newsIssues[:min(4, len(newsIssues))]

	homeData := pageData{
		Site:         site,
		PageTitle:    site.Title,
		Description:  site.Description,
		Canonical:    site.BaseURL,
		RootRel:      "./",
		BasePath:     site.BasePath(),
		IsHome:       true,
		ActiveNav:    "home",
		Latest:       latest,
		Posts:        posts,
		NewsIssues:   newsIssues,
		FeaturedNews: featuredNews,
	}
	if err := renderToFile(homeTmpl, filepath.Join(opts.OutDir, "index.html"), homeData); err != nil {
		return err
	}

	for i := range posts {
		p := posts[i]
		postOutDir := filepath.Join(opts.OutDir, "posts", p.Meta.Slug)
		if err := os.MkdirAll(filepath.Join(postOutDir, "images"), 0o755); err != nil {
			return fmt.Errorf("create post dir %s: %w", p.Meta.Slug, err)
		}
		for _, img := range p.Images {
			src := filepath.Join(p.DirPath, "images", img)
			dst := filepath.Join(postOutDir, "images", img)
			if err := copyFile(src, dst); err != nil {
				return fmt.Errorf("copy image %s: %w", src, err)
			}
		}
		if len(p.Highlights) > 0 {
			if err := os.MkdirAll(filepath.Join(postOutDir, "highlights"), 0o755); err != nil {
				return fmt.Errorf("create post highlights dir %s: %w", p.Meta.Slug, err)
			}
			for _, hl := range p.Highlights {
				src := filepath.Join(p.DirPath, "highlights", hl)
				dst := filepath.Join(postOutDir, "highlights", hl)
				if err := copyFile(src, dst); err != nil {
					return fmt.Errorf("copy highlight %s: %w", src, err)
				}
			}
		}
		postData := pageData{
			Site:        site,
			PageTitle:   fmt.Sprintf("%s — %s", p.Meta.Title, site.Brand),
			Description: p.Meta.Summary,
			Canonical:   site.BaseURL + "posts/" + p.Meta.Slug + "/",
			RootRel:     "../../",
			BasePath:    site.BasePath(),
			ActiveNav:   "posts",
			Post:        &p,
		}
		if err := renderToFile(postTmpl, filepath.Join(postOutDir, "index.html"), postData); err != nil {
			return err
		}
	}

	newsOutRoot := filepath.Join(opts.OutDir, "news")
	if err := os.MkdirAll(newsOutRoot, 0o755); err != nil {
		return fmt.Errorf("create news dir: %w", err)
	}
	newsIndexData := pageData{
		Site:         site,
		PageTitle:    "Golang News — " + site.Brand,
		Description:  "GDG Golang Korea 운영진이 주간·월간으로 큐레이션하는 한국어 Go 언어 기술 소식 아카이브",
		Canonical:    site.BaseURL + "news/",
		RootRel:      "../",
		BasePath:     site.BasePath(),
		ActiveNav:    "news",
		NewsIssues:   newsIssues,
		NewsGroups:   newsGroups,
		LatestNews:   latestNews,
		WeeklyCount:  weeklyCount,
		MonthlyCount: monthlyCount,
	}
	if err := renderToFile(newsIndexTmpl, filepath.Join(newsOutRoot, "index.html"), newsIndexData); err != nil {
		return err
	}

	for i := range newsIssues {
		issue := newsIssues[i]
		issueOutDir := filepath.Join(newsOutRoot, issue.Slug)
		if err := os.MkdirAll(issueOutDir, 0o755); err != nil {
			return fmt.Errorf("create news issue dir %s: %w", issue.Slug, err)
		}
		var prevNews, nextNews *NewsIssue
		if i+1 < len(newsIssues) {
			prevNews = &newsIssues[i+1]
		}
		if i-1 >= 0 {
			nextNews = &newsIssues[i-1]
		}
		issueData := pageData{
			Site:        site,
			PageTitle:   fmt.Sprintf("%s — %s", issue.DisplayTitle, site.Brand),
			Description: issue.Summary,
			Canonical:   site.BaseURL + "news/" + issue.Slug + "/",
			RootRel:     "../../",
			BasePath:    site.BasePath(),
			ActiveNav:   "news",
			News:        &issue,
			PrevNews:    prevNews,
			NextNews:    nextNews,
		}
		if err := renderToFile(newsIssueTmpl, filepath.Join(issueOutDir, "index.html"), issueData); err != nil {
			return err
		}
	}

	notFoundData := pageData{
		Site:        site,
		PageTitle:   "페이지를 찾을 수 없습니다 — " + site.Brand,
		Description: site.Description,
		Canonical:   site.BaseURL,
		RootRel:     site.BasePath(),
		BasePath:    site.BasePath(),
	}
	if err := renderToFile(notFoundTmpl, filepath.Join(opts.OutDir, "404.html"), notFoundData); err != nil {
		return err
	}

	if err := os.WriteFile(filepath.Join(opts.OutDir, ".nojekyll"), []byte(""), 0o644); err != nil {
		return fmt.Errorf("write .nojekyll: %w", err)
	}
	robots := fmt.Sprintf("User-agent: *\nAllow: /\n\nSitemap: %s\n", site.BaseURL)
	if err := os.WriteFile(filepath.Join(opts.OutDir, "robots.txt"), []byte(robots), 0o644); err != nil {
		return fmt.Errorf("write robots.txt: %w", err)
	}
	for _, name := range []string{"favicon.svg", "favicon-32x32.png", "apple-touch-icon.png", "favicon.ico"} {
		data, err := assetFS.ReadFile("assets/" + name)
		if err != nil {
			return fmt.Errorf("read embedded asset %s: %w", name, err)
		}
		if err := os.WriteFile(filepath.Join(opts.OutDir, name), data, 0o644); err != nil {
			return fmt.Errorf("write asset %s: %w", name, err)
		}
	}
	return nil
}

func renderToFile(tmpl *template.Template, outPath string, data pageData) error {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "layout.html", data); err != nil {
		return fmt.Errorf("execute template %s: %w", outPath, err)
	}
	if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", outPath, err)
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
