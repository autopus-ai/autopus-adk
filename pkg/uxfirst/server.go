package uxfirst

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"os"
	"path"
	"strings"
	"time"
)

//go:embed overlay.js
var overlayJS []byte

// overlayBase is the URL prefix the server keeps for itself.
const overlayBase = "/__ux/"

// maxBody bounds a POST body.
const maxBody = 64 << 10

// Server serves one record's prototype with the annotation overlay. It
// binds 127.0.0.1 only and accepts writes only from its own page.
type Server struct {
	root, id string
	token    string
	port     int
	now      func() time.Time
	events   chan string
}

// Listen binds 127.0.0.1 on the given port (0 picks a random one).
func Listen(root, id string, port int) (*Server, net.Listener, error) {
	if _, err := Load(root, id); err != nil {
		return nil, nil, err
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return nil, nil, err
	}
	var tok [24]byte
	if _, err := rand.Read(tok[:]); err != nil {
		_ = ln.Close()
		return nil, nil, err
	}
	s := &Server{events: make(chan string, 1), root: root, id: id, token: hex.EncodeToString(tok[:]), port: ln.Addr().(*net.TCPAddr).Port, now: time.Now}
	record(root, event(KindPrototype, id, id, s.now()))
	return s, ln, nil
}

// URL is the page a person opens.
func (s *Server) URL() string { return fmt.Sprintf("http://127.0.0.1:%d/", s.port) }

// localHost reports whether a Host or Origin authority names this server
// on the loopback interface; anything else is another site or a DNS
// rebinding attempt.
func (s *Server) localHost(host string) bool {
	return host == fmt.Sprintf("127.0.0.1:%d", s.port) || host == fmt.Sprintf("localhost:%d", s.port)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	// Another site must not frame the page and trick a click on Approve.
	w.Header().Set("X-Frame-Options", "DENY")
	// The prototype is agent-authored. Only the review overlay may run
	// scripts in this origin or it could submit its own approval.
	nonce := rand.Text()
	w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'; base-uri 'none'; object-src 'none'; frame-src 'none'; worker-src 'none'; script-src 'nonce-"+nonce+"'")
	if !s.localHost(r.Host) {
		http.Error(w, "forbidden host", http.StatusForbidden)
		return
	}
	if r.Method == http.MethodPost {
		if !s.trusted(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
	} else if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	switch {
	case r.URL.Path == overlayBase+"overlay.js" && r.Method != http.MethodPost:
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write(overlayJS)
	case r.URL.Path == overlayBase+"notes":
		s.notes(w, r)
	case r.URL.Path == overlayBase+"approve" && r.Method == http.MethodPost:
		s.approve(w, r)
	case r.URL.Path == overlayBase+"status" && r.Method == http.MethodGet:
		rec, err := Load(s.root, s.id)
		if err != nil {
			http.Error(w, "record unavailable", http.StatusConflict)
			return
		}
		writeJSONResponse(w, http.StatusOK, statusOf(s.root, rec, ReadProto(s.root, s.id)))
	case strings.HasPrefix(r.URL.Path, overlayBase) || r.Method == http.MethodPost:
		http.NotFound(w, r)
	default:
		s.static(w, r, nonce)
	}
}

// trusted checks a POST: same-origin Origin, JSON body, and the page token.
func (s *Server) trusted(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if !strings.HasPrefix(origin, "http://") || !s.localHost(strings.TrimPrefix(origin, "http://")) {
		return false
	}
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
		return false
	}
	got := r.Header.Get("X-UX-Token")
	return subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) == 1
}

func (s *Server) notes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		open, err := OpenNotes(s.root, s.id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSONResponse(w, http.StatusOK, map[string]any{"notes": nonNil(open)})
		return
	}
	var n Note
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	if err := dec.Decode(&n); err != nil {
		http.Error(w, "bad note", http.StatusBadRequest)
		return
	}
	saved, err := AddNote(s.root, s.id, Note{Page: n.Page, Selector: n.Selector, Snippet: n.Snippet, Text: n.Text}, s.now())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSONResponse(w, http.StatusCreated, saved)
	s.notify("note")
}

// Events signals a saved note or approval. The durable record is authoritative.
func (s *Server) Events() <-chan string { return s.events }

func (s *Server) notify(event string) {
	select {
	case s.events <- event:
	default:
	}
}

func (s *Server) approve(w http.ResponseWriter, r *http.Request) {
	var target struct {
		Review string `json:"review"`
		Page   string `json:"page"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&target); err != nil {
		http.Error(w, "bad review", http.StatusBadRequest)
		return
	}
	a, err := ApproveReview(s.root, s.id, "browser", s.now(), target.Review, target.Page)
	if err != nil {
		writeJSONResponse(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSONResponse(w, http.StatusOK, map[string]any{"approved": true, "files": len(a.Files), "choice": a.Choice})
	s.notify("approved")
}

// static serves regular files under proto/ through an os.Root, so neither
// ".." nor a symlink reaches outside it; HTML gets the overlay injected.
func (s *Server) static(w http.ResponseWriter, r *http.Request, nonce string) {
	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name == "" {
		name = "index.html"
	}
	pr, err := os.OpenRoot(s.root)
	if err != nil {
		http.Error(w, "unavailable", http.StatusInternalServerError)
		return
	}
	defer func() { _ = pr.Close() }()
	// Every component down to proto/ must be a real directory: os.Root
	// follows links inside the project, and a linked proto/ would serve it all.
	if err := realDir(pr, rel(s.id, protoDir)); err != nil {
		http.NotFound(w, r)
		return
	}
	proto, err := pr.OpenRoot(rel(s.id, protoDir))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = proto.Close() }()
	if dir := path.Dir(name); dir != "." && realDir(proto, dir) != nil {
		http.NotFound(w, r)
		return
	}
	if info, err := proto.Lstat(name); err == nil && info.IsDir() {
		if !strings.HasSuffix(r.URL.Path, "/") {
			// Relative links in the page resolve against the directory.
			http.Redirect(w, r, "/"+name+"/", http.StatusMovedPermanently)
			return
		}
		name = path.Join(name, "index.html")
	}
	info, err := proto.Lstat(name)
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	data, err := proto.ReadFile(name)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		http.Error(w, "unreadable", http.StatusInternalServerError)
		return
	}
	ctype := mime.TypeByExtension(path.Ext(name))
	if ctype == "" {
		ctype = "application/octet-stream"
	}
	if isHTML(name) {
		ctype = "text/html; charset=utf-8"
		data = s.inject(data, name, nonce)
	}
	w.Header().Set("Content-Type", ctype)
	_, _ = w.Write(data)
}

// inject adds the overlay script to an HTML response, before the last
// </body> or at the end; the file on disk is never changed.
func (s *Server) inject(page []byte, name, nonce string) []byte {
	rec, err := Load(s.root, s.id)
	p := ReadProto(s.root, s.id)
	st := statusOf(s.root, rec, p)
	// Refuse approval if the HTML changed between the read and hashing the bundle.
	if err != nil || p.Files[name] != fmt.Sprintf("%x", sha256.Sum256(page)) {
		st.Review = ""
	}
	tag := fmt.Sprintf(`<script src="%soverlay.js" data-ux-token="%s" data-ux-page="%s" data-ux-review="%s" data-ux-choice="%s" data-ux-screens="%s" data-ux-state="%s" nonce="%s" defer></script>`,
		overlayBase, s.token, htmlAttr(name), st.Review, htmlAttr(st.Choice), htmlAttr(strings.Join(st.Screens, ", ")), st.State, nonce)
	lower := bytes.ToLower(page)
	if i := bytes.LastIndex(lower, []byte("</body>")); i >= 0 {
		return append(append(append([]byte{}, page[:i]...), tag...), page[i:]...)
	}
	return append(append([]byte{}, page...), tag...)
}

func htmlAttr(s string) string {
	return strings.NewReplacer("&", "&amp;", `"`, "&quot;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func nonNil(notes []Note) []Note {
	if notes == nil {
		return []Note{}
	}
	return notes
}

func writeJSONResponse(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
