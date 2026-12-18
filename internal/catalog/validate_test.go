package catalog

import (
	"strings"
	"testing"
)

func boolPtr(b bool) *bool { return &b }

// validResource returns a resource that passes every check. Tests change one
// field at a time to trigger exactly one problem.
func validResource() rawResource {
	return rawResource{
		ID:          "mdn-web-docs",
		Title:       "MDN Web Docs",
		URL:         "https://developer.mozilla.org/",
		Description: "Reference documentation for the web.",
		Type:        "docs",
		Level:       "beginner",
		Tags:        []string{"html", "css"},
		Free:        boolPtr(true),
	}
}

func fileWith(slug string, resources ...rawResource) sourceFile {
	return sourceFile{
		path: "data/" + slug + ".json",
		slug: slug,
		data: rawCategory{Name: "Frontend", Description: "Building for the web.", Resources: resources},
	}
}

// requireOneProblem fails unless there is exactly one problem and it
// contains want.
func requireOneProblem(t *testing.T, problems []Problem, want string) {
	t.Helper()
	if len(problems) != 1 || !strings.Contains(problems[0].String(), want) {
		t.Fatalf("want one problem containing %q, got %d: %v", want, len(problems), problems)
	}
}

func TestValidateAcceptsValidData(t *testing.T) {
	catalog, problems := validate([]sourceFile{fileWith("frontend", validResource())})
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}

	want := Category{Slug: "frontend", Name: "Frontend", Description: "Building for the web.", Count: 1}
	if len(catalog.Categories) != 1 || catalog.Categories[0] != want {
		t.Errorf("categories = %+v, want [%+v]", catalog.Categories, want)
	}
	if len(catalog.Resources) != 1 {
		t.Fatalf("got %d resources, want 1", len(catalog.Resources))
	}
	if r := catalog.Resources[0]; r.Category != "frontend" || !r.Free {
		t.Errorf("resource = %+v, want category frontend and free true", r)
	}
}

func TestValidateResourceProblems(t *testing.T) {
	tests := []struct {
		name   string
		change func(r *rawResource)
		want   string
	}{
		{"missing id", func(r *rawResource) { r.ID = "" }, `resource #1: "id" is required`},
		{"id with spaces", func(r *rawResource) { r.ID = "MDN Docs" }, `"id" must be lowercase`},
		{"blank title", func(r *rawResource) { r.Title = "   " }, `"title" is required`},
		{"missing url", func(r *rawResource) { r.URL = "" }, `"url" is required`},
		{"not a link", func(r *rawResource) { r.URL = "developer mozilla" }, `"url" is not a valid link`},
		{"http url", func(r *rawResource) { r.URL = "http://example.com" }, `"url" must start with https://`},
		{"missing description", func(r *rawResource) { r.Description = "" }, `"description" is required`},
		{"long description", func(r *rawResource) { r.Description = strings.Repeat("a", 201) }, "the limit is 200"},
		{"html in title", func(r *rawResource) { r.Title = `<img src=x onerror=alert(1)>` }, `"title" can't contain < or >`},
		{"html in description", func(r *rawResource) { r.Description = "<script>alert(1)</script>" }, `"description" can't contain < or >`},
		{"missing type", func(r *rawResource) { r.Type = "" }, `"type" is required`},
		{"unknown type", func(r *rawResource) { r.Type = "podcast" }, `"type" must be one of`},
		{"unknown level", func(r *rawResource) { r.Level = "expert" }, `"level" must be one of`},
		{"no tags", func(r *rawResource) { r.Tags = nil }, `"tags" needs at least one tag`},
		{"bad tag", func(r *rawResource) { r.Tags = []string{"Java Script"} }, `tag "Java Script" must be lowercase`},
		{"repeated tag", func(r *rawResource) { r.Tags = []string{"html", "html"} }, `tag "html" is listed twice`},
		{"missing free", func(r *rawResource) { r.Free = nil }, `"free" is required`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := validResource()
			tt.change(&r)
			_, problems := validate([]sourceFile{fileWith("frontend", r)})
			requireOneProblem(t, problems, tt.want)
		})
	}
}

func TestValidateDescriptionLimitCountsCharactersNotBytes(t *testing.T) {
	r := validResource()
	r.Description = strings.Repeat("é", maxDescriptionLength) // 2 bytes each
	_, problems := validate([]sourceFile{fileWith("frontend", r)})
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
}

func TestValidateCategoryProblems(t *testing.T) {
	tests := []struct {
		name   string
		change func(f *sourceFile)
		want   string
	}{
		{"bad file name", func(f *sourceFile) { f.slug = "Web Design" }, "file name must be lowercase"},
		{"missing name", func(f *sourceFile) { f.data.Name = "" }, `"name" is required`},
		{"missing description", func(f *sourceFile) { f.data.Description = " " }, `"description" is required`},
		{"no resources", func(f *sourceFile) { f.data.Resources = nil }, `"resources" needs at least one resource`},
		{"html in name", func(f *sourceFile) { f.data.Name = "<b>Frontend</b>" }, `"name" can't contain < or >`},
		{"html in description", func(f *sourceFile) { f.data.Description = "<i>Web</i>" }, `"description" can't contain < or >`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := fileWith("frontend", validResource())
			tt.change(&f)
			_, problems := validate([]sourceFile{f})
			requireOneProblem(t, problems, tt.want)
		})
	}
}

func TestValidateDuplicateIDAcrossFiles(t *testing.T) {
	other := validResource()
	other.URL = "https://example.com/"

	_, problems := validate([]sourceFile{
		fileWith("frontend", validResource()),
		fileWith("backend", other),
	})
	requireOneProblem(t, problems, `data/backend.json: mdn-web-docs: "id" is already used in data/frontend.json`)
}

func TestValidateDuplicateURL(t *testing.T) {
	// Same link written differently: host case and trailing slash differ.
	other := validResource()
	other.ID = "mozilla-docs"
	other.URL = "https://Developer.Mozilla.org"

	_, problems := validate([]sourceFile{fileWith("frontend", validResource(), other)})
	requireOneProblem(t, problems, `mozilla-docs: "url" is already listed as mdn-web-docs (data/frontend.json)`)
}

func TestValidateReportsEveryProblem(t *testing.T) {
	r := validResource()
	r.Title = ""
	r.Level = ""
	r.Free = nil

	_, problems := validate([]sourceFile{fileWith("frontend", r)})
	if len(problems) != 3 {
		t.Fatalf("want 3 problems, got %d: %v", len(problems), problems)
	}
}

func TestValidateSortsOutput(t *testing.T) {
	b := validResource()
	b.ID, b.URL = "b-resource", "https://b.example.com/"
	a := validResource()
	a.ID, a.URL = "a-resource", "https://a.example.com/"

	catalog, problems := validate([]sourceFile{
		fileWith("frontend", b),
		fileWith("backend", a),
	})
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
	if catalog.Resources[0].ID != "a-resource" || catalog.Resources[1].ID != "b-resource" {
		t.Errorf("resources not sorted by id: %+v", catalog.Resources)
	}
	if catalog.Categories[0].Slug != "backend" || catalog.Categories[1].Slug != "frontend" {
		t.Errorf("categories not sorted by slug: %+v", catalog.Categories)
	}
}
