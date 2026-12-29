// Package web viser guiden som HTML og leverer punkter til kortet.
package web

import (
	"bytes"
	"compress/gzip"
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/vestigiadk/fortidsminder/internal/period"
	"github.com/vestigiadk/fortidsminder/internal/store"
)

//go:embed templates static
var files embed.FS

const (
	pageSize    = 50
	maxQueryLen = 100
	maxPage     = 10000
)

type Store interface {
	Search(ctx context.Context, f store.Filter, limit, offset int) ([]store.Monument, int, error)
	Get(ctx context.Context, id int) (store.Monument, error)
	Points(ctx context.Context, f store.Filter) ([]store.Point, error)
	AllPoints(ctx context.Context) ([]byte, int64, error)
	Types(ctx context.Context) ([]store.TypeCount, error)
	Periods(ctx context.Context) (map[string]int, error)
	LastImport(ctx context.Context) (time.Time, error)
}

type server struct {
	db    Store
	pages map[string]*template.Template
}

func New(db Store) (http.Handler, error) {
	s := &server{db: db, pages: map[string]*template.Template{}}
	for _, name := range []string{"index", "monument", "about", "error"} {
		t, err := template.ParseFS(files, "templates/layout.html", "templates/results.html", "templates/"+name+".html")
		if err != nil {
			return nil, err
		}
		s.pages[name] = t
	}
	static, err := fs.Sub(files, "static")
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	mux.Handle("GET /static/", http.StripPrefix("/static/", cache("public, max-age=3600", http.FileServerFS(static))))
	mux.HandleFunc("GET /{$}", s.index)
	mux.HandleFunc("GET /resultater", s.results)
	mux.HandleFunc("GET /punkter.geojson", s.points)
	mux.HandleFunc("GET /fortidsminde/{id}", s.monument)
	mux.HandleFunc("GET /om", s.about)
	s.registerAPI(mux)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, _ *http.Request) { s.fail(w, http.StatusNotFound, nil) })
	return secure(mux), nil
}

func cache(value string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", value)
		h.ServeHTTP(w, r)
	})
}

func secure(h http.Handler) http.Handler {
	const csp = "default-src 'self'; img-src 'self' data: blob: https://tile.openstreetmap.org; " +
		"connect-src 'self' https://tile.openstreetmap.org; worker-src 'self' blob:; style-src 'self' 'unsafe-inline'; " +
		"object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", csp)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// OpenStreetMaps tile-servere kræver, at Referer sendes med.
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		// Prototypen skal ikke i søgemaskiner. Bloker ikke også i robots.txt: så ser de ikke denne header.
		w.Header().Set("X-Robots-Tag", "noindex")
		h.ServeHTTP(w, r)
	})
}

func (s *server) render(w http.ResponseWriter, status int, page, name string, data any) {
	var buf bytes.Buffer
	if err := s.pages[page].ExecuteTemplate(&buf, name, data); err != nil {
		slog.Error("skabelon", "side", page, "fejl", err)
		http.Error(w, "Der opstod en fejl.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

func (s *server) fail(w http.ResponseWriter, status int, err error) {
	text := map[int]string{
		http.StatusNotFound:   "Siden findes ikke.",
		http.StatusBadRequest: "Søgningen kunne ikke forstås.",
	}[status]
	if text == "" {
		text = "Der opstod en fejl. Prøv igen om lidt."
		if !errors.Is(err, context.Canceled) {
			slog.Error("forespørgsel", "fejl", err)
		}
	}
	s.render(w, status, "error", "layout", map[string]any{"Title": text, "Message": text})
}

var errBadFilter = errors.New("ugyldigt filter")

// parseFilter læser et filter. Perioden hedder "periode" på siderne og "period" i API'et.
func parseFilter(q url.Values, periodKey string) (store.Filter, error) {
	f := store.Filter{Query: strings.TrimSpace(q.Get("q")), Type: q.Get("type"), Period: q.Get(periodKey)}
	for _, v := range []string{f.Query, f.Type, f.Period} {
		if len([]rune(v)) > maxQueryLen || strings.ContainsRune(v, 0) || strings.ToValidUTF8(v, "") != v {
			return f, errBadFilter
		}
	}
	if raw := q.Get("bbox"); raw != "" {
		parts := strings.Split(raw, ",")
		if len(parts) != 4 {
			return f, errBadFilter
		}
		var n [4]float64
		for i, p := range parts {
			v, err := strconv.ParseFloat(p, 64)
			if err != nil || math.IsNaN(v) || math.Abs(v) > 360 {
				return f, errBadFilter
			}
			n[i] = v
		}
		if n[0] >= n[2] || n[1] >= n[3] {
			return f, errBadFilter
		}
		f.BBox = &store.BBox{West: n[0], South: n[1], East: n[2], North: n[3]}
	}
	return f, nil
}

type resultPage struct {
	Monuments   []store.Monument
	Total       int
	First, Last int
	InView      bool
	Prev, Next  string
}

func (s *server) search(r *http.Request) (store.Filter, resultPage, error) {
	q := r.URL.Query()
	f, err := parseFilter(q, "periode")
	if err != nil {
		return f, resultPage{}, err
	}
	page := 1
	if raw := q.Get("side"); raw != "" {
		if page, err = strconv.Atoi(raw); err != nil || page < 1 || page > maxPage {
			return f, resultPage{}, errBadFilter
		}
	}
	offset := (page - 1) * pageSize
	ms, total, err := s.db.Search(r.Context(), f, pageSize, offset)
	if err != nil {
		return f, resultPage{}, err
	}
	res := resultPage{Monuments: ms, Total: total, First: offset + 1, Last: offset + len(ms), InView: f.BBox != nil}
	link := func(n int) string {
		q.Set("side", strconv.Itoa(n))
		return "/?" + q.Encode()
	}
	if page > 1 {
		res.Prev = link(page - 1)
	}
	if res.Last < total && len(ms) > 0 {
		res.Next = link(page + 1)
	}
	return f, res, nil
}

func (s *server) searchFailed(w http.ResponseWriter, err error) {
	if errors.Is(err, errBadFilter) {
		s.fail(w, http.StatusBadRequest, err)
		return
	}
	s.fail(w, http.StatusInternalServerError, err)
}

func (s *server) index(w http.ResponseWriter, r *http.Request) {
	f, res, err := s.search(r)
	if err != nil {
		s.searchFailed(w, err)
		return
	}
	types, err := s.db.Types(r.Context())
	if err != nil {
		s.fail(w, http.StatusInternalServerError, err)
		return
	}
	s.render(w, http.StatusOK, "index", "layout", map[string]any{
		"Title": "Danmarks fortidsminder", "Wide": true, "Filter": f, "Types": types, "Periods": period.All, "Results": res,
	})
}

func (s *server) results(w http.ResponseWriter, r *http.Request) {
	_, res, err := s.search(r)
	if err != nil {
		s.searchFailed(w, err)
		return
	}
	s.render(w, http.StatusOK, "index", "results", res)
}

func (s *server) points(w http.ResponseWriter, r *http.Request) {
	s.writePoints(w, r, "periode", s.fail)
}

func (s *server) writePoints(w http.ResponseWriter, r *http.Request, periodKey string, fail func(http.ResponseWriter, int, error)) {
	f, err := parseFilter(r.URL.Query(), periodKey)
	if err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	h := w.Header()
	h.Set("Vary", "Accept-Encoding")
	gzipOK := strings.Contains(r.Header.Get("Accept-Encoding"), "gzip")
	if gzipOK && f == (store.Filter{}) {
		body, id, err := s.db.AllPoints(r.Context())
		if err != nil {
			// Kortet virker stadig, bare langsommere, f.eks. før første import efter en opdatering.
			slog.Warn("gemte punkter", "fejl", err)
		} else if body != nil {
			etag := fmt.Sprintf(`"import-%d"`, id)
			h.Set("ETag", etag)
			h.Set("Cache-Control", "public, max-age=300")
			if strings.Contains(r.Header.Get("If-None-Match"), etag) {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			h.Set("Content-Type", "application/geo+json")
			h.Set("Content-Encoding", "gzip")
			h.Set("Content-Length", strconv.Itoa(len(body)))
			w.Write(body)
			return
		}
	}
	ps, err := s.db.Points(r.Context(), f)
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	body, err := store.GeoJSON(ps)
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	h.Set("Content-Type", "application/geo+json")
	h.Set("Cache-Control", "public, max-age=300")
	if !gzipOK {
		w.Write(body)
		return
	}
	h.Set("Content-Encoding", "gzip")
	gz := gzip.NewWriter(w)
	gz.Write(body)
	gz.Close()
}

func (s *server) monument(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil {
		s.fail(w, http.StatusNotFound, nil)
		return
	}
	m, err := s.db.Get(r.Context(), int(id))
	if errors.Is(err, store.ErrNotFound) {
		s.fail(w, http.StatusNotFound, nil)
		return
	}
	if err != nil {
		s.fail(w, http.StatusInternalServerError, err)
		return
	}
	s.render(w, http.StatusOK, "monument", "layout", map[string]any{"Title": m.Name + " – " + m.Type, "M": m})
}

func (s *server) about(w http.ResponseWriter, r *http.Request) {
	t, err := s.db.LastImport(r.Context())
	if err != nil {
		s.fail(w, http.StatusInternalServerError, err)
		return
	}
	date := ""
	if !t.IsZero() {
		date = t.UTC().Format("02.01.2006")
	}
	s.render(w, http.StatusOK, "about", "layout", map[string]any{"Title": "Om guiden", "Updated": date})
}
