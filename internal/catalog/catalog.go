// Package catalog turns the hand-written files in data/ into the static API.
//
// Build reads and checks the data files and returns a Catalog.
// Write saves a Catalog as JSON files that GitHub Pages can serve.
package catalog

import (
	"fmt"
	"strings"
)

// Category is a group of resources. Its slug is the data file's name,
// so data/frontend.json is the category "frontend".
type Category struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Count       int    `json:"count"`
}

// Resource is one link in the list, as served by the API.
type Resource struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	URL         string   `json:"url"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Type        string   `json:"type"`
	Level       string   `json:"level"`
	Tags        []string `json:"tags"`
	Free        bool     `json:"free"`
}

// Catalog is the checked data: categories sorted by slug, resources by id.
type Catalog struct {
	Categories []Category
	Resources  []Resource
}

// Build reads every .json file in dir, checks it, and returns the catalog.
// If anything is wrong it returns a *ValidationError that lists every
// problem found, not just the first one.
func Build(dir string) (*Catalog, error) {
	files, problems, err := loadDir(dir)
	if err != nil {
		return nil, err
	}
	catalog, more := validate(files)
	problems = append(problems, more...)
	if len(problems) > 0 {
		return nil, &ValidationError{Problems: problems}
	}
	return catalog, nil
}

// Problem is one thing wrong with the data.
type Problem struct {
	File    string // the data file, e.g. "data/frontend.json"
	Where   string // the resource id, or "resource #3" if it has no id; empty for the file itself
	Message string
}

func (p Problem) String() string {
	if p.Where == "" {
		return fmt.Sprintf("%s: %s", p.File, p.Message)
	}
	return fmt.Sprintf("%s: %s: %s", p.File, p.Where, p.Message)
}

// ValidationError lists every problem found in the data.
type ValidationError struct {
	Problems []Problem
}

func (e *ValidationError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "found %d problem(s) in the data:", len(e.Problems))
	for _, p := range e.Problems {
		b.WriteString("\n  - ")
		b.WriteString(p.String())
	}
	return b.String()
}
