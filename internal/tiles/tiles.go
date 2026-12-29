// Package tiles henter kort fra Datafordeleren og sender dem videre som
// kvadratiske felter. Nøglen bliver på serveren, og brugernes adresser sendes
// ikke videre.
package tiles

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sync/singleflight"
)

const (
	DefaultURL = "https://wms.datafordeler.dk"

	size       = 512
	minZoom    = 5
	maxZoom    = 18
	maxBody    = 4 << 20
	maxCache   = 48 << 20
	concurrent = 12
	timeout    = 20 * time.Second
	userAgent  = "findfortiden/1.0"
)

type source struct{ path, layer string }

var (
	terrain  = source{"/DHMNedboer/dhm/1.0.0/WMS", "dhm_terraen_skyggekort"}
	aerial   = source{"/GeoDanmarkOrto/orto_foraar/1.0.0/WMS", "orto_foraar"}
	danish   = source{"/HoejeMaalebordsblade/topo20_hoeje_maalebordsblade/1.0.0/wms", "dtk_hoeje_maalebordsblade"}
	prussian = source{"/PreussiskeMaalebordsblade/topo25_preussen_maalebordsblade/1.0.0/wms", "dtk_preussen_maalebordsblade"}
)

type bounds struct{ west, south, east, north float64 } // grader

var (
	denmark = bounds{7.9, 54.5, 15.3, 57.85}
	// Sønderjylland var tysk 1864-1920 og er derfor kun med på de preussiske kort.
	southJutland = bounds{8.2, 54.75, 10.15, 55.55}
)

func (b bounds) overlaps(o bounds) bool {
	return b.west < o.east && b.east > o.west && b.south < o.north && b.north > o.south
}

type Server struct {
	url, key string
	http     *http.Client
	cache    *cache
	flight   singleflight.Group
	slots    chan struct{}
}

func New(baseURL, key string) *Server {
	return &Server{
		url: baseURL, key: key, cache: newCache(maxCache), slots: make(chan struct{}, concurrent),
		// En viderestilling kunne sende nøglen til en anden adresse.
		http: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}
}

// ServeHTTP svarer på stier med layer, z, x og y.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Kortene er til guiden. Andre websteder skal bruge deres egen nøgle.
	if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		http.Error(w, "Kun til brug i guiden.", http.StatusForbidden)
		return
	}
	layer := r.PathValue("layer")
	z, err1 := strconv.Atoi(r.PathValue("z"))
	x, err2 := strconv.Atoi(r.PathValue("x"))
	y, err3 := strconv.Atoi(r.PathValue("y"))
	if errors.Join(err1, err2, err3) != nil || z < minZoom || z > maxZoom || x < 0 || y < 0 || x >= 1<<z || y >= 1<<z || !degrees(z, x, y).overlaps(denmark) {
		http.NotFound(w, r)
		return
	}
	sources := sourcesOf(layer, degrees(z, x, y))
	if sources == nil {
		http.NotFound(w, r)
		return
	}
	// Nøglen dannes af tallene, så samme felt ikke kan gemmes under flere navne.
	name := fmt.Sprintf("%s/%d/%d/%d", layer, z, x, y)
	body, ok := s.cache.get(name)
	if !ok {
		v, err, _ := s.flight.Do(name, func() (any, error) {
			// Andre kan vente på samme felt, så hentningen stopper ikke med den første.
			ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), timeout)
			defer cancel()
			b, err := s.fetch(ctx, sources, z, x, y)
			if err == nil {
				s.cache.put(name, b)
			}
			return b, err
		})
		if err != nil {
			slog.Error("kort", "felt", name, "fejl", err)
			http.Error(w, "Kortet kunne ikke hentes.", http.StatusBadGateway)
			return
		}
		body = v.([]byte)
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.Header().Set("Cache-Control", "public, max-age=604800")
	w.Write(body)
}

func sourcesOf(layer string, b bounds) []source {
	switch layer {
	case "terraen":
		return []source{terrain}
	case "luftfoto":
		return []source{aerial}
	case "1800-tallet":
		if b.overlaps(southJutland) {
			return []source{danish, prussian}
		}
		return []source{danish}
	}
	return nil
}

func (s *Server) fetch(ctx context.Context, sources []source, z, x, y int) ([]byte, error) {
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	first, err := s.image(ctx, sources[0], z, x, y)
	if err != nil || len(sources) == 1 {
		return first, err
	}
	second, err := s.image(ctx, sources[1], z, x, y)
	if err != nil {
		return nil, err
	}
	return darkest(first, second)
}

func (s *Server) image(ctx context.Context, src source, z, x, y int) ([]byte, error) {
	west, north := meters(z, x, y)
	east, south := meters(z, x+1, y+1)
	query := url.Values{
		"SERVICE": {"WMS"}, "VERSION": {"1.3.0"}, "REQUEST": {"GetMap"}, "STYLES": {""}, "CRS": {"EPSG:3857"},
		"FORMAT": {"image/jpeg"}, "LAYERS": {src.layer}, "WIDTH": {strconv.Itoa(size)}, "HEIGHT": {strconv.Itoa(size)},
		"BBOX": {fmt.Sprintf("%f,%f,%f,%f", west, south, east, north)}, "apikey": {s.key},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url+src.path+"?"+query.Encode(), nil)
	if err != nil {
		return nil, errors.New("ugyldig adresse")
	}
	req.Header.Set("User-Agent", userAgent)
	res, err := s.http.Do(req)
	if err != nil {
		// Fejlen indeholder ellers hele adressen med nøglen, og den ville havne i loggen.
		var u *url.Error
		if errors.As(err, &u) {
			err = u.Err
		}
		return nil, fmt.Errorf("%s: %w", src.layer, err)
	}
	defer res.Body.Close()
	// Tjenesten kan svare 200 med en fejl som XML.
	if t := res.Header.Get("Content-Type"); res.StatusCode != http.StatusOK || !strings.HasPrefix(t, "image/jpeg") {
		return nil, fmt.Errorf("%s: svarede %d med %q", src.layer, res.StatusCode, t)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", src.layer, err)
	}
	return body, nil
}

// darkest lægger to kort sammen. Hvert kort er hvidt, hvor det ikke dækker.
func darkest(a, b []byte) ([]byte, error) {
	first, err1 := jpeg.Decode(bytes.NewReader(a))
	second, err2 := jpeg.Decode(bytes.NewReader(b))
	if err := errors.Join(err1, err2); err != nil {
		return nil, err
	}
	if first.Bounds() != second.Bounds() {
		return nil, errors.New("kortene har forskellig størrelse")
	}
	r := first.Bounds()
	out := image.NewRGBA(r)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			r1, g1, b1, _ := first.At(x, y).RGBA()
			r2, g2, b2, _ := second.At(x, y).RGBA()
			out.SetRGBA(x, y, color.RGBA{uint8(min(r1, r2) >> 8), uint8(min(g1, g2) >> 8), uint8(min(b1, b2) >> 8), 255})
		}
	}
	var buf bytes.Buffer
	err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: 80})
	return buf.Bytes(), err
}

// meters er feltets nordvestlige hjørne i EPSG:3857.
func meters(z, x, y int) (east, north float64) {
	const half = math.Pi * 6378137
	side := 2 * half / float64(int(1)<<z)
	return float64(x)*side - half, half - float64(y)*side
}

func degrees(z, x, y int) bounds {
	n := float64(int(1) << z)
	lon := func(x int) float64 { return float64(x)/n*360 - 180 }
	lat := func(y int) float64 { return math.Atan(math.Sinh(math.Pi*(1-2*float64(y)/n))) * 180 / math.Pi }
	return bounds{lon(x), lat(y + 1), lon(x + 1), lat(y)}
}
