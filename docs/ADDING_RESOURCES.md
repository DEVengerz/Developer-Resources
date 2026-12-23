# Adding a resource

Add an entry to the matching file in [`data/`](../data):

```json
{
  "id": "mdn-web-docs",
  "title": "MDN Web Docs",
  "url": "https://developer.mozilla.org/",
  "description": "Reference documentation and guides for HTML, CSS, JavaScript and web APIs.",
  "type": "docs",
  "level": "beginner",
  "tags": ["html", "css", "javascript"],
  "free": true
}
```

| Field | Rule |
|---|---|
| `id` | Unique, lowercase with dashes |
| `url` | Must start with `https://` |
| `title`, `description` | Plain text, no `<` or `>` |
| `description` | Max 200 characters |
| `type` | `article`, `book`, `course`, `docs`, `tool` or `video` |
| `level` | `beginner`, `intermediate` or `advanced` |
| `tags` | At least one, lowercase with dashes |

All fields are required. Run `go run ./cmd/build -check` to validate.

**New category:** create `data/<name>.json` with `name`, `description` and `resources`.
