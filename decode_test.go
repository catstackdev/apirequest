package apirequest

import (
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeUsingContentTypeComparisonIsCaseInsensitive(t *testing.T) {
	req := httptest.NewRequest("POST", "/", strings.NewReader("body"))
	req.Header.Set("Content-Type", "application/xml")

	got, err := DecodeUsing(req, func(reader io.Reader) (string, error) {
		data, err := io.ReadAll(reader)
		return string(data), err
	}, WithContentType("Application/XML"))
	if err != nil {
		t.Fatalf("DecodeUsing() error = %v, want nil", err)
	}
	if got != "body" {
		t.Fatalf("DecodeUsing() = %q, want %q", got, "body")
	}
}

func TestDecodeUsingRejectsNullForJSONMediaTypes(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		wantErr     bool
	}{
		{name: "application/json", contentType: "application/json", wantErr: true},
		{name: "uppercase application/json", contentType: "Application/JSON", wantErr: true},
		{name: "application/json with charset", contentType: "application/json; charset=utf-8", wantErr: true},
		{name: "vendor JSON", contentType: "Application/Problem+JSON", wantErr: true},
		{name: "non-JSON", contentType: "application/xml", wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/", strings.NewReader("null"))
			req.Header.Set("Content-Type", tt.contentType)
			got, err := DecodeUsing(req, func(reader io.Reader) (string, error) {
				data, readErr := io.ReadAll(reader)
				return string(data), readErr
			}, WithContentType(tt.contentType))
			if (err != nil) != tt.wantErr {
				t.Fatalf("DecodeUsing() error = %v, wantErr %t", err, tt.wantErr)
			}
			if !tt.wantErr && got != "null" {
				t.Fatalf("DecodeUsing() = %q, want %q", got, "null")
			}
		})
	}
}

func TestDecodeMaxInt64BodyLimitDoesNotOverflow(t *testing.T) {
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"ok":true}`))
	req.Header.Set("Content-Type", "application/json")

	got, err := Decode[map[string]bool](req, WithMaxBodyBytes(math.MaxInt64))
	if err != nil {
		t.Fatalf("Decode() error = %v, want nil", err)
	}
	if !got["ok"] {
		t.Fatalf("Decode() = %#v, want ok=true", got)
	}
}

func TestDecodeAppliesOptionsOnce(t *testing.T) {
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"unknown":true}`))
	req.Header.Set("Content-Type", "application/json")

	calls := 0
	option := Option(func(cfg *Options) {
		calls++
		cfg.DisallowUnknownFields = calls == 1
	})
	_, err := Decode[struct{}](req, option)
	if err == nil {
		t.Fatal("Decode() error = nil, want unknown-field error")
	}
	if calls != 1 {
		t.Fatalf("option calls = %d, want 1", calls)
	}
}

func TestDecodeJSONCases(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		opts    []Option
		wantErr bool
	}{
		{"valid default", `{"name":"Ada"}`, nil, false},
		{"unknown field rejected", `{"unknown":true}`, nil, true},
		{"unknown field allowed", `{"unknown":true}`, []Option{AllowUnknownFields()}, false},
		{"empty body", " \n\t", nil, true},
		{"null body", "null", nil, true},
		{"trailing value", `{} {}`, nil, true},
		{"invalid JSON", `{`, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json; charset=utf-8")
			var err error
			if strings.HasPrefix(tt.name, "unknown field") {
				_, err = Decode[struct {
					Name string `json:"name"`
				}](req, tt.opts...)
			} else {
				_, err = Decode[map[string]any](req, tt.opts...)
			}
			if (err != nil) != tt.wantErr {
				t.Fatalf("Decode() error = %v, wantErr %t", err, tt.wantErr)
			}
		})
	}
}

type failingBody struct{}

func (failingBody) Read([]byte) (int, error) { return 0, errors.New("read failed") }
func (failingBody) Close() error             { return nil }

func TestDecodeRequestChecksAndLimits(t *testing.T) {
	t.Run("nil request", func(t *testing.T) {
		if _, err := Decode[struct{}](nil); err == nil {
			t.Fatal("Decode(nil) error = nil")
		}
	})
	t.Run("missing content type", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`))
		if _, err := Decode[struct{}](req); err == nil {
			t.Fatal("missing content type error = nil")
		}
	})
	t.Run("missing content type allowed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`))
		if _, err := Decode[map[string]any](req, AllowMissingContentType()); err != nil {
			t.Fatalf("Decode() error = %v", err)
		}
	})
	t.Run("malformed content type", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "not a media type")
		if _, err := Decode[struct{}](req); err == nil {
			t.Fatal("malformed content type error = nil")
		}
	})
	t.Run("wrong content type", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "text/plain")
		if _, err := Decode[struct{}](req); err == nil {
			t.Fatal("wrong content type error = nil")
		}
	})
	t.Run("body read error", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.Header.Set("Content-Type", "application/json")
		req.Body = failingBody{}
		if _, err := Decode[struct{}](req); err == nil {
			t.Fatal("body read error = nil")
		}
	})
	t.Run("nil request body", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.Body = nil
		if _, err := Decode[struct{}](req); err == nil {
			t.Fatal("nil body error = nil")
		}
	})
	t.Run("body exceeds limit and closes HTTP/1 connection", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"x":true}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		if _, err := DecodeRequest[struct{}](w, req, WithMaxBodyBytes(3)); err == nil {
			t.Fatal("oversize body error = nil")
		}
		if got := w.Header().Get("Connection"); got != "close" {
			t.Fatalf("Connection = %q, want close", got)
		}
	})
	t.Run("body exceeds limit without HTTP/1 writer", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"x":true}`))
		req.Header.Set("Content-Type", "application/json")
		if _, err := Decode[struct{}](req, WithMaxBodyBytes(3)); err == nil {
			t.Fatal("oversize body error = nil")
		}
	})
	t.Run("nil decoder", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("body"))
		if _, err := DecodeUsing[string](req, nil, WithContentType("text/plain")); err == nil {
			t.Fatal("nil decoder error = nil")
		}
	})
	t.Run("custom decoder error", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("body"))
		if _, err := DecodeUsing(req, func(io.Reader) (string, error) { return "", errors.New("bad") }, WithContentType("text/plain")); err == nil {
			t.Fatal("decoder error = nil")
		}
	})
	t.Run("vendor JSON content type and null", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("null"))
		req.Header.Set("Content-Type", "application/problem+json")
		if _, err := Decode[any](req, WithContentType("application/problem+json")); err == nil {
			t.Fatal("null JSON error = nil")
		}
	})
	t.Run("invalid expected media type", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("body"))
		req.Header.Set("Content-Type", "application/xml")
		if _, err := DecodeUsing(req, func(io.Reader) (string, error) { return "", nil }, WithContentType("not a media type")); err == nil {
			t.Fatal("invalid expected media type error = nil")
		}
	})
}

func TestDecodeRequestAllowsHTTP2WithoutConnectionClose(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"x":true}`))
	req.Header.Set("Content-Type", "application/json")
	req.ProtoMajor = 2
	w := httptest.NewRecorder()
	if _, err := DecodeRequest[struct{}](w, req, WithMaxBodyBytes(3)); err == nil {
		t.Fatal("oversize body error = nil")
	}
	if got := w.Header().Get("Connection"); got != "" {
		t.Fatalf("Connection = %q, want empty", got)
	}
}
