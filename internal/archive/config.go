package archive

import (
	"cmp"
	"encoding/json/v2"
	"errors"
	"fmt"
	"html/template"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var dateDirPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// SiteConfig describes global site metadata and footer social channels.
type SiteConfig struct {
	Title        string        `json:"title"`
	Brand        string        `json:"brand"`
	Handle       string        `json:"handle"`
	Description  string        `json:"description"`
	BaseURL      string        `json:"base_url"`
	RepoURL      string        `json:"repo_url"`
	SocialHubURL string        `json:"social_hub_url"`
	FooterGroups []FooterGroup `json:"footer_groups"`
}

// FooterGroup groups related social or community links in the site footer.
type FooterGroup struct {
	Title string       `json:"title"`
	Links []FooterLink `json:"links"`
}

// FooterLink represents one link in the global footer.
type FooterLink struct {
	Name   string `json:"name"`
	Handle string `json:"handle"`
	URL    string `json:"url"`
	Icon   string `json:"icon"`
}

// PostMeta is loaded from each YYYY-MM-DD/post.json file.
type PostMeta struct {
	Date         string       `json:"date"`
	Slug         string       `json:"slug"`
	Title        string       `json:"title"`
	Summary      string       `json:"summary"`
	SourceTitle  string       `json:"source_title"`
	SourceAuthor string       `json:"source_author"`
	SourceDate   string       `json:"source_date"`
	SourceURL    string       `json:"source_url"`
	ArtDirection string       `json:"art_direction"`
	SocialLinks  []SocialLink `json:"social_links"`
}

// SocialLink links a post to an official GDG Golang Korea social post or channel.
type SocialLink struct {
	Platform  string `json:"platform"`
	Label     string `json:"label"`
	URL       string `json:"url"`
	Published bool   `json:"published"`
}

// ChannelCopy holds copy-paste-ready social media copy loaded from *.md files.
type ChannelCopy struct {
	ID    string
	Label string
	Body  string
}

// Post represents a complete parsed social post ready for rendering.
type Post struct {
	Meta         PostMeta
	DirPath      string
	Images       []string
	CoverImage   string
	BodyHTML     template.HTML
	ChannelTexts []ChannelCopy
}

// LoadSite loads and validates data/site.json.
func LoadSite(path string) (SiteConfig, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return SiteConfig{}, fmt.Errorf("read site config: %w", err)
	}
	var cfg SiteConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return SiteConfig{}, fmt.Errorf("parse site config: %w", err)
	}
	if err := validateSite(&cfg); err != nil {
		return SiteConfig{}, err
	}
	return cfg, nil
}

func validateSite(cfg *SiteConfig) error {
	cfg.Title = strings.TrimSpace(cfg.Title)
	cfg.Brand = strings.TrimSpace(cfg.Brand)
	cfg.Description = strings.TrimSpace(cfg.Description)
	if cfg.Title == "" || cfg.Brand == "" {
		return errors.New("site config requires non-empty title and brand")
	}
	for _, u := range []struct {
		name string
		val  string
	}{
		{"base_url", cfg.BaseURL},
		{"repo_url", cfg.RepoURL},
		{"social_hub_url", cfg.SocialHubURL},
	} {
		if err := validateHTTPURL(u.val); err != nil {
			return fmt.Errorf("invalid site %s: %w", u.name, err)
		}
	}
	if !strings.HasSuffix(cfg.BaseURL, "/") {
		cfg.BaseURL += "/"
	}
	for gi, grp := range cfg.FooterGroups {
		if strings.TrimSpace(grp.Title) == "" {
			return fmt.Errorf("footer_groups[%d] requires title", gi)
		}
		for li, l := range grp.Links {
			if strings.TrimSpace(l.Name) == "" {
				return fmt.Errorf("footer_groups[%d].links[%d] requires name", gi, li)
			}
			if err := validateHTTPURL(l.URL); err != nil {
				return fmt.Errorf("footer_groups[%d].links[%d] (%s): %w", gi, li, l.Name, err)
			}
			if !HasIcon(l.Icon) {
				return fmt.Errorf("footer_groups[%d].links[%d] (%s): unsupported icon %q", gi, li, l.Name, l.Icon)
			}
		}
	}
	return nil
}

// DiscoverPosts scans rootDir for YYYY-MM-DD directories containing post.json, sorted newest first.
func DiscoverPosts(rootDir string) ([]Post, error) {
	entries, err := os.ReadDir(rootDir)
	if err != nil {
		return nil, fmt.Errorf("read root dir %s: %w", rootDir, err)
	}
	var posts []Post
	for _, entry := range entries {
		if !entry.IsDir() || !dateDirPattern.MatchString(entry.Name()) {
			continue
		}
		postDir := filepath.Join(rootDir, entry.Name())
		metaPath := filepath.Join(postDir, "post.json")
		if _, err := os.Stat(metaPath); errors.Is(err, os.ErrNotExist) {
			continue
		}
		post, err := loadPost(postDir, entry.Name())
		if err != nil {
			return nil, fmt.Errorf("load post %s: %w", entry.Name(), err)
		}
		posts = append(posts, post)
	}
	slices.SortFunc(posts, func(a, b Post) int {
		return cmp.Compare(b.Meta.Date, a.Meta.Date)
	})
	return posts, nil
}

func loadPost(postDir, dirName string) (Post, error) {
	raw, err := os.ReadFile(filepath.Join(postDir, "post.json"))
	if err != nil {
		return Post{}, err
	}
	var meta PostMeta
	if err := json.Unmarshal(raw, &meta); err != nil {
		return Post{}, fmt.Errorf("parse post.json: %w", err)
	}
	meta.Date = cmp.Or(strings.TrimSpace(meta.Date), dirName)
	meta.Slug = cmp.Or(strings.TrimSpace(meta.Slug), dirName)
	if strings.TrimSpace(meta.Title) == "" {
		return Post{}, errors.New("post.json requires non-empty title")
	}
	if err := validateHTTPURL(meta.SourceURL); err != nil {
		return Post{}, fmt.Errorf("invalid source_url: %w", err)
	}
	for i, s := range meta.SocialLinks {
		if strings.TrimSpace(s.Label) == "" {
			return Post{}, fmt.Errorf("social_links[%d] requires label", i)
		}
		if err := validateHTTPURL(s.URL); err != nil {
			return Post{}, fmt.Errorf("social_links[%d] (%s): %w", i, s.Label, err)
		}
		if !HasIcon(s.Platform) {
			return Post{}, fmt.Errorf("social_links[%d] (%s): unsupported platform %q", i, s.Label, s.Platform)
		}
	}

	images, err := discoverImages(filepath.Join(postDir, "images"))
	if err != nil {
		return Post{}, err
	}
	var cover string
	if len(images) > 0 {
		cover = images[0]
	}

	readmeBytes, err := os.ReadFile(filepath.Join(postDir, "README.md"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Post{}, err
	}
	summaryMD := ExtractSummarySection(string(readmeBytes))
	bodyHTML := RenderMarkdownHTML(summaryMD)

	channels := loadChannelCopies(postDir)

	return Post{
		Meta:         meta,
		DirPath:      postDir,
		Images:       images,
		CoverImage:   cover,
		BodyHTML:     template.HTML(bodyHTML), //nolint:gosec // RenderMarkdownHTML escapes all HTML before formatting
		ChannelTexts: channels,
	}, nil
}

func discoverImages(imagesDir string) ([]string, error) {
	entries, err := os.ReadDir(imagesDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".webp" {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	return names, nil
}

func loadChannelCopies(postDir string) []ChannelCopy {
	specs := []struct {
		id    string
		label string
		file  string
	}{
		{"instagram", "Instagram", "instagram.md"},
		{"threads", "Threads", "threads.md"},
		{"x", "X", "x.md"},
		{"facebook_linkedin", "Facebook · LinkedIn", "facebook_linkedin.md"},
	}
	var out []ChannelCopy
	for _, s := range specs {
		raw, err := os.ReadFile(filepath.Join(postDir, s.file))
		if err != nil {
			continue
		}
		body := ExtractChannelCopy(string(raw))
		if body == "" {
			continue
		}
		out = append(out, ChannelCopy{
			ID:    s.id,
			Label: s.label,
			Body:  body,
		})
	}
	return out
}

func validateHTTPURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return err
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("must be an http(s) URL with host: %q", raw)
	}
	return nil
}

// BasePath returns the URL path prefix (e.g. "/social-posts/") for canonical base URLs.
func (c SiteConfig) BasePath() string {
	u, err := url.Parse(c.BaseURL)
	if err != nil || u.Path == "" {
		return "/"
	}
	if !strings.HasSuffix(u.Path, "/") {
		return u.Path + "/"
	}
	return u.Path
}
