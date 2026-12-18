package catalog

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const maxDescriptionLength = 200

var (
	// slugPattern matches lowercase words separated by single dashes,
	// e.g. "mdn-web-docs". Used for ids, tags and file names.
	slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

	levels = []string{"beginner", "intermediate", "advanced"}
	types  = []string{"article", "book", "course", "docs", "tool", "video"}
)

// checker collects problems while walking the data and remembers what it
// has seen, so duplicates across different files are caught.
type checker struct {
	problems []Problem
	ids      map[string]string // id -> file that first used it
	urls     map[string]string // normalized URL -> where it was first used
}

func (c *checker) add(file, where, format string, args ...any) {
	c.problems = append(c.problems, Problem{File: file, Where: where, Message: fmt.Sprintf(format, args...)})
}

// validate checks the parsed files and builds the catalog. The catalog is
// only meaningful when no problems are returned.
func validate(files []sourceFile) (*Catalog, []Problem) {
	c := &checker{ids: map[string]string{}, urls: map[string]string{}}
	catalog := &Catalog{}

	for _, f := range files {
		catalog.Categories = append(catalog.Categories, c.category(f))
		for i, r := range f.data.Resources {
			catalog.Resources = append(catalog.Resources, c.resource(f, i, r))
		}
	}

	slices.SortFunc(catalog.Categories, func(a, b Category) int { return strings.Compare(a.Slug, b.Slug) })
	slices.SortFunc(catalog.Resources, func(a, b Resource) int { return strings.Compare(a.ID, b.ID) })
	return catalog, c.problems
}

func (c *checker) category(f sourceFile) Category {
	add := func(format string, args ...any) { c.add(f.path, "", format, args...) }

	if !slugPattern.MatchString(f.slug) {
		add(`file name must be lowercase words separated by dashes, like "web-design.json"`)
	}
	checkText("name", f.data.Name, add)
	checkText("description", f.data.Description, add)
	if len(f.data.Resources) == 0 {
		add(`"resources" needs at least one resource`)
	}

	return Category{
		Slug:        f.slug,
		Name:        strings.TrimSpace(f.data.Name),
		Description: strings.TrimSpace(f.data.Description),
		Count:       len(f.data.Resources),
	}
}

func (c *checker) resource(f sourceFile, index int, r rawResource) Resource {
	where := strings.TrimSpace(r.ID)
	if where == "" {
		where = fmt.Sprintf("resource #%d", index+1)
	}
	add := func(format string, args ...any) { c.add(f.path, where, format, args...) }

	switch {
	case blank(r.ID):
		add(`"id" is required`)
	case !slugPattern.MatchString(r.ID):
		add(`"id" must be lowercase words separated by dashes, like "mdn-web-docs"`)
	default:
		if first, seen := c.ids[r.ID]; seen {
			add(`"id" is already used in %s`, first)
		} else {
			c.ids[r.ID] = f.path
		}
	}

	checkText("title", r.Title, add)
	c.checkURL(r.URL, fmt.Sprintf("%s (%s)", where, f.path), add)

	checkText("description", r.Description, add)
	if n := utf8.RuneCountInString(strings.TrimSpace(r.Description)); n > maxDescriptionLength {
		add(`"description" is %d characters long; the limit is %d`, n, maxDescriptionLength)
	}

	checkChoice("type", r.Type, types, add)
	checkChoice("level", r.Level, levels, add)
	checkTags(r.Tags, add)

	if r.Free == nil {
		add(`"free" is required (true or false)`)
	}

	return Resource{
		ID:          r.ID,
		Title:       strings.TrimSpace(r.Title),
		URL:         r.URL,
		Description: strings.TrimSpace(r.Description),
		Category:    f.slug,
		Type:        r.Type,
		Level:       r.Level,
		Tags:        r.Tags,
		Free:        r.Free != nil && *r.Free,
	}
}

// checkURL requires an https link and rejects one already in the list.
// label says where this URL is, for the duplicate message.
func (c *checker) checkURL(raw, label string, add func(string, ...any)) {
	if blank(raw) {
		add(`"url" is required`)
		return
	}
	u, err := url.Parse(raw)
	switch {
	case err != nil || u.Host == "":
		add(`"url" is not a valid link`)
	case u.Scheme != "https":
		add(`"url" must start with https://`)
	default:
		key := normalizeURL(u)
		if first, seen := c.urls[key]; seen {
			add(`"url" is already listed as %s`, first)
		} else {
			c.urls[key] = label
		}
	}
}

// normalizeURL makes small differences, like letter case in the host or a
// trailing slash, count as the same link.
func normalizeURL(u *url.URL) string {
	key := strings.ToLower(u.Host) + strings.TrimSuffix(u.EscapedPath(), "/")
	if u.RawQuery != "" {
		key += "?" + u.RawQuery
	}
	return key
}

// checkText requires plain text: not empty, and no < or > so it can't
// contain HTML. Apps showing this text should still escape it; this is an
// extra safety net against XSS.
func checkText(field, value string, add func(string, ...any)) {
	switch {
	case blank(value):
		add(`%q is required`, field)
	case strings.ContainsAny(value, "<>"):
		add(`%q can't contain < or > (HTML is not allowed)`, field)
	}
}

func checkChoice(field, value string, allowed []string, add func(string, ...any)) {
	switch {
	case blank(value):
		add(`%q is required`, field)
	case !slices.Contains(allowed, value):
		add(`%q must be one of: %s`, field, strings.Join(allowed, ", "))
	}
}

func checkTags(tags []string, add func(string, ...any)) {
	if len(tags) == 0 {
		add(`"tags" needs at least one tag`)
		return
	}
	seen := map[string]bool{}
	for _, tag := range tags {
		if !slugPattern.MatchString(tag) {
			add(`tag %q must be lowercase words separated by dashes, like "javascript" or "web-security"`, tag)
			continue
		}
		if seen[tag] {
			add(`tag %q is listed twice`, tag)
		}
		seen[tag] = true
	}
}

func blank(s string) bool {
	return strings.TrimSpace(s) == ""
}
