package apirequest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func FuzzDecode(f *testing.F) {
	for _, seed := range []string{
		`{"name":"Ada"}`,
		`null`,
		`{`,
		"",
		`{} {}`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, body string) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		_, _ = Decode[map[string]any](req, WithMaxBodyBytes(4096))
	})
}
