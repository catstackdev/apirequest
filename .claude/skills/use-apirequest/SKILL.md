---
name: use-apirequest
description: >-
  Handle HTTP request input in Go with github.com/catstackdev/apirequest. Use
  when decoding bounded request bodies, parsing typed path/query/header/cookie
  values, converting request errors, or wiring optional struct validation.
---

# Using apirequest

Library: `github.com/catstackdev/apirequest` (Go 1.22+). Read the project
README for the complete API. Use this package at the HTTP request boundary:
parse request data into typed values and return structured request errors. Keep
application business rules in the application layer.

## Boundaries

- Use `Decode[T]` for JSON bodies and `DecodeUsing` for another body format.
- Use `ParseQuery`, `ParsePath`, `ParseHeader`, or `ParseCookie` for standard
  typed values. Use `Parse[T]` / `ParseOr[T]` with a custom parser for project
  types such as UUIDs or enums.
- Return an `*apirequest.Error` for malformed or invalid request input.
- Do not add framework-specific behavior to `apirequest`.
- `apirequest.Validator` remains supported. Use it when a project already
  relies on its built-in rules; do not add new built-in rules for application
  policy.
- For richer struct validation, `integration/validator` optionally configures
  go-playground/validator with JSON field names and converts its field errors
  to `apirequest` errors. Preserve non-field validator errors when
  `FromValidator` returns nil.
- Business validation belongs in the application layer, after parsing and any
  struct validation.
- `integration/apiresponse` is optional. Use `Adapt` to convert an
  `apirequest` error to an `apiresponse.ErrorBody`. The legacy
  `integration/validator.Adapt` remains available but new code should use the
  separate response integration.

## Decode a request body

In an HTTP handler already using the optional `apiresponse` integration:

```go
input, err := apirequest.Decode[CreateUser](r)
if err != nil {
    if responseErr := responseadapter.Adapt(err); responseErr != nil {
        err = responseErr
    }
    _ = apiresponse.WriteError(w, err)
    return
}
```

Defaults: 1 MiB body limit, JSON content type required, unknown fields rejected,
`null` rejected, and exactly one JSON value accepted. Customize with
`WithMaxBodyBytes`, `AllowUnknownFields`, and `AllowMissingContentType`.
`DecodeRequest(w, r, ...)` can set `Connection: close` on an oversized HTTP/1
body.

For another decoder and media type:

```go
input, err := apirequest.DecodeUsing(r, decodeXML[CreateUser],
    apirequest.WithContentType("application/xml"),
    apirequest.WithMaxBodyBytes(2<<20),
)
```

## Parse request values

Common query accessors:

```go
q := apirequest.ParseQuery(r.URL.Query())
page, err := q.Int("page", 1)
```

Custom parser across query, path, header, or cookie:

```go
id, err := apirequest.Parse[uuid.UUID](
    apirequest.ParsePath(r), "id", uuid.Parse,
)
```

Use `ParseOr(source, key, fallback, parser)` when absence is allowed. Parsing
errors are safe `bad_request` errors; do not expose parser internals as client
messages.

## Optional go-playground validation flow

```go
validate := requestvalidator.New()
input, err := apirequest.Decode[CreateUser](r)
if err == nil {
    if validationErr := validate.Struct(input); validationErr != nil {
        if requestErr := requestvalidator.FromValidator(validationErr); requestErr != nil {
            err = requestErr
        } else {
            err = validationErr
        }
    }
}
if err != nil {
    if responseErr := responseadapter.Adapt(err); responseErr != nil {
        err = responseErr
    }
    _ = apiresponse.WriteError(w, err)
    return
}

// Application/business checks follow request and struct validation.
```

`FromValidator` returns nil for non-field errors such as
`validator.InvalidValidationError`; keep the original error in that case.

## Error response integration

The root package does not depend on `apiresponse`. When a project uses it:

```go
import (
    "github.com/catstackdev/apiresponse"
    responseadapter "github.com/catstackdev/apirequest/integration/apiresponse"
)

responseErr := responseadapter.Adapt(err)
if responseErr != nil {
    _ = apiresponse.WriteError(w, responseErr)
    return
}
```

`integration/apiresponse.Adapt` preserves error statuses in the 400–599 range,
codes, messages, and field details. Invalid or non-error status values become a
generic 500 response. Unrelated errors return nil and should be handled by the
application's normal error path.
