package museum

import (
	"net/url"
	"slices"
	"strings"
	"testing"
)

func TestList(t *testing.T) {
	if rows := strings.Count(strings.TrimSpace(list), "\n"); rows != len(museums) {
		t.Errorf("%d rækker, men %d museer: et navn står der to gange", rows, len(museums))
	}
	for register, m := range museums {
		if u, err := url.Parse(m.URL); err != nil || u.Scheme != "https" || u.Host == "" {
			t.Errorf("%s: ugyldig URL %q", register, m.URL)
		}
		if register == "" || m.Name == "" || strings.TrimSpace(register) != register || strings.TrimSpace(m.Name) != m.Name {
			t.Errorf("ugyldigt navn: %q, %q", register, m.Name)
		}
	}
}

func TestLookup(t *testing.T) {
	if got := Lookup("Moesgård Museum"); got != (Museum{"Moesgaard Museum", "https://moesgaardmuseum.dk/"}) {
		t.Errorf("fik %+v", got)
	}
	if got := Lookup("Nyt Museum"); got != (Museum{Name: "Nyt Museum"}) {
		t.Errorf("fik %+v", got)
	}
}

func TestUnknown(t *testing.T) {
	if got := Unknown([]string{"Å", "ROMU", "", "Nyt", "Nyt"}); !slices.Equal(got, []string{"Nyt", "Å"}) {
		t.Errorf("fik %v", got)
	}
}
