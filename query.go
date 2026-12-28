package apirequest

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Query reads typed values from URL query parameters.
type Query struct{ values url.Values }

// ParseQuery creates a query accessor.
func ParseQuery(v url.Values) Query { return Query{values: v} }

// RequestValue implements ValueSource. It uses the first value for repeated keys.
func (q Query) RequestValue(key string) (string, bool) {
	values, ok := q.values[key]
	if !ok || len(values) == 0 {
		return "", ok
	}
	return values[0], true
}

// Has reports whether key exists, including an empty value.
func (q Query) Has(key string) bool { _, ok := q.values[key]; return ok }

// Values returns a copy of all values for key.
func (q Query) Values(key string) []string { return append([]string(nil), q.values[key]...) }

// String returns the first value or fallback.
func (q Query) String(key, fallback string) string {
	if !q.Has(key) {
		return fallback
	}
	return q.values.Get(key)
}

// RequiredString returns a present, non-empty value.
func (q Query) RequiredString(key string) (string, error) {
	v := strings.TrimSpace(q.values.Get(key))
	if v == "" {
		return "", badRequest("missing query parameter", fmt.Errorf("%s is required", key))
	}
	return v, nil
}

// Int parses an integer, or returns fallback when absent.
func (q Query) Int(key string, fallback int) (int, error) {
	s, ok := q.values[key]
	if !ok {
		return fallback, nil
	}
	v, e := strconv.Atoi(first(s))
	if e != nil {
		return 0, badRequest("invalid query parameter", fmt.Errorf("%s must be an integer", key))
	}
	return v, nil
}

// Int64 parses an int64, or returns fallback when absent.
func (q Query) Int64(key string, fallback int64) (int64, error) {
	s, ok := q.values[key]
	if !ok {
		return fallback, nil
	}
	v, e := strconv.ParseInt(first(s), 10, 64)
	if e != nil {
		return 0, badRequest("invalid query parameter", fmt.Errorf("%s must be an integer", key))
	}
	return v, nil
}

// Bool parses a boolean, or returns fallback when absent.
func (q Query) Bool(key string, fallback bool) (bool, error) {
	s, ok := q.values[key]
	if !ok {
		return fallback, nil
	}
	v, e := strconv.ParseBool(first(s))
	if e != nil {
		return false, badRequest("invalid query parameter", fmt.Errorf("%s must be a boolean", key))
	}
	return v, nil
}

// Duration parses a time.Duration, or returns fallback when absent.
func (q Query) Duration(key string, fallback time.Duration) (time.Duration, error) {
	s, ok := q.values[key]
	if !ok {
		return fallback, nil
	}
	v, e := time.ParseDuration(first(s))
	if e != nil {
		return 0, badRequest("invalid query parameter", fmt.Errorf("%s must be a duration", key))
	}
	return v, nil
}
func first(v []string) string {
	if len(v) == 0 {
		return ""
	}
	return v[0]
}
