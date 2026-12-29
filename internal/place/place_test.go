package place

import (
	"slices"
	"testing"
)

func names(q string, limit int) []string {
	var out []string
	for _, p := range Search(q, limit) {
		out = append(out, p.Name)
	}
	return out
}

func TestSearch(t *testing.T) {
	for _, c := range []struct {
		q     string
		first []string
	}{
		{"knebel", []string{"Knebel"}},
		{"Syddj", []string{"Syddjurs Kommune"}},
		{"  AARHUS ", []string{"Aarhus", "Aarhus Kommune"}},
		{"århus", []string{"Aarhus", "Aarhus Kommune"}},
		{"møn", []string{"Møn"}},
		{"anholt", []string{"Anholt"}},
		{"christiansø", []string{"Christiansø"}},
		{"ærø", []string{"Ærø", "Ærø Kommune", "Ærøskøbing"}},
		{"skjern", []string{"Skjern", "Ringkøbing-Skjern Kommune"}},
		{"ringkøbing-skjern k", []string{"Ringkøbing-Skjern Kommune"}},
	} {
		if got := names(c.q, len(c.first)); !slices.Equal(got, c.first) {
			t.Errorf("%q: fik %v, ventede %v", c.q, got, c.first)
		}
	}
	for _, q := range []string{"", " k ", "findes ikke", "nebel findes"} {
		if got := names(q, 5); got != nil {
			t.Errorf("%q: fik %v", q, got)
		}
	}
	if got := names("sønder", 5); len(got) != 5 {
		t.Errorf("fik %d steder, ventede 5", len(got))
	}
}

func TestDanishOrder(t *testing.T) {
	var towns []string
	for _, p := range places {
		if p.Kind == "city" || p.Kind == "town" {
			towns = append(towns, p.Name)
		}
	}
	at := func(name string) int { return slices.Index(towns, name) }
	if !(at("Esbjerg") < at("Aalborg") && at("Varde") < at("Aabenraa") && at("Aabenraa") < at("Aars")) {
		t.Errorf("forkert rækkefølge: %v", towns)
	}
}

func TestList(t *testing.T) {
	municipalities := map[string]bool{}
	for _, p := range places {
		if p.Kind == "municipality" {
			municipalities[p.Name] = p.West < p.East && p.South < p.North
		}
	}
	if len(municipalities) != 98 {
		t.Errorf("%d kommuner", len(municipalities))
	}
	for _, p := range places {
		if p.West < 7 || p.East > 16 || p.South < 54 || p.North > 58 || p.Kind != "municipality" && p.Kind != "island" && !municipalities[p.Municipality] {
			t.Errorf("uventet: %+v", p)
		}
	}
}
