---
type: reference
scope: project
status: current
tags:
  - apirequest
  - request-boundary
---

# Request input APIs

## Body decoding

`Decode[T]` decodes JSON using safe defaults: a 1 MiB body limit, required JSON Content-Type, rejection of unknown JSON fields, rejection of `null`, and exactly one JSON value. Functional options can change the body limit, allow unknown fields, or permit a missing Content-Type.

`DecodeUsing[T]` applies the same body-size and media-type checks before passing the bounded body to a custom `BodyDecoder[T]`. Use `WithContentType` to select the expected media type. The custom decoder receives the buffered request body.

`DecodeRequest[T]` provides JSON decoding with an optional `http.ResponseWriter`; for an oversized HTTP/1 request body it sets `Connection: close`.

Body read, size, content-type, and decoding failures are returned as structured `*apirequest.Error` values. The body limit is enforced before the decoder is called.

## Typed request values

`ParseQuery`, `ParsePath`, `ParseHeader`, and `ParseCookie` create accessors for request values. Their shared `ValueSource` interface allows `Parse[T]` and `ParseOr[T]` to apply caller-supplied parsers across all four sources.

The accessors also provide source-specific helpers such as query integers and durations, path integers, and header integers. Query repeated values use the first value for single-value accessors; `Query.Values` returns a copy of all values.

Missing or unparsable values produce structured bad-request errors. These APIs parse representation and presence; endpoint authorization and application-specific rules remain outside the package.
