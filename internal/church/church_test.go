package church

import (
	"slices"
	"strings"
	"testing"

	"github.com/vestigiadk/findfortiden/internal/kind"
	"github.com/vestigiadk/findfortiden/internal/period"
	"github.com/vestigiadk/findfortiden/internal/wfs"
)

func TestList(t *testing.T) {
	all := All()
	if len(all) < 2400 {
		t.Fatalf("kun %d kirker", len(all))
	}
	seen, articles := map[int]bool{}, map[string]string{}
	for _, m := range all {
		if seen[m.ID] {
			t.Errorf("%s er med to gange", m.SiteNo)
		}
		seen[m.ID] = true
		if m.Name == "" || kind.Group(m.Type) != kind.Churches {
			t.Errorf("%s: navn %q, type %q", m.SiteNo, m.Name, m.Type)
		}
		if m.X < 430000 || m.X > 910000 || m.Y < 6020000 || m.Y > 6420000 {
			t.Errorf("%s ligger uden for Danmark: %f, %f", m.Name, m.X, m.Y)
		}
		if p := period.Of(m.Dating); p != period.Middle && p != period.Modern && p != period.Historic {
			t.Errorf("%s: %q giver perioden %q", m.Name, m.Dating, p)
		}
		if m.Dating != "Byggeår ukendt" && !strings.HasPrefix(m.Dating, "Formentlig ") {
			t.Errorf("%s: %q lyder for sikker", m.Name, m.Dating)
		}
		for _, a := range m.Articles {
			if other, ok := articles[a.URL]; ok {
				t.Errorf("%s og %s har samme link: %s", other, m.Name, a.URL)
			}
			articles[a.URL] = m.Name
		}
	}
}

func TestChurch(t *testing.T) {
	all := All()
	i := slices.IndexFunc(all, func(m wfs.Monument) bool { return m.SiteNo == "Q175647" })
	if i < 0 {
		t.Fatal("Bjernede Kirke mangler")
	}
	m := all[i]
	if m.ID != 1_500_175_647 || m.Name != "Bjernede Kirke" || m.Type != "Rundkirke" || m.Dating != "Formentlig 1100-tallet" || m.Church.Municipality != "Sorø" {
		t.Errorf("fik %+v %+v", m, m.Church)
	}
	want := []wfs.Article{
		{Title: "Bjernede Kirke", URL: "https://danmarkskirker.natmus.dk/Home/GetChurch/15098"},
		{Title: "Bjernede Kirke", URL: "https://lex.dk/Bjernede_Kirke"},
		{Title: "Bjernede Kirke", URL: "https://da.wikipedia.org/wiki/Bjernede_Kirke"},
	}
	if !slices.Equal(m.Articles, want) {
		t.Errorf("fik %v", m.Articles)
	}
}
