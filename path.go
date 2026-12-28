package apirequest

import (
	"fmt"
	"net/http"
	"strconv"
)

// Path reads typed Go 1.22 net/http path values.
type Path struct{ request *http.Request }

// ParsePath creates a path accessor.
func ParsePath(r *http.Request) Path { return Path{request: r} }

// RequestValue implements ValueSource.
func (p Path) RequestValue(key string) (string, bool) { value := p.raw(key); return value, value != "" }

func (p Path) raw(k string) string {
	if p.request == nil {
		return ""
	}
	return p.request.PathValue(k)
}

// String returns a required path value.
func (p Path) String(k string) (string, error) {
	v := p.raw(k)
	if v == "" {
		return "", badRequest("missing path parameter", fmt.Errorf("%s is required", k))
	}
	return v, nil
}

// Int parses a required integer path value.
func (p Path) Int(k string) (int, error) {
	s, e := p.String(k)
	if e != nil {
		return 0, e
	}
	v, e := strconv.Atoi(s)
	if e != nil {
		return 0, badRequest("invalid path parameter", fmt.Errorf("%s must be an integer", k))
	}
	return v, nil
}

// Int64 parses a required int64 path value.
func (p Path) Int64(k string) (int64, error) {
	s, e := p.String(k)
	if e != nil {
		return 0, e
	}
	v, e := strconv.ParseInt(s, 10, 64)
	if e != nil {
		return 0, badRequest("invalid path parameter", fmt.Errorf("%s must be an integer", k))
	}
	return v, nil
}
