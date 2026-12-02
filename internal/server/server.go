package server

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"path"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/FIXUAI/h5ai/internal/config"
	"github.com/FIXUAI/h5ai/internal/safefs"
)

//go:embed assets/* assets/assets/*
var assets embed.FS

type Policy interface {
	Authorize(context.Context, string) bool
}
type PublicReadOnly struct{}

func (PublicReadOnly) Authorize(context.Context, string) bool { return true }

type Server struct {
	cfg       config.Config
	root      *safefs.Root
	log       *slog.Logger
	policy    Policy
	requests  chan struct{}
	downloads chan struct{}
}

func New(cfg config.Config, logger *slog.Logger, policy Policy) (*Server, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	root, err := safefs.New(cfg.Root)
	if err != nil {
		return nil, err
	}
	if logger == nil {
		logger = slog.New(slog.NewJSONHandler(io.Discard, nil))
	}
	if policy == nil {
		policy = PublicReadOnly{}
	}
	return &Server{cfg: cfg, root: root, log: logger, policy: policy, requests: make(chan struct{}, min(cfg.MaxConnections, 16)), downloads: make(chan struct{}, cfg.MaxDownloads)}, nil
}
func (s *Server) Close() error { return s.root.Close() }

type response struct {
	http.ResponseWriter
	status int
	bytes  int64
}

func (w *response) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	if w.Header().Get("Cache-Control") == "" {
		w.Header().Set("Cache-Control", "private, no-store")
	}
	_ = http.NewResponseController(w.ResponseWriter).SetWriteDeadline(time.Now().Add(60 * time.Second))
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
func (w *response) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	_ = http.NewResponseController(w.ResponseWriter).SetWriteDeadline(time.Now().Add(60 * time.Second))
	n, e := w.ResponseWriter.Write(b)
	w.bytes += int64(n)
	return n, e
}
func (w *response) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (s *Server) ServeHTTP(writer http.ResponseWriter, r *http.Request) {
	started := time.Now()
	w := &response{ResponseWriter: writer}
	defer http.NewResponseController(writer).SetWriteDeadline(time.Time{})
	var id [12]byte
	_, _ = rand.Read(id[:])
	requestID := hex.EncodeToString(id[:])
	h := w.Header()
	h.Set("X-Request-ID", requestID)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "same-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; media-src 'self'; connect-src 'self'; font-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'; object-src 'none'")
	h.Set("Cache-Control", "private, no-store")
	defer func() {
		if w.status == 0 {
			w.status = 200
		}
		peer, client := s.clientIP(r)
		// The query is intentionally excluded; it may contain passwords or signed URLs.
		s.log.Info("access", "time_utc", started.UTC().Format(time.RFC3339Nano), "request_id", requestID, "method", r.Method, "path", bounded(r.URL.Path, 512), "status", w.status, "bytes_sent", w.bytes, "duration_ms", time.Since(started).Milliseconds(), "peer_ip", peer, "client_ip", client)
	}()
	if !s.validHost(r.Host) {
		http.Error(w, "invalid host", http.StatusMisdirectedRequest)
		return
	}
	if len(r.URL.RequestURI()) > 8192 {
		http.Error(w, "request URI too long", http.StatusRequestURITooLong)
		return
	}
	if r.ContentLength > 0 || len(r.TransferEncoding) > 0 {
		h.Set("Connection", "close")
		http.Error(w, "request bodies are not accepted by the read-only service", http.StatusBadRequest)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		h.Set("Allow", "GET, HEAD")
		http.Error(w, "read-only service", http.StatusMethodNotAllowed)
		return
	}
	select {
	case s.requests <- struct{}{}:
		defer func() { <-s.requests }()
	default:
		h.Set("Retry-After", "2")
		http.Error(w, "busy", 503)
		return
	}
	escaped := strings.ToLower(r.URL.EscapedPath())
	if strings.Contains(escaped, "%2f") || strings.Contains(escaped, "%5c") {
		http.NotFound(w, r)
		return
	}
	switch {
	case r.URL.Path == "/healthz":
		h.Set("Content-Type", "text/plain; charset=utf-8")
		if r.Method != "HEAD" {
			io.WriteString(w, "ok\n")
		}
	case r.URL.Path == "/api/v1/list":
		s.list(w, r)
	case r.URL.Path == "/api/v1/preview":
		s.preview(w, r)
	case strings.HasPrefix(r.URL.Path, "/assets/"):
		s.asset(w, r)
	case strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/admin" || strings.HasPrefix(r.URL.Path, "/admin/"):
		http.NotFound(w, r)
	default:
		s.browse(w, r)
	}
}
func bounded(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for !utf8.ValidString(s[:n]) {
		n--
	}
	return s[:n]
}
func (s *Server) validHost(host string) bool {
	if s.cfg.Origin != "" {
		u, _ := url.Parse(s.cfg.Origin)
		return strings.EqualFold(host, u.Host)
	}
	listenHost, port, _ := net.SplitHostPort(s.cfg.Listen)
	return host == net.JoinHostPort(listenHost, port) || host == net.JoinHostPort("localhost", port)
}
func (s *Server) clientIP(r *http.Request) (string, string) {
	peer, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		peer = r.RemoteAddr
	}
	address, err := netip.ParseAddr(peer)
	if err != nil {
		return peer, peer
	}
	address = address.Unmap()
	trusted := false
	for _, prefix := range s.cfg.TrustedProxies {
		if prefix.Contains(address) {
			trusted = true
			break
		}
	}
	if trusted && len(r.Header.Values(s.cfg.IPHeader)) == 1 {
		if visitor, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get(s.cfg.IPHeader))); err == nil && visitor.Zone() == "" && !visitor.IsUnspecified() && !visitor.IsMulticast() {
			return address.String(), visitor.Unmap().String()
		}
	}
	return address.String(), address.String()
}

type Entry struct {
	Name     string    `json:"name"`
	Path     string    `json:"path"`
	IsDir    bool      `json:"isDir"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
}
type Listing struct {
	Path    string  `json:"path"`
	Entries []Entry `json:"entries"`
	Total   int     `json:"total"`
	Offset  int     `json:"offset"`
	Limit   int     `json:"limit"`
	Title   string  `json:"title"`
}

func (s *Server) authorized(r *http.Request, p string) bool {
	rel, err := safefs.Relative(p)
	if err != nil {
		return false
	}
	canonical := "/"
	if rel != "." {
		canonical += rel
	}
	if runtime.GOOS == "windows" {
		canonical = strings.ToLower(canonical)
	}
	return s.policy.Authorize(r.Context(), canonical)
}
func singleQuery(r *http.Request, name, defaultValue string) (string, bool) {
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return "", false
	}
	v, ok := values[name]
	if !ok {
		return defaultValue, true
	}
	if len(v) != 1 {
		return "", false
	}
	return v[0], true
}
func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	p, ok := singleQuery(r, "path", "/")
	if !ok {
		http.Error(w, "invalid query", 400)
		return
	}
	if _, err := safefs.Relative(p); err != nil || !s.authorized(r, p) {
		http.NotFound(w, r)
		return
	}
	dir, info, err := s.root.Open(p)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer dir.Close()
	if !info.IsDir() {
		http.NotFound(w, r)
		return
	}
	limit, offset := 200, 0
	for _, item := range []struct {
		name  string
		value *int
		max   int
	}{{"limit", &limit, 500}, {"offset", &offset, s.cfg.MaxEntries}} {
		raw, ok := singleQuery(r, item.name, strconv.Itoa(*item.value))
		if !ok {
			http.Error(w, "invalid pagination", 400)
			return
		}
		number, e := strconv.Atoi(raw)
		if e != nil || number < 0 || number > item.max || item.name == "limit" && number == 0 {
			http.Error(w, "invalid pagination", 400)
			return
		}
		*item.value = number
	}
	sortBy, ok := singleQuery(r, "sort", "name")
	if !ok || sortBy != "name" && sortBy != "size" && sortBy != "modified" {
		http.Error(w, "invalid sort", 400)
		return
	}
	order, ok := singleQuery(r, "order", "asc")
	if !ok || order != "asc" && order != "desc" {
		http.Error(w, "invalid order", 400)
		return
	}
	filter, ok := singleQuery(r, "q", "")
	if !ok || len(filter) > 200 {
		http.Error(w, "invalid filter", 400)
		return
	}
	filter = strings.ToLower(filter)
	entries := []Entry{}
	scanned := 0
	for {
		select {
		case <-r.Context().Done():
			return
		default:
		}
		batch, readErr := dir.ReadDir(128)
		for _, candidate := range batch {
			scanned++
			if scanned > s.cfg.MaxEntries {
				http.Error(w, "directory exceeds configured entry limit; split it into subdirectories", http.StatusUnprocessableEntity)
				return
			}
			if !safefs.SafeName(candidate.Name()) || !strings.Contains(strings.ToLower(candidate.Name()), filter) {
				continue
			}
			child := strings.TrimSuffix(p, "/") + "/" + candidate.Name()
			if !s.authorized(r, child) {
				continue
			}
			file, fi, err := s.root.Open(child)
			if err != nil {
				continue
			}
			file.Close()
			entries = append(entries, Entry{Name: candidate.Name(), Path: child, IsDir: fi.IsDir(), Size: fi.Size(), Modified: fi.ModTime().UTC()})
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			http.Error(w, "cannot list directory", 500)
			return
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if a.IsDir != b.IsDir {
			return a.IsDir
		}
		cmp := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		if sortBy == "size" && a.Size != b.Size {
			if a.Size < b.Size {
				cmp = -1
			} else {
				cmp = 1
			}
		}
		if sortBy == "modified" && !a.Modified.Equal(b.Modified) {
			if a.Modified.Before(b.Modified) {
				cmp = -1
			} else {
				cmp = 1
			}
		}
		if cmp == 0 {
			cmp = strings.Compare(a.Name, b.Name)
		}
		if order == "desc" {
			return cmp > 0
		}
		return cmp < 0
	})
	total := len(entries)
	start := min(offset, total)
	end := min(start+limit, total)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != "HEAD" {
		json.NewEncoder(w).Encode(Listing{Path: p, Entries: entries[start:end], Total: total, Offset: offset, Limit: limit, Title: s.cfg.Title})
	}
}
func (s *Server) browse(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if _, err := safefs.Relative(p); err != nil || !s.authorized(r, p) {
		http.NotFound(w, r)
		return
	}
	file, info, err := s.root.Open(p)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	if info.IsDir() {
		if !strings.HasSuffix(p, "/") {
			u := *r.URL
			u.Path += "/"
			u.RawPath = ""
			http.Redirect(w, r, u.String(), http.StatusPermanentRedirect)
			return
		}
		b, err := assets.ReadFile("assets/index.html")
		if err != nil {
			http.Error(w, "frontend not built", 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.Method != "HEAD" {
			w.Write(b)
		}
		return
	}
	s.sendFile(w, r, file, info, false)
}
func (s *Server) asset(w http.ResponseWriter, r *http.Request) {
	if path.Clean(r.URL.Path) != r.URL.Path || strings.Contains(r.URL.Path, "\\") || strings.Count(r.URL.Path, "/") != 2 {
		http.NotFound(w, r)
		return
	}
	b, err := assets.ReadFile("assets" + r.URL.Path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	typ := mime.TypeByExtension(path.Ext(r.URL.Path))
	if typ == "" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", typ)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	if r.Method != "HEAD" {
		w.Write(b)
	}
}
func (s *Server) preview(w http.ResponseWriter, r *http.Request) {
	p, ok := singleQuery(r, "path", "")
	if !ok {
		http.Error(w, "invalid path", 400)
		return
	}
	if _, err := safefs.Relative(p); err != nil || !s.authorized(r, p) {
		http.NotFound(w, r)
		return
	}
	file, info, err := s.root.Open(p)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	if info.IsDir() {
		http.NotFound(w, r)
		return
	}
	ext := strings.ToLower(path.Ext(p))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".avif", ".mp3", ".ogg", ".wav", ".mp4", ".webm":
		s.sendFile(w, r, file, info, true)
	case ".txt", ".md", ".csv", ".json", ".log", ".yaml", ".yml", ".go", ".py", ".js", ".ts", ".css":
		if info.Size() > 256*1024 {
			http.Error(w, "text preview is limited to 256 KiB", 413)
			return
		}
		b, e := io.ReadAll(io.LimitReader(file, 256*1024+1))
		if e != nil {
			http.Error(w, "preview unavailable", 500)
			return
		}
		if len(b) > 256*1024 || !utf8.Valid(b) {
			http.Error(w, "not a supported text file", 415)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
		if r.Method != "HEAD" {
			w.Write(b)
		}
	default:
		http.Error(w, "preview not supported; download the file", 415)
	}
}

type deadlineWriter struct {
	http.ResponseWriter
	control *http.ResponseController
}

func (w deadlineWriter) Write(b []byte) (int, error) {
	_ = w.control.SetWriteDeadline(time.Now().Add(60 * time.Second))
	return w.ResponseWriter.Write(b)
}
func (w deadlineWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (s *Server) sendFile(w http.ResponseWriter, r *http.Request, file io.ReadSeeker, info fs.FileInfo, inline bool) {
	select {
	case s.downloads <- struct{}{}:
		defer func() { <-s.downloads }()
	default:
		w.Header().Set("Retry-After", "2")
		http.Error(w, "download limit reached", 503)
		return
	}
	if ranges := r.Header.Values("Range"); len(ranges) > 1 || len(ranges) == 1 && (len(ranges[0]) > 128 || strings.Contains(ranges[0], ",")) {
		http.Error(w, "only a single byte range is supported", 416)
		return
	}
	kind := "attachment"
	typ := "application/octet-stream"
	if inline {
		kind = "inline"
		typ = mime.TypeByExtension(strings.ToLower(path.Ext(info.Name())))
	}
	w.Header().Set("Content-Type", typ)
	w.Header().Set("Content-Disposition", mime.FormatMediaType(kind, map[string]string{"filename": info.Name()}))
	w.Header().Set("ETag", fmt.Sprintf(`W/"%x-%x"`, info.Size(), info.ModTime().UnixNano()))
	control := http.NewResponseController(w)
	defer control.SetWriteDeadline(time.Time{})
	http.ServeContent(deadlineWriter{ResponseWriter: w, control: control}, r, info.Name(), info.ModTime(), file)
}
