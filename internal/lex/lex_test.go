package lex

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vestigiadk/fortidsminder/internal/wfs"
)

func TestUTM32(t *testing.T) {
	// Kontrolpunkter fra PostGIS: ST_Transform(..., 25832).
	for _, c := range []struct{ lat, lon, x, y float64 }{{56.88, 8.55, 472575.643, 6304118.408}, {55.1, 15.1, 888982.341, 6122928.564}, {57.7, 10.6, 595359.083, 6396436.575}, {54.6, 11.9, 687323.374, 6054146.910}} {
		if x, y := utm32(c.lat, c.lon); math.Hypot(x-c.x, y-c.y) > 0.01 {
			t.Errorf("%v, %v: fik %.3f, %.3f, ventede %.3f, %.3f", c.lat, c.lon, x, y, c.x, c.y)
		}
	}
}

func TestNormalize(t *testing.T) {
	for a, b := range map[string]string{"Kraghøi": "Krag-Høj", "Paaskjær  Stenhus": "påskjær stenhus", "Gl. Kirke": "Gamle Kirke", "Høje Bro (vest)": "høje bro"} {
		if normalize(a) != normalize(b) {
			t.Errorf("%q og %q bør være ens: %q, %q", a, b, normalize(a), normalize(b))
		}
	}
	if normalize("Galge Bakke") == normalize("Galgebakker") {
		t.Error("forskellige navne blev ens")
	}
}

const lat, lon = 56.0, 9.5

// north er en position det givne antal meter nord for udgangspunktet.
func north(meters float64) (lat2, lon2 float64) { return lat + meters/111340, lon }

func place(name string, meters float64) Place {
	la, lo := north(meters)
	return Place{Name: name, URL: "https://trap.lex.dk/" + strings.ReplaceAll(name, " ", "_"), Lat: la, Lon: lo}
}

func monument(id int, name, kind string, meters float64) wfs.Monument {
	x, y := utm32(north(meters))
	return wfs.Monument{ID: id, Name: name, Type: kind, X: x, Y: y}
}

func TestMatch(t *testing.T) {
	const far = 5000 // Et andet sted i landet.
	for name, c := range map[string]struct {
		ms     []wfs.Monument
		places []Place
		want   map[int]string
	}{
		"samme sted, type og navn": {
			[]wfs.Monument{monument(1, "Kathøi", "Rundhøj", 0)}, []Place{place("Rundhøj, mv., Kathøj - #2", 0.5)},
			map[int]string{1: "Rundhøj, mv., Kathøj - #2"}},
		"andet navn på samme punkt": {
			[]wfs.Monument{monument(1, "Kathøj", "Rundhøj", 0)}, []Place{place("Rundhøj, Mosen", 0.5)}, map[int]string{1: "Rundhøj, Mosen"}},
		"andet navn i nærheden": {
			[]wfs.Monument{monument(1, "Kathøj", "Rundhøj", 0)}, []Place{place("Rundhøj, Mosen", 1.5)}, nil},
		"anden type på samme punkt": {
			[]wfs.Monument{monument(1, "Kathøj", "Rundhøj", 0)}, []Place{place("Skanse, Kathøj", 0)}, map[int]string{}},
		"alias for type": {
			[]wfs.Monument{monument(1, "Mosen", "Jættestue", 0)}, []Place{place("Dysse eller jættestue, Mosen", 0)}, map[int]string{1: "Dysse eller jættestue, Mosen"}},
		"unikt navn i nærheden": {
			[]wfs.Monument{monument(1, "Kathøj", "Rundhøj", 0)}, []Place{place("Rundhøj, Kathøj", 10)}, map[int]string{1: "Rundhøj, Kathøj"}},
		"unikt navn for langt væk": {
			[]wfs.Monument{monument(1, "Kathøj", "Rundhøj", 0)}, []Place{place("Rundhøj, Kathøj", 20)}, nil},
		"navnet findes to steder i landet": {
			[]wfs.Monument{monument(1, "Kathøj", "Rundhøj", 0), monument(2, "Kathøj", "Rundhøj", far)}, []Place{place("Rundhøj, Kathøj", 10)}, nil},
		"flere artikler med navnet": {
			[]wfs.Monument{monument(1, "Kathøj", "Rundhøj", 0)}, []Place{place("Rundhøj, Kathøj - #1", 10), place("Rundhøj, Kathøj - #2", far)}, nil},
		"to høje på næsten samme punkt": {
			[]wfs.Monument{monument(1, "Kathøj", "Rundhøj", 0), monument(2, "Kathøj", "Rundhøj", 1.5)}, []Place{place("Rundhøj, Kathøj", 0.5)}, nil},
		"artikel uden type i titlen": {
			[]wfs.Monument{monument(1, "Hals skanse", "Skanse", 0), monument(2, "Hals", "Skanse", 0)}, []Place{place("Hals Skanse", 0)}, map[int]string{1: "Hals Skanse"}},
	} {
		got := match(c.ms, c.places)
		if len(got) != len(c.want) {
			t.Errorf("%s: fik %v, ventede %v", name, got, c.want)
		}
		for id, title := range c.want {
			if got[id].Title != title {
				t.Errorf("%s: %d fik %q, ventede %q", name, id, got[id].Title, title)
			}
		}
	}
}

func TestLinkPutsCuratedFirst(t *testing.T) {
	hammershus := monument(122529, "Hammershus", "Borg/Voldsted", 0)
	ms := []wfs.Monument{hammershus, monument(1, "Ukendt", "Rundhøj", 5000)}
	n, err := Link(ms, []Place{place("Borg/Voldsted, Hammershus", 0), place("Hammershus", 5000)})
	if err != nil || n != 1 || len(ms[1].Articles) != 0 {
		t.Fatalf("fik %d og %v (fejl %v)", n, ms, err)
	}
	a := ms[0].Articles
	if len(a) != 3 || a[0].URL != "https://lex.dk/Hammershus" || a[1].URL != "https://trap.lex.dk/Hammershus" || a[2].Title != "Borg/Voldsted, Hammershus" {
		t.Errorf("forkert rækkefølge: %v", a)
	}
}

func TestFetch(t *testing.T) {
	asked := map[string]bool{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked[r.URL.Query().Get("index")] = true
		fmt.Fprint(w, `[{"name":"A","url":"https://trap.lex.dk/A","latitude":56.1,"longitude":9.2,"clarification":null},
			{"name":"B","url":"javascript:alert(1)","latitude":1,"longitude":1},{"name":"C","url":"https://falsklex.dk/C","latitude":1,"longitude":1}]`)
	}))
	defer srv.Close()
	got, err := Client{URL: srv.URL, HTTP: srv.Client()}.Fetch(context.Background())
	if err != nil || len(got) != 1 || got[0] != (Place{"A", "https://trap.lex.dk/A", 56.1, 9.2}) {
		t.Errorf("fik %v (fejl %v)", got, err)
	}
	if len(asked) != 98 || !asked["Ærø Kommune"] {
		t.Errorf("spurgte om %d kommuner", len(asked))
	}
}

func TestFetchFails(t *testing.T) {
	for name, h := range map[string]http.HandlerFunc{
		"fejlkode": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500) },
		"tomt":     func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `[]`) },
		"html":     func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `<html>`) },
	} {
		srv := httptest.NewServer(h)
		if _, err := (Client{URL: srv.URL, HTTP: srv.Client()}).Fetch(context.Background()); err == nil {
			t.Errorf("%s: ventede en fejl", name)
		}
		srv.Close()
	}
}
