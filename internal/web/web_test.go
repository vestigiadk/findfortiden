package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/vestigiadk/fortidsminder/internal/store"
)

type fake struct {
	all    []byte
	err    error
	allErr error
	filter store.Filter
}

var one = store.Monument{ID: 1, Name: "<b>Kraghøi</b>", Type: "Rundhøj", Dating: "Neolitikum", Period: "Stenalder", SourceURL: "https://kulturarv.slks.dk/lokaliteter/1", Lon: 8.55, Lat: 56.88}

func (f *fake) Search(_ context.Context, fl store.Filter, _, offset int) ([]store.Monument, int, error) {
	f.filter = fl
	if offset > 0 {
		return nil, 120, f.err
	}
	return []store.Monument{one}, 120, f.err
}
func (f *fake) Get(_ context.Context, id int) (store.Monument, error) {
	if id != 1 {
		return store.Monument{}, store.ErrNotFound
	}
	return one, f.err
}
func (f *fake) Points(context.Context, store.Filter) ([]store.Point, error) {
	return []store.Point{{ID: 1, Name: one.Name, Lon: 8.123456789, Lat: 56}}, f.err
}
func (f *fake) Periods(context.Context) (map[string]int, error) {
	return map[string]int{"Middelalder": 2, "Stenalder": 1}, f.err
}
func (f *fake) AllPoints(context.Context) ([]byte, int64, error) { return f.all, 7, f.allErr }
func (f *fake) Types(context.Context) ([]store.TypeCount, error) {
	return []store.TypeCount{{Name: "Rundhøj", Count: 1}}, f.err
}
func (f *fake) LastImport(context.Context) (time.Time, error) { return time.Time{}, f.err }

func get(t *testing.T, db Store, path string) *httptest.ResponseRecorder {
	t.Helper()
	h, err := New(db)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestStatus(t *testing.T) {
	for path, want := range map[string]int{
		"/": 200, "/om": 200, "/healthz": 200, "/fortidsminde/1": 200, "/static/explore.js": 200,
		"/resultater?bbox=8,54,13,58": 200, "/?side=2": 200,
		"/fortidsminde/2": 404, "/fortidsminde/x": 404, "/fortidsminde/99999999999": 404, "/findes-ikke": 404,
		"/resultater?bbox=1,2,3": 400, "/resultater?bbox=NaN,1,2,3": 400, "/resultater?bbox=9,54,8,58": 400,
		"/?side=0": 400, "/?side=x": 400, "/?q=%00": 400, "/?q=%ff": 400, "/?q=" + strings.Repeat("a", 101): 400,
	} {
		if w := get(t, &fake{}, path); w.Code != want {
			t.Errorf("%s: fik %d, ventede %d", path, w.Code, want)
		} else if got := w.Header().Get("X-Robots-Tag"); got != "noindex" {
			t.Errorf("%s: X-Robots-Tag er %q", path, got)
		}
	}
}

func TestDatabaseErrorIsHidden(t *testing.T) {
	db := &fake{err: errors.New("hemmelig detalje")}
	for _, path := range []string{"/", "/resultater", "/punkter.geojson", "/fortidsminde/1", "/om"} {
		w := get(t, db, path)
		if w.Code != 500 || strings.Contains(w.Body.String(), "hemmelig") {
			t.Errorf("%s: status %d: %s", path, w.Code, w.Body)
		}
	}
	if w := get(t, db, "/healthz"); w.Code != 200 {
		t.Errorf("/healthz må ikke afhænge af databasen, fik %d", w.Code)
	}
}

func TestEscapesAndPaginates(t *testing.T) {
	db := &fake{}
	body := get(t, db, "/?q=h%C3%B8j&periode=Stenalder").Body.String()
	if strings.Contains(body, "<b>Kraghøi") {
		t.Error("navnet blev ikke escapet")
	}
	if !strings.Contains(body, "side=2") || !strings.Contains(body, "q=h%C3%B8j") {
		t.Error("næste side mangler eller har tabt søgningen")
	}
	if db.filter.Query != "høj" || db.filter.Period != "Stenalder" {
		t.Errorf("forkert filter: %+v", db.filter)
	}
}

func TestPoints(t *testing.T) {
	w := get(t, &fake{}, "/punkter.geojson")
	var fc struct {
		Features []struct {
			Geometry struct{ Coordinates []float64 }
		}
	}
	if err := json.Unmarshal(w.Body.Bytes(), &fc); err != nil || len(fc.Features) != 1 || fc.Features[0].Geometry.Coordinates[0] != 8.12346 {
		t.Fatalf("uventet svar (%v): %s", err, w.Body)
	}
}

func TestStoredPoints(t *testing.T) {
	request := func(db *fake, path, encoding, etag string) *httptest.ResponseRecorder {
		h, err := New(db)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.Header.Set("Accept-Encoding", encoding)
		r.Header.Set("If-None-Match", etag)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	db := &fake{all: []byte("gemt")}
	w := request(db, "/punkter.geojson", "gzip", "")
	if w.Code != 200 || w.Body.String() != "gemt" || w.Header().Get("Content-Encoding") != "gzip" {
		t.Errorf("gemte punkter blev ikke brugt: %d %v", w.Code, w.Header())
	}
	if w := request(db, "/punkter.geojson", "gzip", w.Header().Get("ETag")); w.Code != 304 || w.Body.Len() != 0 {
		t.Errorf("kendt ETag gav %d", w.Code)
	}
	for name, w := range map[string]*httptest.ResponseRecorder{
		"filter":    request(db, "/punkter.geojson?q=x", "gzip", ""),
		"uden gzip": request(db, "/punkter.geojson", "", ""),
		"ikke gemt": request(&fake{}, "/punkter.geojson", "gzip", ""),
		"læsefejl":  request(&fake{all: []byte("gemt"), allErr: errors.New("mangler")}, "/punkter.geojson", "gzip", ""),
	} {
		if w.Code != 200 || w.Body.String() == "gemt" || w.Header().Get("ETag") != "" {
			t.Errorf("%s: skulle beregne punkterne, fik %d", name, w.Code)
		}
	}
}
