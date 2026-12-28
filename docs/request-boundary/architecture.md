---
type: reference
scope: project
status: current
tags:
  - apirequest
  - request-boundary
---

# Package architecture

## Core responsibility

The root `github.com/catstackdev/apirequest` package is a framework-agnostic HTTP request boundary toolkit. It decodes request bodies, parses typed request values, and represents malformed or invalid request input as structured errors. It does not implement application business rules or depend on an HTTP framework.

The root package uses only the Go standard library. The module has optional integration dependencies, but core source files do not import them.

## Package boundaries

- The root package owns bounded body decoding, JSON decoding, custom body decoders, typed path/query/header/cookie access, custom value parsers, and request errors.
- `integration/validator` configures go-playground/validator to use JSON field names and converts its field validation errors to `apirequest` validation errors.
- `integration/apiresponse` converts `apirequest.Error` values to `apiresponse.ErrorBody`. It preserves valid error statuses (400–599), codes, messages, and field details. Invalid statuses become a generic 500 response.
- `integration/validator.Adapt` remains as a compatibility wrapper around `integration/apiresponse.Adapt`.

Neither integration package is required to use the core request APIs. Integrations depend on the root package; the root package does not import either integration.

## Validation layers

Request decoding and request-field parsing establish that incoming values have an expected representation. Struct validation can check request shape and constraints. Business rules, such as whether a user may perform an operation or whether a value conflicts with persisted state, belong in the consuming application.

See [validation and errors](validation-and-errors.md) for the available struct validation options.
