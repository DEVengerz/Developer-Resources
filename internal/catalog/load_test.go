package catalog

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validFile = `{
  "name": "Frontend",
  "description": "Building for the web.",
  "resources": [
    {
      "id": "mdn-web-docs",
      "title": "MDN Web Docs",
      "url": "https://developer.mozilla.org/",
      "description": "Reference documentation for the web.",
      "type": "docs",
      "level": "beginner",
      "tags": ["html"],
      "free": true
    }
  ]
}
`

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBuildReadsDataFolder(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "frontend.json", validFile)
	writeFile(t, dir, "notes.txt", "not data, should be ignored")

	catalog, err := Build(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.Resources) != 1 || catalog.Resources[0].ID != "mdn-web-docs" {
		t.Errorf("resources = %+v", catalog.Resources)
	}
}

func TestBuildReportsFileProblems(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{"typo in field name", strings.Replace(validFile, `"title"`, `"tittle"`, 1), `line 7: unknown field "tittle"`},
		{"wrong letter case", strings.Replace(validFile, `"title"`, `"Title"`, 1), `line 7: unknown field "Title"`},
		{"field written twice", strings.Replace(validFile, `"level": "beginner",`, `"level": "beginner", "level": "advanced",`, 1), `line 11: "level" is written twice`},
		{"missing comma", strings.Replace(validFile, `"Frontend",`, `"Frontend"`, 1), "line 3: invalid JSON"},
		{"wrong type", strings.Replace(validFile, `"free": true`, `"free": "yes"`, 1), `line 13: "free" should be true or false, not a string`},
		{"list instead of object", `[]`, "the file should be an object, not a list"},
		{"empty file", "  \n", "the file is empty"},
		{"cut off", validFile[:40], "the file ends too early"},
		{"content after the object", validFile + `{}`, "invalid JSON"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, "frontend.json", tt.content)

			_, err := Build(dir)
			var verr *ValidationError
			if !errors.As(err, &verr) {
				t.Fatalf("want *ValidationError, got %v", err)
			}
			requireOneProblem(t, verr.Problems, tt.want)
		})
	}
}

func TestBuildChecksOtherFilesWhenOneIsBroken(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "broken.json", `{`)
	writeFile(t, dir, "frontend.json", strings.Replace(validFile, `"level": "beginner"`, `"level": "expert"`, 1))

	_, err := Build(dir)
	var verr *ValidationError
	if !errors.As(err, &verr) || len(verr.Problems) != 2 {
		t.Fatalf("want 2 problems (one per file), got %v", err)
	}
}

func TestBuildFolderErrors(t *testing.T) {
	if _, err := Build(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("want an error for a missing folder")
	}
	if _, err := Build(t.TempDir()); err == nil || !strings.Contains(err.Error(), "no .json files") {
		t.Errorf("want a 'no .json files' error for an empty folder, got %v", err)
	}
}

// TestRepositoryData checks the real files in data/, so a bad resource
// fails `go test ./...` as well as the build.
func TestRepositoryData(t *testing.T) {
	if _, err := Build(filepath.Join("..", "..", "data")); err != nil {
		t.Fatal(err)
	}
}
