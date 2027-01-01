package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestQueryHandler(t *testing.T) {
	for _, test := range []struct {
		target     string
		wantStatus int
		wantBody   string
	}{
		{"/users", http.StatusOK, `"page":1`},
		{"/users?page=3", http.StatusOK, `"page":3`},
		{"/users?page=bad", http.StatusBadRequest, "invalid query parameter"},
	} {
		req := httptest.NewRequest(http.MethodGet, test.target, nil)
		w := httptest.NewRecorder()
		newHandler().ServeHTTP(w, req)
		if w.Code != test.wantStatus {
			t.Errorf("GET %s status = %d, want %d", test.target, w.Code, test.wantStatus)
		}
		if !strings.Contains(w.Body.String(), test.wantBody) {
			t.Errorf("GET %s body = %q, want substring %q", test.target, w.Body.String(), test.wantBody)
		}
	}
}
