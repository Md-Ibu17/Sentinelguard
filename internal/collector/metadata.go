// Package collector captures metadata about incoming HTTP requests so it can
// be analyzed for security threats.
package collector

import (
	"net/http"
	"time"
)

// RedactedValue replaces the value of sensitive headers in captured metadata.
const RedactedValue = "[REDACTED]"

// sensitiveHeaders lists headers whose values are credentials or session
// tokens. Their presence is kept (useful for detection) but values are not.
// Keys must be in canonical form (see http.CanonicalHeaderKey).
var sensitiveHeaders = map[string]bool{
	"Authorization":       true,
	"Proxy-Authorization": true,
	"Cookie":              true,
	"X-Api-Key":           true,
}

// RequestMetadata is a snapshot of the security-relevant parts of an HTTP
// request. Every string field except Timestamp comes from the client and must
// be treated as untrusted input.
type RequestMetadata struct {
	Timestamp     time.Time
	Method        string
	Path          string
	RawQuery      string
	Protocol      string
	Host          string
	RemoteAddr    string
	UserAgent     string
	ContentLength int64 // -1 when unknown (e.g. chunked transfer encoding)
	Headers       http.Header
}

// Extract builds a RequestMetadata snapshot from r, stamped with now.
//
// The headers are deep-copied and sensitive values are redacted, so the
// returned value never aliases r and never carries credentials. The request
// body is not read.
func Extract(r *http.Request, now time.Time) RequestMetadata {
	return RequestMetadata{
		Timestamp:     now.UTC(),
		Method:        r.Method,
		Path:          r.URL.Path,
		RawQuery:      r.URL.RawQuery,
		Protocol:      r.Proto,
		Host:          r.Host,
		RemoteAddr:    r.RemoteAddr,
		UserAgent:     r.UserAgent(),
		ContentLength: r.ContentLength,
		Headers:       redactHeaders(r.Header.Clone()),
	}
}

// redactHeaders replaces sensitive header values in h, in place, keeping the
// number of values so duplicated credential headers remain visible.
func redactHeaders(h http.Header) http.Header {
	for key, values := range h {
		if !sensitiveHeaders[http.CanonicalHeaderKey(key)] {
			continue
		}
		for i := range values {
			values[i] = RedactedValue
		}
	}
	return h
}
