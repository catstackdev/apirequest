# apirequest

`apirequest` is a framework-agnostic Go HTTP request toolkit. It parses bounded
request bodies and typed path, query, header, and cookie values, and returns
structured request errors. It does not own application business rules.

Project architecture and API notes are maintained in the
[project documentation](docs/_index.md).

## Example integration flow

This is one possible handler flow. `apirequest.Validator` remains available;
go-playground/validator is an optional alternative. Business validation stays in
the application layer.

```text
HTTP request
    ↓
apirequest
  body decoding, query/path/header/cookie parsing, request errors
    ↓
optional go-playground/validator struct validation
    ↓
application business validation
    ↓
response (for example, apiresponse)
```

A handler using the optional go-playground integration can look like this
(imports and surrounding handler setup omitted):

```go
input, err := apirequest.Decode[CreateUser](r)
if err == nil {
    err = validate.Struct(input)
    if err != nil {
        if requestErr := requestvalidator.FromValidator(err); requestErr != nil {
            err = requestErr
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

// Apply application/business rules here, after request validation.
_ = apiresponse.Write(w, http.StatusCreated, apiresponse.OK(input))
```

Both integrations are optional. `integration/validator.New()` creates a
go-playground validator configured to use JSON field names, and `FromValidator`
converts its field errors to `apirequest` 422 errors.
`integration/apiresponse.Adapt` converts `apirequest` errors to
`apiresponse.ErrorBody`, preserving 400–599 status codes, error codes, and field
details. Invalid or non-error statuses fall back to a generic 500. The old
`integration/validator.Adapt` remains as a compatibility wrapper; new code
should use `integration/apiresponse.Adapt`. The root `apirequest` package
imports neither integration dependency.

## Body decoding

`Decode[T]` parses JSON. By default it requires a JSON content type, caps the
body at 1 MiB, rejects `null`, rejects unknown fields, and accepts exactly one
JSON value. Functional options customize it:

```go
input, err := apirequest.Decode[CreateUser](r,
    apirequest.WithMaxBodyBytes(4<<20),
    apirequest.AllowUnknownFields(),
    apirequest.AllowMissingContentType(),
)
```

Use `DecodeUsing` with `BodyDecoder[T]` and `WithContentType` for another body
format while retaining the same size and content-type checks:

```go
input, err := apirequest.DecodeUsing(r, decodeXML[CreateUser],
    apirequest.WithContentType("application/xml"),
    apirequest.WithMaxBodyBytes(2<<20),
)
```

`DecodeRequest` is the JSON variant that also accepts a `ResponseWriter` to set
`Connection: close` for an oversized HTTP/1 request body.

## Request values

`ParseQuery`, `ParsePath`, `ParseHeader`, and `ParseCookie` provide typed
accessors. They implement `ValueSource`, so custom parsers work across all four
sources:

```go
id, err := apirequest.Parse[uuid.UUID](
    apirequest.ParsePath(r), "id", uuid.Parse,
)
```

`ParseOr` returns a fallback when a value is absent. Parser failures become safe
`bad_request` errors.

## Included validator

For projects that want a small built-in option, `apirequest.Validator{}`
supports `required`, `email`, `min=N`, `max=N`, and `oneof=a|b`. `min` and `max`
compare string/collection length or numeric value. It supports nested value
structs, pointers to structs, embedded structs, and structs in slices/arrays;
paths use JSON names, for example `address.city` and `items.0.name`. Map values
are not traversed. Cyclic pointer references are stopped safely.

Built-in rules dereference supported pointers. `required` fails for nil pointers
and pointers to zero or empty values. Optional nil/empty pointers skip email,
range, and oneof checks. `oneof` supports string, boolean, and numeric scalar
values.

Custom rules and messages are optional:

```go
validator := apirequest.NewValidator(
    apirequest.WithRule("starts_with", func(c apirequest.ValidationContext) bool {
        value, ok := c.Value.(string)
        return ok && strings.HasPrefix(value, c.Parameter)
    }),
    apirequest.WithMessage("starts_with", "{field} must start with {param}"),
)
err := validator.Validate(input) // `validate:"starts_with=usr_"`
```

Custom names match `[A-Za-z_][A-Za-z0-9_]*` and cannot collide with built-in
names. Invalid parameters, unknown rules, and unsupported field types return
`*ValidationConfigError`, not a 422 input error. Inspect them with `errors.Is`
or `errors.As`. Configure a validator before sharing it; concurrent `Validate`
calls are safe after setup.

## Examples and development

- `go run ./examples/json` shows the optional go-playground validation flow and
  API error writing.
- `go run ./examples/query` shows typed query parsing and request error
  handling.
- `go run ./examples/validation` shows struct validation followed by an
  application-level check.

```sh
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## Agent skill

This repository includes the `use-apirequest` skill at
`.claude/skills/use-apirequest/SKILL.md`. It gives coding agents the request
boundary rules and examples for decoding, typed value parsing, optional
validation, and error integration. It is shipped with the project so any user
can install it in their own agent environment.

From a consuming Go project, install the skill that matches the library version:

```sh
go get github.com/catstackdev/apirequest@latest
skill_source="$(go list -m -f '{{.Dir}}' github.com/catstackdev/apirequest)/.claude/skills/use-apirequest"
mkdir -p .claude/skills
cp -R "$skill_source" .claude/skills/
chmod -R u+w .claude/skills/use-apirequest
```

Or, from a local apirequest checkout, copy
`/path/to/apirequest/.claude/skills/use-apirequest` into the consuming project's
`.claude/skills/` directory.

Install it globally for Claude Code:

```sh
gh skill install catstackdev/apirequest use-apirequest \
  --allow-hidden-dirs --agent claude-code --scope user
```

The global install is per-user on the machine running Claude Code; it is not
part of the Go library runtime or required by consumers.
