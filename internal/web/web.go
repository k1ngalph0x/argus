package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed all:dist
var distFS embed.FS

func Handler() (http.Handler, bool) {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		return nil, false
	}

	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return nil, false
	}
	return spaHandler{fs: http.FS(sub), fsys: sub}, true
}

type spaHandler struct {
	fs   http.FileSystem
	fsys fs.FS
}

func (h spaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/")
	if p == "" {
		p = "index.html"
	}
	if _, err := fs.Stat(h.fsys, p); err != nil {
		r2 := *r
		r2.URL.Path = "/"
		http.FileServer(h.fs).ServeHTTP(w, &r2)
		return
	}
	http.FileServer(h.fs).ServeHTTP(w, r)
}