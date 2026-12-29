// Package lex finder artikler på Lex (Danmarks Nationalleksikon), herunder Trap Danmark, som
// med sikkerhed handler om et bestemt fortidsminde.
package lex

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/vestigiadk/fortidsminder/internal/wfs"
)

const (
	// DefaultURL er tjenesten bag kortet på trap.lex.dk. Den leverer navn, link og
	// position for alle artikler i en kommune i ét svar.
	DefaultURL = "https://trap.lex.dk/api/map/v1/featurePoints"
	maxBody    = 16 << 20
)

// Kommunenavnene, som kortet på trap.lex.dk bruger dem.
//
//go:embed municipalities.txt
var municipalities string

// Artikler, der er valgt i hånden: fortidsmindets id, titel og adresse.
//
//go:embed curated.csv
var curatedCSV []byte

// Place er en artikel med en position.
type Place struct {
	Name string  `json:"name"`
	URL  string  `json:"url"`
	Lat  float64 `json:"latitude"`
	Lon  float64 `json:"longitude"`
}

type Client struct {
	URL  string
	HTTP *http.Client
	// Pause mellem to kald, så tjenesten ikke belastes.
	Pause time.Duration
}

// Fetch henter alle artikler med en position, én kommune ad gangen.
func (c Client) Fetch(ctx context.Context) ([]Place, error) {
	var all []Place
	seen := map[string]bool{}
	for name := range strings.Lines(municipalities) {
		name = strings.TrimSpace(name)
		places, err := c.fetch(ctx, name)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if len(places) == 0 {
			return nil, fmt.Errorf("%s: ingen artikler", name)
		}
		for _, p := range places {
			if !seen[p.URL] && validURL(p.URL) {
				seen[p.URL] = true
				all = append(all, p)
			}
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(c.Pause):
		}
	}
	return all, nil
}

func (c Client) fetch(ctx context.Context, municipality string) ([]Place, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+"?"+url.Values{"index": {municipality}}.Encode(), nil)
	if err != nil {
		return nil, err
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("svarede %s", res.Status)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxBody {
		return nil, errors.New("svaret er for stort")
	}
	var places []Place
	return places, json.Unmarshal(body, &places)
}

// validURL sikrer, at guiden kun linker til leksikonet.
func validURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && (u.Host == "lex.dk" || strings.HasSuffix(u.Host, ".lex.dk"))
}

// Link sætter artikler på fortidsminderne og returnerer antallet af
// fortidsminder, der fik mindst én. De håndudvalgte kommer først.
func Link(ms []wfs.Monument, places []Place) (int, error) {
	links, err := curated()
	if err != nil {
		return 0, err
	}
	for id, a := range match(ms, places) {
		if !slices.ContainsFunc(links[id], func(b wfs.Article) bool { return b.URL == a.URL }) {
			links[id] = append(links[id], a)
		}
	}
	linked := 0
	for i := range ms {
		if ms[i].Articles = links[ms[i].ID]; len(ms[i].Articles) > 0 {
			linked++
		}
	}
	return linked, nil
}

func curated() (map[int][]wfs.Article, error) {
	rows, err := csv.NewReader(bytes.NewReader(curatedCSV)).ReadAll()
	if err != nil {
		return nil, err
	}
	out := map[int][]wfs.Article{}
	for _, row := range rows {
		id, err := strconv.Atoi(row[0])
		if err != nil || len(row) != 3 || row[1] == "" || !validURL(row[2]) {
			return nil, fmt.Errorf("ugyldig linje i curated.csv: %v", row)
		}
		out[id] = append(out[id], wfs.Article{Title: row[1], URL: row[2]})
	}
	return out, nil
}
