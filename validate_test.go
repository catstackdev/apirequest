package apirequest

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestValidatorEmptyValues(t *testing.T) {
	t.Run("required email reports only required", func(t *testing.T) {
		input := struct {
			Email string `json:"email" validate:"required,email"`
		}{}
		err := (Validator{}).Validate(input)
		var validationErr *Error
		if !errors.As(err, &validationErr) {
			t.Fatalf("Validate() error = %T %v, want *Error", err, err)
		}
		if validationErr.Status != 422 || len(validationErr.Details) != 1 || validationErr.Details[0].Code != "required" {
			t.Fatalf("validation details = %#v, want only required", validationErr.Details)
		}
	})

	t.Run("optional email skips empty", func(t *testing.T) {
		input := struct {
			Email string `validate:"email"`
		}{}
		if err := (Validator{}).Validate(input); err != nil {
			t.Fatalf("Validate() error = %v, want nil", err)
		}
	})

	t.Run("non-empty invalid email fails", func(t *testing.T) {
		input := struct {
			Email string `validate:"email"`
		}{Email: "not-an-email"}
		err := (Validator{}).Validate(input)
		var validationErr *Error
		if !errors.As(err, &validationErr) || len(validationErr.Details) != 1 || validationErr.Details[0].Code != "email" {
			t.Fatalf("Validate() error = %#v, want one email detail", err)
		}
	})

	t.Run("empty optional strings and collections skip min and max", func(t *testing.T) {
		input := struct {
			Text  string   `validate:"min=2,max=8"`
			Items []string `validate:"min=1,max=4"`
		}{}
		if err := (Validator{}).Validate(input); err != nil {
			t.Fatalf("Validate() error = %v, want nil", err)
		}
	})

	t.Run("numeric zero is still checked by min", func(t *testing.T) {
		input := struct {
			Count int `validate:"min=1"`
		}{}
		err := (Validator{}).Validate(input)
		var validationErr *Error
		if !errors.As(err, &validationErr) || len(validationErr.Details) != 1 || validationErr.Details[0].Code != "min" {
			t.Fatalf("Validate() error = %#v, want min detail for zero", err)
		}
	})

	t.Run("required explicitly checks empty", func(t *testing.T) {
		input := struct {
			Text string `validate:"required"`
		}{}
		err := (Validator{}).Validate(input)
		var validationErr *Error
		if !errors.As(err, &validationErr) || !reflect.DeepEqual(validationErr.Details, []FieldError{{Field: "Text", Code: "required", Message: "is required"}}) {
			t.Fatalf("Validate() error = %#v, want required detail", err)
		}
	})
}

func TestValidatorMinMaxPreservesLargeIntegerPrecision(t *testing.T) {
	type Input struct {
		TooLarge int64  `validate:"max=9007199254740992"`
		AtLeast  uint64 `validate:"min=9007199254740993"`
	}

	err := NewValidator().Validate(Input{
		TooLarge: 9007199254740993,
		AtLeast:  9007199254740993,
	})
	var validationErr *Error
	if !errors.As(err, &validationErr) || len(validationErr.Details) != 1 {
		t.Fatalf("Validate() error = %#v, want one max detail", err)
	}
	if got := validationErr.Details[0]; got.Field != "TooLarge" || got.Code != "max" {
		t.Fatalf("validation detail = %#v, want TooLarge max failure", got)
	}
}

func TestValidatorCustomRuleRunsOnEmptyOnlyWhenConfigured(t *testing.T) {
	var calls int
	rule := func(ctx ValidationContext) bool { calls++; return ctx.Value != "" }
	type input struct {
		Value string `validate:"custom"`
	}

	v := NewValidator(WithRule("custom", rule))
	if err := v.Validate(input{}); err != nil {
		t.Fatalf("Validate() error = %v, want nil", err)
	}
	if calls != 0 {
		t.Fatalf("custom rule calls = %d, want 0 for empty field", calls)
	}

	v = NewValidator(WithRuleOnEmpty("custom", rule))
	err := v.Validate(input{})
	var validationErr *Error
	if !errors.As(err, &validationErr) || len(validationErr.Details) != 1 {
		t.Fatalf("Validate() error = %#v, want one custom detail", err)
	}
	if calls != 1 {
		t.Fatalf("custom rule calls = %d, want 1 after opt-in", calls)
	}
}

func TestValidatorInvalidRuleParametersAreConfigurationErrors(t *testing.T) {
	tests := []struct {
		name  string
		input any
	}{
		{"min invalid number", struct {
			Value string `validate:"min=abc"`
		}{Value: "anything"}},
		{"max nan", struct {
			Value string `validate:"max=NaN"`
		}{Value: "anything"}},
		{"min infinity", struct {
			Value string `validate:"min=+Inf"`
		}{Value: "anything"}},
		{"required parameter", struct {
			Value string `validate:"required=yes"`
		}{Value: "anything"}},
		{"email parameter", struct {
			Value string `validate:"email=work"`
		}{Value: "a@example.test"}},
		{"missing oneof choices", struct {
			Value string `validate:"oneof"`
		}{Value: "anything"}},
		{"empty oneof choice", struct {
			Value string `validate:"oneof=a||b"`
		}{Value: "a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertConfigError(t, (Validator{}).Validate(tt.input), ErrInvalidRuleParameter)
		})
	}
}

func TestValidatorChecksConfigurationBeforeCallingRules(t *testing.T) {
	calls := 0
	type input struct {
		First  string `validate:"custom"`
		Second string `validate:"min=broken"`
	}
	v := NewValidator(WithRule("custom", func(ValidationContext) bool { calls++; return true }))
	err := v.Validate(input{First: "ok", Second: "ok"})
	assertConfigError(t, err, ErrInvalidRuleParameter)
	if calls != 0 {
		t.Fatalf("custom rule called %d times before bad configuration was returned", calls)
	}
}

func TestValidatorUnsupportedFieldTypesAreConfigurationErrors(t *testing.T) {
	tests := []struct {
		name  string
		input any
	}{
		{"email on int", struct {
			Value int `validate:"email"`
		}{Value: 4}},
		{"min on bool", struct {
			Value bool `validate:"min=1"`
		}{Value: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertConfigError(t, (Validator{}).Validate(tt.input), ErrUnsupportedRuleType)
		})
	}
}

func TestValidatorUnknownRuleIsConfigurationError(t *testing.T) {
	type input struct {
		Value string `validate:"missing"`
	}
	assertConfigError(t, (Validator{}).Validate(input{}), ErrUnknownValidationRule)
}

func TestValidatorMultipleRulesOnOneField(t *testing.T) {
	type input struct {
		Value string `json:"value" validate:"email,min=10"`
	}
	err := (Validator{}).Validate(input{Value: "x"})
	var validationErr *Error
	if !errors.As(err, &validationErr) || len(validationErr.Details) != 2 {
		t.Fatalf("Validate() error = %#v, want email and min details", err)
	}
	if got := []string{validationErr.Details[0].Code, validationErr.Details[1].Code}; !reflect.DeepEqual(got, []string{"email", "min"}) {
		t.Fatalf("detail codes = %v, want [email min]", got)
	}
}

func TestCustomRuleNames(t *testing.T) {
	validNames := []string{"starts_with", "rule2", "_private"}
	for _, name := range validNames {
		t.Run("valid/"+name, func(t *testing.T) {
			v := NewValidator(WithRule(name, func(ValidationContext) bool { return true }))
			if err := v.ConfigurationError(); err != nil {
				t.Fatalf("ConfigurationError() = %v, want nil", err)
			}
		})
	}

	invalidNames := []string{"", "2starts", "has-hyphen", "dot.name", "white space", "é"}
	for _, name := range invalidNames {
		t.Run("invalid/"+name, func(t *testing.T) {
			v := NewValidator(WithRule(name, func(ValidationContext) bool { return true }))
			assertConfigError(t, v.ConfigurationError(), ErrInvalidRuleName)
			assertConfigError(t, v.Validate(struct{}{}), ErrInvalidRuleName)
		})
	}
}

func TestCustomRuleCannotCollideWithBuiltins(t *testing.T) {
	for _, name := range []string{"required", "email", "min", "max", "oneof"} {
		t.Run(name, func(t *testing.T) {
			v := NewValidator(WithRule(name, func(ValidationContext) bool { return true }))
			assertConfigError(t, v.ConfigurationError(), ErrRuleCollision)
		})
	}
}

func TestRegisterRuleReturnsInspectableErrors(t *testing.T) {
	v := NewValidator()
	err := v.RegisterRule("bad-name", func(ValidationContext) bool { return true })
	assertConfigError(t, err, ErrInvalidRuleName)
	if got := v.ConfigurationError(); got != nil {
		t.Fatalf("ConfigurationError() = %v after directly reported registration error, want nil", got)
	}
	if err := v.RegisterRule("is_ok", func(ctx ValidationContext) bool { return ctx.Value == "ok" }); err != nil {
		t.Fatalf("RegisterRule(valid) error = %v, want nil", err)
	}
	type input struct {
		Value string `validate:"is_ok"`
	}
	if err := v.Validate(input{Value: "ok"}); err != nil {
		t.Fatalf("Validate() error = %v, want nil", err)
	}
}

func TestWithRuleOptionRetainsConfigurationError(t *testing.T) {
	v := NewValidator(WithRule("bad-name", func(ValidationContext) bool { return true }))
	assertConfigError(t, v.ConfigurationError(), ErrInvalidRuleName)
	assertConfigError(t, v.Validate(struct{}{}), ErrInvalidRuleName)
}

func TestValidationConfigErrorCanBeWrappedAndInspected(t *testing.T) {
	type input struct {
		Value string `validate:"min=bad"`
	}
	err := (Validator{}).Validate(input{})
	wrapped := fmt.Errorf("request setup: %w", err)
	assertConfigError(t, wrapped, ErrInvalidRuleParameter)
	var configErr *ValidationConfigError
	if !errors.As(wrapped, &configErr) || configErr.Field != "Value" || configErr.Rule != "min" || configErr.Parameter != "bad" {
		t.Fatalf("errors.As() config error = %#v", configErr)
	}
}

func TestValidatorConcurrentReuse(t *testing.T) {
	type input struct {
		Email string `validate:"required,email"`
		Role  string `validate:"oneof=reader|writer"`
	}
	v := NewValidator(WithMessage("email", "invalid {field}"))
	const workers = 24
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := v.Validate(input{Email: "a@example.test", Role: "reader"}); err != nil {
				t.Errorf("Validate() error = %v, want nil", err)
			}
		}()
	}
	wg.Wait()
}

func assertConfigError(t *testing.T, err, kind error) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want %v", kind)
	}
	if !errors.Is(err, kind) {
		t.Errorf("errors.Is(%v, %v) = false", err, kind)
	}
	if !errors.Is(err, ErrInvalidValidationConfig) {
		t.Errorf("errors.Is(%v, ErrInvalidValidationConfig) = false", err)
	}
	var configErr *ValidationConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("errors.As(%T, *ValidationConfigError) = false", err)
	}
	var requestErr *Error
	if errors.As(err, &requestErr) {
		t.Fatalf("configuration error %T was exposed as HTTP input error", err)
	}
}

func TestValidatorNestedStructJSONPaths(t *testing.T) {
	type Address struct {
		City string `json:"city" validate:"required"`
	}
	type User struct {
		Name    string  `json:"name" validate:"required"`
		Address Address `json:"address"`
	}

	err := (Validator{}).Validate(User{Name: "Ada"})
	var validationErr *Error
	if !errors.As(err, &validationErr) || len(validationErr.Details) != 1 {
		t.Fatalf("Validate() error = %#v, want one nested detail", err)
	}
	if got := validationErr.Details[0].Field; got != "address.city" {
		t.Fatalf("field path = %q, want address.city", got)
	}
}

func TestValidatorNestedPointersAndNilStructPointers(t *testing.T) {
	type City struct {
		Name string `json:"name" validate:"required"`
	}
	type Address struct {
		City *City `json:"city"`
	}
	type User struct {
		Address *Address `json:"address"`
	}

	t.Run("nested pointer path", func(t *testing.T) {
		err := (Validator{}).Validate(User{Address: &Address{City: &City{}}})
		var validationErr *Error
		if !errors.As(err, &validationErr) || len(validationErr.Details) != 1 || validationErr.Details[0].Field != "address.city.name" {
			t.Fatalf("Validate() error = %#v, want address.city.name detail", err)
		}
	})
	t.Run("nil optional nested pointer is skipped", func(t *testing.T) {
		if err := (Validator{}).Validate(User{}); err != nil {
			t.Fatalf("Validate() error = %v, want nil", err)
		}
	})
	t.Run("nil required nested pointer fails parent", func(t *testing.T) {
		type RequiredUser struct {
			Address *Address `json:"address" validate:"required"`
		}
		err := (Validator{}).Validate(RequiredUser{})
		var validationErr *Error
		if !errors.As(err, &validationErr) || len(validationErr.Details) != 1 || validationErr.Details[0].Field != "address" {
			t.Fatalf("Validate() error = %#v, want address required detail", err)
		}
	})
}

func TestValidatorEmbeddedStructPaths(t *testing.T) {
	type Embedded struct {
		City string `json:"city" validate:"required"`
	}
	type Flat struct {
		Embedded
	}
	type Named struct {
		Embedded `json:"location"`
	}
	type privateEmbedded struct {
		City string `json:"city" validate:"required"`
	}
	type PrivateFlat struct {
		privateEmbedded
	}
	type PrivatePointerFlat struct {
		*privateEmbedded
	}

	for _, test := range []struct {
		name  string
		input any
		field string
	}{
		{"flattened", Flat{}, "city"},
		{"named", Named{}, "location.city"},
		{"unexported embedded struct", PrivateFlat{}, "city"},
		{"unexported embedded struct pointer", PrivatePointerFlat{&privateEmbedded{}}, "city"},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := (Validator{}).Validate(test.input)
			var validationErr *Error
			if !errors.As(err, &validationErr) || len(validationErr.Details) != 1 || validationErr.Details[0].Field != test.field {
				t.Fatalf("Validate() error = %#v, want field %q", err, test.field)
			}
		})
	}
}

func TestValidatorStructsInSlicesAndArrays(t *testing.T) {
	type Item struct {
		Name string `json:"name" validate:"required"`
	}
	type Input struct {
		Items [1]Item `json:"items"`
	}
	err := (Validator{}).Validate(Input{Items: [1]Item{{}}})
	var validationErr *Error
	if !errors.As(err, &validationErr) || len(validationErr.Details) != 1 || validationErr.Details[0].Field != "items.0.name" {
		t.Fatalf("Validate() error = %#v, want items.0.name detail", err)
	}

	type SliceInput struct {
		Items []*Item `json:"items"`
	}
	err = (Validator{}).Validate(SliceInput{Items: []*Item{{}}})
	if !errors.As(err, &validationErr) || len(validationErr.Details) != 1 || validationErr.Details[0].Field != "items.0.name" {
		t.Fatalf("Validate() error = %#v, want items.0.name detail", err)
	}
}

func TestValidatorStopsAtPointerCycles(t *testing.T) {
	type Node struct {
		Name string `json:"name" validate:"required"`
		Next *Node  `json:"next"`
	}
	node := &Node{}
	node.Next = node
	err := (Validator{}).Validate(node)
	var validationErr *Error
	if !errors.As(err, &validationErr) || len(validationErr.Details) != 1 || validationErr.Details[0].Field != "name" {
		t.Fatalf("Validate() error = %#v, want one root name detail without cycle expansion", err)
	}
}

func TestValidatorRequiredPointers(t *testing.T) {
	empty := ""
	text := "present"
	zero := 0
	one := 1
	falseValue := false
	trueValue := true
	emptySlice := []string{}
	nonEmptySlice := []string{"x"}

	tests := []struct {
		name  string
		input any
		valid bool
	}{
		{"nil string pointer", struct {
			Value *string `validate:"required"`
		}{}, false},
		{"pointer to empty string", struct {
			Value *string `validate:"required"`
		}{&empty}, false},
		{"pointer to non-empty string", struct {
			Value *string `validate:"required"`
		}{&text}, true},
		{"nil int pointer", struct {
			Value *int `validate:"required"`
		}{}, false},
		{"pointer to zero int", struct {
			Value *int `validate:"required"`
		}{&zero}, false},
		{"pointer to nonzero int", struct {
			Value *int `validate:"required"`
		}{&one}, true},
		{"pointer to false", struct {
			Value *bool `validate:"required"`
		}{&falseValue}, false},
		{"pointer to true", struct {
			Value *bool `validate:"required"`
		}{&trueValue}, true},
		{"pointer to empty slice", struct {
			Value *[]string `validate:"required"`
		}{&emptySlice}, false},
		{"pointer to non-empty slice", struct {
			Value *[]string `validate:"required"`
		}{&nonEmptySlice}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := (Validator{}).Validate(test.input)
			if got := err == nil; got != test.valid {
				t.Fatalf("Validate() error = %v, valid = %t, want valid = %t", err, got, test.valid)
			}
		})
	}
}

func TestValidatorOneOfPointersAndScalars(t *testing.T) {
	reader := "reader"
	writer := "writer"
	one := 1
	two := 2
	tests := []struct {
		name  string
		input any
		valid bool
	}{
		{"matching string", struct {
			Value string `validate:"oneof=reader|writer"`
		}{"reader"}, true},
		{"invalid string", struct {
			Value string `validate:"oneof=reader|writer"`
		}{"admin"}, false},
		{"matching string pointer", struct {
			Value *string `validate:"oneof=reader|writer"`
		}{&reader}, true},
		{"invalid string pointer", struct {
			Value *string `validate:"oneof=reader|writer"`
		}{&writer}, true},
		{"nil pointer is optional", struct {
			Value *string `validate:"oneof=reader|writer"`
		}{}, true},
		{"matching integer", struct {
			Value int `validate:"oneof=1|2"`
		}{2}, true},
		{"invalid integer", struct {
			Value int `validate:"oneof=1|2"`
		}{3}, false},
		{"matching integer pointer", struct {
			Value *int `validate:"oneof=1|2"`
		}{&one}, true},
		{"invalid integer pointer", struct {
			Value *int `validate:"oneof=1|2"`
		}{&two}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := (Validator{}).Validate(test.input)
			if got := err == nil; got != test.valid {
				t.Fatalf("Validate() error = %v, valid = %t, want valid = %t", err, got, test.valid)
			}
		})
	}
}

func TestValidatorPreflightsNestedSchemasWithoutValues(t *testing.T) {
	type Child struct {
		Count int `json:"count" validate:"min=bad"`
	}
	type PointerParent struct {
		Child *Child `json:"child"`
	}
	type SliceParent struct {
		Children []Child `json:"children"`
	}

	assertConfigError(t, (Validator{}).Validate(PointerParent{}), ErrInvalidRuleParameter)
	assertConfigError(t, (Validator{}).Validate(SliceParent{}), ErrInvalidRuleParameter)
	var nilRoot *Child
	assertConfigError(t, (Validator{}).Validate(nilRoot), ErrInvalidRuleParameter)
}

func TestValidatorPreflightsInterfaceHeldStructs(t *testing.T) {
	type Child struct {
		Value string `json:"value" validate:"unknown_rule"`
	}
	type Input struct {
		Child any `json:"child"`
	}

	t.Run("populated interface", func(t *testing.T) {
		err := (Validator{}).Validate(Input{Child: Child{Value: "present"}})
		assertConfigError(t, err, ErrUnknownValidationRule)
	})

	t.Run("typed nil pointer in interface", func(t *testing.T) {
		var child *Child
		err := (Validator{}).Validate(Input{Child: child})
		assertConfigError(t, err, ErrUnknownValidationRule)
	})
}

func TestValidatorPointerEmailAndRangeRules(t *testing.T) {
	email := "a@example.test"
	name := "Ada"
	type Input struct {
		Email *string `validate:"email"`
		Name  *string `validate:"min=3,max=5"`
	}
	if err := (Validator{}).Validate(Input{Email: &email, Name: &name}); err != nil {
		t.Fatalf("Validate(valid pointers) error = %v, want nil", err)
	}
	if err := (Validator{}).Validate(Input{}); err != nil {
		t.Fatalf("Validate(nil optional pointers) error = %v, want nil", err)
	}
}

func TestValidatorNilPointerOneOfAndRequired(t *testing.T) {
	type Optional struct {
		Value *string `validate:"oneof=reader|writer"`
	}
	if err := (Validator{}).Validate(Optional{}); err != nil {
		t.Fatalf("Validate(nil optional oneof) error = %v, want nil", err)
	}
	type Required struct {
		Value *string `validate:"required,oneof=reader|writer"`
	}
	err := (Validator{}).Validate(Required{})
	var validationErr *Error
	if !errors.As(err, &validationErr) || len(validationErr.Details) != 1 || validationErr.Details[0].Code != "required" {
		t.Fatalf("Validate(nil required oneof) error = %#v, want only required detail", err)
	}
}

func TestValidatorNestedCustomRuleUsesJSONPathAndMessage(t *testing.T) {
	type Address struct {
		Code string `json:"code" validate:"starts_with=MM-"`
	}
	type Input struct {
		Address Address `json:"address"`
	}
	v := NewValidator(
		WithRule("starts_with", func(ctx ValidationContext) bool {
			value, ok := ctx.Value.(string)
			return ok && strings.HasPrefix(value, ctx.Parameter)
		}),
		WithMessage("starts_with", "{field} must start with {param}"),
	)
	err := v.Validate(Input{Address: Address{Code: "bad"}})
	var validationErr *Error
	if !errors.As(err, &validationErr) || len(validationErr.Details) != 1 {
		t.Fatalf("Validate() error = %#v, want one custom detail", err)
	}
	if detail := validationErr.Details[0]; detail.Field != "address.code" || detail.Message != "address.code must start with MM-" {
		t.Fatalf("custom detail = %#v, want dotted path and configured message", detail)
	}
}

func TestValidatorUnsupportedOneOfTypeIsConfigurationError(t *testing.T) {
	type Input struct {
		Value struct{ Name string } `validate:"oneof=a|b"`
	}
	assertConfigError(t, (Validator{}).Validate(Input{}), ErrUnsupportedRuleType)
}

func TestValidatorRemainingConfigurationAndRuleCases(t *testing.T) {
	var nilValidator *Validator
	assertConfigError(t, nilValidator.ConfigurationError(), ErrInvalidValidationConfig)
	assertConfigError(t, nilValidator.RegisterRule("x", func(ValidationContext) bool { return true }), ErrInvalidValidationConfig)
	assertConfigError(t, nilValidator.RegisterRuleOnEmpty("x", func(ValidationContext) bool { return true }), ErrInvalidValidationConfig)
	if err := (Validator{}).Validate(nil); err == nil {
		t.Fatal("Validate(nil) error = nil")
	}
	if err := (Validator{}).Validate(7); err == nil {
		t.Fatal("Validate(non-struct) error = nil")
	}
	var nilRoot *struct {
		Value string `validate:"required"`
	}
	if err := (Validator{}).Validate(nilRoot); err == nil {
		t.Fatal("Validate(nil struct pointer) error = nil")
	}

	invalidRegistration := Validator{}
	if err := invalidRegistration.RegisterRule("custom", nil); err == nil {
		t.Fatal("RegisterRule(nil) error = nil")
	}
	assertConfigError(t, NewValidator(WithRule("custom", nil)).ConfigurationError(), ErrInvalidValidationConfig)
	var zeroConfigured Validator
	if err := zeroConfigured.RegisterRule("custom", func(ValidationContext) bool { return true }); err != nil {
		t.Fatal(err)
	}
	v := NewValidator()
	if err := v.RegisterRuleOnEmpty("custom", func(ctx ValidationContext) bool { return ctx.Value == "x" }); err != nil {
		t.Fatal(err)
	}
	type input struct {
		Value string `validate:"custom"`
	}
	if err := v.Validate(input{}); err == nil {
		t.Fatal("empty custom rule expected failure")
	}

	var zero Validator
	WithMessage("required", "{field}:{param}")(&zero)
	if got := zero.message("required", "Value", "p"); got != "Value:p" {
		t.Fatalf("zero validator message = %q", got)
	}

	if (Validator{}).checkRule("unknown", ValidationContext{Value: "present"}) {
		t.Fatal("unknown checkRule returned true")
	}
	if (Validator{}).checkRule("required", ValidationContext{Value: (*string)(nil)}) {
		t.Fatal("required nil pointer returned true")
	}
	if dereferencedKind(nil) != reflect.Invalid {
		t.Fatal("dereferencedKind(nil) != Invalid")
	}
	if joinFieldPath("", "") != "" || joinFieldPath("parent", "") != "parent" {
		t.Fatal("joinFieldPath empty handling failed")
	}
	plans := []fieldPlan(nil)
	if err := (Validator{}).collectPlans(reflect.Value{}, "", nil, &plans); err != nil {
		t.Fatal(err)
	}
	var nilInterface any
	if err := (Validator{}).collectPlans(reflect.ValueOf(&nilInterface).Elem(), "", nil, &plans); err != nil {
		t.Fatal(err)
	}
}

func TestValidatorNumericAndCollectionRuleBranches(t *testing.T) {
	values := []any{
		struct {
			V int8 `validate:"min=1,max=3"`
		}{V: 2},
		struct {
			V int16 `validate:"min=1,max=3"`
		}{V: 2},
		struct {
			V int32 `validate:"min=1,max=3"`
		}{V: 2},
		struct {
			V uint `validate:"min=1,max=3"`
		}{V: 2},
		struct {
			V uint8 `validate:"min=1,max=3"`
		}{V: 2},
		struct {
			V uint16 `validate:"min=1,max=3"`
		}{V: 2},
		struct {
			V uint32 `validate:"min=1,max=3"`
		}{V: 2},
		struct {
			V uintptr `validate:"min=1,max=3"`
		}{V: 2},
		struct {
			V float32 `validate:"min=1.5,max=2.5"`
		}{V: 2},
		struct {
			V float64 `validate:"min=1.5,max=2.5"`
		}{V: 2},
		struct {
			V [2]int `validate:"min=1,max=3"`
		}{V: [2]int{}},
		struct {
			V map[string]int `validate:"min=1,max=3"`
		}{V: map[string]int{"a": 1}},
		struct {
			V bool `validate:"oneof=true|false"`
		}{V: true},
		struct {
			V float64 `validate:"oneof=1|2"`
		}{V: 1},
	}
	for _, value := range values {
		if err := (Validator{}).Validate(value); err != nil {
			t.Errorf("Validate(%T) error = %v", value, err)
		}
	}
	if meetsMinMax(reflect.ValueOf(1), "bad", "min") {
		t.Fatal("invalid min parameter returned true")
	}
	if !meetsMinMax(reflect.ValueOf(float64(2)), "1.5", "min") || !meetsMinMax(reflect.ValueOf(float64(2)), "2.5", "max") {
		t.Fatal("float min/max branch failed")
	}
	if meetsMinMax(reflect.ValueOf(true), "1", "min") {
		t.Fatal("unsupported min/max value returned true")
	}
}

func TestValidatorCollectsValidInterfaceHeldStruct(t *testing.T) {
	type Child struct {
		Value string `json:"value" validate:"required"`
	}
	type Input struct {
		Child any `json:"child"`
	}
	err := (Validator{}).Validate(Input{Child: Child{}})
	var requestErr *Error
	if !errors.As(err, &requestErr) || len(requestErr.Details) != 1 || requestErr.Details[0].Field != "child.value" {
		t.Fatalf("Validate() = %#v, want child.value", err)
	}
}

func TestValidatorCollectPlansReturnsInterfaceSchemaError(t *testing.T) {
	type Invalid struct {
		Value string `validate:"not_registered"`
	}
	items := []any{Invalid{}}
	var plans []fieldPlan
	err := (Validator{}).collectPlans(reflect.ValueOf(items), "items", make(map[pointerVisit]bool), &plans)
	assertConfigError(t, err, ErrUnknownValidationRule)
}

func TestValidatorFieldNamesAndMapValues(t *testing.T) {
	type Child struct {
		Value string `json:"value" validate:"required"`
	}
	type Input struct {
		Ignored  string           `json:"-" validate:"unknown"`
		ByName   Child            `json:"named"`
		Children map[string]Child `json:"children"`
		//nolint:unused // This field verifies that unexported validation tags are ignored.
		hidden string `validate:"unknown"`
	}
	if err := (Validator{}).Validate(Input{ByName: Child{Value: "ok"}, Children: map[string]Child{"x": {}}}); err != nil {
		t.Fatalf("map values should not be traversed: %v", err)
	}
	var detail *Error
	err := (Validator{}).Validate(Input{ByName: Child{}})
	if !errors.As(err, &detail) || len(detail.Details) != 1 || detail.Details[0].Field != "named.value" {
		t.Fatalf("Validate() = %#v, want only named.value", err)
	}
	if name, skip, flatten := validationFieldName(reflect.StructField{Name: "X", Type: reflect.TypeOf(Child{}), Tag: `json:"-"`}); !skip || flatten || name != "" {
		t.Fatal("json '-' field handling failed")
	}
	if name, skip, flatten := validationFieldName(reflect.StructField{Name: "Child", Anonymous: true, Type: reflect.TypeOf(Child{})}); skip || !flatten || name != "" {
		t.Fatal("anonymous struct flattening failed")
	}
}
