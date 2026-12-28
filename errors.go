package apirequest

import (
	"errors"
	"fmt"
)

// FieldError describes one invalid input field.
type FieldError struct {
	Field   string `json:"field,omitempty"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
}

// Error represents a malformed or invalid request input.
type Error struct {
	Status  int          `json:"-"`
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Details []FieldError `json:"details,omitempty"`
	Cause   error        `json:"-"`
}

func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Cause)
	}
	return e.Code + ": " + e.Message
}
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}
func badRequest(msg string, cause error) *Error {
	return &Error{Status: 400, Code: "bad_request", Message: msg, Cause: cause}
}
func unsupportedMediaType() *Error {
	return &Error{Status: 415, Code: "unsupported_media_type", Message: "unsupported request Content-Type"}
}
func payloadTooLarge() *Error {
	return &Error{Status: 413, Code: "payload_too_large", Message: "request body too large"}
}

// ValidationError returns a 422 error with field-level details.
func ValidationError(details ...FieldError) *Error {
	return &Error{Status: 422, Code: "validation_failed", Message: "validation failed", Details: append([]FieldError(nil), details...)}
}

// Public sentinels classify validator configuration failures. Use errors.Is
// with these values or errors.As with *ValidationConfigError.
var (
	ErrInvalidValidationConfig = errors.New("apirequest: invalid validation configuration")
	ErrInvalidRuleName         = errors.New("apirequest: invalid custom rule name")
	ErrRuleCollision           = errors.New("apirequest: custom rule collides with built-in rule")
	ErrInvalidRuleParameter    = errors.New("apirequest: invalid rule parameter")
	ErrUnsupportedRuleType     = errors.New("apirequest: unsupported field type for rule")
	ErrUnknownValidationRule   = errors.New("apirequest: unknown validation rule")
)

// ValidationConfigError describes a validator schema or setup error. It is
// distinct from *Error, which represents an HTTP 422 input validation failure.
type ValidationConfigError struct {
	Kind      error
	Field     string
	Rule      string
	Parameter string
	Reason    string
}

func (e *ValidationConfigError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Field != "" {
		return fmt.Sprintf("%v for field %q (rule %q): %s", e.Kind, e.Field, e.Rule, e.Reason)
	}
	return fmt.Sprintf("%v (rule %q): %s", e.Kind, e.Rule, e.Reason)
}

// Unwrap lets errors.Is classify both the specific failure and the general
// validation-configuration category.
func (e *ValidationConfigError) Unwrap() []error {
	if e == nil {
		return nil
	}
	if e.Kind == nil || e.Kind == ErrInvalidValidationConfig {
		return []error{ErrInvalidValidationConfig}
	}
	return []error{e.Kind, ErrInvalidValidationConfig}
}

func configError(kind error, field, rule, parameter, reason string) *ValidationConfigError {
	return &ValidationConfigError{Kind: kind, Field: field, Rule: rule, Parameter: parameter, Reason: reason}
}
