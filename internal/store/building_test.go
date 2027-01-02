package store

import (
	"reflect"
	"testing"

	"github.com/vestigiadk/findfortiden/internal/wfs"
)

func TestBuildings(t *testing.T) {
	s := testStore(t)
	home := &wfs.Building{Municipality: "Skive", Home: true}
	if err := s.Replace(t.Context(), []wfs.Monument{
		{ID: 1, Name: "Borgen", Type: "Borg/Voldsted", Dating: "Middelalder", X: 550000, Y: 6200000},
		{ID: 2, Name: "Borgen", Type: "Slot eller palæ", Dating: "Opført 1500", X: 550010, Y: 6200000, Visit: wfs.Inside, Building: &wfs.Building{Municipality: "Skive", Address: "Vej 1"}},
		{ID: 3, Name: "Godset", Type: "Herregård", Dating: "Ældste del opført 1750", X: 560000, Y: 6200000, Visit: wfs.Outside, Building: home},
	}, 1); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		f    Filter
		want int
	}{
		"begge registre":    {Filter{}, 3},
		"kun fortidsminder": {Filter{Register: Monuments}, 1},
		"kun bygninger":     {Filter{Register: Buildings}, 2},
		"værd at besøge":    {Filter{WorthVisiting: true}, 1},
		"kommune":           {Filter{Query: "skive"}, 2},
		"flertal":           {Filter{Query: "herregårde"}, 1},
		"middelalder":       {Filter{Periods: []string{"Middelalder"}}, 2},
	} {
		if _, total, err := s.Search(t.Context(), c.f, 10, 0); err != nil || total != c.want {
			t.Errorf("%s: fik %d, ventede %d (fejl %v)", name, total, c.want, err)
		}
	}
	// En bygning og et fortidsminde med samme navn er to forskellige steder.
	if _, groups, _, err := s.Groups(t.Context(), Filter{}, 10, 0); err != nil || groups != 3 {
		t.Errorf("fik %d grupper (fejl %v)", groups, err)
	}
	if e, err := s.Extras(t.Context(), 3); err != nil || !reflect.DeepEqual(e.Building, home) {
		t.Errorf("fik %+v (fejl %v)", e.Building, err)
	}
	ps, err := s.Points(t.Context(), Filter{Register: Buildings})
	if err != nil || len(ps) != 2 || ps[0].Visit != wfs.Inside || ps[1].Period != "Nyere tid" {
		t.Errorf("fik %+v (fejl %v)", ps, err)
	}
}
