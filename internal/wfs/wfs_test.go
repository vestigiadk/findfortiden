package wfs

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

const head = `<?xml version="1.0"?><wfs:FeatureCollection xmlns:wfs="http://www.opengis.net/wfs/2.0" xmlns:ff="https://kulturarv.slks.dk/api/ows/ff" xmlns:gml="http://www.opengis.net/gml/3.2">`

func member(id int, pos string) string {
	return fmt.Sprintf(`<wfs:member><ff:lokalitet_beskyttet><ff:id>%d</ff:id><ff:sted_lok_nr>110110-155</ff:sted_lok_nr><ff:litra/><ff:beskyttelses_id>1304132</ff:beskyttelses_id><ff:stednavn>Testhøj</ff:stednavn><ff:ansvarligt_museum>Testmuseet</ff:ansvarligt_museum><ff:beskyttelseslinje>JA</ff:beskyttelseslinje><ff:anlaeg_type>Rundhøj</ff:anlaeg_type><ff:datering_type>1919-39,  Mellemskrigstiden</ff:datering_type><ff:url>https://kulturarv.slks.dk/lokaliteter/%d</ff:url><ff:geometri><gml:Point><gml:pos>%s</gml:pos></gml:Point></ff:geometri></ff:lokalitet_beskyttet></wfs:member>`, id, id, pos)
}

func TestParse(t *testing.T) {
	ms, err := Parse(strings.NewReader(head + member(7, "472674 6304236.5") + `</wfs:FeatureCollection>`))
	if err != nil {
		t.Fatal(err)
	}
	want := Monument{ID: 7, SiteNo: "110110-155", ProtectionID: "1304132", Name: "Testhøj", Museum: "Testmuseet",
		ProtectionZone: true, Type: "Rundhøj", Dating: "1919-39, Mellemskrigstiden",
		URL: "https://kulturarv.slks.dk/lokaliteter/7", X: 472674, Y: 6304236.5}
	if len(ms) != 1 || !reflect.DeepEqual(ms[0], want) {
		t.Fatalf("fik %+v, ventede %+v", ms, want)
	}
}

func TestParseRejectsBadResponses(t *testing.T) {
	for name, body := range map[string]string{
		"fejlrapport":    `<ows:ExceptionReport xmlns:ows="http://www.opengis.net/ows/1.1"/>`,
		"html":           `<html></html>`,
		"tomt":           ``,
		"afkortet":       head + member(1, "1 2"),
		"uden position":  head + member(1, "") + `</wfs:FeatureCollection>`,
		"forkert tal":    head + member(1, "a b") + `</wfs:FeatureCollection>`,
		"uden gyldig id": head + member(0, "1 2") + `</wfs:FeatureCollection>`,
	} {
		if _, err := Parse(strings.NewReader(body)); err == nil {
			t.Errorf("%s: ventede en fejl", name)
		}
	}
}

func TestFetchPages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := map[string]string{"0": member(1, "1 2") + member(2, "1 2"), "2": member(3, "1 2")}[r.URL.Query().Get("startIndex")]
		fmt.Fprint(w, head+body+`</wfs:FeatureCollection>`)
	}))
	defer srv.Close()
	ms, err := Client{URL: srv.URL, HTTP: srv.Client(), PageSize: 2}.Fetch(context.Background())
	if err != nil || len(ms) != 3 {
		t.Fatalf("fik %d poster, fejl %v", len(ms), err)
	}
}
