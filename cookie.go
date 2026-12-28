package apirequest

import "net/http"

// Cookie reads cookies from an HTTP request.
type Cookie struct{ request *http.Request }

// ParseCookie creates a cookie accessor.
func ParseCookie(r *http.Request) Cookie { return Cookie{request: r} }

// RequestValue implements ValueSource.
func (c Cookie) RequestValue(name string) (string, bool) {
	if c.request == nil {
		return "", false
	}
	value, err := c.request.Cookie(name)
	if err != nil {
		return "", false
	}
	return value.Value, true
}

// String returns a cookie value or an error when absent.
func (c Cookie) String(name string) (string, error) {
	if c.request == nil {
		return "", badRequest("missing cookie", nil)
	}
	v, e := c.request.Cookie(name)
	if e != nil {
		return "", badRequest("missing cookie", e)
	}
	return v.Value, nil
}

// Optional returns a cookie value and whether it exists.
func (c Cookie) Optional(name string) (string, bool) { v, e := c.String(name); return v, e == nil }
