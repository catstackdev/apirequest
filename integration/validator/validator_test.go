package validator

import (
	"errors"
	"testing"

	"github.com/catstackdev/apirequest"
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
