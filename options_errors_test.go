package apirequest

import (
	"errors"
	"reflect"
	"testing"
)

func TestOptionsDefaultsAndOverrides(t *testing.T) {
	defaults := DefaultOptions()
	if defaults.MaxBodyBytes != DefaultMaxBodyBytes || !defaults.DisallowUnknownFields || !defaults.RequireContentType || defaults.ContentType != "application/json" {
		t.Fatalf("DefaultOptions() = %#v", defaults)
	}
	configured := options([]Option{
		WithMaxBodyBytes(100), AllowUnknownFields(), AllowMissingContentType(), WithContentType("application/xml"), nil,
	})
	if configured.MaxBodyBytes != 100 || configured.DisallowUnknownFields || configured.RequireContentType || configured.ContentType != "application/xml" {
		t.Fatalf("options(overrides) = %#v", configured)
	}
	for _, n := range []int64{0, -1} {
		if got := options([]Option{WithMaxBodyBytes(n)}).MaxBodyBytes; got != DefaultMaxBodyBytes {
			t.Errorf("options(max=%d) = %d, want default", n, got)
		}
	}
}

func TestErrorMethodsAndConstructors(t *testing.T) {
	var nilErr *Error
	if nilErr.Error() != "<nil>" || nilErr.Unwrap() != nil {
		t.Fatal("nil Error methods returned unexpected values")
	}
	plain := &Error{Code: "bad", Message: "invalid"}
	if plain.Error() != "bad: invalid" {
		t.Fatalf("Error() = %q", plain.Error())
	}
	cause := errors.New("cause")
	wrapped := &Error{Code: "bad", Message: "invalid", Cause: cause}
	if wrapped.Unwrap() != cause || wrapped.Error() != "bad: invalid: cause" {
		t.Fatalf("wrapped error methods = %q", wrapped.Error())
	}
	if got := badRequest("bad input", cause); got.Status != 400 || got.Code != "bad_request" || got.Cause != cause {
		t.Fatalf("badRequest() = %#v", got)
	}
	if got := unsupportedMediaType(); got.Status != 415 || got.Code != "unsupported_media_type" {
		t.Fatalf("unsupportedMediaType() = %#v", got)
	}
	if got := payloadTooLarge(); got.Status != 413 || got.Code != "payload_too_large" {
		t.Fatalf("payloadTooLarge() = %#v", got)
	}
	details := []FieldError{{Field: "x", Code: "required", Message: "required"}}
	validation := ValidationError(details...)
	details[0].Field = "mutated"
	if validation.Status != 422 || validation.Code != "validation_failed" || !reflect.DeepEqual(validation.Details, []FieldError{{Field: "x", Code: "required", Message: "required"}}) {
		t.Fatalf("ValidationError() = %#v", validation)
	}
}

func TestValidationConfigErrorMethods(t *testing.T) {
	var nilErr *ValidationConfigError
	if nilErr.Error() != "<nil>" || nilErr.Unwrap() != nil {
		t.Fatal("nil config error methods returned unexpected values")
	}
	noKind := &ValidationConfigError{Rule: "custom", Reason: "invalid"}
	if got := noKind.Error(); got != `<nil> (rule "custom"): invalid` {
		t.Fatalf("Error() without field = %q", got)
	}
	if !errors.Is(noKind, ErrInvalidValidationConfig) || errors.Is(noKind, ErrUnknownValidationRule) {
		t.Fatal("nil-kind config error unwrap is incorrect")
	}
	general := &ValidationConfigError{Kind: ErrInvalidValidationConfig, Rule: "x", Reason: "bad"}
	if !errors.Is(general, ErrInvalidValidationConfig) {
		t.Fatal("general config error does not unwrap")
	}
	specific := configError(ErrUnknownValidationRule, "name", "unknown", "", "not registered")
	if !errors.Is(specific, ErrUnknownValidationRule) || !errors.Is(specific, ErrInvalidValidationConfig) {
		t.Fatal("specific config error does not expose both kinds")
	}
	if specific.Error() != `apirequest: unknown validation rule for field "name" (rule "unknown"): not registered` {
		t.Fatalf("Error() = %q", specific.Error())
	}
}
