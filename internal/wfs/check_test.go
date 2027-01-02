package wfs

import (
	"errors"
	"testing"
)

func TestCheck(t *testing.T) {
	full := func(change func(int, *Monument)) []Monument {
		ms := make([]Monument, 10)
		for i := range ms {
			ms[i] = Monument{ID: i + 1, SiteNo: "1", ProtectionID: "2", Name: "Høj", Museum: "Museet", Type: "Rundhøj", Dating: "Oldtid",
				URL: "https://kulturarv.slks.dk/", X: 550000, Y: 6200000, Sign: i < 3, Access: &Access{}}
			if i < 5 {
				ms[i].Articles = []Article{{Title: "A", URL: "https://lex.dk/A"}}
			}
			change(i, &ms[i])
		}
		return append(ms, Monument{ID: 99, Name: "Mølle", Visit: Inside}, Monument{ID: 100, Name: "Kirke", Church: &Church{}})
	}
	for name, change := range map[string]func(int, *Monument){
		"som det skal være":   func(int, *Monument) {},
		"enkelte uden navn":   func(i int, m *Monument) { m.Name = map[bool]string{true: "Høj"}[i > 0] },
		"et forkert sted":     func(i int, m *Monument) { m.X += float64(i/9) * 1e6 },
		"flere seværdigheder": func(_ int, m *Monument) { m.Attraction = "local" },
	} {
		if err := Check(full(change), 3, 5, 1, 1); err != nil {
			t.Errorf("%s blev afvist: %v", name, err)
		}
	}
	whole := full(func(int, *Monument) {})
	if err := Check(whole[:11], 3, 5, 1, 1); !errors.Is(err, ErrIncomplete) {
		t.Errorf("uden kirker: fik %v", err)
	}
	if err := Check(append(whole[:10:10], whole[11]), 3, 5, 1, 1); !errors.Is(err, ErrIncomplete) {
		t.Errorf("uden fredede bygninger: fik %v", err)
	}
	for name, change := range map[string]func(int, *Monument){
		"navnefeltet er omdøbt":   func(_ int, m *Monument) { m.Name = "" },
		"typefeltet er omdøbt":    func(_ int, m *Monument) { m.Type = "" },
		"dateringen er omdøbt":    func(_ int, m *Monument) { m.Dating = "" },
		"to ud af ti uden navn":   func(i int, m *Monument) { m.Name = map[bool]string{true: "Høj"}[i > 1] },
		"akserne er byttet om":    func(_ int, m *Monument) { m.X, m.Y = m.Y, m.X },
		"uden faciliteter":        func(_ int, m *Monument) { m.Access = nil },
		"hentet med gammel fetch": func(_ int, m *Monument) { m.Attraction, m.Sign = "", false },
		"uden artikler":           func(_ int, m *Monument) { m.Articles = nil },
	} {
		if err := Check(full(change), 3, 5, 1, 1); !errors.Is(err, ErrIncomplete) {
			t.Errorf("%s: fik %v", name, err)
		}
	}
}
