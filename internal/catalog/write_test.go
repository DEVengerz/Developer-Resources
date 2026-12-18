package catalog

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sampleCatalog() *Catalog {
	return &Catalog{
		Categories: []Category{
			{Slug: "backend", Name: "Backend", Description: "Servers.", Count: 1},
			{Slug: "frontend", Name: "Frontend", Description: "Browsers.", Count: 1},
		},
		Resources: []Resource{
			{ID: "go-by-example", Title: "Go by Example", URL: "https://gobyexample.com/?a=1&b=2", Category: "backend", Tags: []string{"go"}},
			{ID: "mdn-web-docs", Title: "MDN Web Docs", URL: "https://developer.mozilla.org/", Category: "frontend", Tags: []string{"html"}},
		},
	}
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(content, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

func TestWriteCreatesEndpoints(t *testing.T) {
	out := t.TempDir()
	if err := Write(sampleCatalog(), out); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(out, "api", "v1")

	var all listResponse[Resource]
	readJSON(t, filepath.Join(root, "resources.json"), &all)
	if all.Count != 2 || len(all.Data) != 2 {
		t.Errorf("resources.json: count %d, %d items; want 2", all.Count, len(all.Data))
	}

	var categories listResponse[Category]
	readJSON(t, filepath.Join(root, "categories.json"), &categories)
	if categories.Count != 2 || categories.Data[0].Slug != "backend" {
		t.Errorf("categories.json = %+v", categories)
	}

	var frontend categoryResponse
	readJSON(t, filepath.Join(root, "categories", "frontend.json"), &frontend)
	if frontend.Category.Slug != "frontend" || frontend.Count != 1 || frontend.Data[0].ID != "mdn-web-docs" {
		t.Errorf("categories/frontend.json = %+v", frontend)
	}
}

func TestWriteKeepsURLsReadable(t *testing.T) {
	out := t.TempDir()
	if err := Write(sampleCatalog(), out); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(out, "api", "v1", "resources.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "?a=1&b=2") {
		t.Errorf("want the '&' in the URL left as is, got:\n%s", content)
	}
}

func TestWriteRemovesStaleFiles(t *testing.T) {
	out := t.TempDir()
	stale := filepath.Join(out, "api", "v1", "categories", "removed.json")
	if err := os.MkdirAll(filepath.Dir(stale), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Write(sampleCatalog(), out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Error("stale category file was not removed")
	}
}
