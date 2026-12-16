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

type pageData struct {
	Site        SiteConfig
	PageTitle   string
	Description string
	Canonical   string
	RootRel     string
	BasePath    string
	IsHome      bool
	Latest      *Post
	Posts       []Post
	Post        *Post
}

// Build loads site configuration and posts from rootDir, then writes the static archive into outDir.
func Build(rootDir, configPath, outDir, baseURLOverride string) error {
	site, err := LoadSite(configPath)
	if err != nil {
		return err
	}
	if baseURLOverride != "" {
		if err := validateHTTPURL(baseURLOverride); err != nil {
			return fmt.Errorf("invalid base-url override: %w", err)
		}
		site.BaseURL = baseURLOverride
		if site.BaseURL[len(site.BaseURL)-1] != '/' {
			site.BaseURL += "/"
		}
	}

	posts, err := DiscoverPosts(rootDir)
	if err != nil {
		return err
	}

	if err := os.RemoveAll(outDir); err != nil {
		return fmt.Errorf("clean output dir: %w", err)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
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
	notFoundTmpl, err := template.New("layout.html").Funcs(funcs).ParseFS(templateFS, "templates/layout.html", "templates/404.html")
	if err != nil {
		return fmt.Errorf("parse 404 template: %w", err)
	}

	var latest *Post
	if len(posts) > 0 {
		latest = &posts[0]
	}

	homeData := pageData{
		Site:        site,
		PageTitle:   site.Title,
		Description: site.Description,
		Canonical:   site.BaseURL,
		RootRel:     "./",
		BasePath:    site.BasePath(),
		IsHome:      true,
		Latest:      latest,
		Posts:       posts,
	}
	if err := renderToFile(homeTmpl, filepath.Join(outDir, "index.html"), homeData); err != nil {
		return err
	}

	for i := range posts {
		p := posts[i]
		postOutDir := filepath.Join(outDir, "posts", p.Meta.Slug)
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
		postData := pageData{
			Site:        site,
			PageTitle:   fmt.Sprintf("%s — %s", p.Meta.Title, site.Brand),
			Description: p.Meta.Summary,
			Canonical:   site.BaseURL + "posts/" + p.Meta.Slug + "/",
			RootRel:     "../../",
			BasePath:    site.BasePath(),
			Post:        &p,
		}
		if err := renderToFile(postTmpl, filepath.Join(postOutDir, "index.html"), postData); err != nil {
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
	if err := renderToFile(notFoundTmpl, filepath.Join(outDir, "404.html"), notFoundData); err != nil {
		return err
	}

	if err := os.WriteFile(filepath.Join(outDir, ".nojekyll"), []byte(""), 0o644); err != nil {
		return fmt.Errorf("write .nojekyll: %w", err)
	}
	robots := fmt.Sprintf("User-agent: *\nAllow: /\n\nSitemap: %s\n", site.BaseURL)
	if err := os.WriteFile(filepath.Join(outDir, "robots.txt"), []byte(robots), 0o644); err != nil {
		return fmt.Errorf("write robots.txt: %w", err)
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
