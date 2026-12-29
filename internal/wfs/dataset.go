package wfs

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

const (
	// Et fuldt datasæt fylder cirka 1 MB komprimeret og 9 MB udpakket.
	maxUnpacked = 64 << 20
	maxRecords  = maxPages * PageSize
)

// Write skriver datasættet som gzippet JSON med én post pr. linje.
func Write(w io.Writer, ms []Monument) error {
	gz := gzip.NewWriter(w)
	enc := json.NewEncoder(gz)
	for _, m := range ms {
		if err := enc.Encode(m); err != nil {
			return err
		}
	}
	return gz.Close()
}

// Read læser et datasæt fra Write. Gzip-kontrolsummen afslører afkortede filer.
func Read(r io.Reader) ([]Monument, error) { return read(r, maxUnpacked) }

func read(r io.Reader, limit int64) ([]Monument, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("ikke et gzippet datasæt: %w", err)
	}
	unpacked := &io.LimitedReader{R: gz, N: limit + 1}
	dec := json.NewDecoder(unpacked)
	dec.DisallowUnknownFields()
	var out []Monument
	seen := map[int]bool{}
	for {
		var m Monument
		err := dec.Decode(&m)
		if unpacked.N <= 0 {
			return nil, errors.New("datasættet er for stort")
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("post %d: %w", len(out)+1, err)
		}
		switch {
		case m.ID <= 0:
			return nil, fmt.Errorf("post %d mangler id", len(out)+1)
		case m.X == 0 || m.Y == 0:
			return nil, fmt.Errorf("lokalitet %d mangler position", m.ID)
		case seen[m.ID]:
			return nil, fmt.Errorf("lokalitet %d findes flere gange", m.ID)
		case len(out) == maxRecords:
			return nil, fmt.Errorf("mere end %d poster", maxRecords)
		}
		seen[m.ID] = true
		out = append(out, m)
	}
	if len(out) == 0 {
		return nil, errors.New("datasættet er tomt")
	}
	return out, nil
}
