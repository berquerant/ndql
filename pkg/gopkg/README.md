# pkg/gopkg

Go source comment loader and structured documentation extractor powering `cmd/gendoc` and `ndql explain`.

## File Layout

| File | Responsibility |
|---|---|
| `doc.go` | Package comment for `go doc`. |
| `load.go` | `Loader` (`NewLoader`, `Load`, `Get`, `Comments`) loading Go packages via `golang.org/x/tools/go/packages` and iterating over comments with module-relative file paths. |
| `document.go` | `Annotation`, `Document`, `ErrDocument`, `(*Comment).GetAnnotation`, and `(*Comment).GetDocument` parsing `@path`, `@title`, and `@document` comment tags. |
| `set.go` | `DocumentMap` (`jsonmap.Map[*Document]`) and `DocumentSet` (`NewDocumentSet`, `Keys`, `Get`, JSON marshaling/unmarshaling) for hierarchical lookup. |
| `fs.go` | `(*DocumentSet).IntoFiles` rendering the document hierarchy into nested `README.md` files with `# Children` links. |

## Comment Annotation Format

Comments processed by `GetDocument()` must declare `@path` and `@title` before `@document`, followed by non-empty Markdown content:

```go
// @title Data Type
// @path data.type
// @document
// Markdown body...
```

## Usage

```go
loader := gopkg.NewLoader()
if err := loader.Load(ctx, "./pkg/..."); err != nil {
	return err
}
var docs []*gopkg.Document
for c := range loader.Comments() {
	if doc, err := c.GetDocument(); err == nil {
		docs = append(docs, doc)
	}
}
set := gopkg.NewDocumentSet(docs...)
_ = set.IntoFiles("docs")
```

Run package tests with the race detector:

```sh
mise x -- go test -race -cover ./pkg/gopkg/...
```
