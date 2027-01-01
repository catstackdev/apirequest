package validator

import (
	"errors"
	"testing"

	"github.com/catstackdev/apirequest"
	playground "github.com/go-playground/validator/v10"
)

func TestFromValidatorUsesJSONNamesAndDottedPaths(t *testing.T) {
	type Address struct {
		City string `json:"city" validate:"required"`
	}
	type CreateUser struct {
		Address Address `json:"address"`
	}

	err := New().Struct(CreateUser{})
	requestErr := FromValidator(err)
	if requestErr == nil || requestErr.Status != 422 || requestErr.Code != "validation_failed" {
		t.Fatalf("FromValidator() = %#v, want 422 validation error", requestErr)
	}
	if len(requestErr.Details) != 1 || requestErr.Details[0].Field != "address.city" || requestErr.Details[0].Code != "required" {
		t.Fatalf("details = %#v, want address.city required", requestErr.Details)
	}
}

func TestFromValidatorNormalizesSliceIndexes(t *testing.T) {
	type Item struct {
		Name string `json:"name" validate:"required"`
	}
	type Input struct {
		Items []Item `json:"items" validate:"dive"`
	}

	requestErr := FromValidator(New().Struct(Input{Items: []Item{{}}}))
	if requestErr == nil || len(requestErr.Details) != 1 || requestErr.Details[0].Field != "items.0.name" {
		t.Fatalf("FromValidator() = %#v, want items.0.name", requestErr)
	}
}

func TestFromValidatorIgnoresNonFieldErrors(t *testing.T) {
	if got := FromValidator(nil); got != nil {
		t.Fatalf("FromValidator(nil) = %#v, want nil", got)
	}
	if got := FromValidator(errors.New("not a validator field error")); got != nil {
		t.Fatalf("FromValidator(non-field error) = %#v, want nil", got)
	}
	if got := FromValidator(New().Struct(42)); got != nil {
		t.Fatalf("FromValidator(InvalidValidationError) = %#v, want nil", got)
	}
}

func TestAdaptDoesNotConvertConfigurationErrorToRequestError(t *testing.T) {
	type input struct {
		Value string `validate:"min=bad"`
	}
	err := (apirequest.Validator{}).Validate(input{})
	if got := Adapt(err); got != nil {
		t.Fatalf("Adapt(configuration error) = %#v, want nil", got)
	}
}

func TestLegacyAdaptForwardsToResponseIntegration(t *testing.T) {
	got := Adapt(&apirequest.Error{Status: 429, Code: "rate_limited", Message: "slow down"})
	if got == nil || got.HTTPStatus() != 429 || got.Code != "rate_limited" {
		t.Fatalf("Adapt() = %#v, want preserved 429 response", got)
	}
}

func TestNewFallbacksAndValidationMessages(t *testing.T) {
	type Input struct {
		Default string `validate:"required"`
		Ignored string `json:"-" validate:"required"`
		Email   string `json:"email" validate:"email"`
		Min     string `json:"min" validate:"min=3"`
		Max     string `json:"max" validate:"max=2"`
		Role    string `json:"role" validate:"oneof=reader writer"`
		Custom  string `json:"custom" validate:"custom_rule"`
	}
	validation := New()
	if err := validation.RegisterValidation("custom_rule", func(playground.FieldLevel) bool { return false }); err != nil {
		t.Fatal(err)
	}
	err := FromValidator(validation.Struct(Input{Max: "too long"}))
	if err == nil || len(err.Details) != 7 {
		t.Fatalf("FromValidator() = %#v, want seven field errors", err)
	}
	want := map[string]string{
		"Default": "is required", "Ignored": "is required", "email": "must be a valid email",
		"min": "must be at least 3", "max": "must be at most 2",
		"role": "must be one of reader writer", "custom": "is invalid",
	}
	for _, detail := range err.Details {
		if message, ok := want[detail.Field]; !ok || detail.Message != message {
			t.Errorf("detail = %#v; want message for %q", detail, detail.Field)
		}
	}
}

func TestValidationMessageFallbackDirectly(t *testing.T) {
	for _, test := range []struct{ tag, param, want string }{
		{"required", "", "is required"},
		{"email", "", "must be a valid email"},
		{"min", "4", "must be at least 4"},
		{"max", "6", "must be at most 6"},
		{"oneof", "a b", "must be one of a b"},
		{"custom", "", "is invalid"},
	} {
		if got := validationMessage(test.tag, test.param); got != test.want {
			t.Errorf("validationMessage(%q) = %q, want %q", test.tag, got, test.want)
		}
	}
}
