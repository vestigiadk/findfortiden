// Package access finder parkering, toiletter og oplysninger om kørestolsadgang
// ved fortidsminderne.
package access

import (
	"context"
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

	"github.com/vestigiadk/findfortiden/internal/geo"
)

const (
	// OSMURL er en Overpass-tjeneste, som kan søge i OpenStreetMap.
	OSMURL = "https://overpass-api.de/api/interpreter"
	// GeoFAURL er kommunernes fælles database, Geografiske Fagdata i GeoDanmark.
	GeoFAURL = "https://geofa.geodanmark.dk/api/v2/sql/fkg"

	userAgent = "findfortiden-import/1.0"
	maxBody   = 64 << 20
)

// Færre poster end disse tyder på et ufuldstændigt svar. Overpass svarer 200,
// også når en søgning er afbrudt.
var minOSM, minGeoFA = 40000, 5000

var retryPause = 20 * time.Second

type Kind int

const (
	Parking Kind = iota
	Toilet
	Site // formidling ved et fortidsminde eller historisk sted
)

const (
	yes     = "yes"
	limited = "limited"
	no      = "no"
)

type Place struct {
	Kind       Kind
	Name       string
	Lat, Lon   float64
	Wheelchair string // yes, limited, no eller tom
	x, y       float64
}

func newPlace(kind Kind, name string, lat, lon float64, wheelchair string) Place {
	p := Place{Kind: kind, Name: strings.TrimSpace(name), Lat: lat, Lon: lon, Wheelchair: wheelchair}
	p.x, p.y = geo.UTM32(lat, lon)
	return p
}

const osmQuery = `[out:csv(::lat,::lon,amenity,access,wheelchair,"toilets:wheelchair";false;"\t")][timeout:90];
area["ISO3166-1"="DK"][admin_level=2]->.dk;
nwr(area.dk)[amenity~"^(toilets|parking)$"];
out center;`

// FetchOSM henter offentligt tilgængelige parkeringspladser og toiletter.
func FetchOSM(ctx context.Context, client *http.Client, source string) ([]Place, error) {
	body, err := request(ctx, client, source, url.Values{"data": {osmQuery}})
	if err != nil {
		return nil, err
	}
	r := csv.NewReader(strings.NewReader(string(body)))
	r.Comma, r.LazyQuotes, r.FieldsPerRecord = '\t', true, 6
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) < minOSM {
		return nil, fmt.Errorf("fik %d poster, ventede mindst %d", len(rows), minOSM)
	}
	var out []Place
	for _, row := range rows {
		lat, err1 := strconv.ParseFloat(row[0], 64)
		lon, err2 := strconv.ParseFloat(row[1], 64)
		if err := errors.Join(err1, err2); err != nil {
			return nil, err
		}
		// Uden access er stedet normalt åbent for alle. Kunder, beboere og private udelades.
		if !slices.Contains([]string{"", "yes", "permissive", "public", "destination"}, row[3]) {
			continue
		}
		kind, wheelchair := Parking, row[4]
		if row[2] == "toilets" {
			kind = Toilet
			if row[5] != "" {
				wheelchair = row[5]
			}
		}
		if wheelchair == "designated" {
			wheelchair = yes
		}
		if !slices.Contains([]string{yes, limited, no}, wheelchair) {
			wheelchair = ""
		}
		out = append(out, newPlace(kind, "", lat, lon, wheelchair))
	}
	return out, nil
}

// Typerne er 1012 toilet, 1291 holdeplads (især P-pladser i skove), 1351
// parkeringsplads, 5072 formidling af fortidsminder og 5082 historiske steder.
// Status 3 er gældende, og off_kode 1 er synlig for alle.
const geoFAQuery = `SELECT facil_ty_k AS type, handicap_k AS handicap, navn AS name, ST_Y(g) AS lat, ST_X(g) AS lon
FROM (SELECT *, (ST_Dump(ST_Transform(geometri, 4326))).geom AS g FROM fkg.t_5800_fac_pkt
WHERE facil_ty_k IN (1012, 1291, 1351, 5072, 5082) AND statuskode = 3 AND off_kode = 1) AS f`

var geoFAKinds = map[int]Kind{1012: Toilet, 1291: Parking, 1351: Parking, 5072: Site, 5082: Site}

// 4 er "Handicapvenligt". Det er svagere end "Handicapegnet" og tæller som delvist.
var geoFAWheelchair = map[int]string{1: yes, 2: limited, 3: no, 4: limited}

// FetchGeoFA henter kommunernes og Naturstyrelsens faciliteter.
func FetchGeoFA(ctx context.Context, client *http.Client, source string) ([]Place, error) {
	body, err := request(ctx, client, source, url.Values{"q": {geoFAQuery}})
	if err != nil {
		return nil, err
	}
	var res struct {
		Features []struct {
			Properties struct {
				Type     int
				Handicap *int
				Name     string
				Lat, Lon float64
			}
		}
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, err
	}
	if len(res.Features) < minGeoFA {
		return nil, fmt.Errorf("fik %d poster, ventede mindst %d", len(res.Features), minGeoFA)
	}
	out := make([]Place, 0, len(res.Features))
	for _, f := range res.Features {
		p := f.Properties
		kind, ok := geoFAKinds[p.Type]
		if !ok {
			return nil, fmt.Errorf("ukendt type %d", p.Type)
		}
		wheelchair := ""
		if p.Handicap != nil {
			wheelchair = geoFAWheelchair[*p.Handicap]
		}
		out = append(out, newPlace(kind, p.Name, p.Lat, p.Lon, wheelchair))
	}
	return out, nil
}

// request prøver igen, hvis tjenesten er optaget. Det er Overpass jævnligt.
func request(ctx context.Context, client *http.Client, source string, form url.Values) ([]byte, error) {
	for attempt := 1; ; attempt++ {
		body, status, err := get(ctx, client, source, form)
		if err != nil || status == http.StatusOK {
			return body, err
		}
		if status != http.StatusTooManyRequests && status < 500 || attempt == 3 {
			return nil, fmt.Errorf("svarede %d", status)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(retryPause):
		}
	}
}

func get(ctx context.Context, client *http.Client, source string, form url.Values) ([]byte, int, error) {
	// GeoFA læser mellemrum forkert, både i POST og skrevet som plus.
	query := strings.ReplaceAll(form.Encode(), "+", "%20")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source+"?"+query, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", userAgent)
	res, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if err == nil && len(body) > maxBody {
		err = errors.New("svaret er for stort")
	}
	return body, res.StatusCode, err
}
