package lex

import (
	"math"
	"regexp"
	"strings"

	"github.com/vestigiadk/fortidsminder/internal/wfs"
)

// Artiklerne i Trap Danmark bygger på samme register, men uden registerets id i
// kortdata. De genkendes derfor på type, navn og position. Reglerne er afstemt
// mod det lokalitetsnummer, der står i artiklerne: 0 fejl i 433 stikprøver op
// til samePoint, og 2 afvigelser i 268 op til sameName.
const (
	samePoint = 1.0  // meter; her er samme type eller samme navn nok
	sameName  = 15.0 // meter; her skal navnet også være det eneste af sin slags i landet
	// Andre kandidater inden for denne afstand kan gøre et match tvetydigt.
	searchRadius = 60.0
)

var (
	serial      = regexp.MustCompile(` - #\d+$`)
	parentheses = regexp.MustCompile(`\(.*?\)`)
	hoej        = regexp.MustCompile(`høie?( |$)`)
	gammel      = regexp.MustCompile(`(^| )gl( |$)`)
	punctuation = strings.NewReplacer("-", " ", "–", " ", ".", " ", ",", " ", "'", " ", "’", " ", `"`, " ", "/", " ", "_", " ")
	// Trap Danmark bruger ét navn for tre af registerets typer.
	aliases = map[string][]string{"Dysse eller jættestue": {"Megalitgrav (uspecificeret type)", "Dysse", "Jættestue"}}
)

// normalize udligner stavemåder: "Kraghøi" og "Krag-Høj" er samme navn.
func normalize(s string) string {
	s = strings.ReplaceAll(strings.ToLower(s), "aa", "å")
	s = punctuation.Replace(parentheses.ReplaceAllString(s, ""))
	s = strings.Join(strings.Fields(s), " ")
	s = gammel.ReplaceAllString(hoej.ReplaceAllString(s, "høj$1"), "${1}gamle$2")
	return strings.ReplaceAll(s, " ", "")
}

type article struct {
	Place
	x, y       float64
	types      map[string]bool // nil, hvis titlen ikke begynder med en type
	name, full string
}

// parse deler titler som "Rundhøj, mv., Kathøj - #2" i type og navn.
func parse(p Place, types map[string]bool) article {
	title := serial.ReplaceAllString(p.Name, "")
	a := article{Place: p, name: normalize(title), full: normalize(title)}
	a.x, a.y = utm32(p.Lat, p.Lon)
	kind, name, ok := strings.Cut(title, ", ")
	if !ok {
		return a
	}
	if alias := aliases[kind]; alias != nil {
		a.types = map[string]bool{}
		for _, t := range alias {
			a.types[normalize(t)] = true
		}
	} else if types[normalize(kind)] {
		a.types = map[string]bool{normalize(kind): true}
	} else {
		return a
	}
	a.name = normalize(strings.TrimPrefix(name, "mv., "))
	return a
}

type candidate struct {
	article, monument int
	distance          float64
	named             bool
}

type cell struct{ x, y int }

func cellOf(x, y float64) cell {
	return cell{int(math.Floor(x / searchRadius)), int(math.Floor(y / searchRadius))}
}

// match finder højst én artikel til hvert fortidsminde og omvendt.
func match(ms []wfs.Monument, places []Place) map[int]wfs.Article {
	types, names, titles := map[string]bool{}, map[string]int{}, map[string]int{}
	grid := map[cell][]int{}
	for i, m := range ms {
		types[normalize(m.Type)] = true
		names[normalize(m.Name)]++
		grid[cellOf(m.X, m.Y)] = append(grid[cellOf(m.X, m.Y)], i)
	}
	var articles []article
	for _, p := range places {
		if strings.HasPrefix(p.URL, "https://trap.lex.dk/") {
			a := parse(p, types)
			titles[a.name]++
			articles = append(articles, a)
		}
	}

	byArticle, byMonument := map[int][]candidate{}, map[int][]candidate{}
	for i, a := range articles {
		center := cellOf(a.x, a.y)
		for dx := -1; dx <= 1; dx++ {
			for dy := -1; dy <= 1; dy++ {
				for _, j := range grid[cell{center.x + dx, center.y + dy}] {
					m := ms[j]
					d := math.Hypot(m.X-a.x, m.Y-a.y)
					if d > searchRadius || a.types != nil && !a.types[normalize(m.Type)] {
						continue
					}
					name := normalize(m.Name)
					named := name == a.name || name == a.full
					if !named && (a.types == nil || d > 2*samePoint) {
						continue
					}
					c := candidate{i, j, d, named}
					byArticle[i] = append(byArticle[i], c)
					byMonument[j] = append(byMonument[j], c)
				}
			}
		}
	}

	out := map[int]wfs.Article{}
	for i, cs := range byArticle {
		for _, c := range cs {
			unique := c.named && names[normalize(ms[c.monument].Name)] == 1 && titles[articles[i].name] == 1
			if c.distance > samePoint && !(unique && c.distance <= sameName) {
				continue
			}
			if clear(c, cs) && clear(c, byMonument[c.monument]) {
				out[ms[c.monument].ID] = wfs.Article{Title: articles[i].Name, URL: articles[i].URL}
			}
		}
	}
	return out
}

// clear afgør, om c ligger tydeligt nærmere end alle andre kandidater. Høje i en
// gruppe ligger ofte få meter fra hinanden.
func clear(c candidate, others []candidate) bool {
	for _, o := range others {
		if o != c && o.distance < max(2, 3*c.distance+1) {
			return false
		}
	}
	return true
}

// utm32 omregner bredde og længde til EPSG:25832, som registeret bruger.
func utm32(lat, lon float64) (x, y float64) {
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
