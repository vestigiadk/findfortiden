package access

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/vestigiadk/findfortiden/internal/geo"
	"github.com/vestigiadk/findfortiden/internal/wfs"
)

const lat, lon = 56.0, 9.5

func at(kind Kind, meters float64, wheelchair string) Place {
	return newPlace(kind, "Sted", lat+meters/111340, lon, wheelchair)
}

func TestLink(t *testing.T) {
	type found struct{ parking, toilet, wheelchairToilet, site string }
	show := func(f *wfs.Facility) string {
		if f == nil {
			return ""
		}
		return strings.TrimSpace(fmt.Sprint((f.Distance+5)/10*10, " ", f.Wheelchair))
	}
	for name, c := range map[string]struct {
		places []Place
		want   found
	}{
		"intet":                      {nil, found{}},
		"nærmeste vælges":            {[]Place{at(Parking, 700, ""), at(Parking, -200, ""), at(Toilet, 1900, "yes")}, found{parking: "200", toilet: "1900 yes"}},
		"for langt væk":              {[]Place{at(Parking, 1100, ""), at(Toilet, 2100, "yes"), at(Site, 60, "yes")}, found{}},
		"egnet toilet længere væk":   {[]Place{at(Toilet, 100, "no"), at(Toilet, 900, "yes")}, found{toilet: "100 no", wheelchairToilet: "900 yes"}},
		"ukendt toilet":              {[]Place{at(Toilet, 100, "")}, found{toilet: "100"}},
		"kilder supplerer hinanden":  {[]Place{at(Toilet, 100, ""), at(Toilet, 110, "yes")}, found{toilet: "100 yes"}},
		"uenige kilder er forsigtig": {[]Place{at(Toilet, 100, "yes"), at(Toilet, 110, "no")}, found{toilet: "100 no"}},
		"naboer er ikke samme sted":  {[]Place{at(Toilet, 100, ""), at(Toilet, 150, "yes")}, found{toilet: "100", wheelchairToilet: "150 yes"}},
		"vurderet sted":              {[]Place{at(Site, 10, ""), at(Site, 40, "limited")}, found{site: "limited"}},
	} {
		x, y := geo.UTM32(lat, lon)
		ms := []wfs.Monument{{ID: 1, X: x, Y: y}}
		Link(ms, c.places)
		a := ms[0].Access
		got := found{show(a.Parking), show(a.Toilet), show(a.WheelchairToilet), ""}
		if a.Site != nil {
			got.site = a.Site.Wheelchair
		}
		if got != c.want {
			t.Errorf("%s: fik %+v, ventede %+v", name, got, c.want)
		}
	}
}

func serve(t *testing.T, statuses []int, body string) *httptest.Server {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(statuses[min(calls, len(statuses)-1)])
		calls++
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	minOSM, minGeoFA, retryPause = 1, 1, 0
	return srv
}

func TestFetchOSM(t *testing.T) {
	srv := serve(t, []int{504, 200}, "56.1\t9.1\tparking\t\t\t\n56.2\t9.2\tparking\tprivate\t\t\n56.3\t9.3\ttoilets\tcustomers\tyes\t\n"+
		"56.4\t9.4\ttoilets\tyes\tno\tyes\n56.5\t9.5\ttoilets\t\tdesignated\t\n56.6\t9.6\ttoilets\t\tmåske\t\n")
	got, err := FetchOSM(t.Context(), srv.Client(), srv.URL)
	want := []Place{newPlace(Parking, "", 56.1, 9.1, ""), newPlace(Toilet, "", 56.4, 9.4, "yes"), newPlace(Toilet, "", 56.5, 9.5, "yes"), newPlace(Toilet, "", 56.6, 9.6, "")}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("fik %+v (fejl %v)", got, err)
	}
}

func TestFetchGeoFA(t *testing.T) {
	srv := serve(t, []int{200}, `{"features":[{"properties":{"type":1012,"handicap":4,"name":"Havnen   ","lat":56,"lon":9}},
		{"properties":{"type":1291,"handicap":null,"name":null,"lat":56,"lon":9}},{"properties":{"type":5072,"handicap":9,"name":"Høj","lat":56,"lon":9}}]}`)
	got, err := FetchGeoFA(t.Context(), srv.Client(), srv.URL)
	want := []Place{newPlace(Toilet, "Havnen", 56, 9, "limited"), newPlace(Parking, "", 56, 9, ""), newPlace(Site, "Høj", 56, 9, "")}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("fik %+v (fejl %v)", got, err)
	}
}

func TestFetchFails(t *testing.T) {
	for name, c := range map[string]struct {
		status int
		body   string
	}{"optaget": {429, ""}, "afvist": {400, ""}, "html": {200, "<html>"}, "tomt": {200, ""}} {
		srv := serve(t, []int{c.status}, c.body)
		if _, err := FetchOSM(t.Context(), srv.Client(), srv.URL); err == nil {
			t.Errorf("OSM, %s: ventede en fejl", name)
		}
		if _, err := FetchGeoFA(t.Context(), srv.Client(), srv.URL); err == nil {
			t.Errorf("GeoFA, %s: ventede en fejl", name)
		}
	}
}
