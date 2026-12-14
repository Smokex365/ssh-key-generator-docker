// Static file server for the built app. Standard library only.
//
// The app is built with a placeholder base path. At start-up every file is
// loaded into memory and the placeholder is replaced with BASE_PATH, so one
// image works at "/" or in any subfolder, even on a read-only filesystem.
package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path"
	"regexp"
	"runtime/debug"
	"strings"
	"syscall"
	"time"
)

const placeholder = "/__BASE_PATH__/"

var (
	validBase    = regexp.MustCompile(`^/([A-Za-z0-9_-]+/)*$`)
	inlineScript = regexp.MustCompile(`(?s)<script>(.*?)</script>`)
)

// Extensions that are rewritten and compressed. scratch has no /etc/mime.types,
// so content types are listed here too.
var textTypes = map[string]string{
	".html":        "text/html; charset=utf-8",
	".js":          "text/javascript; charset=utf-8",
	".css":         "text/css; charset=utf-8",
	".json":        "application/json",
	".webmanifest": "application/manifest+json",
	".xml":         "application/xml",
	".txt":         "text/plain; charset=utf-8",
	".svg":         "image/svg+xml",
}

var binaryTypes = map[string]string{
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".jpeg":  "image/jpeg",
	".webp":  "image/webp",
	".ico":   "image/x-icon",
	".woff":  "font/woff",
	".woff2": "font/woff2",
}

// file holds either plain or compressed bytes, never both, to save memory.
type file struct {
	data        []byte
	gzipped     bool
	etag, ctype string
}

// plain returns the uncompressed content.
func (f *file) plain() ([]byte, error) {
	if !f.gzipped {
		return f.data, nil
	}
	zr, err := gzip.NewReader(bytes.NewReader(f.data))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(zr)
}

type site struct {
	base, csp string
	files     map[string]*file
}

// normalizeBase accepts "", "/", "ssh", "/ssh" and "/ssh/" style values.
func normalizeBase(v string) (string, error) {
	base := "/"
	if t := strings.Trim(v, "/"); t != "" {
		base = "/" + t + "/"
	}
	if !validBase.MatchString(base) || strings.Contains(base, "__BASE_PATH__") {
		return "", fmt.Errorf("invalid BASE_PATH %q: use letters, digits, - and _, for example /ssh/", v)
	}
	return base, nil
}

func load(root fs.FS, base string) (*site, error) {
	s := &site{base: base, files: map[string]*file{}}
	// The service worker holds the path inside a regular expression, with
	// escaped slashes.
	escape := func(p string) string { return strings.ReplaceAll(p, "/", `\/`) }
	rewrite := func(b []byte) []byte {
		b = bytes.ReplaceAll(b, []byte(escape(placeholder)), []byte(escape(base)))
		return bytes.ReplaceAll(b, []byte(placeholder), []byte(base))
	}
	// Reused for every file: a new compressor each time is expensive.
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)

	err := fs.WalkDir(root, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		body, err := fs.ReadFile(root, name)
		if err != nil {
			return err
		}
		ext := path.Ext(name)
		f := &file{data: body, ctype: textTypes[ext]}
		isText := f.ctype != ""
		if isText {
			if bytes.Contains(body, []byte("__BASE_PATH__")) {
				f.data = rewrite(body)
			}
			if bytes.Contains(f.data, []byte("__BASE_PATH__")) {
				return fmt.Errorf("%s: placeholder left after rewriting", name)
			}
		} else if f.ctype = binaryTypes[ext]; f.ctype == "" {
			f.ctype = "application/octet-stream"
		}
		sum := sha256.Sum256(f.data)
		f.etag = base64.RawURLEncoding.EncodeToString(sum[:12])
		if isText {
			buf.Reset()
			zw.Reset(&buf)
			if _, err := zw.Write(f.data); err != nil {
				return err
			}
			if err := zw.Close(); err != nil {
				return err
			}
			if buf.Len() < len(f.data) {
				f.data, f.gzipped = bytes.Clone(buf.Bytes()), true
			}
		}
		s.files[name] = f
		return nil
	})
	if err != nil {
		return nil, err
	}

	index, ok := s.files["index.html"]
	if !ok || s.files["404.html"] == nil {
		return nil, errors.New("index.html or 404.html is missing")
	}
	page, err := index.plain()
	if err != nil {
		return nil, err
	}
	scripts := "'self'"
	for _, m := range inlineScript.FindAllSubmatch(page, -1) {
		sum := sha256.Sum256(m[1])
		scripts += " 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	}
	s.csp = strings.Join([]string{
		"default-src 'none'",
		"script-src " + scripts,
		"style-src 'self' 'unsafe-inline'",
		"img-src 'self' data:",
		"font-src 'self'",
		"connect-src 'self'",
		"worker-src 'self'",
		"manifest-src 'self'",
		"base-uri 'none'",
		"form-action 'none'",
		"frame-ancestors 'none'",
	}, "; ")
	return s, nil
}

func (s *site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", s.csp)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Permissions-Policy", "camera=(), geolocation=(), microphone=(), payment=(), usb=()")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Cache-Control", "no-cache")

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		h.Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// "/ssh" -> "/ssh/"
	if s.base != "/" && r.URL.Path == strings.TrimSuffix(s.base, "/") {
		redirect(w, r, s.base)
		return
	}

	name, inside := strings.CutPrefix(r.URL.Path, s.base)
	if inside {
		if name == "" || strings.HasSuffix(name, "/") {
			name += "index.html"
		}
		if f := s.files[name]; f != nil {
			serve(w, r, name, f)
			return
		}
		// Directory without its trailing slash. Only known directories are
		// redirected, so this cannot send visitors to another host.
		if s.files[name+"/index.html"] != nil {
			redirect(w, r, s.base+name+"/")
			return
		}
	}

	f := s.files["404.html"]
	body, err := f.plain()
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h.Set("Content-Type", f.ctype)
	w.WriteHeader(http.StatusNotFound)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}

func redirect(w http.ResponseWriter, r *http.Request, to string) {
	if r.URL.RawQuery != "" {
		to += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, to, http.StatusPermanentRedirect)
}

func serve(w http.ResponseWriter, r *http.Request, name string, f *file) {
	h := w.Header()
	h.Set("Content-Type", f.ctype)
	body, etag := f.data, f.etag
	if f.gzipped {
		h.Set("Vary", "Accept-Encoding")
		if acceptsGzip(r) {
			h.Set("Content-Encoding", "gzip")
			etag += "-gz"
		} else {
			var err error
			if body, err = f.plain(); err != nil {
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}
		}
	}
	h.Set("ETag", `"`+etag+`"`)
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
}

func acceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		coding, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if coding == "gzip" {
			return strings.ReplaceAll(params, " ", "") != "q=0"
		}
	}
	return false
}

func main() {
	base, err := normalizeBase(os.Getenv("BASE_PATH"))
	if err != nil {
		log.Fatal(err)
	}
	s, err := load(os.DirFS("/site"), base)
	if err != nil {
		log.Fatal(err)
	}
	// Return the memory used while loading to the system.
	debug.FreeOSMemory()

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           s,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()

	log.Printf("serving %d files at %s on port 8080", len(s.files), base)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	<-done
}
