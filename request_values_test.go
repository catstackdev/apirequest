package apirequest

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestParseAndParseOr(t *testing.T) {
	query := ParseQuery(url.Values{"count": {"42"}})
	got, err := Parse[int](query, "count", strconv.Atoi)
	if err != nil || got != 42 {
		t.Fatalf("Parse() = %d, %v; want 42, nil", got, err)
	}
	if fallback, err := ParseOr(query, "missing", 7, strconv.Atoi); err != nil || fallback != 7 {
		t.Fatalf("ParseOr(absent) = %d, %v; want 7, nil", fallback, err)
	}
	if _, err := Parse[int](query, "missing", strconv.Atoi); err == nil {
		t.Fatal("Parse(missing) error = nil, want error")
	}
	if _, err := Parse[int](query, "count", func(string) (int, error) { return 0, errors.New("bad") }); err == nil {
		t.Fatal("Parse(invalid) error = nil, want error")
	}
	for _, parse := range []func() (int, error){
		func() (int, error) { return Parse[int](nil, "x", strconv.Atoi) },
		func() (int, error) { return Parse[int](query, "x", nil) },
		func() (int, error) { return ParseOr[int](nil, "x", 9, strconv.Atoi) },
		func() (int, error) { return ParseOr[int](query, "x", 9, nil) },
	} {
		if _, err := parse(); err == nil {
			t.Fatal("Parse with missing source/parser error = nil, want error")
		}
	}
	if got, err := ParseOr(query, "count", 7, strconv.Atoi); err != nil || got != 42 {
		t.Fatalf("ParseOr(present) = %d, %v; want 42, nil", got, err)
	}
}

func TestQueryAccessors(t *testing.T) {
	q := ParseQuery(url.Values{
		"name": {" Ada "}, "empty": {""}, "many": {"first", "second"},
		"int": {"12"}, "bool": {"true"}, "duration": {"2s"},
	})
	if value, ok := q.RequestValue("many"); !ok || value != "first" {
		t.Fatalf("RequestValue() = %q, %t; want first, true", value, ok)
	}
	if _, ok := q.RequestValue("none"); ok {
		t.Fatal("RequestValue(missing) present")
	}
	if !q.Has("empty") || q.Has("none") {
		t.Fatal("Has() mishandled empty or absent key")
	}
	got := q.Values("many")
	if !reflect.DeepEqual(got, []string{"first", "second"}) {
		t.Fatalf("Values() = %#v", got)
	}
	got[0] = "changed"
	if q.Values("many")[0] != "first" {
		t.Fatal("Values() did not return a copy")
	}
	if q.String("none", "fallback") != "fallback" || q.String("empty", "fallback") != "" {
		t.Fatal("String() fallback/present-empty behavior changed")
	}
	if value, err := q.RequiredString("name"); err != nil || value != "Ada" {
		t.Fatalf("RequiredString() = %q, %v", value, err)
	}
	if _, err := ParseQuery(url.Values{"x": {"  "}}).RequiredString("x"); err == nil {
		t.Fatal("RequiredString(empty) error = nil")
	}
	if value, err := q.Int("int", 4); err != nil || value != 12 {
		t.Fatalf("Int() = %d, %v", value, err)
	}
	if value, err := q.Int("none", 4); err != nil || value != 4 {
		t.Fatalf("Int(absent) = %d, %v", value, err)
	}
	if value, err := q.Int64("int", 5); err != nil || value != 12 {
		t.Fatalf("Int64() = %d, %v", value, err)
	}
	if value, err := q.Int64("none", 5); err != nil || value != 5 {
		t.Fatalf("Int64(absent) = %d, %v", value, err)
	}
	if value, err := q.Bool("bool", false); err != nil || !value {
		t.Fatalf("Bool() = %t, %v", value, err)
	}
	if value, err := q.Bool("none", true); err != nil || !value {
		t.Fatalf("Bool(absent) = %t, %v", value, err)
	}
	if value, err := q.Duration("duration", time.Second); err != nil || value != 2*time.Second {
		t.Fatalf("Duration() = %v, %v", value, err)
	}
	if value, err := q.Duration("none", 3*time.Second); err != nil || value != 3*time.Second {
		t.Fatalf("Duration(absent) = %v, %v", value, err)
	}
	bad := ParseQuery(url.Values{"v": {"bad"}})
	for _, call := range []func() error{
		func() error { _, e := bad.Int("v", 0); return e },
		func() error { _, e := bad.Int64("v", 0); return e },
		func() error { _, e := bad.Bool("v", false); return e },
		func() error { _, e := bad.Duration("v", 0); return e },
	} {
		if call() == nil {
			t.Fatal("invalid query value error = nil")
		}
	}
	if first(nil) != "" || first([]string{"x"}) != "x" {
		t.Fatal("first() returned unexpected value")
	}
}

func TestPathAccessors(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/items/17", nil)
	r.SetPathValue("id", "17")
	p := ParsePath(r)
	if value, ok := p.RequestValue("id"); !ok || value != "17" {
		t.Fatalf("RequestValue() = %q, %t", value, ok)
	}
	if value, err := p.String("id"); err != nil || value != "17" {
		t.Fatalf("String() = %q, %v", value, err)
	}
	if value, err := p.Int("id"); err != nil || value != 17 {
		t.Fatalf("Int() = %d, %v", value, err)
	}
	if value, err := p.Int64("id"); err != nil || value != 17 {
		t.Fatalf("Int64() = %d, %v", value, err)
	}
	var nilPath Path
	if _, ok := nilPath.RequestValue("id"); ok {
		t.Fatal("nil Path has a value")
	}
	for _, call := range []func() error{
		func() error { _, e := nilPath.String("id"); return e },
		func() error { _, e := nilPath.Int("id"); return e },
		func() error { _, e := nilPath.Int64("id"); return e },
	} {
		if call() == nil {
			t.Fatal("missing path value error = nil")
		}
	}
	r.SetPathValue("bad", "nope")
	if _, err := ParsePath(r).Int("bad"); err == nil {
		t.Fatal("invalid path integer error = nil")
	}
	if _, err := ParsePath(r).Int64("bad"); err == nil {
		t.Fatal("invalid path int64 error = nil")
	}
}

func TestHeaderAccessors(t *testing.T) {
	h := ParseHeader(http.Header{"X-Name": {" Ada "}, "X-Count": {"12"}, "X-Empty": {""}})
	if value, ok := h.RequestValue("x-name"); !ok || value != " Ada " {
		t.Fatalf("RequestValue() = %q, %t", value, ok)
	}
	if !h.Has("x-name") || h.Has("x-missing") || !h.Has("x-empty") {
		t.Fatal("Has() mishandled present headers")
	}
	if h.String("x-name", "fallback") != "Ada" || h.String("x-empty", "fallback") != "fallback" || h.String("x-none", "fallback") != "fallback" {
		t.Fatal("String() returned unexpected value")
	}
	if value, err := h.RequiredString("x-name"); err != nil || value != "Ada" {
		t.Fatalf("RequiredString() = %q, %v", value, err)
	}
	if _, err := h.RequiredString("x-empty"); err == nil {
		t.Fatal("RequiredString(empty) error = nil")
	}
	if value, err := h.Int("x-count", 2); err != nil || value != 12 {
		t.Fatalf("Int() = %d, %v", value, err)
	}
	if value, err := h.Int("x-none", 2); err != nil || value != 2 {
		t.Fatalf("Int(absent) = %d, %v", value, err)
	}
	if _, err := ParseHeader(http.Header{"X-Count": {"bad"}}).Int("x-count", 0); err == nil {
		t.Fatal("Int(invalid) error = nil")
	}
}

func TestCookieAccessors(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: "session", Value: "abc"})
	c := ParseCookie(r)
	if value, ok := c.RequestValue("session"); !ok || value != "abc" {
		t.Fatalf("RequestValue() = %q, %t", value, ok)
	}
	if value, err := c.String("session"); err != nil || value != "abc" {
		t.Fatalf("String() = %q, %v", value, err)
	}
	if value, ok := c.Optional("session"); !ok || value != "abc" {
		t.Fatalf("Optional() = %q, %t", value, ok)
	}
	if _, ok := c.RequestValue("missing"); ok {
		t.Fatal("missing cookie present")
	}
	if _, err := c.String("missing"); err == nil {
		t.Fatal("missing cookie error = nil")
	}
	if value, ok := c.Optional("missing"); ok || value != "" {
		t.Fatalf("Optional(missing) = %q, %t", value, ok)
	}
	var nilCookie Cookie
	if _, ok := nilCookie.RequestValue("x"); ok {
		t.Fatal("nil Cookie has a value")
	}
	if _, err := nilCookie.String("x"); err == nil {
		t.Fatal("nil Cookie error = nil")
	}
}

func TestParseErrorsCarrySafeRequestClassification(t *testing.T) {
	_, err := Parse[int](ParseQuery(url.Values{"x": {"bad"}}), "x", strconv.Atoi)
	var requestErr *Error
	if !errors.As(err, &requestErr) || requestErr.Status != 400 || requestErr.Code != "bad_request" || !strings.Contains(requestErr.Error(), "invalid request parameter") {
		t.Fatalf("Parse() error = %#v", err)
	}
}
