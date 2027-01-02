// Package church kender landets kirker. Listen ligger i programmet, så importen ikke afhænger af en kilde mere.
package church

import (
	"bytes"
	_ "embed"
	"encoding/csv"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"

	"github.com/vestigiadk/findfortiden/internal/geo"
	"github.com/vestigiadk/findfortiden/internal/wfs"
)

const (
	// firstID holder numrene fri af fortidsmindernes og de fredede bygningers, se internal/building. Summen er
	// under grænsen for et 32-bit heltal.
	firstID = 1_500_000_000
	maxID   = math.MaxInt32 - firstID

	museum    = "https://danmarkskirker.natmus.dk/Home/GetChurch/"
	lex       = "https://lex.dk/"
	wikipedia = "https://da.wikipedia.org/wiki/"
	wikidata  = "https://www.wikidata.org/wiki/Q"
)

// churches.csv er et gennemgået udtræk fra Wikidata (CC0). Kolonnerne er nummeret i Wikidata, navn, guidens egen
// type, kommune, bredde, længde, datering, nummeret i Nationalmuseets Danmarks Kirker, Lex-id og titlen på en
// artikel på dansk Wikipedia. Dateringerne er fra Wikipedia og Wikidata og er usikre, så de begynder med
// »Formentlig«.
//
//go:embed churches.csv
var list []byte

// All returnerer alle kirker. En fejl i listen stopper programmet, og testene læser den.
func All() []wfs.Monument {
	r := csv.NewReader(bytes.NewReader(list))
	r.Comma = ';'
	rows, err := r.ReadAll()
	if err != nil {
		panic("churches.csv: " + err.Error())
	}
	out := make([]wfs.Monument, 0, len(rows)-1)
	for _, row := range rows[1:] {
		id, errID := strconv.Atoi(row[0])
		lat, errLat := strconv.ParseFloat(row[4], 64)
		lon, errLon := strconv.ParseFloat(row[5], 64)
		if errID != nil || errLat != nil || errLon != nil || id < 1 || id > maxID {
			panic(fmt.Sprintf("churches.csv: ugyldig linje %v", row))
		}
		m := wfs.Monument{ID: firstID + id, SiteNo: "Q" + row[0], Name: row[1], Type: row[2], Dating: row[6], URL: wikidata + row[0], Church: &wfs.Church{Municipality: row[3]}}
		m.X, m.Y = geo.UTM32(lat, lon)
		if row[7] != "" {
			m.Articles = append(m.Articles, wfs.Article{Title: row[1], URL: museum + row[7]})
		}
		for _, a := range []struct{ base, title string }{{lex, row[8]}, {wikipedia, row[9]}} {
			if a.title != "" {
				m.Articles = append(m.Articles, wfs.Article{Title: strings.ReplaceAll(a.title, "_", " "), URL: a.base + url.PathEscape(a.title)})
			}
		}
		out = append(out, m)
	}
	return out
}
