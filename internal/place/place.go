// Package place finder byer, øer og kommuner ud fra navnet.
package place

import (
	_ "embed"
	"encoding/csv"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"github.com/vestigiadk/findfortiden/internal/store"
)

// places.csv hentes med scripts/places.py. Data er © OpenStreetMaps bidragydere
// og under ODbL.
//
//go:embed places.csv
var list string

type Place struct {
	Name, Kind   string
	Municipality string // tom for kommuner og øer
	// Kommuner og øer fylder et område. For andre steder er vest lig øst og syd lig nord.
	West, South, East, North float64

	key string
}

// De største først, når flere steder passer lige godt.
var kinds = []string{"city", "town", "island", "municipality", "village", "suburb", "hamlet"}

var places = parse()

func parse() []Place {
	rows, err := csv.NewReader(strings.NewReader(list)).ReadAll()
	if err != nil {
		panic("places.csv: " + err.Error())
	}
	out := make([]Place, len(rows)-1)
	for i, r := range rows[1:] {
		p := Place{Name: r[0], Kind: r[1], Municipality: r[2], key: store.Normalize(r[0])}
		for j, v := range []*float64{&p.West, &p.South, &p.East, &p.North} {
			if *v, err = strconv.ParseFloat(r[3+j], 64); err != nil {
				panic("places.csv: " + err.Error())
			}
		}
		if !slices.Contains(kinds, p.Kind) {
			panic("places.csv: ukendt slags " + p.Kind)
		}
		out[i] = p
	}
	danish := collate.New(language.Danish)
	slices.SortStableFunc(out, func(a, b Place) int {
		if c := slices.Index(kinds, a.Kind) - slices.Index(kinds, b.Kind); c != 0 {
			return c
		}
		if c := danish.CompareString(a.Name, b.Name); c != 0 {
			return c
		}
		return danish.CompareString(a.Municipality, b.Municipality)
	})
	return out
}

// Search returnerer højst limit steder, hvor et af ordene i navnet begynder med
// query. Først kommer hele navne, så navne, der begynder med query, og så resten.
func Search(query string, limit int) []Place {
	q := store.Normalize(query)
	if len([]rune(q)) < 2 {
		return nil
	}
	var ranked [3][]Place
	for _, p := range places {
		switch {
		case p.key == q:
			ranked[0] = append(ranked[0], p)
		case strings.HasPrefix(p.key, q):
			ranked[1] = append(ranked[1], p)
		case strings.Contains(p.key, " "+q) || strings.Contains(p.key, "-"+q):
			ranked[2] = append(ranked[2], p)
		}
	}
	found := slices.Concat(ranked[:]...)
	return found[:min(limit, len(found))]
}
