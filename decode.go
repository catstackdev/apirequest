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
	cfg := options(opts)
	return decodeRequestWithConfig(nil, r, jsonDecoder[T](cfg.DisallowUnknownFields), cfg)
}

var errTrailingJSON = errors.New("request body must contain a single value")

// DecodeRequest parses JSON and accepts a ResponseWriter for HTTP/1 close
// handling when the body exceeds its limit.
func DecodeRequest[T any](w http.ResponseWriter, r *http.Request, opts ...Option) (T, error) {
	cfg := options(opts)
	return decodeRequestWithConfig(w, r, jsonDecoder[T](cfg.DisallowUnknownFields), cfg)
}

// DecodeUsing applies the same size and content-type checks as Decode, then
// calls decoder with the request body. Use WithContentType to configure the
// expected media type. The decoder must consume exactly the input it accepts.
func DecodeUsing[T any](r *http.Request, decoder BodyDecoder[T], opts ...Option) (T, error) {
	cfg := options(opts)
	return decodeRequestWithConfig(nil, r, decoder, cfg)
}

func jsonDecoder[T any](disallowUnknownFields bool) BodyDecoder[T] {
	return func(reader io.Reader) (T, error) {
		var value T
		decoder := json.NewDecoder(reader)
		if disallowUnknownFields {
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

func decodeRequestWithConfig[T any](w http.ResponseWriter, r *http.Request, decoder BodyDecoder[T], cfg Options) (T, error) {
	var zero T
	if r == nil {
		return zero, badRequest("request is required", nil)
	}
	if decoder == nil {
		return zero, badRequest("request decoder is required", nil)
	}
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
	readLimit := cfg.MaxBodyBytes
	if readLimit < int64(^uint64(0)>>1) {
		readLimit++
	}
	data, err := io.ReadAll(io.LimitReader(body, readLimit))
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
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) && isJSONMediaType(cfg.ContentType) {
		return zero, badRequest("request body must not be null", nil)
	}
	value, err := decoder(bytes.NewReader(data))
	if err != nil {
		return value, badRequest("invalid request body", err)
	}
	return value, nil
}

func mediaTypeMatches(actual, expected string) bool {
	var err error
	expected, _, err = mime.ParseMediaType(expected)
	if err != nil {
		return false
	}
	if actual == expected {
		return true
	}
	return expected == "application/json" && strings.HasPrefix(actual, "application/") && strings.HasSuffix(actual, "+json")
}

func isJSONMediaType(mediaType string) bool {
	parsed, _, err := mime.ParseMediaType(mediaType)
	if err != nil {
		return false
	}
	return parsed == "application/json" || strings.HasSuffix(parsed, "+json")
}
