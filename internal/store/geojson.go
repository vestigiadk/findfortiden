package store

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"math"
)

type geoFeature struct {
	Type       string        `json:"type"`
	ID         int           `json:"id"`
	Properties geoProperties `json:"properties"`
	Geometry   geoPoint      `json:"geometry"`
}

type geoProperties struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	Period     string `json:"period"`
	Attraction string `json:"attraction,omitempty"`
	Sign       bool   `json:"sign,omitempty"`
	Group      int    `json:"group,omitempty"`
	Visit      string `json:"visit,omitempty"`
	Church     bool   `json:"church,omitempty"`
}

type geoPoint struct {
	Type        string     `json:"type"`
	Coordinates [2]float64 `json:"coordinates"`
}

// GeoJSON skriver punkterne som en FeatureCollection. Fem decimaler er cirka en meter.
func GeoJSON(ps []Point) ([]byte, error) {
	round := func(v float64) float64 { return math.Round(v*1e5) / 1e5 }
	features := make([]geoFeature, len(ps))
	for i, p := range ps {
		features[i] = geoFeature{"Feature", p.ID, geoProperties{p.ID, p.Name, p.Type, p.Period, p.Attraction, p.Sign, p.Group, p.Visit, p.Church},
			geoPoint{"Point", [2]float64{round(p.Lon), round(p.Lat)}}}
	}
	return json.Marshal(map[string]any{"type": "FeatureCollection", "features": features})
}

func gzipped(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := gz.Write(data); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
