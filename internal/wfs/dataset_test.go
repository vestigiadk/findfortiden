package wfs

import (
	"bytes"
	"compress/gzip"
	"reflect"
	"strings"
	"testing"
)

func pack(s string) []byte {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	gz.Write([]byte(s))
	gz.Close()
	return buf.Bytes()
}

func TestDatasetRoundTrip(t *testing.T) {
	want := []Monument{
		{ID: 1, SiteNo: "110110-155", ProtectionID: "1304132", Name: "Kraghøi <æ>", Museum: "M", ProtectionZone: true, Type: "Rundhøj", Dating: "Oldtid", URL: "https://example.com/1", X: 472674.25, Y: 6304236.5, Attraction: "national", Sign: true,
			Articles: []Article{{Title: "Kraghøj", URL: "https://trap.lex.dk/Kraghøj"}}},
		{ID: 2, X: 1, Y: 2},
	}
	var buf bytes.Buffer
	if err := Write(&buf, want); err != nil {
		t.Fatal(err)
	}
	got, err := Read(&buf)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("fik %+v, fejl %v", got, err)
	}
}

func TestReadRejectsBadDatasets(t *testing.T) {
	good := `{"ID":1,"X":1,"Y":2}` + "\n"
	for name, body := range map[string][]byte{
		"tom krop":      nil,
		"ikke gzip":     []byte(good),
		"tomt datasæt":  pack(""),
		"afkortet gzip": pack(good)[:len(pack(good))-4],
		"afkortet json": pack(good + `{"ID":2`),
		"ukendt felt":   pack(`{"ID":1,"X":1,"Y":2,"Z":3}`),
		"uden id":       pack(`{"X":1,"Y":2}`),
		"uden position": pack(`{"ID":1}`),
		"dublet":        pack(good + good),
	} {
		if _, err := Read(bytes.NewReader(body)); err == nil {
			t.Errorf("%s: ventede en fejl", name)
		}
	}
}

func TestReadLimitsUnpackedSize(t *testing.T) {
	body := `{"ID":1,"X":1,"Y":2}`
	if _, err := read(bytes.NewReader(pack(body)), int64(len(body))); err != nil {
		t.Errorf("præcis på grænsen: %v", err)
	}
	if _, err := read(bytes.NewReader(pack(body+strings.Repeat(" ", 1000))), 100); err == nil || !strings.Contains(err.Error(), "for stort") {
		t.Errorf("over grænsen: %v", err)
	}
}
