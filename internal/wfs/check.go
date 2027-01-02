package wfs

import (
	"errors"
	"fmt"
	"slices"
)

var ErrIncomplete = errors.New("datasættet er ufuldstændigt")

// Check afviser et datasæt, hvor en kilde tydeligvis har ændret form, eller som er hentet med en ældre udgave
// af programmet. Et omdøbt felt giver ingen fejl, når svaret læses, men er tomt i alle poster. Op til
// 10 procent af posterne må have mangler. minMarked er antallet med en seværdighed eller et skilt,
// minLinked med en artikel, minBuildings antallet af fredede bygninger og minChurches antallet af kirker.
func Check(all []Monument, minMarked, minLinked, minBuildings, minChurches int) error {
	ms := slices.DeleteFunc(slices.Clone(all), func(m Monument) bool { return m.Visit != "" || m.Church != nil })
	if n := count(all, func(m Monument) bool { return m.Church != nil }); n < minChurches {
		return fmt.Errorf("%w: kun %d kirker, ventede mindst %d", ErrIncomplete, n, minChurches)
	}
	if n := count(all, func(m Monument) bool { return m.Visit != "" }); n < minBuildings {
		return fmt.Errorf("%w: kun %d fredede bygninger, ventede mindst %d", ErrIncomplete, n, minBuildings)
	}
	fields := []struct {
		name string
		ok   func(Monument) bool
	}{
		{"navn", func(m Monument) bool { return m.Name != "" }},
		{"type", func(m Monument) bool { return m.Type != "" }},
		{"datering", func(m Monument) bool { return m.Dating != "" }},
		{"museum", func(m Monument) bool { return m.Museum != "" }},
		{"lokalitetsnummer", func(m Monument) bool { return m.SiteNo != "" }},
		{"beskyttelses-id", func(m Monument) bool { return m.ProtectionID != "" }},
		{"adresse i registeret", func(m Monument) bool { return m.URL != "" }},
		{"position i Danmark", func(m Monument) bool { return inDenmark(m.X, m.Y) }},
		{"oplysninger om faciliteter", func(m Monument) bool { return m.Access != nil }},
	}
	for _, f := range fields {
		if n := count(ms, f.ok); n*10 < len(ms)*9 {
			return fmt.Errorf("%w: kun %d af %d har %s", ErrIncomplete, n, len(ms), f.name)
		}
	}
	if n := count(ms, func(m Monument) bool { return m.Attraction != "" || m.Sign }); n < minMarked {
		return fmt.Errorf("%w: kun %d er seværdigheder eller har et skilt, ventede mindst %d", ErrIncomplete, n, minMarked)
	}
	if n := count(ms, func(m Monument) bool { return len(m.Articles) > 0 }); n < minLinked {
		return fmt.Errorf("%w: kun %d har en artikel, ventede mindst %d", ErrIncomplete, n, minLinked)
	}
	return nil
}

func count(ms []Monument, ok func(Monument) bool) int {
	n := 0
	for _, m := range ms {
		if ok(m) {
			n++
		}
	}
	return n
}

// inDenmark er et rummeligt udsnit i EPSG:25832, fra Vesterhavet til Christiansø.
func inDenmark(x, y float64) bool { return x > 430000 && x < 910000 && y > 6020000 && y < 6420000 }
