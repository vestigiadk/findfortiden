package web

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

// checkContract fejler, hvis svaret ikke passer til openapi.yaml.
func checkContract(t *testing.T, path string, w *httptest.ResponseRecorder) {
	t.Helper()
	checkContractFor(t, http.MethodGet, path, w)
}

func checkContractFor(t *testing.T, method, path string, w *httptest.ResponseRecorder) {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromData(openAPI)
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Validate(t.Context()); err != nil {
		t.Fatal(err)
	}
	router, err := gorillamux.NewRouter(doc)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(method, path, nil)
	route, params, err := router.FindRoute(r)
	if err != nil {
		t.Fatalf("%s mangler i openapi.yaml: %v", path, err)
	}
	err = openapi3filter.ValidateResponse(t.Context(), &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{Request: r, PathParams: params, Route: route},
		Status:                 w.Code, Header: w.Header(), Body: io.NopCloser(bytes.NewReader(w.Body.Bytes())),
		Options: &openapi3filter.Options{IncludeResponseStatus: true},
	})
	if err != nil {
		t.Errorf("%s følger ikke kontrakten: %v", path, err)
	}
}

func TestAPIFollowsContract(t *testing.T) {
	openapi3filter.RegisterBodyDecoder("application/geo+json", openapi3filter.JSONBodyDecoder)
	broken := &fake{err: errors.New("hemmelig detalje")}
	for _, c := range []struct {
		path string
		db   *fake
		want int
	}{
		{"/api/v1/monuments", &fake{}, 200},
		{"/api/v1/monuments?q=h%C3%B8j&type=Rundh%C3%B8j&period=Stenalder&period=Bronzealder&worthVisiting=true&bbox=8,54,13,58&page=2&pageSize=10", &fake{}, 200},
		{"/api/v1/monuments?page=0", &fake{}, 400},
		{"/api/v1/monuments?worthVisiting=1", &fake{}, 400},
		{"/api/v1/monuments?pageSize=101", &fake{}, 400},
		{"/api/v1/monuments?bbox=1,2,3", &fake{}, 400},
		{"/api/v1/monuments", broken, 500},
		{"/api/v1/monuments?group=7", &fake{}, 200},
		{"/api/v1/monuments?group=x", &fake{}, 400},
		{"/api/v1/monuments?register=buildings", &fake{}, 200},
		{"/api/v1/monuments?register=churches", &fake{}, 200},
		{"/api/v1/monuments/4", &fake{}, 200},
		{"/api/v1/monuments?register=x", &fake{}, 400},
		{"/api/v1/groups?worthVisiting=true&page=2&pageSize=10", &fake{}, 200},
		{"/api/v1/groups?pageSize=0", &fake{}, 400},
		{"/api/v1/groups", broken, 500},
		{"/api/v1/monuments/1", &fake{}, 200},
		{"/api/v1/monuments/3", &fake{}, 200},
		{"/api/v1/monuments/2", &fake{}, 404},
		{"/api/v1/monuments/99999999999", &fake{}, 404},
		{"/api/v1/monuments/1", broken, 500},
		{"/api/v1/monuments.geojson", &fake{}, 200},
		{"/api/v1/monuments.geojson?bbox=x", &fake{}, 400},
		{"/api/v1/monuments.geojson", broken, 500},
		{"/api/v1/places?q=knebel", &fake{}, 200},
		{"/api/v1/places?q=syddjurs", &fake{}, 200},
		{"/api/v1/places?q=k", &fake{}, 200},
		{"/api/v1/places?q=%00", &fake{}, 400},
		{"/api/v1/meta", &fake{}, 200},
		{"/api/v1/meta", broken, 500},
	} {
		w := get(t, c.db, c.path)
		if w.Code != c.want {
			t.Errorf("%s: fik %d, ventede %d", c.path, w.Code, c.want)
		}
		if strings.Contains(w.Body.String(), "hemmelig") {
			t.Errorf("%s afslører fejlen", c.path)
		}
		checkContract(t, c.path, w)
	}
}

func TestAPISearch(t *testing.T) {
	db := &fake{}
	var page apiPage
	w := get(t, db, "/api/v1/monuments?type=Runesten&type=Mindesm%C3%A6rker+og+krigergrave&period=Stenalder&period=Jernalder&page=2&pageSize=10")
	if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(db.filter.Types) != 5 || !slices.Equal(db.filter.Periods, []string{"Stenalder", "Jernalder"}) || page.Total != 120 || page.Page != 2 || page.PageSize != 10 || page.Items == nil {
		t.Errorf("filter %+v gav %+v", db.filter, page)
	}
}

func TestAPIMetaIsChronological(t *testing.T) {
	var meta apiMeta
	if err := json.Unmarshal(get(t, &fake{}, "/api/v1/meta").Body.Bytes(), &meta); err != nil {
		t.Fatal(err)
	}
	if len(meta.Periods) != 2 || meta.Periods[0].Name != "Stenalder" || meta.Periods[1].Count != 2 || meta.UpdatedAt != nil {
		t.Errorf("uventet: %+v", meta)
	}
}

func TestAPIUnknownPath(t *testing.T) {
	w := get(t, &fake{}, "/api/v1/findes-ikke")
	if w.Code != 404 || w.Header().Get("Content-Type") != "application/problem+json" {
		t.Errorf("fik %d %s", w.Code, w.Header().Get("Content-Type"))
	}
}
