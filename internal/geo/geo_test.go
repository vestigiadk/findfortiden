package geo

import (
	"math"
	"testing"
)

func TestUTM32(t *testing.T) {
	// Kontrolpunkter fra PostGIS: ST_Transform(..., 25832).
	for _, c := range []struct{ lat, lon, x, y float64 }{{56.88, 8.55, 472575.643, 6304118.408}, {55.1, 15.1, 888982.341, 6122928.564}, {57.7, 10.6, 595359.083, 6396436.575}, {54.6, 11.9, 687323.374, 6054146.910}} {
		if x, y := UTM32(c.lat, c.lon); math.Hypot(x-c.x, y-c.y) > 0.01 {
			t.Errorf("%v, %v: fik %.3f, %.3f, ventede %.3f, %.3f", c.lat, c.lon, x, y, c.x, c.y)
		}
	}
}
