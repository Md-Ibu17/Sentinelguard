package collector

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestExtract_CapturesRequestFields(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "http://api.example.com/v1/users?id=42&debug=1", strings.NewReader("hello"))
	req.RemoteAddr = "203.0.113.7:54321"
	req.Header.Set("User-Agent", "curl/8.5.0")

	now := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	got := Extract(req, now)

	checks := []struct {
		field     string
		got, want any
	}{
		{"Method", got.Method, http.MethodPost},
		{"Path", got.Path, "/v1/users"},
		{"RawQuery", got.RawQuery, "id=42&debug=1"},
		{"Protocol", got.Protocol, "HTTP/1.1"},
		{"Host", got.Host, "api.example.com"},
		{"RemoteAddr", got.RemoteAddr, "203.0.113.7:54321"},
		{"UserAgent", got.UserAgent, "curl/8.5.0"},
		{"ContentLength", got.ContentLength, int64(5)},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.field, c.got, c.want)
		}
	}
	if !got.Timestamp.Equal(now) {
		t.Errorf("Timestamp = %v, want %v", got.Timestamp, now)
	}
}

func TestExtract_TimestampIsUTC(t *testing.T) {
	ist := time.FixedZone("IST", 5*60*60+30*60)
	now := time.Date(2026, 12, 30, 15, 30, 0, 0, ist)

	got := Extract(httptest.NewRequest(http.MethodGet, "/", nil), now)

	if got.Timestamp.Location() != time.UTC {
		t.Errorf("Timestamp location = %v, want UTC", got.Timestamp.Location())
	}
	if !got.Timestamp.Equal(now) {
		t.Errorf("Timestamp = %v, want same instant as %v", got.Timestamp, now)
	}
}

func TestExtract_RedactsSensitiveHeaders(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer secret-token")
	req.Header.Set("Proxy-Authorization", "Basic dXNlcjpwYXNz")
	req.Header.Add("Cookie", "session=abc")
	req.Header.Add("Cookie", "csrf=xyz")
	req.Header.Set("X-Api-Key", "key-123")
	req.Header.Set("Accept", "application/json")

	got := Extract(req, time.Now())

	for _, name := range []string{"Authorization", "Proxy-Authorization", "Cookie", "X-Api-Key"} {
		values := got.Headers.Values(name)
		if len(values) == 0 {
			t.Errorf("%s: header missing, want it present but redacted", name)
		}
		for _, v := range values {
			if v != RedactedValue {
				t.Errorf("%s = %q, want %q", name, v, RedactedValue)
			}
		}
	}
	if n := len(got.Headers.Values("Cookie")); n != 2 {
		t.Errorf("Cookie value count = %d, want 2 (count must be preserved)", n)
	}
	if v := got.Headers.Get("Accept"); v != "application/json" {
		t.Errorf("Accept = %q, want it unchanged", v)
	}
}

func TestExtract_RedactsNonCanonicalHeaderKeys(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	// Bypass Header.Set canonicalization, as hand-built requests can.
	req.Header["authorization"] = []string{"Bearer secret-token"}

	got := Extract(req, time.Now())

	if v := got.Headers["authorization"]; len(v) != 1 || v[0] != RedactedValue {
		t.Errorf("authorization = %q, want [%q]", v, RedactedValue)
	}
}

func TestExtract_DoesNotAliasRequestHeaders(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer secret-token")
	req.Header.Set("Accept", "text/html")

	got := Extract(req, time.Now())

	// Redaction must not leak back into the live request.
	if v := req.Header.Get("Authorization"); v != "Bearer secret-token" {
		t.Errorf("request Authorization was modified to %q", v)
	}
	// Changing the snapshot must not change the request.
	got.Headers.Set("Accept", "changed")
	if v := req.Header.Get("Accept"); v != "text/html" {
		t.Errorf("request Accept was modified to %q", v)
	}
}

func TestExtract_UnknownContentLength(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("data"))
	req.ContentLength = -1 // as with Transfer-Encoding: chunked

	got := Extract(req, time.Now())

	if got.ContentLength != -1 {
		t.Errorf("ContentLength = %d, want -1", got.ContentLength)
	}
}

func TestExtract_NilHeaders(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header = nil

	got := Extract(req, time.Now())

	if got.Headers != nil {
		t.Errorf("Headers = %v, want nil", got.Headers)
	}
	if got.UserAgent != "" {
		t.Errorf("UserAgent = %q, want empty", got.UserAgent)
	}
}
