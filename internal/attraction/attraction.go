// Package attraction finder de fortidsminder, som registeret udpeger som
// seværdigheder, eller som har et skilt på stedet.
package attraction

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/vestigiadk/findfortiden/internal/wfs"
)

const (
	// DefaultURL er tjenesten bag styrelsens egen hjemmeside. Den er åben, men ikke
	// dokumenteret. Oplysningerne findes ikke i WFS'en eller i den daglige eksport.
	DefaultURL = "https://kulturarv.slks.dk/api/ff/lokaliteter"

	userAgent = "findfortiden-import/1.0"
	pageSize  = 500
	maxPages  = 40
	maxBody   = 16 << 20
)

// Kategorierne i registeret: lokal, national og verdensarv.
var kinds = map[int]string{2: "local", 3: "national", 4: "world"}

// worldHeritage er de fortidsminder, der er på UNESCOs verdensarvsliste, men som
// registeret ikke har mærket. Kilde: styrelsens egne sider om verdensarven,
// https://slks.dk/omraader/kulturarv/verdensarv/. Fortidsminder, der blot ligger
// i et verdensarvsområde, er ikke med.
var worldHeritage = map[int]string{
	15339:  "Aggersborg", // Vikingetidens ringborge, 2023
	46729:  "Fyrkat",
	111031: "Trelleborg",
	5636:   "Nonnebakken",
	95462:  "Borgring",
	59951:  "Dronning Thyras Høi", // Jelling-monumenterne, 1994
	59952:  "Kong Gorms Høj",
}

const filter = `and(equals(isBeskyttet,'true'),or(any(formidling.sevaerdighedKategoriId,'2','3','4'),equals(formidling.harSkiltFortidsminde,'true')))`

type Mark struct {
	Attraction string // world, national, local eller tom
	Sign       bool
}

type Client struct {
	URL   string
	HTTP  *http.Client
	Pause time.Duration // mellem siderne
	Min   int           // færre fortidsminder end dette afvises
}

type page struct {
	Included []struct {
		Type       string
		ID         string
		Attributes struct {
			Category *int `json:"sevaerdighedKategoriId"`
			Sign     bool `json:"harSkiltFortidsminde"`
		}
	}
	Meta struct{ Total int }
}

// Fetch henter mærkerne for alle beskyttede fortidsminder, der har et. Kun
// kategori og skilt hentes, ikke registerets tekster.
func (c Client) Fetch(ctx context.Context) (map[int]Mark, error) {
	out := map[int]Mark{}
	for n := 1; n <= maxPages; n++ {
		p, err := c.page(ctx, n)
		if err != nil {
			return nil, fmt.Errorf("side %d: %w", n, err)
		}
		for _, r := range p.Included {
			id, err := strconv.Atoi(r.ID)
			if err != nil || r.Type != "lokalitetFormidlinger" {
				return nil, fmt.Errorf("side %d: uventet post %q %q", n, r.Type, r.ID)
			}
			m := Mark{Sign: r.Attributes.Sign}
			if r.Attributes.Category != nil {
				m.Attraction = kinds[*r.Attributes.Category]
			}
			out[id] = m
		}
		if n*pageSize >= p.Meta.Total {
			if len(out) != p.Meta.Total || len(out) < c.Min {
				return nil, fmt.Errorf("fik %d af %d, ventede mindst %d", len(out), p.Meta.Total, c.Min)
			}
			return out, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(c.Pause):
		}
	}
	return nil, errors.New("for mange sider")
}

func (c Client) page(ctx context.Context, n int) (page, error) {
	var p page
	query := url.Values{
		"filter": {filter}, "include": {"formidling"}, "sort": {"id"},
		"fields[lokaliteter]":           {"formidling"},
		"fields[lokalitetFormidlinger]": {"sevaerdighedKategoriId,harSkiltFortidsminde"},
		"page[size]":                    {strconv.Itoa(pageSize)}, "page[number]": {strconv.Itoa(n)},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+"?"+query.Encode(), nil)
	if err != nil {
		return p, err
	}
	req.Header.Set("User-Agent", userAgent)
	res, err := c.HTTP.Do(req)
	if err != nil {
		return p, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return p, fmt.Errorf("svarede %d", res.StatusCode)
	}
	if t := res.Header.Get("Content-Type"); !strings.Contains(t, "json") {
		return p, fmt.Errorf("svarede med %q", t)
	}
	return p, json.NewDecoder(io.LimitReader(res.Body, maxBody)).Decode(&p)
}

// Link sætter mærkerne på fortidsminderne, retter registeret for verdensarven og
// returnerer, hvor mange der fik et mærke.
func Link(ms []wfs.Monument, marks map[int]Mark) int {
	n := 0
	for i := range ms {
		m, ok := marks[ms[i].ID]
		if _, world := worldHeritage[ms[i].ID]; world {
			m.Attraction, ok = "world", true
		}
		if ok {
			ms[i].Attraction, ms[i].Sign = m.Attraction, m.Sign
			n++
		}
	}
	return n
}
