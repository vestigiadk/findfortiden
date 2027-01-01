package web

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3filter"

	"github.com/vestigiadk/findfortiden/internal/account"
)

type fakeAccounts struct {
	err      error
	added    account.Marks
	remember bool
}

func (f *fakeAccounts) StartLogin(context.Context, string) (string, error) { return "token", f.err }
func (f *fakeAccounts) FinishLogin(_ context.Context, token, code string, _ bool) (string, error) {
	if token != "token" || code != "123456" {
		return "", account.ErrCode
	}
	return "session", f.err
}
func (f *fakeAccounts) check(session string) error {
	if session != "session" {
		return account.ErrSession
	}
	return f.err
}
func (f *fakeAccounts) Get(_ context.Context, session string) (account.Account, error) {
	return account.Account{Email: "gorm@example.com", CreatedAt: time.Now(), Marks: account.Marks{"saved": {1: time.Now()}, "visited": {}}, Remember: f.remember}, f.check(session)
}
func (f *fakeAccounts) Data(ctx context.Context, session string) (account.Data, error) {
	a, err := f.Get(ctx, session)
	a.Marks["visited"][404] = time.Date(2026, 7, 1, 22, 30, 0, 0, time.UTC)
	return account.Data{Account: a, Sessions: []account.Session{{UsedAt: time.Now(), Current: true}}, Logins: []account.Login{{SentAt: time.Now(), Attempts: 5}}}, err
}
func (f *fakeAccounts) Add(_ context.Context, session string, m account.Marks) error {
	f.added = m
	return f.check(session)
}
func (f *fakeAccounts) Remove(_ context.Context, session, _ string, _ int) error {
	return f.check(session)
}
func (f *fakeAccounts) Logout(context.Context, string) error           { return f.err }
func (f *fakeAccounts) Delete(_ context.Context, session string) error { return f.check(session) }

func accountRequest(t *testing.T, a Accounts, method, path, body, cookie string, header ...string) *httptest.ResponseRecorder {
	t.Helper()
	h, err := New(&fake{}, frontend, nil, a)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if cookie != "" {
		r.Header.Set("Cookie", cookie)
	}
	for i := 0; i < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestAccountFollowsContract(t *testing.T) {
	openapi3filter.RegisterBodyDecoder("application/pdf", openapi3filter.FileBodyDecoder)
	const signedIn, marks = "__Host-session=session", `{"saved":{"1":"2026-12-30T10:00:00Z"},"visited":{}}`
	for _, c := range []struct {
		method, path, body, cookie string
		err                        error
		want                       int
	}{
		{"GET", "/api/v1/account", "", "", nil, 200},
		{"GET", "/api/v1/account", "", signedIn, nil, 200},
		{"GET", "/api/v1/account", "", "__Host-session=gammel", nil, 200},
		{"GET", "/api/v1/account", "", signedIn, errors.New("hemmelig detalje"), 500},
		{"POST", "/api/v1/account/login", `{"email":"gorm@example.com"}`, "", nil, 204},
		{"POST", "/api/v1/account/login", `{"email":"gorm"}`, "", account.ErrEmail, 400},
		{"POST", "/api/v1/account/login", `ikke json`, "", nil, 400},
		{"POST", "/api/v1/account/login", `{"email":"` + strings.Repeat("a", 2000) + `"}`, "", nil, 400},
		{"POST", "/api/v1/account/login", `{"email":"gorm@example.com"}`, "", account.ErrTooMany, 429},
		{"POST", "/api/v1/account/login", `{"email":"gorm@example.com"}`, "", account.ErrTooManyToday, 429},
		{"POST", "/api/v1/account/login", `{"email":"gorm@example.com"}`, "", account.ErrQuota, 429},
		{"POST", "/api/v1/account/login", `{"email":"gorm@example.com"}`, "", errors.New("hemmelig detalje"), 500},
		{"POST", "/api/v1/account/session", `{"code":"123456"}`, "__Host-login=token", nil, 204},
		{"POST", "/api/v1/account/session", `{"code":"123456"}`, "", nil, 400},
		{"POST", "/api/v1/account/session", `{"code":"000000"}`, "__Host-login=token", nil, 400},
		{"DELETE", "/api/v1/account/session", "", signedIn, nil, 204},
		{"POST", "/api/v1/account/marks", marks, signedIn, nil, 204},
		{"POST", "/api/v1/account/marks", marks, "", nil, 401},
		{"POST", "/api/v1/account/marks", marks, signedIn, account.ErrFull, 409},
		{"POST", "/api/v1/account/marks", `{"saved":{"0":"2026-12-30T10:00:00Z"}}`, signedIn, nil, 400},
		{"POST", "/api/v1/account/marks", `{"saved":{"1":"i går"}}`, signedIn, nil, 400},
		{"DELETE", "/api/v1/account/marks/saved/1", "", signedIn, nil, 204},
		{"DELETE", "/api/v1/account/marks/saved/1", "", "", nil, 401},
		{"DELETE", "/api/v1/account/marks/saved/99999999999", "", signedIn, nil, 404},
		{"GET", "/api/v1/account/data", "", signedIn, nil, 200},
		{"GET", "/api/v1/account/data", "", "", nil, 401},
		{"GET", "/api/v1/account/data.pdf", "", signedIn, nil, 200},
		{"GET", "/api/v1/account/data.pdf", "", "", nil, 401},
		{"GET", "/api/v1/account/data.pdf", "", signedIn, errors.New("hemmelig detalje"), 500},
		{"DELETE", "/api/v1/account", "", signedIn, nil, 204},
		{"DELETE", "/api/v1/account", "", "", nil, 401},
	} {
		w := accountRequest(t, &fakeAccounts{err: c.err}, c.method, c.path, c.body, c.cookie)
		name := c.method + " " + c.path + " " + c.cookie
		if w.Code != c.want {
			t.Errorf("%s: fik %d, ventede %d", name, w.Code, c.want)
		}
		if strings.Contains(w.Body.String(), "hemmelig") {
			t.Errorf("%s afslører fejlen", name)
		}
		if c.want < 300 && w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s kan blive gemt i en cache", name)
		}
		checkContractFor(t, c.method, c.path, w)
	}
	if w := accountRequest(t, &fakeAccounts{}, "DELETE", "/api/v1/account/marks/andet/1", "", signedIn); w.Code != 404 {
		t.Errorf("ukendt slags: fik %d", w.Code)
	}
}

func TestSessionCookieIsLockedDown(t *testing.T) {
	w := accountRequest(t, &fakeAccounts{}, "POST", "/api/v1/account/session", `{"code":"123456"}`, "__Host-login=token")
	for _, c := range w.Result().Cookies() {
		if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/" || c.Domain != "" {
			t.Errorf("cookien er for åben: %v", c)
		}
	}
	if n := len(w.Result().Cookies()); n != 2 {
		t.Errorf("fik %d cookies, ventede en ny session og en slettet login", n)
	}
}

func TestCodeWithoutCookieIsExplained(t *testing.T) {
	w := accountRequest(t, &fakeAccounts{}, "POST", "/api/v1/account/session", `{"code":"123456"}`, "")
	if w.Code != 400 || !strings.Contains(w.Body.String(), "en anden browser") {
		t.Errorf("fik %d: %s", w.Code, w.Body)
	}
}

// Safari afviser sikre cookies uden HTTPS, også på ens egen maskine.
func TestLocalCookiesWorkWithoutHTTPS(t *testing.T) {
	for url, want := range map[string]string{
		"http://127.0.0.1:8080": "login=token; ", "http://localhost:8080": "login=token; ",
		"http://findfortiden.dk": "__Host-login=token; ", "http://127.0.0.1.example.com": "__Host-login=token; ",
	} {
		w := accountRequest(t, &fakeAccounts{}, "POST", url+"/api/v1/account/login", `{"email":"gorm@example.com"}`, "")
		got := w.Header().Get("Set-Cookie")
		if !strings.HasPrefix(got, want) || strings.Contains(got, "Secure") != strings.HasPrefix(want, "__Host-") || !strings.Contains(got, "HttpOnly") {
			t.Errorf("%s gav %q", url, got)
		}
	}
	if w := accountRequest(t, &fakeAccounts{}, "GET", "http://127.0.0.1:8080/api/v1/account", "", "session=session"); !strings.Contains(w.Body.String(), "gorm") {
		t.Errorf("cookien blev ikke læst: %s", w.Body)
	}
	if w := accountRequest(t, &fakeAccounts{}, "GET", "https://findfortiden.dk/api/v1/account", "", "session=session"); strings.Contains(w.Body.String(), "gorm") {
		t.Error("den rigtige side må kun tage imod den låste cookie")
	}
}

func TestOtherSitesCannotChangeAccounts(t *testing.T) {
	for _, header := range [][]string{{"Sec-Fetch-Site", "cross-site"}, {"Origin", "https://ond.example"}} {
		w := accountRequest(t, &fakeAccounts{}, "DELETE", "/api/v1/account", "", "__Host-session=session", header...)
		if w.Code != http.StatusForbidden {
			t.Errorf("%v: fik %d, ventede 403", header, w.Code)
		}
	}
}

func TestAccountsAreOffByDefault(t *testing.T) {
	for _, path := range []string{"/api/v1/account", "/konto", "/privatliv"} {
		if w := get(t, &fake{}, path); w.Code != http.StatusNotFound {
			t.Errorf("%s: fik %d, ventede 404", path, w.Code)
		}
	}
}

func TestDanishTime(t *testing.T) {
	if got := danish(time.Date(2026, 7, 1, 22, 30, 0, 0, time.UTC)); got != "2. juli 2026 kl. 00.30" {
		t.Errorf("fik %q", got)
	}
}

func TestLongPDF(t *testing.T) {
	d := apiData{Controller: controller, About: about}
	for i := range 500 {
		d.Marks = append(d.Marks, apiDataMark{Kind: "visited", MonumentID: i, Name: strings.Repeat("Ærø Åby ", i%30)})
	}
	body, err := d.pdf()
	if err != nil || !strings.HasPrefix(string(body), "%PDF-") {
		t.Errorf("fik %d bytes (fejl %v)", len(body), err)
	}
}

func TestSessionCookieLastsOnlyWhenAsked(t *testing.T) {
	const day = 24 * 60 * 60
	for _, c := range []struct {
		body     string
		remember bool
		maxAge   int
	}{{`{"code":"123456"}`, false, 0}, {`{"code":"123456","remember":false}`, false, 0}, {`{"code":"123456","remember":true}`, true, 180 * day}} {
		f := &fakeAccounts{remember: c.remember}
		for _, w := range []*httptest.ResponseRecorder{
			accountRequest(t, f, "POST", "/api/v1/account/session", c.body, "__Host-login=token"),
			accountRequest(t, f, "GET", "/api/v1/account", "", "__Host-session=session"),
		} {
			found := false
			for _, x := range w.Result().Cookies() {
				if x.Name == sessionCookie {
					found = true
					if x.MaxAge != c.maxAge || !x.Expires.IsZero() {
						t.Errorf("%s: cookien varer %d sekunder, ventede %d", c.body, x.MaxAge, c.maxAge)
					}
				}
			}
			if !found {
				t.Errorf("%s: ingen session", c.body)
			}
		}
	}
}
