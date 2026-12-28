---
type: reference
scope: project
status: current
tags:
  - apirequest
  - request-boundary
---

# Validation and errors

## Built-in validator

`apirequest.Validator` remains available and is not deprecated. A zero value supports `required`, `email`, `min=N`, `max=N`, and `oneof=a|b`. Custom rules and message overrides are available through validator options and registration methods.

Validation paths use JSON field names and dot notation. The implementation traverses nested value structs, pointers to structs, embedded structs, and struct elements in slices and arrays. It does not traverse map values. Pointer cycles stop traversal safely.

Built-in rules dereference supported pointers. `required` fails for nil pointers and zero or empty underlying values. Optional empty strings and collections skip email, range, and oneof checks; numeric zero remains a supplied value for range checks. Custom rules skip empty values by default and can opt in with `WithRuleOnEmpty` or `RegisterRuleOnEmpty`.

Invalid tags, invalid rule parameters, and unsupported built-in rule types return `*ValidationConfigError`. They are validator schema/configuration problems, not HTTP 422 request errors. Configuration is completed before concurrent use; concurrent `Validate` calls are safe after setup.

## Optional go-playground integration

Projects may use `integration/validator.New()` to configure go-playground/validator with JSON field names. `FromValidator` converts field validation errors to `apirequest.ValidationError`; non-field validator errors are not converted and should be handled as configuration or programming errors by the application.

The integration is optional. The root package remains standard-library-only. The included validator is also optional; applications can choose an external validator without removing or deprecating the public `apirequest.Validator` API.

## Structured request errors and response conversion

`apirequest.Error` carries an HTTP status, stable code, message, optional field details, and an underlying cause. `ValidationError` creates a 422 error with field-level details. `ValidationConfigError` is a separate error type and must not be treated as a user input error.

`integration/apiresponse.Adapt` maps known `apirequest.Error` values into `apiresponse.ErrorBody`, preserving valid status, code, message, and details. Statuses outside 400–599 use a generic 500 fallback. Unrelated errors return nil so the application can handle them according to its policy. The older `integration/validator.Adapt` delegates to this adapter for compatibility.

Application business validation belongs in the consuming application after request parsing and any chosen request-shape validation.
