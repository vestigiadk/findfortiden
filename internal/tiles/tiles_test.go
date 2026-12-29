package tiles

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

const key = "hemmelig-nøgle"

func picture(t *testing.T, left, right color.Color) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.Draw(img, image.Rect(0, 0, size/2, size), image.NewUniform(left), image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(size/2, 0, size, size), image.NewUniform(right), image.Point{}, draw.Src)
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func get(s *Server, path, site string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	mux.Handle("GET /{layer}/{z}/{x}/{y}", s)
	r := httptest.NewRequest("GET", path, nil)
	if site != "" {
		r.Header.Set("Sec-Fetch-Site", site)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w
}

func TestTile(t *testing.T) {
	var calls atomic.Int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		q := r.URL.Query()
		if q.Get("apikey") != key || q.Get("CRS") != "EPSG:3857" || q.Get("LAYERS") == "" {
			t.Errorf("uventet forespørgsel: %v", r.URL)
		}
		w.Header().Set("Content-Type", "image/jpeg")
		if q.Get("LAYERS") == prussian.layer {
			w.Write(picture(t, color.White, color.Black))
			return
		}
		w.Write(picture(t, color.Black, color.White))
	}))
	defer up.Close()
	s := New(up.URL, key)

	for range 2 { // anden gang fra hukommelsen
		if w := get(s, "/terraen/9/269/157", "same-origin"); w.Code != 200 || w.Header().Get("Content-Type") != "image/jpeg" || w.Body.Len() == 0 {
			t.Fatalf("fik %d %v", w.Code, w.Header())
		}
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("%d kald, ventede 1", n)
	}
	// Ribe: begge kort lagt sammen, så begge halvdele er sorte.
	w := get(s, "/1800-tallet/9/268/161", "")
	img, err := jpeg.Decode(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []int{size / 4, size * 3 / 4} {
		if r, _, _, _ := img.At(x, size/2).RGBA(); r > 0x1000 {
			t.Errorf("x=%d er ikke dækket", x)
		}
	}
	// Fyrkat: kun det danske kort.
	before := calls.Load()
	get(s, "/1800-tallet/12/2159/1261", "")
	if n := calls.Load() - before; n != 1 {
		t.Errorf("%d kald nord for Sønderjylland", n)
	}
}

func TestRejected(t *testing.T) {
	s := New("http://127.0.0.1:1", key)
	for path, want := range map[string]int{
		"/ukendt/9/269/157": 404, "/terraen/4/8/4": 404, "/terraen/19/1/1": 404, "/terraen/9/-1/157": 404,
		"/terraen/9/x/157": 404, "/terraen/9/512/157": 404, "/terraen/9/100/157": 404,
	} {
		if w := get(s, path, ""); w.Code != want {
			t.Errorf("%s: fik %d", path, w.Code)
		}
	}
	if w := get(s, "/terraen/9/269/157", "cross-site"); w.Code != 403 {
		t.Errorf("andet websted: fik %d", w.Code)
	}
}

func TestFailureHidesKey(t *testing.T) {
	var log bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	defer slog.SetDefault(old)
	for name, h := range map[string]http.HandlerFunc{
		"afvist":        func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(401) },
		"xml":           func(w http.ResponseWriter, _ *http.Request) { w.Header().Set("Content-Type", "text/xml") },
		"viderestillet": func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/andet", 302) },
		"afbrudt":       func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) },
	} {
		up := httptest.NewServer(h)
		w := get(New(up.URL, key), "/terraen/9/269/157", "")
		up.Close()
		if w.Code != 502 || w.Header().Get("Cache-Control") != "" {
			t.Errorf("%s: fik %d %v", name, w.Code, w.Header())
		}
		log.WriteString(w.Body.String())
	}
	if s := log.String(); !strings.Contains(s, "terraen/9/269/157") || strings.Contains(s, "hemmelig") || strings.Contains(s, "apikey") {
		t.Errorf("uventet log: %s", s)
	}
}

func TestCache(t *testing.T) {
	c := newCache(10)
	c.put("a", make([]byte, 4))
	c.put("b", make([]byte, 4))
	c.get("a")
	c.put("c", make([]byte, 4)) // b er brugt for længst siden
	c.put("stor", make([]byte, 11))
	for name, want := range map[string]bool{"a": true, "b": false, "c": true, "stor": false} {
		if _, ok := c.get(name); ok != want {
			t.Errorf("%s: %v", name, ok)
		}
	}
	if c.size != 8 {
		t.Errorf("størrelse %d", c.size)
	}
}
