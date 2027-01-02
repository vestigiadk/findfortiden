package web

import (
	"compress/gzip"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/vestigiadk/findfortiden/internal/kind"
	"github.com/vestigiadk/findfortiden/internal/store"
)

var errBadFilter = errors.New("ugyldigt filter")

func parseFilter(q url.Values) (store.Filter, error) {
	empty := func(v string) bool { return v == "" }
	f := store.Filter{Query: strings.TrimSpace(q.Get("q")), Periods: slices.DeleteFunc(slices.Clone(q["period"]), empty)}
	types := slices.DeleteFunc(slices.Clone(q["type"]), empty)
	if len(f.Periods) > maxPeriods || len(types) > maxTypes {
		return f, errBadFilter
	}
	for _, v := range slices.Concat([]string{f.Query}, types, f.Periods) {
		if len([]rune(v)) > maxQueryLen || strings.ContainsRune(v, 0) || strings.ToValidUTF8(v, "") != v {
			return f, errBadFilter
		}
	}
	f.Types, f.NotOther = kind.Expand(types)
	switch q.Get("worthVisiting") {
	case "", "false":
	case "true":
		f.WorthVisiting = true
	default:
		return f, errBadFilter
	}
	switch f.Register = q.Get("register"); f.Register {
	case "", store.Monuments, store.Buildings, store.Churches:
	default:
		return f, errBadFilter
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

func (s *server) apiPoints(w http.ResponseWriter, r *http.Request) {
	f, err := parseFilter(r.URL.Query())
	if err != nil {
		apiFail(w, http.StatusBadRequest, err)
		return
	}
	h := w.Header()
	h.Set("Vary", "Accept-Encoding")
	gzipOK := strings.Contains(r.Header.Get("Accept-Encoding"), "gzip")
	if gzipOK && f.IsZero() {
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
		apiFail(w, http.StatusInternalServerError, err)
		return
	}
	body, err := store.GeoJSON(ps)
	if err != nil {
		apiFail(w, http.StatusInternalServerError, err)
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
