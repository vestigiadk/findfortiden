package store

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"maps"
	"math"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/vestigiadk/findfortiden/internal/wfs"
)

func testStore(t *testing.T) *Store {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL er ikke sat")
	}
	s, err := Open(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	if err := s.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(t.Context(), `TRUNCATE monument, import_run`); err != nil {
		t.Fatal(err)
	}
	return s
}

var sample = []wfs.Monument{
	{ID: 1, Name: "Kraghøi", Type: "Rundhøj", Dating: "Neolitikum", X: 472674, Y: 6304236},
	{ID: 2, Name: "Blåbjerg", Type: "Langhøj", Dating: "Oldtid", X: 867536, Y: 6125503},
	{ID: 3, Name: "100% Høj", Type: "Runesten", Dating: "Vikingetid", X: 550000, Y: 6200000},
}

func TestSearch(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	if err := s.Replace(ctx, sample, 1); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		f    Filter
		want int
	}{
		"alt":                {Filter{}, 3},
		"å som aa":           {Filter{Query: "BLAABJERG"}, 1},
		"flere ord":          {Filter{Query: "rundhøj kraghøi"}, 1},
		"procent er tegn":    {Filter{Query: "100%"}, 1},
		"understreg er tegn": {Filter{Query: "_"}, 0},
		"type":               {Filter{Types: []string{"Langhøj"}}, 1},
		"ikke andre typer":   {Filter{NotOther: []string{"Langhøj"}}, 2},
		"type eller øvrige":  {Filter{Types: []string{"Langhøj"}, NotOther: []string{"Langhøj"}}, 3},
		"periode":            {Filter{Periods: []string{"Stenalder"}}, 1},
		"flere perioder":     {Filter{Periods: []string{"Stenalder", "Findes ikke"}}, 1},
		"Bornholm":           {Filter{BBox: &BBox{14, 54, 16, 56}}, 1},
	} {
		ms, total, err := s.Search(ctx, c.f, 10, 0)
		if err != nil || total != c.want || len(ms) != c.want {
			t.Errorf("%s: fik %d/%d, ventede %d (fejl %v)", name, len(ms), total, c.want, err)
		}
	}
	m, err := s.Get(ctx, 1)
	if err != nil || math.Abs(m.Lat-56.8811) > 0.001 || math.Abs(m.Lon-8.5516) > 0.001 {
		t.Errorf("forkert position: %+v (fejl %v)", m, err)
	}
	if _, err := s.Get(ctx, 99); !errors.Is(err, ErrNotFound) {
		t.Errorf("ventede ErrNotFound, fik %v", err)
	}
}

func TestSearchKnowsCommonWords(t *testing.T) {
	s := testStore(t)
	var ms []wfs.Monument
	for i, m := range []wfs.Monument{
		{Name: "Jelling", Type: "Milepæl/-sten"}, {Name: "Jelling-stenen 1", Type: "Runesten", Attraction: "world"},
		{Name: "Gravhøjen", Type: "Skanse"}, {Name: "Åby", Type: "Rundhøj", Attraction: "national"}, {Name: "Blåhøj", Type: "Rundhøj"},
		{Name: "Tustrup", Type: "Megalitgrav (uspecificeret type)"}, {Name: "Fyrkat", Type: "Borg/Voldsted", Attraction: "world"},
	} {
		m.ID, m.X, m.Y = i+1, 550000+float64(i)*1000, 6200000
		ms = append(ms, m)
	}
	if err := s.Replace(t.Context(), ms, 1); err != nil {
		t.Fatal(err)
	}
	for query, want := range map[string]string{
		"jelling":          "Jelling-stenen 1, Jelling", // verdensarven først
		"jellingstenen":    "Jelling-stenen 1",          // uden bindestreg
		"Jelling-stenen":   "Jelling-stenen 1",          //
		"gravhøj":          "Gravhøjen, Åby, Blåhøj",    // navnet før typen, og seværdigheden før de andre
		"jættestuer":       "Tustrup",                   //
		"vikingeborg":      "Fyrkat",                    //
		"verdensarv":       "Fyrkat, Jelling-stenen 1",  //
		"blåhøj rundhøj":   "Blåhøj",                    //
		"blaahøj gravhøje": "Blåhøj",                    //
	} {
		f := Filter{Query: query}
		found, _, err := s.Search(t.Context(), f, 10, 0)
		if err != nil {
			t.Fatal(err)
		}
		groups, _, _, err := s.Groups(t.Context(), f, 10, 0)
		if err != nil {
			t.Fatal(err)
		}
		var names, groupNames []string
		for _, m := range found {
			names = append(names, m.Name)
		}
		for _, g := range groups {
			groupNames = append(groupNames, g.Name)
		}
		if strings.Join(names, ", ") != want || !slices.Equal(names, groupNames) {
			t.Errorf("%q: fik %v og grupperne %v, ventede %s", query, names, groupNames, want)
		}
	}
}

func TestSearchUsesDanishOrder(t *testing.T) {
	s := testStore(t)
	want := []string{"Abildgård", "Bro", "Zebrahøj", "Ærø", "Østerhøj", "Aabo", "Åby", "Aakirkeby"}
	var ms []wfs.Monument
	for i, name := range want {
		ms = append(ms, wfs.Monument{ID: len(want) - i, Name: name, Type: "Rundhøj", X: 550000, Y: 6200000})
	}
	if err := s.Replace(t.Context(), ms, 1); err != nil {
		t.Fatal(err)
	}
	found, _, err := s.Search(t.Context(), Filter{}, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range found {
		got = append(got, m.Name)
	}
	if !slices.Equal(got, want) {
		t.Errorf("fik %v, ventede %v", got, want)
	}
}

func TestGroups(t *testing.T) {
	s := testStore(t)
	at := func(id int, name, kind string, x float64) wfs.Monument {
		return wfs.Monument{ID: id, Name: name, Type: kind, Dating: "Oldtid", X: 550000 + x, Y: 6200000}
	}
	ms := []wfs.Monument{
		at(1, "Alstrup", "Rundhøj", 0), at(2, "Alstrup", "Langhøj", 450), at(3, "Alstrup", "Rundhøj", 900), // en kæde
		at(4, "Alstrup", "Rundhøj", 1500), // for langt væk
		at(5, "Barkær", "Rundhøj", 100),   // et andet navn
	}
	ms[1].Attraction, ms[2].Sign, ms[4].Sign = "national", true, true
	if err := s.Replace(t.Context(), ms, 1); err != nil {
		t.Fatal(err)
	}
	type row struct{ group, first, count, types int }
	check := func(when string, f Filter, limit, offset, wantGroups, wantTotal int, want ...row) {
		t.Helper()
		gs, groups, total, err := s.Groups(t.Context(), f, limit, offset)
		var got []row
		for _, g := range gs {
			got = append(got, row{g.GroupID, g.ID, g.Count, len(g.Types)})
		}
		if err != nil || groups != wantGroups || total != wantTotal || !slices.Equal(got, want) {
			t.Errorf("%s: fik %v, %d grupper og %d i alt (fejl %v)", when, got, groups, total, err)
		}
	}
	check("alt", Filter{}, 10, 0, 3, 5, row{1, 2, 3, 2}, row{4, 4, 1, 1}, row{5, 5, 1, 1})
	check("side 2", Filter{}, 2, 2, 3, 5, row{5, 5, 1, 1})
	check("type", Filter{Types: []string{"Rundhøj"}}, 10, 0, 3, 4, row{1, 1, 2, 1}, row{4, 4, 1, 1}, row{5, 5, 1, 1})
	check("værd at besøge", Filter{WorthVisiting: true}, 10, 0, 2, 3, row{1, 2, 2, 2}, row{5, 5, 1, 1})
	if found, total, err := s.Search(t.Context(), Filter{Group: 1}, 10, 0); err != nil || total != 3 || len(found) != 3 {
		t.Errorf("gruppe 1: fik %d af %d (fejl %v)", len(found), total, err)
	}
	points, err := s.Points(t.Context(), Filter{})
	var groups []int
	for _, p := range points {
		groups = append(groups, p.Group)
	}
	if err != nil || !slices.Equal(groups, []int{0, 1, 1, 0, 0}) {
		t.Errorf("punkternes grupper: %v (fejl %v)", groups, err)
	}
	// Før første import med grupper står alle for sig selv.
	if _, err := s.pool.Exec(t.Context(), `ALTER TABLE monument DROP COLUMN group_id`); err != nil {
		t.Fatal(err)
	}
	check("uden kolonnen", Filter{Query: "alstrup"}, 10, 0, 4, 4, row{2, 2, 1, 1}, row{1, 1, 1, 1}, row{3, 3, 1, 1}, row{4, 4, 1, 1})
}

func TestWorthVisitingOrder(t *testing.T) {
	s := testStore(t)
	var ms []wfs.Monument
	for i, m := range []wfs.Monument{{Name: "A", Sign: true}, {Name: "B", Attraction: "local"}, {Name: "C", Attraction: "national"}, {Name: "D", Attraction: "world"}, {Name: "Aa", Attraction: "national"}} {
		m.ID, m.Type, m.X, m.Y = i+1, "Rundhøj", 550000, 6200000
		ms = append(ms, m)
	}
	if err := s.Replace(t.Context(), ms, 1); err != nil {
		t.Fatal(err)
	}
	for worth, want := range map[bool]string{true: "D C Aa B A", false: "A B C D Aa"} {
		found, _, err := s.Search(t.Context(), Filter{WorthVisiting: worth}, 10, 0)
		var got []string
		for _, m := range found {
			got = append(got, m.Name)
		}
		if err != nil || strings.Join(got, " ") != want {
			t.Errorf("%v: fik %v, ventede %s (fejl %v)", worth, got, want, err)
		}
	}
}

func TestWorthVisiting(t *testing.T) {
	s := testStore(t)
	ms := slices.Clone(sample)
	ms[0].Attraction, ms[0].Sign = "national", true
	ms[1].Sign = true
	if err := s.Replace(t.Context(), ms, 1); err != nil {
		t.Fatal(err)
	}
	check := func(when string, want []int) {
		t.Helper()
		f := Filter{WorthVisiting: true}
		var listed, mapped []int
		found, total, err1 := s.Search(t.Context(), f, 10, 0)
		for _, m := range found {
			listed = append(listed, m.ID)
		}
		points, err2 := s.Points(t.Context(), f)
		for _, p := range points {
			mapped = append(mapped, p.ID)
		}
		slices.Sort(listed)
		n, err3 := s.WorthVisiting(t.Context())
		if err := errors.Join(err1, err2, err3); err != nil || total != len(want) || n != len(want) || !slices.Equal(listed, want) || !slices.Equal(mapped, want) {
			t.Errorf("%s: fik %v, %v, %d og %d, ventede %v (fejl %v)", when, listed, mapped, total, n, want, err)
		}
	}
	check("efter import", []int{1, 2})
	if m, err := s.Get(t.Context(), 1); err != nil || m.Attraction != "national" || !m.Sign {
		t.Errorf("fik %+v (fejl %v)", m, err)
	}
	// Før første import med de nye kolonner skal alt andet virke som før.
	if _, err := s.pool.Exec(t.Context(), `ALTER TABLE monument DROP COLUMN attraction, DROP COLUMN sign, DROP COLUMN visit, DROP COLUMN building`); err != nil {
		t.Fatal(err)
	}
	check("uden kolonner", nil)
	if m, err := s.Get(t.Context(), 1); err != nil || m.Name != "Kraghøi" || m.Attraction != "" || m.Sign {
		t.Errorf("uden kolonner: fik %+v (fejl %v)", m, err)
	}
	if found, total, err := s.Search(t.Context(), Filter{Query: "høj", BBox: &BBox{8, 54, 16, 58}}, 10, 0); err != nil || total != 3 || len(found) != 3 {
		t.Errorf("uden kolonner: fik %d af %d (fejl %v)", len(found), total, err)
	}
	// Importen tilføjer dem, mens forbindelserne stadig er åbne.
	if err := s.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := s.Replace(t.Context(), ms, 1); err != nil {
		t.Fatal(err)
	}
	check("efter næste import", []int{1, 2})
}

func TestExtras(t *testing.T) {
	s := testStore(t)
	articles := []wfs.Article{{Title: "B", URL: "https://lex.dk/B"}, {Title: "A", URL: "https://trap.lex.dk/A"}}
	access := &wfs.Access{Toilet: &wfs.Facility{Distance: 120, Lon: 9.5, Lat: 56, Wheelchair: "no"}, Site: &wfs.Site{Name: "Høj", Wheelchair: "limited"}}
	ms := slices.Clone(sample)
	ms[0].Articles, ms[0].Access = articles, access
	for range 2 { // Gentagen import må ikke ændre noget.
		if err := s.Replace(t.Context(), ms, 1); err != nil {
			t.Fatal(err)
		}
	}
	if e, err := s.Extras(t.Context(), 1); err != nil || !slices.Equal(e.Articles, articles) || !reflect.DeepEqual(e.Access, access) || e.Building != nil {
		t.Errorf("fik %v og %+v (fejl %v)", e.Articles, e.Access, err)
	}
	if e, err := s.Extras(t.Context(), 2); err != nil || len(e.Articles) != 0 || e.Access != nil {
		t.Errorf("fik %v og %+v, ventede intet (fejl %v)", e.Articles, e.Access, err)
	}
	if _, err := s.Extras(t.Context(), 99); !errors.Is(err, ErrNotFound) {
		t.Errorf("ventede ErrNotFound, fik %v", err)
	}
	if _, err := s.pool.Exec(t.Context(), `ALTER TABLE monument DROP COLUMN articles, DROP COLUMN access`); err != nil {
		t.Fatal(err)
	}
	if e, err := s.Extras(t.Context(), 1); err != nil || len(e.Articles) != 0 || e.Access != nil {
		t.Errorf("uden kolonner: fik %v og %+v (fejl %v)", e.Articles, e.Access, err)
	}
}

func TestPeriods(t *testing.T) {
	s := testStore(t)
	if err := s.Replace(t.Context(), sample, 1); err != nil {
		t.Fatal(err)
	}
	got, err := s.Periods(t.Context())
	want := map[string]int{"Stenalder": 1, "Oldtid, uspecificeret": 1, "Vikingetid": 1}
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("fik %v, ventede %v (fejl %v)", got, want, err)
	}
}

func TestReplaceKeepsDataWhenImportIsTooSmall(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	if err := s.Replace(ctx, sample, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.Replace(ctx, sample[:1], 1); err == nil {
		t.Fatal("ventede, at en for lille import blev afvist")
	}
	if _, total, _ := s.Search(ctx, Filter{}, 10, 0); total != 3 {
		t.Fatalf("data blev ændret: %d tilbage", total)
	}
}

func TestStoredPointsMatchData(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	if body, _, err := s.AllPoints(ctx); body != nil || err != nil {
		t.Fatalf("før import: %d bytes, fejl %v", len(body), err)
	}
	var last int64
	for range 2 {
		if err := s.Replace(ctx, sample, 1); err != nil {
			t.Fatal(err)
		}
		body, id, err := s.AllPoints(ctx)
		if err != nil || id <= last {
			t.Fatalf("id %d efter %d, fejl %v", id, last, err)
		}
		last = id
		gz, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(gz)
		if err != nil {
			t.Fatal(err)
		}
		ps, err := s.Points(ctx, Filter{})
		if err != nil {
			t.Fatal(err)
		}
		if want, _ := GeoJSON(ps); len(ps) != 3 || !bytes.Equal(got, want) {
			t.Errorf("gemte punkter afviger: %s", got)
		}
	}
	var stored int
	if err := s.pool.QueryRow(ctx, `SELECT count(points) FROM import_run`).Scan(&stored); err != nil || stored != 1 {
		t.Errorf("%d importer har gemte punkter, ventede 1 (fejl %v)", stored, err)
	}
}
