package apirequest

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// Header reads typed HTTP header values.
type Header struct{ values http.Header }

// ParseHeader creates a header accessor.
func ParseHeader(h http.Header) Header { return Header{values: h} }

// RequestValue implements ValueSource.
func (h Header) RequestValue(key string) (string, bool) { return h.values.Get(key), h.Has(key) }

// Has reports whether a header exists.
func (h Header) Has(k string) bool { _, ok := h.values[http.CanonicalHeaderKey(k)]; return ok }

// String returns a trimmed value or fallback.
func (h Header) String(k, fallback string) string {
	v := strings.TrimSpace(h.values.Get(k))
	if v == "" {
		return fallback
	}
	return v
}

// RequiredString returns a non-empty header.
func (h Header) RequiredString(k string) (string, error) {
	v := strings.TrimSpace(h.values.Get(k))
	if v == "" {
		return "", badRequest("missing request header", fmt.Errorf("%s is required", k))
	}
	return v, nil
}

// Int parses an integer header.
func (h Header) Int(k string, fallback int) (int, error) {
	s := h.values.Get(k)
	if s == "" {
		return fallback, nil
	}
	v, e := strconv.Atoi(s)
	if e != nil {
		return 0, badRequest("invalid request header", fmt.Errorf("%s must be an integer", k))
	}
	return v, nil
}
