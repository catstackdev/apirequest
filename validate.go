package apirequest

import (
	"fmt"
	"math"
	"math/big"
	"net/mail"
	"reflect"
	"strconv"
	"strings"
)

// ValidationContext contains the value and field information supplied to a rule.
// Struct is the complete input value, so custom rules can validate relationships
// between fields. Value is the current field's value.
type ValidationContext struct {
	Struct    any
	Field     string
	Value     any
	Parameter string
}

// RuleFunc returns true when the field is valid. The parameter comes from the
// portion after '=' in a validate tag, for example min=3.
type RuleFunc func(ValidationContext) bool

// ValidatorOption customizes a Validator created with NewValidator.
type ValidatorOption func(*Validator)

// Validator checks struct fields using required, email, min=N, max=N, and
// oneof=a|b tags. A zero Validator includes the built-in rules. Configure a
// Validator before sharing it for concurrent use; do not register rules while
// Validate is running.
type Validator struct {
	rules       map[string]RuleFunc
	emptyRules  map[string]bool
	messages    map[string]string
	configError error
}

// NewValidator creates a validator with the built-in rules and the supplied
// custom rules and message overrides. Configuration errors from options are
// available through ConfigurationError and returned by Validate.
func NewValidator(opts ...ValidatorOption) *Validator {
	v := &Validator{rules: make(map[string]RuleFunc), emptyRules: make(map[string]bool), messages: make(map[string]string)}
	for _, opt := range opts {
		if opt != nil {
			opt(v)
		}
	}
	return v
}

// WithRule registers a custom rule. Rule names must match
// [A-Za-z_][A-Za-z0-9_]* and cannot use a built-in rule name. Names may not
// begin with a digit. The rule is skipped for empty field values; use
// WithRuleOnEmpty to opt in to checking them.
func WithRule(name string, rule RuleFunc) ValidatorOption {
	return func(v *Validator) { _ = v.addRule(name, rule, false, true) }
}

// WithRuleOnEmpty registers a custom rule that also runs for empty values.
// Names follow the same restrictions as WithRule.
func WithRuleOnEmpty(name string, rule RuleFunc) ValidatorOption {
	return func(v *Validator) { _ = v.addRule(name, rule, true, true) }
}

// WithMessage overrides the message for a rule. The message may use {field}
// and {param} placeholders.
func WithMessage(name, message string) ValidatorOption {
	return func(v *Validator) {
		if v.messages == nil {
			v.messages = make(map[string]string)
		}
		v.messages[name] = message
	}
}

// RegisterRule adds a custom rule to a validator and returns configuration
// errors immediately. It is intended for setup before concurrent Validate use.
func (v *Validator) RegisterRule(name string, rule RuleFunc) error {
	return v.addRule(name, rule, false, false)
}

// RegisterRuleOnEmpty adds a custom rule that runs for empty field values.
func (v *Validator) RegisterRuleOnEmpty(name string, rule RuleFunc) error {
	return v.addRule(name, rule, true, false)
}

// ConfigurationError reports an invalid option supplied to NewValidator or
// WithRule. Validate also returns this error before inspecting the input.
func (v *Validator) ConfigurationError() error {
	if v == nil {
		return configError(ErrInvalidValidationConfig, "", "", "", "validator is nil")
	}
	return v.configError
}

func (v *Validator) addRule(name string, rule RuleFunc, checkEmpty, rememberError bool) error {
	if v == nil {
		return configError(ErrInvalidValidationConfig, "", name, "", "validator is nil")
	}
	if !validRuleName(name) {
		err := configError(ErrInvalidRuleName, "", name, "", "rule name must match [A-Za-z_][A-Za-z0-9_]*")
		if rememberError {
			v.configError = err
		}
		return err
	}
	if isBuiltinRule(name) {
		err := configError(ErrRuleCollision, "", name, "", "custom rules cannot replace built-in rules")
		if rememberError {
			v.configError = err
		}
		return err
	}
	if rule == nil {
		err := configError(ErrInvalidValidationConfig, "", name, "", "rule function is nil")
		if rememberError {
			v.configError = err
		}
		return err
	}
	if v.rules == nil {
		v.rules = make(map[string]RuleFunc)
	}
	if v.emptyRules == nil {
		v.emptyRules = make(map[string]bool)
	}
	v.rules[name] = rule
	v.emptyRules[name] = checkEmpty
	return nil
}

// Validate validates a struct and returns a 422 Error with field-level details.
// Invalid validator configuration and unsupported built-in rule types are
// returned as *ValidationConfigError, never as HTTP 422 validation errors.
func (v Validator) Validate(input any) error {
	if v.configError != nil {
		return v.configError
	}
	root := reflect.ValueOf(input)
	if !root.IsValid() {
		return ValidationError(FieldError{Code: "required", Message: "value is required"})
	}
	rootType := root.Type()
	for rootType.Kind() == reflect.Pointer {
		rootType = rootType.Elem()
	}
	if rootType.Kind() != reflect.Struct {
		return fmt.Errorf("apirequest: Validate expects a struct, got %s", rootType.Kind())
	}
	if err := v.validateStructConfig(rootType, "", make(map[reflect.Type]bool)); err != nil {
		return err
	}

	visiting := make(map[pointerVisit]bool)
	for root.Kind() == reflect.Pointer {
		if root.IsNil() {
			return ValidationError(FieldError{Code: "required", Message: "value is required"})
		}
		visiting[pointerVisit{typ: root.Type(), ptr: root.Pointer()}] = true
		root = root.Elem()
	}

	// Prepare every rule before running any of them so configuration failures
	// cannot be mixed with input validation errors or custom rule side effects.
	plans := make([]fieldPlan, 0, root.NumField())
	if err := v.collectPlans(root, "", visiting, &plans); err != nil {
		return err
	}

	var details []FieldError
	for _, plan := range plans {
		for _, rule := range plan.rules {
			if rule.name != "required" && isOptionalEmpty(plan.value) && !v.emptyRules[rule.name] {
				continue
			}
			valid := v.checkRule(rule.name, ValidationContext{
				Struct: input, Field: plan.name, Value: plan.value.Interface(), Parameter: rule.param,
			})
			if !valid {
				details = append(details, FieldError{Field: plan.name, Code: rule.name, Message: v.message(rule.name, plan.name, rule.param)})
			}
		}
	}
	if len(details) > 0 {
		return ValidationError(details...)
	}
	return nil
}

type fieldPlan struct {
	name  string
	value reflect.Value
	rules []plannedRule
}
type plannedRule struct {
	name  string
	param string
}
type pointerVisit struct {
	typ reflect.Type
	ptr uintptr
}

func (v Validator) validateStructConfig(typ reflect.Type, prefix string, visiting map[reflect.Type]bool) error {
	for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Array || typ.Kind() == reflect.Slice {
		typ = typ.Elem()
	}
	if typ.Kind() != reflect.Struct || visiting[typ] {
		return nil
	}
	visiting[typ] = true
	defer delete(visiting, typ)
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if !field.IsExported() && !isUnexportedEmbeddedStruct(field) {
			continue
		}
		jsonName, skip, flatten := validationFieldName(field)
		if skip {
			continue
		}
		fieldPath := prefix
		if !flatten {
			fieldPath = joinFieldPath(prefix, jsonName)
		}
		if field.IsExported() {
			for _, raw := range strings.Split(field.Tag.Get("validate"), ",") {
				raw = strings.TrimSpace(raw)
				if raw == "" {
					continue
				}
				parts := strings.SplitN(raw, "=", 2)
				rule, param := parts[0], ""
				if len(parts) == 2 {
					param = parts[1]
				}
				if err := v.validateRuleConfig(fieldPath, rule, param, field.Type); err != nil {
					return err
				}
			}
		}
		if err := v.validateStructConfig(field.Type, fieldPath, visiting); err != nil {
			return err
		}
	}
	return nil
}

func (v Validator) collectPlans(value reflect.Value, prefix string, visiting map[pointerVisit]bool, plans *[]fieldPlan) error {
	if !value.IsValid() {
		return nil
	}
	if value.Kind() == reflect.Interface {
		if value.IsNil() {
			return nil
		}
		if err := v.validateStructConfig(value.Elem().Type(), prefix, make(map[reflect.Type]bool)); err != nil {
			return err
		}
		return v.collectPlans(value.Elem(), prefix, visiting, plans)
	}
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return nil
		}
		visit := pointerVisit{typ: value.Type(), ptr: value.Pointer()}
		if visiting[visit] {
			return nil
		}
		visiting[visit] = true
		defer delete(visiting, visit)
		return v.collectPlans(value.Elem(), prefix, visiting, plans)
	}

	switch value.Kind() {
	case reflect.Struct:
		typ := value.Type()
		for i := 0; i < value.NumField(); i++ {
			field := typ.Field(i)
			if !field.IsExported() && !isUnexportedEmbeddedStruct(field) {
				continue
			}
			jsonName, skip, flatten := validationFieldName(field)
			if skip {
				continue
			}
			fieldPath := prefix
			if !flatten {
				fieldPath = joinFieldPath(prefix, jsonName)
			}
			fieldValue := value.Field(i)
			plan := fieldPlan{name: fieldPath, value: fieldValue}
			if field.IsExported() {
				for _, raw := range strings.Split(field.Tag.Get("validate"), ",") {
					raw = strings.TrimSpace(raw)
					if raw == "" {
						continue
					}
					parts := strings.SplitN(raw, "=", 2)
					rule, param := parts[0], ""
					if len(parts) == 2 {
						param = parts[1]
					}
					plan.rules = append(plan.rules, plannedRule{name: rule, param: param})
				}
			}
			if len(plan.rules) > 0 {
				*plans = append(*plans, plan)
			}
			if err := v.collectPlans(fieldValue, fieldPath, visiting, plans); err != nil {
				return err
			}
		}
	case reflect.Array, reflect.Slice:
		for i := 0; i < value.Len(); i++ {
			if err := v.collectPlans(value.Index(i), joinFieldPath(prefix, strconv.Itoa(i)), visiting, plans); err != nil {
				return err
			}
		}
	}
	return nil
}

func validationFieldName(field reflect.StructField) (name string, skip, flatten bool) {
	tag, tagged := field.Tag.Lookup("json")
	if tagged {
		name = strings.Split(tag, ",")[0]
		if name == "-" {
			return "", true, false
		}
	}
	if name != "" {
		return name, false, false
	}
	fieldType := field.Type
	for fieldType.Kind() == reflect.Pointer {
		fieldType = fieldType.Elem()
	}
	if field.Anonymous && fieldType.Kind() == reflect.Struct {
		return "", false, true
	}
	return field.Name, false, false
}

func isUnexportedEmbeddedStruct(field reflect.StructField) bool {
	if !field.Anonymous || field.IsExported() {
		return false
	}
	typ := field.Type
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	return typ.Kind() == reflect.Struct
}

func joinFieldPath(prefix, name string) string {
	if prefix == "" {
		return name
	}
	if name == "" {
		return prefix
	}
	return prefix + "." + name
}

func (v Validator) validateRuleConfig(field, rule, param string, fieldType reflect.Type) error {
	if _, custom := v.rules[rule]; custom {
		return nil
	}
	kind := dereferencedKind(fieldType)
	switch rule {
	case "required", "email":
		if param != "" {
			return configError(ErrInvalidRuleParameter, field, rule, param, "rule does not accept a parameter")
		}
	case "oneof":
		choices := strings.Split(param, "|")
		if param == "" {
			return configError(ErrInvalidRuleParameter, field, rule, param, "oneof requires at least one choice")
		}
		for _, choice := range choices {
			if choice == "" {
				return configError(ErrInvalidRuleParameter, field, rule, param, "oneof choices cannot be empty")
			}
		}
	case "min", "max":
		limit, err := strconv.ParseFloat(param, 64)
		if err != nil || math.IsNaN(limit) || math.IsInf(limit, 0) {
			return configError(ErrInvalidRuleParameter, field, rule, param, "parameter must be a finite number")
		}
	default:
		return configError(ErrUnknownValidationRule, field, rule, param, "rule is not registered")
	}
	if rule == "email" && kind != reflect.String {
		return configError(ErrUnsupportedRuleType, field, rule, param, "email requires a string field")
	}
	if (rule == "min" || rule == "max") && !supportsMinMax(kind) {
		return configError(ErrUnsupportedRuleType, field, rule, param, "min and max require a string, array, slice, map, or numeric field")
	}
	if rule == "oneof" && !supportsOneOf(kind) {
		return configError(ErrUnsupportedRuleType, field, rule, param, "oneof requires a scalar field")
	}
	return nil
}

func (v Validator) checkRule(rule string, ctx ValidationContext) bool {
	if custom, ok := v.rules[rule]; ok {
		return custom(ctx)
	}
	value, ok := indirectValue(reflect.ValueOf(ctx.Value))
	if !ok {
		return false
	}
	switch rule {
	case "required":
		return !isEmpty(value)
	case "email":
		address, err := mail.ParseAddress(value.String())
		return err == nil && address.Address == value.String()
	case "oneof":
		actual := fmt.Sprint(value.Interface())
		for _, choice := range strings.Split(ctx.Parameter, "|") {
			if actual == choice {
				return true
			}
		}
		return false
	case "min", "max":
		return meetsMinMax(value, ctx.Parameter, rule)
	default:
		return false
	}
}

func (v Validator) message(code, field, param string) string {
	message, ok := v.messages[code]
	if !ok {
		switch code {
		case "required":
			message = "is required"
		case "email":
			message = "must be a valid email"
		case "min":
			message = "must be at least {param}"
		case "max":
			message = "must be at most {param}"
		case "oneof":
			message = "must be one of {param}"
		default:
			message = "is invalid"
		}
	}
	return strings.NewReplacer("{field}", field, "{param}", param).Replace(message)
}

func indirectValue(value reflect.Value) (reflect.Value, bool) {
	for value.IsValid() && (value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface) {
		if value.IsNil() {
			return reflect.Value{}, false
		}
		value = value.Elem()
	}
	return value, value.IsValid()
}

func dereferencedKind(typ reflect.Type) reflect.Kind {
	for typ != nil && typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	if typ == nil {
		return reflect.Invalid
	}
	return typ.Kind()
}

func isOptionalEmpty(value reflect.Value) bool {
	value, ok := indirectValue(value)
	if !ok {
		return true
	}
	switch value.Kind() {
	case reflect.String:
		return strings.TrimSpace(value.String()) == ""
	case reflect.Array, reflect.Map, reflect.Slice:
		return value.Len() == 0
	default:
		// Numeric zero is still a supplied value and must be checked by min/max.
		return false
	}
}

func isEmpty(value reflect.Value) bool {
	value, ok := indirectValue(value)
	if !ok || value.IsZero() {
		return true
	}
	if value.Kind() == reflect.String {
		return strings.TrimSpace(value.String()) == ""
	}
	if value.Kind() == reflect.Array || value.Kind() == reflect.Map || value.Kind() == reflect.Slice {
		return value.Len() == 0
	}
	return false
}

func meetsMinMax(value reflect.Value, parameter, rule string) bool {
	limit, ok := new(big.Rat).SetString(parameter)
	if !ok {
		// Configuration validation already checked this parameter. Keep the
		// runtime path defensive if a Validator was copied or constructed oddly.
		return false
	}

	var actual *big.Rat
	switch value.Kind() {
	case reflect.String, reflect.Array, reflect.Slice, reflect.Map:
		actual = new(big.Rat).SetInt64(int64(value.Len()))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		actual = new(big.Rat).SetInt64(value.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		actual = new(big.Rat).SetInt(new(big.Int).SetUint64(value.Uint()))
	case reflect.Float32, reflect.Float64:
		n, _ := strconv.ParseFloat(parameter, 64) // checked before evaluation
		if rule == "min" {
			return value.Float() >= n
		}
		return value.Float() <= n
	default:
		return false
	}
	comparison := actual.Cmp(limit)
	if rule == "min" {
		return comparison >= 0
	}
	return comparison <= 0
}

func supportsMinMax(kind reflect.Kind) bool {
	switch kind {
	case reflect.String, reflect.Array, reflect.Slice, reflect.Map,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

func supportsOneOf(kind reflect.Kind) bool {
	switch kind {
	case reflect.String, reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

func validRuleName(name string) bool {
	if name == "" {
		return false
	}
	for i, char := range name {
		letter := char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char == '_'
		digit := char >= '0' && char <= '9'
		if !letter && (i == 0 || !digit) {
			return false
		}
	}
	return true
}

func isBuiltinRule(name string) bool {
	switch name {
	case "required", "email", "min", "max", "oneof":
		return true
	default:
		return false
	}
}
