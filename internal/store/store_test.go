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
	"slices"
	"testing"

	"github.com/vestigiadk/fortidsminder/internal/wfs"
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

func TestArticles(t *testing.T) {
	s := testStore(t)
	want := []wfs.Article{{Title: "B", URL: "https://lex.dk/B"}, {Title: "A", URL: "https://trap.lex.dk/A"}}
	ms := slices.Clone(sample)
	ms[0].Articles = want
	for range 2 { // Gentagen import må ikke efterlade dubletter.
		if err := s.Replace(t.Context(), ms, 1); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := s.Articles(t.Context(), 1); err != nil || !slices.Equal(got, want) {
		t.Errorf("fik %v, ventede %v (fejl %v)", got, want, err)
	}
	if got, err := s.Articles(t.Context(), 2); err != nil || len(got) != 0 {
		t.Errorf("fik %v, ventede ingen (fejl %v)", got, err)
	}
	if _, err := s.pool.Exec(t.Context(), `ALTER TABLE monument DROP COLUMN articles`); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Articles(t.Context(), 1); err != nil || len(got) != 0 {
		t.Errorf("uden kolonne: fik %v (fejl %v)", got, err)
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
