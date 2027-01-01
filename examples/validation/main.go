package main

import (
	"fmt"

	"github.com/catstackdev/apirequest"
	requestvalidator "github.com/catstackdev/apirequest/integration/validator"
)

type Signup struct {
	Email string `json:"email" validate:"required,email"`
	Age   int    `json:"age" validate:"min=13,max=120"`
}

func main() {
	run()
}

func run() {
	validate := requestvalidator.New()
	input := Signup{Email: "ada@example.test", Age: 17}
	if err := validate.Struct(input); err != nil {
		requestErr := requestvalidator.FromValidator(err)
		fmt.Printf("request validation error: %#v\n", requestErr)
		return
	}

	// Domain checks run after transport and struct validation.
	if input.Age < 18 {
		fmt.Println(apirequest.ValidationError(apirequest.FieldError{
			Field: "age", Code: "must_be_adult", Message: "must be at least 18",
		}))
	}
}
