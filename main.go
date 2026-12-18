package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/golangkorea/social-posts/internal/archive"
)

func main() {
	rootDir := flag.String("root", ".", "Repository root containing YYYY-MM-DD post folders")
	configPath := flag.String("config", filepath.Join("data", "site.json"), "Site configuration JSON path")
	outDir := flag.String("out", "dist", "Static output directory")
	baseURL := flag.String("base-url", "", "Optional override for site base_url")
	newsDir := flag.String("news-dir", "", "Optional golang-news issues directory (auto-detects .golang-news/issues or ../golang-news/issues)")
	serveAddr := flag.String("serve", "", "Optional HTTP listen address (e.g. :8080) to preview built site")
	flag.Parse()

	if err := archive.BuildWithOptions(archive.BuildOptions{
		RootDir:    *rootDir,
		ConfigPath: *configPath,
		OutDir:     *outDir,
		BaseURL:    *baseURL,
		NewsDir:    *newsDir,
	}); err != nil {
		log.Fatalf("build failed: %v", err)
	}
	fmt.Printf("Built static archive into %s\n", *outDir)

	if *serveAddr != "" {
		absOut, err := filepath.Abs(*outDir)
		if err != nil {
			log.Fatalf("resolve output path: %v", err)
		}
		mux := http.NewServeMux()
		mux.Handle("/", http.FileServer(http.Dir(absOut)))
		fmt.Printf("Serving %s on http://localhost%s\n", absOut, *serveAddr)
		if err := http.ListenAndServe(*serveAddr, mux); err != nil {
			fmt.Fprintf(os.Stderr, "server stopped: %v\n", err)
			os.Exit(1)
		}
	}
}
