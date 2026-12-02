package server

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/FIXUAI/h5ai/internal/config"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setup(t *testing.T, policy Policy) (*Server, string, *bytes.Buffer) {
	t.Helper()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "hello.txt"), []byte("0123456789"), 0600)
	os.WriteFile(filepath.Join(dir, ".env"), []byte("PRIVATE"), 0600)
	os.WriteFile(filepath.Join(dir, "page.html"), []byte("<script>alert(1)</script>"), 0600)
	os.WriteFile(filepath.Join(dir, "notes.md"), []byte("<script>alert(1)</script>"), 0600)
	os.Mkdir(filepath.Join(dir, "子目录"), 0700)
	c := config.Defaults()
	c.Root = dir
	var logs bytes.Buffer
	s, e := New(c, slog.New(slog.NewJSONHandler(&logs, nil)), policy)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	return s, dir, &logs
}
func req(s *Server, method, p string, headers map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://127.0.0.1:25025"+p, nil)
	r.RemoteAddr = "198.51.100.9:1234"
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}
func TestListing(t *testing.T) {
	s, _, _ := setup(t, nil)
	w := req(s, "GET", "/api/v1/list?limit=2", nil)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var out Listing
	if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil {
		t.Fatal(e)
	}
	if out.Total != 4 || len(out.Entries) != 2 || !out.Entries[0].IsDir {
		t.Fatalf("listing: %+v", out)
	}
	if strings.Contains(w.Body.String(), ".env") {
		t.Fatal("hidden file leaked")
	}
	w = req(s, "GET", "/api/v1/list?q=hello", nil)
	json.Unmarshal(w.Body.Bytes(), &out)
	if out.Total != 1 || out.Entries[0].Name != "hello.txt" {
		t.Fatal(w.Body.String())
	}
	for _, p := range []string{"/api/v1/list?limit=501", "/api/v1/list?offset=-1", "/api/v1/list?path=/&path=/secret", "/api/v1/list?sort=bad", "/api/v1/list?path=%ZZ"} {
		if w := req(s, "GET", p, nil); w.Code != 400 {
			t.Errorf("%s: %d", p, w.Code)
		}
	}
}
func TestReadOnlyAndEscape(t *testing.T) {
	s, _, _ := setup(t, nil)
	for _, p := range []string{"/.env", "/../secret", "/%2e%2e/secret", "/%252e%252e/secret", "/a%2fb", "/_h5ai/private/options.json", "/api/v1/list?path=/../x", "/api/v1/preview?path=/.env", "/assets/../index.html"} {
		if w := req(s, "GET", p, nil); w.Code != 404 {
			t.Errorf("%s: %d", p, w.Code)
		}
	}
	for _, m := range []string{"POST", "PUT", "DELETE", "PATCH"} {
		if w := req(s, m, "/hello.txt", nil); w.Code != 405 {
			t.Error(m, w.Code)
		}
	}
	r := httptest.NewRequest("GET", "http://evil.example/hello.txt", nil)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != 421 {
		t.Fatal(w.Code)
	}
}
func TestDownloadRangeAndHeaders(t *testing.T) {
	s, _, _ := setup(t, nil)
	for _, item := range []struct {
		method, rng string
		status      int
		body        string
	}{{"GET", "", 200, "0123456789"}, {"GET", "bytes=2-4", 206, "234"}, {"GET", "bytes=100-", 416, "invalid range: failed to overlap\n"}, {"HEAD", "", 200, ""}} {
		w := req(s, item.method, "/hello.txt", map[string]string{"Range": item.rng})
		if w.Code != item.status || w.Body.String() != item.body {
			t.Errorf("%s %s: %d %q", item.method, item.rng, w.Code, w.Body.String())
		}
		if w.Header().Get("Cache-Control") != "private, no-store" {
			t.Fatal("file caching allowed")
		}
		if w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatal("missing nosniff")
		}
	}
	w := req(s, "GET", "/hello.txt", nil)
	if !strings.HasPrefix(w.Header().Get("Content-Disposition"), "attachment;") {
		t.Fatal(w.Header())
	}
	tag := w.Header().Get("ETag")
	if w = req(s, "GET", "/hello.txt", map[string]string{"If-None-Match": tag}); w.Code != 304 {
		t.Fatal(w.Code)
	}
	if w = req(s, "GET", "/hello.txt", map[string]string{"Range": "bytes=0-1,3-4"}); w.Code != 416 {
		t.Fatal(w.Code)
	}
}
func TestPreviewIsolation(t *testing.T) {
	s, dir, _ := setup(t, nil)
	for _, p := range []string{"/api/v1/preview?path=/page.html", "/api/v1/preview?path=/x.svg"} {
		if w := req(s, "GET", p, nil); w.Code != 415 && w.Code != 404 {
			t.Fatal(p, w.Code)
		}
	}
	w := req(s, "GET", "/api/v1/preview?path=/notes.md", nil)
	if w.Code != 200 || w.Header().Get("Content-Type") != "text/plain; charset=utf-8" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Fatal(w.Code, w.Header())
	}
	os.WriteFile(filepath.Join(dir, "large.txt"), make([]byte, 256*1024+1), 0600)
	if w := req(s, "GET", "/api/v1/preview?path=/large.txt", nil); w.Code != 413 {
		t.Fatal(w.Code)
	}
}

type denyHello struct{}

func (denyHello) Authorize(_ context.Context, p string) bool { return p != "/hello.txt" }
func TestAuthorizationBeforeConditionalAndPreview(t *testing.T) {
	s, _, _ := setup(t, denyHello{})
	for _, p := range []string{"/hello.txt", "/api/v1/preview?path=/hello.txt"} {
		for _, h := range []map[string]string{nil, {"Range": "bytes=0-1"}, {"If-None-Match": "*"}} {
			if w := req(s, "GET", p, h); w.Code != 404 {
				t.Fatal(p, w.Code)
			}
		}
	}
	w := req(s, "GET", "/api/v1/list", nil)
	if strings.Contains(w.Body.String(), "hello.txt") {
		t.Fatal("denied name leaked")
	}
}
func TestProxyAndLogRedaction(t *testing.T) {
	s, _, logs := setup(t, nil)
	req(s, "GET", "/hello.txt?password=TOPSECRET&token=SIGNATURE", map[string]string{"CF-Connecting-IP": "1.1.1.1", "X-Real-IP": "2.2.2.2"})
	if strings.Contains(logs.String(), "TOPSECRET") || strings.Contains(logs.String(), "SIGNATURE") || strings.Contains(logs.String(), "2.2.2.2") {
		t.Fatal(logs.String())
	}
	s.cfg.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("198.51.100.0/24")}
	req(s, "GET", "/hello.txt", map[string]string{"X-Real-IP": "2001:db8::5"})
	if !strings.Contains(logs.String(), "2001:db8::5") {
		t.Fatal(logs.String())
	}
	r := httptest.NewRequest("GET", "http://127.0.0.1:25025/", nil)
	r.RemoteAddr = "198.51.100.9:1"
	r.Header.Add("X-Real-IP", "1.1.1.1")
	r.Header.Add("X-Real-IP", "2.2.2.2")
	_, client := s.clientIP(r)
	if client != "198.51.100.9" {
		t.Fatal("trusted duplicate headers")
	}
}
func TestDirectoryLimitAndReservedNames(t *testing.T) {
	s, dir, _ := setup(t, nil)
	s.cfg.MaxEntries = 2
	if w := req(s, "GET", "/api/v1/list", nil); w.Code != 422 {
		t.Fatal(w.Code)
	}
	s.cfg.MaxEntries = 200
	os.Mkdir(filepath.Join(dir, "api"), 0700)
	os.WriteFile(filepath.Join(dir, "api", "private.txt"), []byte("PRIVATE"), 0600)
	w := req(s, "GET", "/api/v1/list", nil)
	var out Listing
	json.Unmarshal(w.Body.Bytes(), &out)
	for _, e := range out.Entries {
		if e.Name == "api" {
			t.Fatal("reserved directory listed")
		}
	}
}
func TestFrontendAndEncodedNames(t *testing.T) {
	s, dir, _ := setup(t, nil)
	os.WriteFile(filepath.Join(dir, "中文 #+100%.txt"), []byte("download me"), 0600)
	w := req(s, "GET", "/%E4%B8%AD%E6%96%87%20%23%2B100%25.txt", nil)
	if w.Code != 200 || w.Body.String() != "download me" {
		t.Fatal(w.Code, w.Body.String())
	}
	for _, p := range []string{"/", "/%E5%AD%90%E7%9B%AE%E5%BD%95/"} {
		if w := req(s, "GET", p, nil); w.Code != 200 || !strings.Contains(w.Body.String(), "<html") {
			t.Fatal(p, w.Code)
		}
	}
	if w := req(s, "GET", "/%E5%AD%90%E7%9B%AE%E5%BD%95", nil); w.Code != 308 {
		t.Fatal(w.Code)
	}
	entries, e := assets.ReadDir("assets/assets")
	if e != nil {
		t.Fatal(e)
	}
	for _, entry := range entries {
		w = req(s, "GET", "/assets/"+entry.Name(), nil)
		if w.Code != 200 || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
			t.Fatal(w.Code, w.Header())
		}
	}
}
func TestTransferLimits(t *testing.T) {
	s, _, _ := setup(t, nil)
	s.downloads = make(chan struct{}, 1)
	s.downloads <- struct{}{}
	if w := req(s, "GET", "/hello.txt", nil); w.Code != 503 {
		t.Fatal(w.Code)
	}
}
func TestStreamingAndIfRange(t *testing.T) {
	s, dir, _ := setup(t, nil)
	f, e := os.Create(filepath.Join(dir, "large.bin"))
	if e != nil {
		t.Fatal(e)
	}
	if e = f.Truncate(32 * 1024 * 1024); e != nil {
		t.Fatal(e)
	}
	f.Close()
	host := httptest.NewServer(s)
	defer host.Close()
	r, _ := http.NewRequest("GET", host.URL+"/large.bin", nil)
	r.Host = "127.0.0.1:25025"
	resp, e := host.Client().Do(r)
	if e != nil {
		t.Fatal(e)
	}
	defer resp.Body.Close()
	n, e := io.Copy(io.Discard, resp.Body)
	if e != nil || n != 32*1024*1024 {
		t.Fatal(n, e)
	}
	w := req(s, "GET", "/hello.txt", map[string]string{"Range": "bytes=1-2", "If-Range": "\"stale\""})
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}

type recordPolicy struct{ seen []string }

func (p *recordPolicy) Authorize(_ context.Context, path string) bool {
	p.seen = append(p.seen, path)
	return true
}
func TestPolicyCanonicalPaths(t *testing.T) {
	p := &recordPolicy{}
	s, _, _ := setup(t, p)
	req(s, "GET", "/hello.txt/", nil)
	if len(p.seen) != 1 || p.seen[0] != "/hello.txt" {
		t.Fatal(p.seen)
	}
}
func TestRejectRequestBodiesAndAdminPrefix(t *testing.T) {
	s, dir, _ := setup(t, nil)
	r := httptest.NewRequest("GET", "http://127.0.0.1:25025/", strings.NewReader("unwanted"))
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != 400 || w.Header().Get("Connection") != "close" {
		t.Fatal(w.Code, w.Header())
	}
	os.Mkdir(filepath.Join(dir, "administration"), 0700)
	if w := req(s, "GET", "/administration/", nil); w.Code != 200 {
		t.Fatal(w.Code)
	}
}
