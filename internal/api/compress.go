package api

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"
)

// gzipResponseWriter compresses text-like responses when the client accepts it.
// It forwards Flush so the SSE stream still works on the wrapped path (the
// stream itself is skipped by the middleware).
type gzipResponseWriter struct {
	http.ResponseWriter
	gz     *gzip.Writer
	active bool
	wrote  bool
}

func compressibleType(contentType string) bool {
	contentType = strings.ToLower(contentType)
	if contentType == "" {
		return false
	}
	return strings.HasPrefix(contentType, "text/") ||
		strings.Contains(contentType, "json") ||
		strings.Contains(contentType, "javascript") ||
		strings.Contains(contentType, "xml") ||
		strings.Contains(contentType, "svg")
}

func (g *gzipResponseWriter) WriteHeader(code int) {
	if g.wrote {
		return
	}
	g.wrote = true
	if code >= 200 && code < 300 && code != http.StatusNoContent && code != http.StatusNotModified &&
		g.Header().Get("Content-Encoding") == "" && compressibleType(g.Header().Get("Content-Type")) {
		g.Header().Set("Content-Encoding", "gzip")
		g.Header().Del("Content-Length")
		g.Header().Add("Vary", "Accept-Encoding")
		g.gz.Reset(g.ResponseWriter)
		g.active = true
	}
	g.ResponseWriter.WriteHeader(code)
}

func (g *gzipResponseWriter) Write(b []byte) (int, error) {
	if !g.wrote {
		g.WriteHeader(http.StatusOK)
	}
	if g.active {
		return g.gz.Write(b)
	}
	return g.ResponseWriter.Write(b)
}

func (g *gzipResponseWriter) Flush() {
	if g.active {
		_ = g.gz.Flush()
	}
	if f, ok := g.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// withGzip compresses text responses for clients that accept gzip. The event
// stream is excluded: it must stay unbuffered.
func (s *Server) withGzip(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead ||
			strings.HasPrefix(r.URL.Path, "/api/v1/stream") ||
			!strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		gz := gzip.NewWriter(io.Discard)
		gw := &gzipResponseWriter{ResponseWriter: w, gz: gz}
		defer func() { _ = gz.Close() }()
		next.ServeHTTP(gw, r)
	})
}
