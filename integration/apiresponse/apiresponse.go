// Package apiresponse adapts apirequest errors to apiresponse error bodies.
package apiresponse

import (
	"errors"
	"net/http"

	"github.com/catstackdev/apirequest"
	response "github.com/catstackdev/apiresponse"
)

// Adapt converts a known apirequest error to an apiresponse error body.
// Error statuses from 400 through 599 are preserved with their code, message,
// and field details. Errors with a status outside that range become a generic
// 500 response so invalid or non-error statuses cannot leak as client errors.
// It returns nil for nil, unrelated, or typed-nil errors.
func Adapt(err error) *response.ErrorBody {
	if err == nil {
		return nil
	}
	var input *apirequest.Error
	if !errors.As(err, &input) || input == nil {
		return nil
	}
	if input.Status < http.StatusBadRequest || input.Status > 599 {
		return response.Internal("internal server error").WithCause(input)
	}

	details := make([]response.Detail, 0, len(input.Details))
	for _, detail := range input.Details {
		details = append(details, response.Detail{
			Field: detail.Field, Code: detail.Code, Message: detail.Message,
		})
	}
	return response.New(input.Status, input.Code, input.Message).WithDetails(details...)
}
