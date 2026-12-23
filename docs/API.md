# API

Static JSON files served by GitHub Pages.

**Base URL:** `https://devengerz.github.io/Developer-Resources/api/v1`

| Endpoint | Returns |
|---|---|
| `GET /resources.json` | All resources |
| `GET /categories.json` | All categories |
| `GET /categories/{slug}.json` | One category and its resources |

## Response

```json
{
  "count": 1,
  "data": [
    {
      "id": "mdn-web-docs",
      "title": "MDN Web Docs",
      "url": "https://developer.mozilla.org/",
      "description": "Reference documentation and guides for HTML, CSS, JavaScript and web APIs.",
      "category": "frontend",
      "type": "docs",
      "level": "beginner",
      "tags": ["html", "css", "javascript"],
      "free": true
    }
  ]
}
```

`/categories/{slug}.json` also includes a `category` object.

## Build locally

```sh
go run ./cmd/build          # writes dist/api/v1
go run ./cmd/build -check   # only validates data/
go test ./...
```
