// Package validator adapts go-playground/validator and apirequest errors for
// use in HTTP handlers.
package validator

import (
	"errors"
	"reflect"
	"strings"

	"github.com/catstackdev/apirequest"
	responseadapter "github.com/catstackdev/apirequest/integration/apiresponse"
	"github.com/catstackdev/apiresponse"
	playground "github.com/go-playground/validator/v10"
)

// New creates a go-playground validator that uses JSON field names in error
// namespaces. Configure project-specific rules on the returned validator before
// sharing it for concurrent use.
func New() *playground.Validate {
	v := playground.New()
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			return field.Name
		}
		return name
	})
	return v
}

// FromValidator converts go-playground field validation errors to an
// apirequest 422 error. It returns nil for nil errors and non-field errors
// such as validator.InvalidValidationError.
func FromValidator(err error) *apirequest.Error {
	if err == nil {
		return nil
	}
	var validationErrors playground.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return nil
	}
	details := make([]apirequest.FieldError, 0, len(validationErrors))
	for _, fieldErr := range validationErrors {
		details = append(details, apirequest.FieldError{
			Field:   fieldPath(fieldErr.Namespace()),
			Code:    fieldErr.Tag(),
			Message: validationMessage(fieldErr.Tag(), fieldErr.Param()),
		})
	}
	return apirequest.ValidationError(details...)
}

// Adapt converts known apirequest request errors to apiresponse error bodies.
//
// Deprecated: use integration/apiresponse.Adapt. This wrapper remains for
// backwards compatibility.
func Adapt(err error) *apiresponse.ErrorBody {
	return responseadapter.Adapt(err)
}

func fieldPath(namespace string) string {
	if _, path, ok := strings.Cut(namespace, "."); ok {
		namespace = path
	}
	return strings.NewReplacer("[", ".", "]", "").Replace(namespace)
}

func validationMessage(tag, param string) string {
	switch tag {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email"
	case "min":
		return "must be at least " + param
	case "max":
		return "must be at most " + param
	case "oneof":
		return "must be one of " + param
	default:
		return "is invalid"
	}
}
