# Project guidance

## Package boundaries

- `apirequest` parses HTTP input and reports request-format/input errors. Keep it framework-agnostic.
- Keep application/business rules in consuming applications.
- Struct validation is optional. Preserve the included `apirequest.Validator` API; use `integration/validator` when demonstrating go-playground/validator.
- The go-playground adapter maps field validation errors into `apirequest.ValidationError`. It must not map validator configuration errors to HTTP 422 errors.
- `integration/validator` configures go-playground and converts its field errors to `apirequest` errors.
- `integration/apiresponse.Adapt` converts request errors to `apiresponse`, preserving valid error status, code, and details. The old `integration/validator.Adapt` is a compatibility wrapper.

## Validation behavior

- Validate nested structs, pointers, embedded structs, and struct elements in slices/arrays using JSON field paths.
- Stop traversal at pointer cycles. Map values are not traversed.
- Configuration errors use `ValidationConfigError` and are distinct from request `Error` values.
- Configure validators before concurrent use; concurrent validation after setup must remain safe.

## Checks

Run these before submitting changes:

```sh
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## Agent skill

When public request APIs or boundaries change, keep `.claude/skills/use-apirequest/SKILL.md` and the README skill instructions aligned with the shipped API. The skill is repository content for consumers and agents; do not add machine-specific/global installation state to the project.

<!-- iwe -->
## Notes in this repository

These notes are an [IWE](https://iwe.md) knowledge graph — markdown documents the `iwe` CLI reads, searches and edits as one structure.

Key principles:

- Every document is a node in the graph, addressed by key — its path without the extension.
- A document starts with a single `#` header; that header is its title.
- Links between documents are the graph's edges; edit through `iwe` so they stay valid.
- `iwe normalize` rewrites every document in canonical form — run it after bulk edits.

Learn the tool from the binary itself: `iwe help` lists the commands, `iwe docs` prints the reference for the installed version.

As the graph forms, extend this section with the `iwe` queries that answer this repository's recurring questions.
<!-- /iwe -->
