package web

import (
	"io"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/w-brunette/ptag/src/internal/web/views"
)

func TestRendererRejectsMissingComponent(t *testing.T) {
	files := fstest.MapFS{}
	paths, err := fs.Glob(templates, "templates/*/*.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		if path == "templates/tags/messages.html" {
			continue
		}
		src, err := templates.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		files[path] = &fstest.MapFile{Data: src}
	}
	if _, err := newRenderer(files); err == nil || !strings.Contains(err.Error(), "tags/messages") {
		t.Fatalf("componente ausente não identificado: %v", err)
	}
}

func TestRendererEntryPoints(t *testing.T) {
	for name, s := range screens {
		var b strings.Builder
		if err := pages.execute(&b, name, s.model, views.Session{}); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		html := b.String()
		if strings.Count(html, "<!doctype html>") != 1 || !strings.Contains(html, "</main>") || strings.Contains(html, "ZgotmplZ") {
			t.Errorf("layout inválido em %s", name)
		}
	}
	if err := pages.execute(io.Discard, "components/header", nil, views.Session{}); err == nil {
		t.Fatal("componente exposto como página")
	}
}
