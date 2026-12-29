// Package geo omregner koordinater.
package geo

import "math"

// UTM32 omregner bredde og længde til EPSG:25832, som registeret bruger.
func UTM32(lat, lon float64) (x, y float64) {
	const (
		f  = 1 / 298.257222101
		n  = f / (2 - f)
		a  = 6378137 / (1 + n) * (1 + n*n/4 + n*n*n*n/64)
		k0 = 0.9996
	)
	alpha := [3]float64{n/2 - 2*n*n/3 + 5*n*n*n/16, 13*n*n/48 - 3*n*n*n/5, 61 * n * n * n / 240}
	phi, lambda := lat*math.Pi/180, (lon-9)*math.Pi/180
	e := 2 * math.Sqrt(n) / (1 + n)
	t := math.Sinh(math.Atanh(math.Sin(phi)) - e*math.Atanh(e*math.Sin(phi)))
	xi, eta := math.Atan2(t, math.Cos(lambda)), math.Atanh(math.Sin(lambda)/math.Sqrt(1+t*t))
	x, y = eta, xi
	for i, c := range alpha {
		j := 2 * float64(i+1)
		x += c * math.Cos(j*xi) * math.Sinh(j*eta)
		y += c * math.Sin(j*xi) * math.Cosh(j*eta)
	}
	return 500000 + k0*a*x, k0 * a * y
}
