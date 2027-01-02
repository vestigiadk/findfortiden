package period

import "testing"

func TestOf(t *testing.T) {
	for dating, want := range map[string]string{
		"Tragtbægerkultur":                       Stone,
		"Senneolitikum":                          Stone,
		"Ældre Bronzealder per.2":                Bronze,
		"Yngre Romersk Jernalder, C3":            Iron,
		"Yngre Vikingetid":                       Viking,
		"Ældre Middelalder (1066 - 1300)":        Middle,
		"Nyere tid (1661 - )":                    Modern,
		"1919-39,  Mellemskrigstiden":            Modern,
		"Tidligt demokrati og industrialisering": Modern,
		"Oldtid":                                 Prehistory,
		"Historisk tid (1067 -)":                 Historic,
		"Udateret":                               Undated,
		"":                                       Undated,
		"Opført 1535":                            Middle,
		"Ældste del opført 1606":                 Modern,
		"Byggeår ukendt":                         Historic,
		"Noget nyt":                              Other,
		"Yngre Jernalder (Germansk jernalder og Vikingetid)": Iron,
	} {
		if got := Of(dating); got != want {
			t.Errorf("Of(%q) = %q, ventede %q", dating, got, want)
		}
	}
}
