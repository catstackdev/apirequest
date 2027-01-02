package main

import (
	"net/http"

	"github.com/catstackdev/apirequest"
	responseadapter "github.com/catstackdev/apirequest/integration/apiresponse"
	requestvalidator "github.com/catstackdev/apirequest/integration/validator"
	"github.com/catstackdev/apiresponse"
)

type CreateUser struct {
	Name string `json:"name" validate:"required,min=2"`
	Age  int    `json:"age" validate:"min=13,max=120"`
}

func main() {
	_ = http.ListenAndServe(":8080", apiresponse.Recover(newHandler()))
}

func newHandler() http.Handler {
	validate := requestvalidator.New()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		input, err := apirequest.Decode[CreateUser](r)
		if err == nil {
			if validationErr := validate.Struct(input); validationErr != nil {
				if requestErr := requestvalidator.FromValidator(validationErr); requestErr != nil {
					err = requestErr
				} else {
					err = validationErr
				}
			}
		}
		if err != nil {
			writeError(w, r, err)
			return
		}

		// Business rules belong in the application layer after struct validation.
		if input.Name == "system" {
			writeError(w, r, apiresponse.Validation(apiresponse.Detail{
				Field: "name", Code: "reserved_name", Message: "name is reserved",
			}))
			return
		}
		_ = apiresponse.Write(w, http.StatusCreated, apiresponse.OK(input))
	})
	return mux
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	if mapped := responseadapter.Adapt(err); mapped != nil {
		err = mapped
	}
	_ = apiresponse.WriteError(w, r, err)
}
