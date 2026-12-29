package attraction

import (
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vestigiadk/findfortiden/internal/wfs"
)

func record(id int, category string, sign bool) string {
	return fmt.Sprintf(`{"type":"lokalitetFormidlinger","id":"%d","attributes":{"sevaerdighedKategoriId":%s,"harSkiltFortidsminde":%t}}`, id, category, sign)
}

func serve(t *testing.T, status int, contentType string, total int, pages ...string) Client {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if q := r.URL.Query(); !strings.Contains(q.Get("filter"), "isBeskyttet") || q.Get("fields[lokalitetFormidlinger]") != "sevaerdighedKategoriId,harSkiltFortidsminde" {
			t.Errorf("uventet forespørgsel: %v", q)
		}
		var n int
		fmt.Sscan(r.URL.Query().Get("page[number]"), &n)
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		body := ""
		if n <= len(pages) {
			body = pages[n-1]
		}
		fmt.Fprintf(w, `{"included":[%s],"meta":{"total":%d}}`, body, total)
	}))
	t.Cleanup(srv.Close)
	return Client{URL: srv.URL, HTTP: srv.Client()}
}

const jsonAPI = "application/vnd.api+json"

func TestFetch(t *testing.T) {
	first := make([]string, pageSize)
	for i := range first {
		first[i] = record(1000+i, "null", true)
	}
	c := serve(t, 200, jsonAPI, pageSize+4, strings.Join(first, ","),
		strings.Join([]string{record(1, "4", true), record(2, "3", false), record(3, "2", false), record(4, "9", true)}, ","))
	got, err := c.Fetch(t.Context())
	if err != nil || len(got) != pageSize+4 {
		t.Fatalf("fik %d (fejl %v)", len(got), err)
	}
	maps.DeleteFunc(got, func(id int, _ Mark) bool { return id > 1000 })
	want := map[int]Mark{1: {"world", true}, 2: {"national", false}, 3: {"local", false}, 4: {"", true}, 1000: {"", true}}
	if !maps.Equal(got, want) {
		t.Errorf("fik %v", got)
	}
}

func TestFetchFails(t *testing.T) {
	ok := record(1, "3", true)
	small := serve(t, 200, jsonAPI, 1, ok)
	small.Min = 2
	for name, c := range map[string]Client{
		"afvist":           serve(t, 500, jsonAPI, 1, ok),
		"html":             serve(t, 200, "text/html", 1, ok),
		"mangler poster":   serve(t, 200, jsonAPI, 2, ok),
		"uventet id":       serve(t, 200, jsonAPI, 1, strings.Replace(ok, `"1"`, `"x"`, 1)),
		"for få":           small,
		"uendeligt mange":  serve(t, 200, jsonAPI, 1<<30, ok),
		"filteret ændrede": serve(t, 200, jsonAPI, 0),
	} {
		if name == "filteret ændrede" {
			c.Min = 1
		}
		if got, err := c.Fetch(t.Context()); err == nil {
			t.Errorf("%s: ventede en fejl, fik %v", name, got)
		}
	}
}

func TestLink(t *testing.T) {
	ms := []wfs.Monument{{ID: 1}, {ID: 2}}
	if n := Link(ms, map[int]Mark{2: {"local", true}, 3: {"world", false}}); n != 1 || ms[0].Sign || ms[1].Attraction != "local" || !ms[1].Sign {
		t.Errorf("fik %d, %+v", n, ms)
	}
}

func TestLinkWorldHeritage(t *testing.T) {
	ms := []wfs.Monument{{ID: 15339}, {ID: 5636}}
	n := Link(ms, map[int]Mark{15339: {"national", true}})
	if n != 2 || ms[0].Attraction != "world" || !ms[0].Sign || ms[1].Attraction != "world" || ms[1].Sign {
		t.Errorf("fik %d, %+v", n, ms)
	}
}
