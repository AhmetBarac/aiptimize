package api

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"
	"testing"
)

// Text responses must be compressed for browsers that accept gzip; the CSS and
// ECharts chunk are several hundred kB each.
func TestJSONIsGzippedWhenAccepted(t *testing.T) {
	a := newTestAPI(t, nil)

	req, _ := http.NewRequest(http.MethodGet, a.server.URL+"/api/v1/meta", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	resp, err := a.client.Do(req)
	if err != nil {
		t.Fatalf("meta: %v", err)
	}
	defer resp.Body.Close()
	if resp.Header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("Content-Encoding = %q, want gzip", resp.Header.Get("Content-Encoding"))
	}
	if !strings.Contains(resp.Header.Get("Vary"), "Accept-Encoding") {
		t.Fatalf("Vary = %q, want Accept-Encoding", resp.Header.Get("Vary"))
	}
	zr, err := gzip.NewReader(resp.Body)
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	body, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !strings.Contains(string(body), "setup_required") {
		t.Fatalf("decoded body = %s", body)
	}
}

// Without the header the response stays plain, so curl and tests keep working.
func TestJSONIsPlainWithoutAcceptEncoding(t *testing.T) {
	a := newTestAPI(t, nil)

	resp, body := a.get("/api/v1/meta")
	if resp.Header.Get("Content-Encoding") != "" {
		t.Fatalf("Content-Encoding = %q, want none", resp.Header.Get("Content-Encoding"))
	}
	if !strings.Contains(string(body), "setup_required") {
		t.Fatalf("body = %s", body)
	}
}
