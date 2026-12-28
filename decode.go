package apirequest

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
)

// DefaultMaxBodyBytes is the default body limit (1 MiB).
const DefaultMaxBodyBytes int64 = 1 << 20

// BodyDecoder decodes a bounded request body.
type BodyDecoder[T any] func(io.Reader) (T, error)

// Decode parses a JSON request body into T with safe defaults.
func Decode[T any](r *http.Request, opts ...Option) (T, error) {
	return decodeRequest(nil, r, jsonDecoder[T](opts), opts...)
}

var errTrailingJSON = errors.New("request body must contain a single value")

// DecodeRequest parses JSON and accepts a ResponseWriter for HTTP/1 close
// handling when the body exceeds its limit.
func DecodeRequest[T any](w http.ResponseWriter, r *http.Request, opts ...Option) (T, error) {
	return decodeRequest(w, r, jsonDecoder[T](opts), opts...)
}

// DecodeUsing applies the same size and content-type checks as Decode, then
// calls decoder with the request body. Use WithContentType to configure the
// expected media type. The decoder must consume exactly the input it accepts.
func DecodeUsing[T any](r *http.Request, decoder BodyDecoder[T], opts ...Option) (T, error) {
	return decodeRequest(nil, r, decoder, opts...)
}

func jsonDecoder[T any](opts []Option) BodyDecoder[T] {
	return func(reader io.Reader) (T, error) {
		var value T
		decoder := json.NewDecoder(reader)
		if options(opts).DisallowUnknownFields {
			decoder.DisallowUnknownFields()
		}
		if err := decoder.Decode(&value); err != nil {
			return value, err
		}
		var extra any
		if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
			return value, errTrailingJSON
		}
		return value, nil
	}
}

func decodeRequest[T any](w http.ResponseWriter, r *http.Request, decoder BodyDecoder[T], opts ...Option) (T, error) {
	var zero T
	if r == nil {
		return zero, badRequest("request is required", nil)
	}
	if decoder == nil {
		return zero, badRequest("request decoder is required", nil)
	}
	cfg := options(opts)
	contentType := r.Header.Get("Content-Type")
	if contentType == "" && cfg.RequireContentType {
		return zero, unsupportedMediaType()
	}
	if contentType != "" {
		actual, _, err := mime.ParseMediaType(contentType)
		if err != nil || !mediaTypeMatches(actual, cfg.ContentType) {
			return zero, unsupportedMediaType()
		}
	}
	body := r.Body
	if body == nil {
		body = http.NoBody
	}
	data, err := io.ReadAll(io.LimitReader(body, cfg.MaxBodyBytes+1))
	if err != nil {
		return zero, badRequest("could not read request body", err)
	}
	if int64(len(data)) > cfg.MaxBodyBytes {
		if w != nil && r.ProtoMajor == 1 {
			w.Header().Set("Connection", "close")
		}
		return zero, payloadTooLarge()
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return zero, badRequest("request body is empty", nil)
	}
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) && (cfg.ContentType == "application/json" || strings.HasSuffix(cfg.ContentType, "+json")) {
		return zero, badRequest("request body must not be null", nil)
	}
	value, err := decoder(bytes.NewReader(data))
	if err != nil {
		return value, badRequest("invalid request body", err)
	}
	return value, nil
}

func mediaTypeMatches(actual, expected string) bool {
	if actual == expected {
		return true
	}
	return expected == "application/json" && strings.HasPrefix(actual, "application/") && strings.HasSuffix(actual, "+json")
}
