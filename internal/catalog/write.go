package catalog

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
)

// APIPath is where the API lives inside the output folder, with forward
// slashes as in the public URL.
const APIPath = "api/v1"

// listResponse is the shape of every list endpoint.
type listResponse[T any] struct {
	Count int `json:"count"`
	Data  []T `json:"data"`
}

// categoryResponse is a list of resources plus the category they belong to.
type categoryResponse struct {
	Category Category   `json:"category"`
	Count    int        `json:"count"`
	Data     []Resource `json:"data"`
}

// Write saves the API as JSON files under outDir/api/v1. That folder is
// cleared first, so a removed category does not leave a stale file behind.
func Write(c *Catalog, outDir string) error {
	root := filepath.Join(outDir, filepath.FromSlash(APIPath))
	if err := os.RemoveAll(root); err != nil {
		return err
	}

	type file struct {
		path string
		body any
	}
	files := []file{
		{"resources.json", listResponse[Resource]{Count: len(c.Resources), Data: c.Resources}},
		{"categories.json", listResponse[Category]{Count: len(c.Categories), Data: c.Categories}},
	}
	byCategory := map[string][]Resource{}
	for _, r := range c.Resources {
		byCategory[r.Category] = append(byCategory[r.Category], r)
	}
	for _, category := range c.Categories {
		resources := byCategory[category.Slug]
		files = append(files, file{
			path: filepath.Join("categories", category.Slug+".json"),
			body: categoryResponse{Category: category, Count: len(resources), Data: resources},
		})
	}

	for _, f := range files {
		if err := writeJSON(filepath.Join(root, f.path), f.body); err != nil {
			return err
		}
	}
	return nil
}

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// json/v2 leaves "&" in URLs as is (v1 escaped it to "\u0026").
	content, err := json.Marshal(v, jsontext.WithIndent("  "))
	if err != nil {
		return fmt.Errorf("encoding %s: %w", path, err)
	}
	return os.WriteFile(path, append(content, '\n'), 0o644)
}
