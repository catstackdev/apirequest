package apirequest

// Options configures request body decoding.
type Options struct {
	MaxBodyBytes          int64
	DisallowUnknownFields bool
	RequireContentType    bool
	ContentType           string
}

// DefaultOptions returns the safe JSON API defaults.
func DefaultOptions() Options {
	return Options{MaxBodyBytes: DefaultMaxBodyBytes, DisallowUnknownFields: true, RequireContentType: true, ContentType: "application/json"}
}

// Option changes a decoder setting.
type Option func(*Options)

// WithMaxBodyBytes sets the body limit. Non-positive values use the default.
func WithMaxBodyBytes(n int64) Option { return func(o *Options) { o.MaxBodyBytes = n } }

// AllowUnknownFields allows JSON object fields with no matching Go field.
func AllowUnknownFields() Option { return func(o *Options) { o.DisallowUnknownFields = false } }

// AllowMissingContentType permits a missing Content-Type header.
func AllowMissingContentType() Option { return func(o *Options) { o.RequireContentType = false } }

// WithContentType sets the expected request media type for DecodeUsing.
func WithContentType(mediaType string) Option { return func(o *Options) { o.ContentType = mediaType } }

func options(opts []Option) Options {
	o := DefaultOptions()
	for _, fn := range opts {
		if fn != nil {
			fn(&o)
		}
	}
	if o.MaxBodyBytes <= 0 {
		o.MaxBodyBytes = DefaultMaxBodyBytes
	}
	return o
}
