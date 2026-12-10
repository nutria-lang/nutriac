package compiler

import (
	"fmt"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// HTTPTestFixture describes one offline response. Exactly one of BodyFile or
// Timeout must be supplied. Body files are decoded when the test calls HTTP.
type HTTPTestFixture struct {
	BodyFile string `json:"body_file,omitempty"`
	Timeout  bool   `json:"timeout,omitempty"`
}

type httpTestResponse struct {
	body    []byte
	timeout bool
}

// HTTPTestResponses is an immutable, per-test set of fake HTTP responses.
type HTTPTestResponses struct {
	byURL map[string]httpTestResponse
}

// PrepareHTTPTestResponses validates one test's fixture declarations and reads
// their bodies through the caller's bounded fixture filesystem. It never makes
// an HTTP request and never parses a response before the program requests it.
func PrepareHTTPTestResponses(spec map[string]HTTPTestFixture, readBody func(string) ([]byte, error)) (HTTPTestResponses, error) {
	if len(spec) > 64 {
		return HTTPTestResponses{}, fmt.Errorf("HTTP fixture limit exceeded (maximum 64 per test)")
	}
	keys := make([]string, 0, len(spec))
	for raw := range spec {
		keys = append(keys, raw)
	}
	sort.Strings(keys)
	out := HTTPTestResponses{byURL: make(map[string]httpTestResponse, len(spec))}
	total := 0
	for _, raw := range keys {
		u, err := url.Parse(raw)
		if len(raw) > 4096 || err != nil || u == nil || !strings.EqualFold(u.Scheme, "https") ||
			u.Hostname() == "" || u.User != nil || strings.Contains(raw, "#") ||
			strings.IndexFunc(raw, unicode.IsSpace) >= 0 ||
			(u.Port() != "" && u.Port() != "443") {
			return HTTPTestResponses{}, fmt.Errorf("HTTP fixture URL must be an absolute HTTPS URL without credentials or fragment, on port 443")
		}
		entry := spec[raw]
		if (entry.BodyFile != "") == entry.Timeout {
			return HTTPTestResponses{}, fmt.Errorf("HTTP fixture for %s must specify exactly one of body_file or timeout: true", httpTestURL(raw))
		}
		if entry.Timeout {
			out.byURL[raw] = httpTestResponse{timeout: true}
			continue
		}
		path := entry.BodyFile
		if !filepath.IsLocal(path) || path == "." || filepath.Clean(path) != path ||
			strings.ContainsAny(path, "\\:") || strings.IndexFunc(path, unicode.IsControl) >= 0 {
			return HTTPTestResponses{}, fmt.Errorf("unsafe HTTP fixture body path %q", path)
		}
		body, err := readBody(path)
		if err != nil {
			return HTTPTestResponses{}, fmt.Errorf("HTTP fixture body %q: %w", path, err)
		}
		total += len(body)
		if len(body) > sourceLimit || total > 16*sourceLimit {
			return HTTPTestResponses{}, fmt.Errorf("HTTP fixture bodies must be at most 1 MiB each and 16 MiB per test")
		}
		out.byURL[raw] = httpTestResponse{body: append([]byte(nil), body...)}
	}
	return out, nil
}

// httpTestURL deliberately shows no credentials, query values, or fragment.
func httpTestURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u == nil || u.Hostname() == "" || len(raw) > 4096 {
		return "the requested URL"
	}
	hasQuery := u.ForceQuery || u.RawQuery != ""
	u.User, u.RawQuery, u.Fragment, u.RawFragment, u.ForceQuery = nil, "", "", "", false
	display := u.String()
	if hasQuery {
		display += "?[query omitted]"
	}
	return fmt.Sprintf("%q", display)
}
