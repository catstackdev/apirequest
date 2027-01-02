# Contributing

Keep `apirequest` framework-agnostic and compatible with Go 1.23. Keep parsing
and request-shape errors in the package, and leave application business rules to
consumers. The included validator remains supported; use `integration/validator`
for examples that opt into go-playground/validator. Keep apiresponse conversion
in `integration/apiresponse`; preserve `integration/validator.Adapt` as a
compatibility wrapper.

Keep `ValidationConfigError` separate from request `Error` values. Preserve JSON
field paths and concurrent `Validate` safety after validator configuration. Add
regression tests for behavioral changes.

Run these checks before submitting changes:

```sh
go test ./...
go test -race ./...
go vet ./...
go build ./...
```
