package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUserHandler(t *testing.T) {
	for _, test := range []struct {
		name, body string
		want       int
	}{
		{"created", `{"name":"Ada","age":17}`, http.StatusCreated},
		{"decode error", `{`, http.StatusBadRequest},
		{"validation error", `{"name":"A","age":17}`, http.StatusUnprocessableEntity},
		{"business error", `{"name":"system","age":17}`, http.StatusUnprocessableEntity},
	} {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(test.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			newHandler().ServeHTTP(w, req)
			if w.Code != test.want {
				t.Fatalf("status = %d, want %d; body=%s", w.Code, test.want, w.Body.String())
			}
		})
	}
}

func TestWriteErrorForUnrelatedError(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	writeError(w, r, errTest{})
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
}

type errTest struct{}

func (errTest) Error() string { return "internal" }
