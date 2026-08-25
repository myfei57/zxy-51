package console

import (
	"net/http"
	"os"
	"path/filepath"
)

type PageServer struct {
	root string
}

func NewPageServer(root string) *PageServer {
	return &PageServer{root: root}
}

func (p *PageServer) Serve(w http.ResponseWriter, r *http.Request, name string) {
	path := filepath.Join(p.root, name+".html")
	data, err := os.ReadFile(path)
	if err != nil {
		writeError(w, http.StatusNotFound, "page not found")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (p *PageServer) List() []string {
	entries, err := os.ReadDir(p.root)
	if err != nil {
		return nil
	}
	names := make([]string, 0)
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".html" {
			names = append(names, entry.Name())
		}
	}
	return names
}
