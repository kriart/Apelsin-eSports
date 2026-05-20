package web

import (
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
)

type Renderer struct {
	templates map[string]*template.Template
}

func loadRenderer(root string) (*Renderer, error) {
	pagesDir := filepath.Join(root, "pages")
	pageEntries, err := os.ReadDir(pagesDir)
	if err != nil {
		return nil, err
	}

	funcs := template.FuncMap{
		"formatGame":    formatGame,
		"truncate":      truncate,
		"withAuth":      withAuth,
		"withAuthQuery": withAuthQuery,
		"newsURL":       newsURL,
		"newsCard":      newsCardModel,
		"paragraphs":    paragraphs,
		"formatValue":   formatValue,
		"socialLabel":   socialLabel,
		"matchDate":     matchDate,
		"articleImage":  articleImage,
		"playerPhoto":   playerPhoto,
		"timelineClass": timelineClass,
		"selectedGame":  selectedGameText,
		"commentDate":   commentDate,
		"isAdmin":       isAdmin,
	}

	cache := make(map[string]*template.Template)
	for _, entry := range pageEntries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".tmpl") {
			continue
		}

		name := strings.TrimSuffix(entry.Name(), ".tmpl")
		files := []string{
			filepath.Join(root, "layouts", "base.tmpl"),
			filepath.Join(root, "partials", "head.tmpl"),
			filepath.Join(root, "partials", "header.tmpl"),
			filepath.Join(root, "partials", "menu.tmpl"),
			filepath.Join(root, "partials", "session.tmpl"),
			filepath.Join(root, "partials", "content.tmpl"),
			filepath.Join(root, "partials", "footer.tmpl"),
			filepath.Join(root, "partials", "cards.tmpl"),
			filepath.Join(root, "partials", "scripts.tmpl"),
			filepath.Join(root, "pages", entry.Name()),
		}

		tmpl, err := template.New("base").Funcs(funcs).ParseFiles(files...)
		if err != nil {
			return nil, err
		}
		cache[name] = tmpl
	}

	return &Renderer{templates: cache}, nil
}

func (r *Renderer) Render(w templateExecutor, page string, data any) error {
	tmpl, ok := r.templates[page]
	if !ok {
		return fmt.Errorf("unknown template %q", page)
	}
	return tmpl.ExecuteTemplate(w, "base", data)
}

type templateExecutor interface {
	Write([]byte) (int, error)
}
