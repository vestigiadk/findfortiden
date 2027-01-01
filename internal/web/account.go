package web

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/vestigiadk/findfortiden/internal/account"
)

// Accounts er brugernes konti. Den er nil, når konti ikke er slået til.
type Accounts interface {
	StartLogin(ctx context.Context, email string) (token string, err error)
	FinishLogin(ctx context.Context, token, code string, remember bool) (session string, err error)
	Get(ctx context.Context, session string) (account.Account, error)
	Data(ctx context.Context, session string) (account.Data, error)
	Add(ctx context.Context, session string, marks account.Marks) error
	Remove(ctx context.Context, session, kind string, monument int) error
	Logout(ctx context.Context, session string) error
	Delete(ctx context.Context, session string) error
}

// __Host- gør, at browseren kun tager imod cookien over HTTPS og kun sender den til netop denne adresse.
const (
	loginCookie   = "__Host-login"
	sessionCookie = "__Host-session"

	maxCodesPerHour = 10 // til samme forbindelse, som en skole eller et bibliotek kan være fælles om

	maxLoginBody = 1 << 10
	maxMarksBody = 6 << 20
)

type apiMarks struct {
	Saved   map[int]time.Time `json:"saved"`
	Visited map[int]time.Time `json:"visited"`
}

type apiAccount struct {
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
	Marks     apiMarks  `json:"marks"`
}

type apiSession struct {
	Account *apiAccount `json:"account"`
}

func (s *server) registerAccounts(mux *http.ServeMux) {
	// Afviser ændringer, som en anden hjemmeside beder browseren om.
	protect := http.NewCrossOriginProtection()
	protect.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		problem(w, http.StatusForbidden, "Kaldet kom fra en anden side.")
	}))
	handle := func(pattern string, h http.HandlerFunc) {
		mux.Handle(pattern, protect.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			h(w, r)
		})))
	}
	handle("GET /api/v1/account", s.accountGet)
	handle("DELETE /api/v1/account", s.accountDelete)
	handle("GET /api/v1/account/data", s.accountData)
	handle("GET /api/v1/account/data.pdf", s.accountPDF)
	handle("POST /api/v1/account/login", s.accountLogin)
	handle("POST /api/v1/account/session", s.accountSession)
	handle("DELETE /api/v1/account/session", s.accountLogout)
	handle("POST /api/v1/account/marks", s.accountAdd)
	handle("DELETE /api/v1/account/marks/{kind}/{id}", s.accountRemove)
	for path, title := range map[string]string{"/konto": "Din konto", "/konto/data": "Dine data", "/privatliv": "Privatliv"} {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, _ *http.Request) {
			s.page(w, http.StatusOK, title+" – "+siteTitle, siteDescription)
		})
	}
}

// isLocal er sand under udvikling, hvor siden åbnes uden HTTPS på ens egen maskine. Safari afviser
// sikre cookies dér. En browser kan kun nå den rigtige server med serverens eget navn.
func isLocal(r *http.Request) bool {
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return r.TLS == nil && (host == "localhost" || host == "127.0.0.1")
}

// setCookie sætter en cookie. Uden levetid forsvinder den, når browseren lukkes, og uden værdi slettes den.
func setCookie(w http.ResponseWriter, r *http.Request, name, value string, life time.Duration) {
	c := &http.Cookie{Name: name, Value: value, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: int(life.Seconds())}
	if isLocal(r) {
		c.Name, c.Secure = strings.TrimPrefix(name, "__Host-"), false
	}
	if value == "" {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

func cookieLife(remember bool) time.Duration {
	if remember {
		return account.SessionLifetime
	}
	return 0
}

func cookie(r *http.Request, name string) string {
	if isLocal(r) {
		name = strings.TrimPrefix(name, "__Host-")
	}
	if c, err := r.Cookie(name); err == nil {
		return c.Value
	}
	return ""
}

func readBody(w http.ResponseWriter, r *http.Request, limit int64, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit)).Decode(v); err != nil {
		problem(w, http.StatusBadRequest, "Oplysningerne kunne ikke læses.")
		return false
	}
	return true
}

func accountFail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, account.ErrEmail):
		problem(w, http.StatusBadRequest, "Skriv en hel mailadresse, for eksempel navn@eksempel.dk.")
	case errors.Is(err, account.ErrCode):
		problem(w, http.StatusBadRequest, "Koden er forkert eller udløbet. Tjek den nyeste mail, eller få en ny kode.")
	case errors.Is(err, account.ErrQuota):
		problem(w, http.StatusTooManyRequests, "Vi kan ikke sende flere koder lige nu. Prøv igen i morgen. Guiden virker også uden konto.")
	case errors.Is(err, account.ErrTooManyToday):
		problem(w, http.StatusTooManyRequests, "Der er sendt for mange koder til adressen i dag. Prøv igen i morgen.")
	case errors.Is(err, account.ErrTooMany):
		problem(w, http.StatusTooManyRequests, "Der er sendt for mange koder. Vent et kvarter, og prøv igen.")
	case errors.Is(err, account.ErrSession):
		problem(w, http.StatusUnauthorized, "Du er ikke logget ind længere.")
	case errors.Is(err, account.ErrFull):
		problem(w, http.StatusConflict, "Der er ikke plads til flere steder på kontoen.")
	default:
		apiFail(w, http.StatusInternalServerError, err)
	}
}

func (s *server) accountLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email string `json:"email"`
	}
	if !readBody(w, r, maxLoginBody, &in) {
		return
	}
	if !s.codes.allow(clientNetwork(r), time.Now()) {
		problem(w, http.StatusTooManyRequests, "Der er sendt for mange koder fra din forbindelse. Prøv igen om en time.")
		return
	}
	token, err := s.accounts.StartLogin(r.Context(), in.Email)
	if err != nil {
		accountFail(w, err)
		return
	}
	setCookie(w, r, loginCookie, token, account.CodeLifetime)
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) accountSession(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code     string `json:"code"`
		Remember bool   `json:"remember"`
	}
	if !readBody(w, r, maxLoginBody, &in) {
		return
	}
	token := cookie(r, loginCookie)
	if token == "" {
		problem(w, http.StatusBadRequest, "Koden er udløbet, eller du har bedt om den i en anden browser. Få en ny kode her. Hjælper det ikke, så tjek, at browseren tillader cookies.")
		return
	}
	session, err := s.accounts.FinishLogin(r.Context(), token, in.Code, in.Remember)
	if err != nil {
		accountFail(w, err)
		return
	}
	setCookie(w, r, loginCookie, "", 0)
	setCookie(w, r, sessionCookie, session, cookieLife(in.Remember))
	w.WriteHeader(http.StatusNoContent)
}

// accountGet svarer også uden login, så siden kan spørge uden at få en fejl.
func (s *server) accountGet(w http.ResponseWriter, r *http.Request) {
	session := cookie(r, sessionCookie)
	res := apiSession{}
	if session != "" {
		a, err := s.accounts.Get(r.Context(), session)
		switch {
		case errors.Is(err, account.ErrSession):
			setCookie(w, r, sessionCookie, "", 0)
		case err != nil:
			accountFail(w, err)
			return
		default:
			setCookie(w, r, sessionCookie, session, cookieLife(a.Remember))
			res.Account = &apiAccount{a.Email, a.CreatedAt.UTC(), apiMarks{a.Marks["saved"], a.Marks["visited"]}}
		}
	}
	apiWrite(w, res)
}

func (s *server) accountDelete(w http.ResponseWriter, r *http.Request) {
	if err := s.accounts.Delete(r.Context(), cookie(r, sessionCookie)); err != nil {
		accountFail(w, err)
		return
	}
	setCookie(w, r, sessionCookie, "", 0)
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) accountLogout(w http.ResponseWriter, r *http.Request) {
	if err := s.accounts.Logout(r.Context(), cookie(r, sessionCookie)); err != nil {
		accountFail(w, err)
		return
	}
	setCookie(w, r, sessionCookie, "", 0)
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) accountAdd(w http.ResponseWriter, r *http.Request) {
	var in apiMarks
	if !readBody(w, r, maxMarksBody, &in) {
		return
	}
	for _, marks := range []map[int]time.Time{in.Saved, in.Visited} {
		for id := range marks {
			if id < 1 || id > math.MaxInt32 {
				problem(w, http.StatusBadRequest, "Oplysningerne kunne ikke læses.")
				return
			}
		}
	}
	if err := s.accounts.Add(r.Context(), cookie(r, sessionCookie), account.Marks{"saved": in.Saved, "visited": in.Visited}); err != nil {
		accountFail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) accountRemove(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil || id < 1 || (kind != "saved" && kind != "visited") {
		problem(w, http.StatusNotFound, "Det, du leder efter, findes ikke.")
		return
	}
	if err := s.accounts.Remove(r.Context(), cookie(r, sessionCookie), kind, int(id)); err != nil {
		accountFail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
