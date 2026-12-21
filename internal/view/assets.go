package view

import (
	"embed"
	"io/fs"
	"strings"
)

// Embedded static assets. index.css is the compiled Tailwind output while
// input.css is the source — the source is a build input and must not appear
// in this FS, hence the itemized list instead of embedding the whole tree.
//
//go:embed assets/css/index.css assets/css/katex
//go:embed assets/img assets/js assets/map
var assetFiles embed.FS

// Assets serves the static assets under the addresses the templates reference:
// /assets/index.css, /assets/katex/…, /assets/img/…, /assets/js/…,
// /assets/map/…. Pair it with http.StripPrefix("/assets/").
//
// On disk things are grouped by type (Tailwind source and output live
// together); the URL space stays flatter and more stable:
//
//	/assets/index.css   ← assets/css/index.css
//	/assets/katex/…     ← assets/css/katex/…
//	/assets/img/…       ← assets/img/…
//	/assets/js/…        ← assets/js/…
//	/assets/map/…       ← assets/map/…
func Assets() fs.FS { return assetFS{files: assetFiles} }

// assetFS maps the URL space back to the embedded paths. A lookup table
// instead of walking the tree: a path either names one file or does not
// exist, so an unknown path can never resolve to something that happens to
// sit elsewhere in the tree.
type assetFS struct {
	files fs.FS // rooted at the package directory, paths like "assets/css/…"
}

// publish maps a URL path under /assets to the embedded path.
func (a assetFS) publish(name string) []string {
	switch {
	case name == "index.css":
		return []string{"assets/css/index.css"}
	case strings.HasPrefix(name, "katex/"):
		return []string{"assets/css/" + name}
	case strings.HasPrefix(name, "img/"):
		return []string{"assets/" + name}
	case strings.HasPrefix(name, "js/"):
		return []string{"assets/" + name}
	case strings.HasPrefix(name, "map/"):
		return []string{"assets/" + name}
	}
	return nil
}

// Open implements fs.FS. Directories are not served: /assets holds files
// only, so requesting a directory is a 404 rather than a listing.
func (a assetFS) Open(name string) (fs.File, error) {
	for _, candidate := range a.publish(name) {
		if f, err := a.files.Open(candidate); err == nil {
			return f, nil
		}
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}
