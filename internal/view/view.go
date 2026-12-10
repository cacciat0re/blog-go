// Package view holds the site's templates and static assets.
//
// It does exactly two things, with no rendering abstraction: at startup it
// parses each page into its own plain html/template set; it serves the
// embedded static assets under the addresses the templates reference. Each
// page file is a complete document on its own (it writes its own <head>
// metadata) and the partials are the only shared pieces, so every page needs
// its own template set.
package view

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"net/http"
)

// Page names. Handlers use only these names and never the files behind them.
const (
	HomeView          = "home"
	ArticleListView   = "article-list"
	ArticleDetailView = "article-detail"
	GalleryView       = "gallery"
	AboutView         = "about"
	ErrorView         = "error"
)

// pageFiles maps a page name to its page file. Adding a page = one row here.
var pageFiles = map[string]string{
	HomeView:          "home.html",
	ArticleListView:   "article-list.html",
	ArticleDetailView: "article-detail.html",
	GalleryView:       "gallery.html",
	AboutView:         "about.html",
	ErrorView:         "error.html",
}

//go:embed templates
var tmplFS embed.FS

// sets holds one template set per page (partials + that page file).
// Pages must not share a set — their document roots would conflict.
var sets = map[string]*template.Template{}

func init() {
	for name, page := range pageFiles {
		sets[name] = template.Must(template.ParseFS(tmplFS,
			"templates/partials/*.html",
			"templates/"+page,
		))
	}
}

// Execute renders a page to w. data is what the page template consumes
// directly, with no wrapper. When w is an http.ResponseWriter (the normal
// case), the Content-Type is pinned instead of relying on browser sniffing.
func Execute(w io.Writer, name string, data any) error {
	if rw, ok := w.(http.ResponseWriter); ok {
		rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	}
	t, ok := sets[name]
	if !ok {
		return fmt.Errorf("view: unknown page %q", name)
	}
	return t.ExecuteTemplate(w, pageFiles[name], data)
}
