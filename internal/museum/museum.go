// Package museum kender de ansvarlige museers egne navne og websteder.
package museum

import (
	_ "embed"
	"encoding/csv"
	"slices"
	"strings"
)

// museums.csv vedligeholdes i hånden. Første kolonne er navnet, som det står i
// registeret.
//
//go:embed museums.csv
var list string

type Museum struct{ Name, URL string }

var museums = parse()

func parse() map[string]Museum {
	rows, err := csv.NewReader(strings.NewReader(list)).ReadAll()
	if err != nil {
		panic("museums.csv: " + err.Error())
	}
	out := map[string]Museum{}
	for _, r := range rows[1:] {
		out[r[0]] = Museum{r[1], r[2]}
	}
	return out
}

// Lookup finder museet ud fra registerets navn. Et ukendt museum beholder navnet
// og har ingen URL.
func Lookup(register string) Museum {
	if m, ok := museums[register]; ok {
		return m
	}
	return Museum{Name: register}
}

// Unknown returnerer de navne, der mangler i listen, hver for sig og sorteret.
func Unknown(registers []string) []string {
	var out []string
	for _, r := range registers {
		if _, ok := museums[r]; !ok && r != "" {
			out = append(out, r)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}
