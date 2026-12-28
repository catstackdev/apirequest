package apirequest

import "fmt"

// ValueSource can supply a single raw request value by name. Query, Path,
// Header, and Cookie implement it.
type ValueSource interface {
	RequestValue(key string) (value string, present bool)
}

// ValueParser converts a raw request value into a typed value.
type ValueParser[T any] func(string) (T, error)

// Parse reads a required value from any request source and converts it with
// parser. Parsing failures become safe bad-request errors.
func Parse[T any](source ValueSource, key string, parser ValueParser[T]) (T, error) {
	var zero T
	if source == nil || parser == nil {
		return zero, badRequest("request value parser is required", nil)
	}
	raw, present := source.RequestValue(key)
	if !present {
		return zero, badRequest("missing request parameter", fmt.Errorf("%s is required", key))
	}
	value, err := parser(raw)
	if err != nil {
		return zero, badRequest("invalid request parameter", fmt.Errorf("%s: %w", key, err))
	}
	return value, nil
}

// ParseOr parses a value when present and otherwise returns fallback.
func ParseOr[T any](source ValueSource, key string, fallback T, parser ValueParser[T]) (T, error) {
	if source == nil || parser == nil {
		return fallback, badRequest("request value parser is required", nil)
	}
	if _, present := source.RequestValue(key); !present {
		return fallback, nil
	}
	return Parse(source, key, parser)
}
