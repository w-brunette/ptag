package web

import (
	"go/build"
	"reflect"
	"slices"
	"testing"
)

// Only production imports count. Integration tests assemble real adapters.
func TestHandlerBoundary(t *testing.T) {
	const root = "github.com/w-brunette/ptag/src/"
	contracts := map[string]string{
		root + "internal/access/api": "../access/api",
		root + "internal/admin/api":  "../admin/api",
		root + "tags/api":            "../../tags/api",
	}
	check := func(dir string, allowed []string) {
		t.Helper()
		pkg, err := build.ImportDir(dir, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range pkg.Imports {
			if !slices.Contains(allowed, path) {
				t.Errorf("%s importa %s fora do contrato da camada HTTP", dir, path)
			}
		}
	}
	// Check the contracts too, so an API cannot bring an adapter back into web.
	web := []string{
		"bytes", "context", "crypto/rand", "embed", "encoding/base64", "encoding/json", "errors", "fmt",
		"html/template", "io", "io/fs", "net", "net/http", "net/netip", "net/url", "regexp", "slices", "strconv",
		"strings", "sync", "time", "time/tzdata", "github.com/labstack/echo/v4",
	}
	for path, dir := range contracts {
		check(dir, []string{"context", "errors", "fmt", "regexp", "strconv", "strings", "time"})
		web = append(web, path)
	}
	check("views", web)
	web = append(web, root+"internal/web/views")
	check("handlers", web)
	check(".", append(web, root+"internal/web/handlers"))
	for field := range reflect.TypeFor[Digital]().Fields() {
		switch field.Type.Kind() {
		case reflect.Interface, reflect.String, reflect.Bool:
		default:
			t.Errorf("Digital.%s deve receber um contrato, não %s", field.Name, field.Type)
		}
	}
}

// A module's core can only depend on its own inner layers and Go packages.
func TestModuleBoundaries(t *testing.T) {
	const root = "github.com/w-brunette/ptag/src/"
	for _, module := range []string{"tags", "internal/access", "internal/admin"} {
		for layer, deps := range map[string][]string{
			"api":                  nil,
			"internal/domain":      nil,
			"internal/repository":  {"api", "internal/domain"},
			"internal/application": {"api", "internal/domain", "internal/repository"},
		} {
			t.Run(module+"/"+layer, func(t *testing.T) {
				pkg, err := build.ImportDir("../../"+module+"/"+layer, 0)
				if err != nil {
					t.Fatal(err)
				}
				allowed := map[string]bool{}
				for _, dep := range deps {
					allowed[root+module+"/"+dep] = true
				}
				for _, path := range pkg.Imports {
					if allowed[path] {
						continue
					}
					p, err := build.Import(path, pkg.Dir, build.FindOnly)
					if err != nil || !p.Goroot {
						t.Errorf("%s importa %s fora da camada permitida", layer, path)
					}
				}
			})
		}
	}
}
