package web

import (
	"bytes"
	"cmp"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // Containeren skal kende dansk tid.

	"codeberg.org/go-pdf/fpdf"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

type apiData struct {
	GeneratedAt time.Time       `json:"generatedAt"`
	Controller  apiController   `json:"controller"`
	About       []apiAbout      `json:"about"`
	Account     apiDataAccount  `json:"account"`
	Marks       []apiDataMark   `json:"marks"`
	Sessions    []apiDataLogin  `json:"sessions"`
	Logins      []apiDataMailed `json:"logins"`
}

type apiController struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	CVR     string `json:"cvr"`
	Email   string `json:"email"`
}

type apiAbout struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

type apiDataAccount struct {
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

type apiDataMark struct {
	Kind       string    `json:"kind"`
	MonumentID int       `json:"monumentId"`
	Name       string    `json:"name,omitempty"`
	Type       string    `json:"type,omitempty"`
	URL        string    `json:"url"`
	MarkedAt   time.Time `json:"markedAt"`
}

type apiDataLogin struct {
	LastUsedAt time.Time `json:"lastUsedAt"`
	Current    bool      `json:"current"`
	Remember   bool      `json:"remember"`
}

type apiDataMailed struct {
	SentAt   time.Time `json:"sentAt"`
	Attempts int       `json:"attempts"`
}

// Oplysningerne står også på privatlivssiden, frontend/src/components/Privacy.tsx.
var (
	controller = apiController{"Vestigia", "Kratvej 43, 2760 Måløv", "46487982", "kontakt@vestigia.dk"}
	about      = []apiAbout{
		{"Hvad vi bruger oplysningerne til", "Vi bruger dem kun til at vise dig din egen liste på dine enheder og til at logge dig ind. Grundlaget er databeskyttelsesforordningens artikel 6, stk. 1, litra b: vi leverer den konto, du har bedt om."},
		{"Hvor de kommer fra", "Du har selv givet os dem, da du loggede ind og markerede fortidsminder."},
		{"Hvem der ellers har dem", "Scaleway i Frankrig driver server og database, og Lettermint i Holland sender mailen med koden. Vi giver ikke oplysningerne til andre. Når nogen besøger guiden, gemmer Scaleway IP-adresse, tidspunkt og browsertype i 70 dage af hensyn til drift og sikkerhed. Det er ikke knyttet til din konto."},
		{"Hvor længe vi har dem", "Til du fjerner dem eller beder os glemme dig. Sikkerhedskopier overskrives efter syv dage. Imens husker vi en slettet kontos nummer og oprettelsestidspunkt, men ikke mailadressen, så vi kan slette kontoen igen, hvis vi må gendanne en kopi. Koder sendt på mail slettes hos os efter omkring et døgn. Lettermint sletter mailen og din adresse efter 28 dage og sikkerhedskopier op til 14 dage senere. Statistik over mails, hvor adressen er erstattet af en kode, slettes efter 90 dage. Kan en mail ikke leveres, eller melder du den som spam, står adressen på Lettermints spærreliste, indtil vi fjerner den. Skriv til os, hvis du vil have den fjernet. Har du bedt om at blive husket, udløber et login efter 180 dage uden brug. Ellers udløber det efter et døgn."},
		{"Dine rettigheder", "Du kan få oplysningerne at se, rettet, slettet og udleveret, og du kan gøre indsigelse eller bede om, at brugen begrænses. Du kan klage til Datatilsynet på datatilsynet.dk."},
	}
)

func (s *server) collectData(r *http.Request) (apiData, error) {
	d, err := s.accounts.Data(r.Context(), cookie(r, sessionCookie))
	if err != nil {
		return apiData{}, err
	}
	res := apiData{
		GeneratedAt: time.Now().UTC().Truncate(time.Second), Controller: controller, About: about,
		Account: apiDataAccount{d.Email, d.CreatedAt.UTC()},
		Marks:   []apiDataMark{}, Sessions: []apiDataLogin{}, Logins: []apiDataMailed{},
	}
	var ids []int
	for kind, marks := range d.Marks {
		for id, at := range marks {
			ids = append(ids, id)
			res.Marks = append(res.Marks, apiDataMark{Kind: kind, MonumentID: id, URL: "https://" + canonicalHost + "/fortidsminde/" + strconv.Itoa(id), MarkedAt: at.UTC()})
		}
	}
	names, err := s.db.Named(r.Context(), ids)
	if err != nil {
		return apiData{}, err
	}
	for i := range res.Marks {
		n := names[res.Marks[i].MonumentID]
		res.Marks[i].Name, res.Marks[i].Type = n.Name, n.Type
	}
	slices.SortFunc(res.Marks, func(a, b apiDataMark) int {
		return cmp.Or(b.MarkedAt.Compare(a.MarkedAt), cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.MonumentID, b.MonumentID))
	})
	for _, x := range d.Sessions {
		res.Sessions = append(res.Sessions, apiDataLogin{x.UsedAt.UTC(), x.Current, x.Remember})
	}
	for _, x := range d.Logins {
		res.Logins = append(res.Logins, apiDataMailed{x.SentAt.UTC(), x.Attempts})
	}
	return res, nil
}

func attach(w http.ResponseWriter, ext string) {
	w.Header().Set("Content-Disposition", `attachment; filename="find-fortiden-mine-data.`+ext+`"`)
}

func (s *server) accountData(w http.ResponseWriter, r *http.Request) {
	d, err := s.collectData(r)
	if err != nil {
		accountFail(w, err)
		return
	}
	attach(w, "json")
	apiWrite(w, d)
}

func (s *server) accountPDF(w http.ResponseWriter, r *http.Request) {
	d, err := s.collectData(r)
	if err != nil {
		accountFail(w, err)
		return
	}
	body, err := d.pdf()
	if err != nil {
		accountFail(w, err)
		return
	}
	attach(w, "pdf")
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.Write(body)
}

var (
	danishTime, _ = time.LoadLocation("Europe/Copenhagen")
	months        = [...]string{"januar", "februar", "marts", "april", "maj", "juni", "juli", "august", "september", "oktober", "november", "december"}
)

func danish(t time.Time) string {
	t = t.In(danishTime)
	return fmt.Sprintf("%d. %s %d kl. %s", t.Day(), months[t.Month()-1], t.Year(), t.Format("15.04"))
}

func (d apiData) pdf() ([]byte, error) {
	p := fpdf.New("P", "mm", "A4", "")
	p.SetTitle("Dine data hos Find Fortiden", true)
	p.SetAuthor(d.Controller.Name, true)
	p.SetLang("da")
	p.SetCreationDate(d.GeneratedAt)
	p.AddUTF8FontFromBytes("go", "", goregular.TTF)
	p.AddUTF8FontFromBytes("go", "B", gobold.TTF)
	p.SetMargins(20, 20, 20)
	p.SetAutoPageBreak(true, 20)
	p.SetTextColor(29, 43, 42)
	p.AliasNbPages("{sider}")
	p.SetFooterFunc(func() {
		p.SetY(-14)
		p.SetFont("go", "", 8)
		p.CellFormat(0, 5, fmt.Sprintf("Side %d af {sider}", p.PageNo()), "", 0, "R", false, 0, "")
	})
	p.AddPage()

	text := func(s string) {
		p.SetFont("go", "", 10)
		p.MultiCell(0, 5, s, "", "L", false)
	}
	heading := func(s string) {
		// En overskrift må ikke stå alene nederst på siden.
		if p.GetY() > 255 {
			p.AddPage()
		}
		p.Ln(5)
		p.SetFont("go", "B", 13)
		p.MultiCell(0, 7, s, "", "L", false)
		p.Ln(1)
	}
	p.SetFont("go", "B", 20)
	p.MultiCell(0, 10, "Dine data hos Find Fortiden", "", "L", false)
	p.Ln(1)
	text("Dette er alt, vi har gemt om dig. Opgjort " + danish(d.GeneratedAt) + ", dansk tid.")

	heading("Konto")
	text("Mailadresse: " + d.Account.Email)
	text("Oprettet: " + danish(d.Account.CreatedAt))

	for _, k := range []struct{ kind, title, none string }{
		{"saved", "Gemt", "Du har ikke gemt nogen fortidsminder."},
		{"visited", "Besøgt", "Du har ikke markeret nogen fortidsminder som besøgt."},
	} {
		var marks []apiDataMark
		for _, m := range d.Marks {
			if m.Kind == k.kind {
				marks = append(marks, m)
			}
		}
		heading(fmt.Sprintf("%s (%d)", k.title, len(marks)))
		if len(marks) == 0 {
			text(k.none)
		}
		for _, m := range marks {
			if p.GetY() > 262 {
				p.AddPage()
			}
			name := m.Name
			if name == "" {
				name = "Ikke længere i registeret"
			}
			p.SetFont("go", "B", 10)
			p.MultiCell(0, 5, name, "", "L", false)
			p.SetFont("go", "", 9)
			details := []string{"nr. " + strconv.Itoa(m.MonumentID), "markeret " + danish(m.MarkedAt)}
			if m.Type != "" {
				details = append([]string{m.Type}, details...)
			}
			p.MultiCell(0, 4.5, strings.Join(details, ", "), "", "L", false)
			p.Ln(1.5)
		}
	}

	heading("Browsere, der er logget ind")
	for _, x := range d.Sessions {
		line := "Sidst brugt " + danish(x.LastUsedAt)
		if x.Current {
			line += " (den, du bruger nu)"
		}
		if x.Remember {
			line += ". Du har bedt om at blive husket."
		}
		text(line)
	}
	p.SetFont("go", "", 9)
	p.MultiCell(0, 4.5, "Tidspunktet opdateres højst én gang i døgnet. Vi gemmer ikke, hvilken enhed det er.", "", "L", false)

	heading("Koder sendt til dig på mail")
	if len(d.Logins) == 0 {
		text("Ingen inden for det seneste døgn.")
	}
	for _, x := range d.Logins {
		text("Sendt " + danish(x.SentAt))
	}

	for _, a := range d.About {
		heading(a.Title)
		text(a.Text)
	}
	heading("Dataansvarlig")
	text(d.Controller.Name + "\n" + strings.ReplaceAll(d.Controller.Address, ", ", "\n") + "\nCVR-nr.: " + d.Controller.CVR + "\n" + d.Controller.Email)

	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, fmt.Errorf("pdf: %w", err)
	}
	return buf.Bytes(), nil
}
