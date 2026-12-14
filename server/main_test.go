package main

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func testSite(t *testing.T, base string) *site {
	t.Helper()
	page := `<script>theme()</script><a href="/__BASE_PATH__/about/">` + strings.Repeat("x", 500)
	s, err := load(fstest.MapFS{
		"index.html":       {Data: []byte(page)},
		"404.html":         {Data: []byte("missing")},
		"about/index.html": {Data: []byte("about")},
		"sw.js":            {Data: []byte(`[/^\/__BASE_PATH__\/$/]`)},
		"a.png":            {Data: []byte("/__BASE_PATH__/")},
	}, base)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func get(s *site, method, url, encoding string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, url, nil)
	r.Header.Set("Accept-Encoding", encoding)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func content(t *testing.T, s *site, name string) string {
	t.Helper()
	b, err := s.files[name].plain()
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestNormalizeBase(t *testing.T) {
	for in, want := range map[string]string{"": "/", "/": "/", "ssh": "/ssh/", "/ssh": "/ssh/", "/a/b/": "/a/b/"} {
		if got, err := normalizeBase(in); err != nil || got != want {
			t.Errorf("%q: got %q, %v", in, got, err)
		}
	}
	for _, in := range []string{"/a b/", "/../", "/x\"y/", "//evil.com//x", "/__BASE_PATH__/"} {
		if got, err := normalizeBase(in); err == nil {
			t.Errorf("%q: accepted as %q", in, got)
		}
	}
}

func TestRewrite(t *testing.T) {
	for base, want := range map[string]string{"/": `[/^\/$/]`, "/a/b/": `[/^\/a\/b\/$/]`} {
		s := testSite(t, base)
		if got := content(t, s, "sw.js"); got != want {
			t.Errorf("%s: sw.js = %s", base, got)
		}
		if !strings.Contains(content(t, s, "index.html"), `href="`+base+`about/"`) {
			t.Errorf("%s: link not rewritten", base)
		}
		if content(t, s, "a.png") != "/__BASE_PATH__/" {
			t.Errorf("%s: binary file changed", base)
		}
		if !strings.Contains(s.csp, "script-src 'self' 'sha256-") {
			t.Errorf("%s: no script hash in %s", base, s.csp)
		}
	}
}

func TestRouting(t *testing.T) {
	s := testSite(t, "/ssh/")
	for _, c := range []struct {
		method, url string
		status      int
		location    string
	}{
		{"GET", "/ssh/", 200, ""},
		{"HEAD", "/ssh/about/", 200, ""},
		{"GET", "/ssh", 308, "/ssh/"},
		{"GET", "/ssh/about?q=1", 308, "/ssh/about/?q=1"},
		{"GET", "/", 404, ""},
		{"GET", "/about/", 404, ""},
		{"GET", "/ssh/../etc/passwd", 404, ""},
		{"GET", "/ssh//evil.com", 404, ""},
		{"POST", "/ssh/", 405, ""},
	} {
		w := get(s, c.method, c.url, "")
		if w.Code != c.status || w.Header().Get("Location") != c.location {
			t.Errorf("%s %s: %d %q", c.method, c.url, w.Code, w.Header().Get("Location"))
		}
		if w.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s %s: no CSP", c.method, c.url)
		}
	}
}

func TestGzipAndETag(t *testing.T) {
	s := testSite(t, "/")
	w := get(s, http.MethodGet, "/", "br, gzip")
	if w.Header().Get("Content-Encoding") != "gzip" {
		t.Fatal("not compressed")
	}
	zr, err := gzip.NewReader(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	if body, _ := io.ReadAll(zr); string(body) != content(t, s, "index.html") {
		t.Fatal("compressed body differs")
	}
	if get(s, http.MethodGet, "/", "gzip;q=0").Header().Get("Content-Encoding") != "" {
		t.Error("q=0 ignored")
	}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("If-None-Match", get(s, http.MethodGet, "/", "").Header().Get("ETag"))
	again := httptest.NewRecorder()
	s.ServeHTTP(again, r)
	if again.Code != http.StatusNotModified {
		t.Errorf("revalidation: %d", again.Code)
	}
}
