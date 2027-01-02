package kind

import (
	"slices"
	"testing"
)

func TestGroup(t *testing.T) {
	for kind, want := range map[string]string{"Rundhøj": "Grave og gravhøje", "Runesten": "Runesten og andre sten", "Ny type i registeret": Other} {
		if got := Group(kind); got != want {
			t.Errorf("%s: fik %q, ventede %q", kind, got, want)
		}
	}
}

func TestTypesHaveOneGroup(t *testing.T) {
	if n := len(slices.Compact(slices.Clone(known))); n != len(known) {
		t.Errorf("en type står i flere grupper: %d af %d er unikke", n, len(known))
	}
	for g := range members {
		if _, clash := groupOf[g]; clash {
			t.Errorf("%q er både en gruppe og en type", g)
		}
	}
}

func TestWordsBelongToTypes(t *testing.T) {
	for k := range words {
		if _, ok := groupOf[k]; !ok {
			t.Errorf("%q er ikke en type", k)
		}
	}
}

func TestExpand(t *testing.T) {
	types, notOther := Expand([]string{"Mindesmærker og krigergrave", "Runesten"})
	if len(types) != 5 || !slices.Contains(types, "Krigergrav") || !slices.Contains(types, "Runesten") || notOther != nil {
		t.Errorf("fik %v, %v", types, notOther)
	}
	if types, notOther = Expand([]string{Other}); len(types) != 0 || !slices.Contains(notOther, "Rundhøj") {
		t.Errorf("fik %v, %v", types, notOther)
	}
}
