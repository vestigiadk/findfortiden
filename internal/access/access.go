package access

import (
	"math"

	"github.com/vestigiadk/findfortiden/internal/wfs"
)

const (
	parkingRadius = 1000.0 // meter
	toiletRadius  = 2000.0
	// Så tæt på skal et formidlingssted ligge, før vurderingen gælder fortidsmindet.
	siteRadius = 50.0
	// Samme facilitet kan stå i begge kilder. Så tæt på regnes de for den samme.
	sameRadius = 30.0
)

type cell struct{ x, y int }

type index map[cell][]Place

func cellOf(x, y float64) cell {
	return cell{int(math.Floor(x / 1000)), int(math.Floor(y / 1000))}
}

// each kalder f for alle steder inden for radius.
func (ix index) each(x, y, radius float64, f func(p Place, distance float64)) {
	from, to := cellOf(x-radius, y-radius), cellOf(x+radius, y+radius)
	for i := from.x; i <= to.x; i++ {
		for j := from.y; j <= to.y; j++ {
			for _, p := range ix[cell{i, j}] {
				if d := math.Hypot(p.x-x, p.y-y); d <= radius {
					f(p, d)
				}
			}
		}
	}
}

func (ix index) nearest(x, y, radius float64, ok func(Place) bool) (Place, float64, bool) {
	var best Place
	distance, found := math.Inf(1), false
	ix.each(x, y, radius, func(p Place, d float64) {
		if d < distance && ok(p) {
			best, distance, found = p, d, true
		}
	})
	return best, distance, found
}

// Link sætter oplysninger om parkering, toiletter og kørestolsadgang på alle
// fortidsminder.
func Link(ms []wfs.Monument, places []Place) {
	by := map[Kind]index{Parking: {}, Toilet: {}, Site: {}}
	for _, p := range places {
		by[p.Kind][cellOf(p.x, p.y)] = append(by[p.Kind][cellOf(p.x, p.y)], p)
	}
	parking, toilets := by[Parking].agree(), by[Toilet].agree()
	for i := range ms {
		m := &ms[i]
		a := &wfs.Access{
			Parking: facility(parking, m, parkingRadius, anyPlace),
			Toilet:  facility(toilets, m, toiletRadius, anyPlace),
		}
		if a.Toilet != nil && a.Toilet.Wheelchair != yes {
			a.WheelchairToilet = facility(toilets, m, toiletRadius, func(p Place) bool { return p.Wheelchair == yes })
		}
		if p, _, ok := by[Site].nearest(m.X, m.Y, siteRadius, func(p Place) bool { return p.Wheelchair != "" && p.Name != "" }); ok {
			a.Site = &wfs.Site{Name: p.Name, Wheelchair: p.Wheelchair}
		}
		m.Access = a
	}
}

func anyPlace(Place) bool { return true }

func facility(ix index, m *wfs.Monument, radius float64, ok func(Place) bool) *wfs.Facility {
	p, d, found := ix.nearest(m.X, m.Y, radius, ok)
	if !found {
		return nil
	}
	return &wfs.Facility{Distance: int(math.Round(d)), Lon: p.Lon, Lat: p.Lat, Wheelchair: p.Wheelchair}
}

// agree lader registreringer af samme facilitet dele oplysningen om kørestol. Er
// de uenige, gælder den dårligste vurdering: et forkert ja er værre end et forkert nej.
func (ix index) agree() index {
	rank := map[string]int{"": 0, yes: 1, limited: 2, no: 3}
	out := index{}
	for c, ps := range ix {
		for _, p := range ps {
			worst := p.Wheelchair
			ix.each(p.x, p.y, sameRadius, func(o Place, _ float64) {
				if rank[o.Wheelchair] > rank[worst] {
					worst = o.Wheelchair
				}
			})
			p.Wheelchair = worst
			out[c] = append(out[c], p)
		}
	}
	return out
}
