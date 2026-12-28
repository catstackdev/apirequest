package apiresponse

import (
	"errors"
	"net/http"
	"testing"

	"github.com/catstackdev/apirequest"
	response "github.com/catstackdev/apiresponse"
)

func TestAdaptPreservesHTTPStatusCodeAndDetails(t *testing.T) {
	input := &apirequest.Error{
		Status:  429,
		Code:    "rate_limited",
		Message: "slow down",
		Details: []apirequest.FieldError{
			{Field: "account.name", Code: "too_many", Message: "try later"},
		},
	}
	got := Adapt(input)
	if got == nil {
		t.Fatal("Adapt() = nil, want response error")
	}
	if got.HTTPStatus() != input.Status {
		t.Errorf("status = %d, want %d", got.HTTPStatus(), input.Status)
	}
	if got.Code != input.Code || got.Message != input.Message {
		t.Errorf("code/message = %q/%q, want %q/%q", got.Code, got.Message, input.Code, input.Message)
	}
	if len(got.Details) != 1 || got.Details[0].Field != "account.name" || got.Details[0].Code != "too_many" || got.Details[0].Message != "try later" {
		t.Fatalf("details = %#v, want copied field detail", got.Details)
	}
}

func TestAdaptPreservesOtherValidErrorStatuses(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusTeapot, http.StatusInternalServerError} {
		got := Adapt(&apirequest.Error{Status: status, Code: "custom", Message: "message"})
		if got == nil || got.HTTPStatus() != status || got.Code != "custom" {
			t.Errorf("Adapt(status=%d) = %#v, want preserved status and code", status, got)
		}
	}
}

func TestAdaptFallsBackForInvalidOrNonErrorStatuses(t *testing.T) {
	for _, status := range []int{0, 204, 399, 600, 999} {
		got := Adapt(&apirequest.Error{Status: status, Code: "private_code", Message: "private detail"})
		if got == nil {
			t.Fatalf("Adapt(status=%d) = nil, want safe internal error", status)
		}
		if got.HTTPStatus() != http.StatusInternalServerError || got.Code != response.CodeInternal || got.Message != "internal server error" {
			t.Errorf("Adapt(status=%d) = status %d code %q message %q, want generic 500", status, got.HTTPStatus(), got.Code, got.Message)
		}
	}
}

func TestAdaptIgnoresUnknownAndNilErrors(t *testing.T) {
	if got := Adapt(nil); got != nil {
		t.Fatalf("Adapt(nil) = %#v, want nil", got)
	}
	if got := Adapt(errors.New("unrelated")); got != nil {
		t.Fatalf("Adapt(unrelated) = %#v, want nil", got)
	}
	var input *apirequest.Error
	if got := Adapt(input); got != nil {
		t.Fatalf("Adapt(typed nil) = %#v, want nil", got)
	}
}
