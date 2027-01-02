package account

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vestigiadk/findfortiden/internal/store"
)

type outbox struct{ to, code string }

func (o *outbox) SendCode(_ context.Context, to, code string) error {
	o.to, o.code = to, code
	return nil
}

func testService(t *testing.T) (*Service, *outbox) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL er ikke sat")
	}
	pool, err := store.Connect(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	o := &outbox{}
	s := New(pool, o)
	if err := s.ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `TRUNCATE account, login, session, mark`); err != nil {
		t.Fatal(err)
	}
	return s, o
}

func login(t *testing.T, s *Service, o *outbox, email string) string {
	t.Helper()
	token, err := s.StartLogin(t.Context(), email)
	if err != nil {
		t.Fatal(err)
	}
	session, err := s.FinishLogin(t.Context(), token, o.code, true)
	if err != nil {
		t.Fatal(err)
	}
	return session
}

func exec(t *testing.T, s *Service, sql string) {
	t.Helper()
	if _, err := s.pool.Exec(t.Context(), sql); err != nil {
		t.Fatal(err)
	}
}

func TestLogin(t *testing.T) {
	s, o := testService(t)
	token, err := s.StartLogin(t.Context(), " Gorm@Example.com ")
	if err != nil || o.to != "gorm@example.com" || len(o.code) != 6 {
		t.Fatalf("fik %+v (fejl %v)", o, err)
	}
	if _, err := s.FinishLogin(t.Context(), "et andet token", o.code, true); !errors.Is(err, ErrCode) {
		t.Errorf("koden virkede i en anden browser: %v", err)
	}
	session, err := s.FinishLogin(t.Context(), token, o.code[:3]+" "+o.code[3:], true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.FinishLogin(t.Context(), token, o.code, true); !errors.Is(err, ErrCode) {
		t.Errorf("koden virkede to gange: %v", err)
	}
	if a, err := s.Get(t.Context(), session); err != nil || a.Email != "gorm@example.com" {
		t.Errorf("fik %+v (fejl %v)", a, err)
	}
	exec(t, s, `UPDATE session SET used_at = now() - interval '181 days'`)
	if _, err := s.Get(t.Context(), session); !errors.Is(err, ErrSession) {
		t.Errorf("en gammel session virker stadig: %v", err)
	}
}

func TestReview(t *testing.T) {
	s, o := testService(t)
	for _, code := range []string{"", "12345", "1234567", "abcdef"} {
		if s.AllowReview(code) == nil {
			t.Errorf("koden %q blev godtaget", code)
		}
	}
	try := func(email, code string) error {
		t.Helper()
		token, err := s.StartLogin(t.Context(), email)
		if err != nil {
			t.Fatal(err)
		}
		_, err = s.FinishLogin(t.Context(), token, code, false)
		return err
	}
	// Slået fra er testkontoen som alle andre: koden er tilfældig og sendes på mail.
	if err := try(ReviewEmail, "").Error(); err != ErrCode.Error() || o.to != ReviewEmail {
		t.Errorf("uden fast kode: fejl %q, mail til %q", err, o.to)
	}
	if err := s.AllowReview("402917"); err != nil {
		t.Fatal(err)
	}
	*o = outbox{}
	if err := try(" App-Test@findfortiden.dk", "402917"); err != nil || o.to != "" {
		t.Errorf("fast kode: fejl %v, mail til %q", err, o.to)
	}
	if err := try(ReviewEmail, "402918"); !errors.Is(err, ErrCode) {
		t.Errorf("forkert kode gav %v", err)
	}
	// Testkontoen har sin egen grænse og bruger ikke af de mails, andre kan få.
	for n := 3; n < maxReviewPerQuarter; n++ {
		if _, err := s.StartLogin(t.Context(), ReviewEmail); err != nil {
			t.Fatalf("kode nr. %d: %v", n+1, err)
		}
	}
	if _, err := s.StartLogin(t.Context(), ReviewEmail); !errors.Is(err, ErrTooMany) {
		t.Errorf("testkontoen har ingen grænse for koder: %v", err)
	}
	exec(t, s, `UPDATE login SET created_at = created_at - interval '20 minutes'`)
	for n := maxReviewPerQuarter; n < maxReviewPerDay; n++ {
		if _, err := s.StartLogin(t.Context(), ReviewEmail); err != nil {
			t.Fatalf("kode nr. %d: %v", n+1, err)
		}
	}
	exec(t, s, `UPDATE login SET created_at = created_at - interval '20 minutes'`)
	if _, err := s.StartLogin(t.Context(), ReviewEmail); !errors.Is(err, ErrTooMany) {
		t.Errorf("testkontoen har ingen grænse pr. døgn: %v", err)
	}
	exec(t, s, `INSERT INTO login (token_hash, code_hash, email) SELECT decode(md5(n::text), 'hex'), '', 'x' || n || '@example.com' FROM generate_series(1, 59) n`)
	// Den faste kode åbner ikke andres konti.
	if err := try("gorm@example.com", "402917"); o.code != "402917" && !errors.Is(err, ErrCode) || o.to != "gorm@example.com" {
		t.Errorf("anden konto: fejl %v, mail til %q", err, o.to)
	}
}

func TestCodeCannotBeGuessed(t *testing.T) {
	s, o := testService(t)
	token, err := s.StartLogin(t.Context(), "gorm@example.com")
	if err != nil {
		t.Fatal(err)
	}
	for range maxAttempts {
		if _, err := s.FinishLogin(t.Context(), token, "forkert", true); !errors.Is(err, ErrCode) {
			t.Fatal(err)
		}
	}
	if _, err := s.FinishLogin(t.Context(), token, o.code, true); !errors.Is(err, ErrCode) {
		t.Errorf("koden virker efter %d forkerte forsøg: %v", maxAttempts, err)
	}

	if token, err = s.StartLogin(t.Context(), "gorm@example.com"); err != nil {
		t.Fatal(err)
	}
	exec(t, s, `UPDATE login SET created_at = now() - interval '11 minutes'`)
	if _, err := s.FinishLogin(t.Context(), token, o.code, true); !errors.Is(err, ErrCode) {
		t.Errorf("en udløbet kode virker: %v", err)
	}
}

func TestOneCodeGivesOneSession(t *testing.T) {
	s, o := testService(t)
	token, err := s.StartLogin(t.Context(), "gorm@example.com")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	won := make(chan string, 4)
	for range 4 {
		wg.Go(func() {
			if session, err := s.FinishLogin(context.Background(), token, o.code, true); err == nil {
				won <- session
			}
		})
	}
	wg.Wait()
	if len(won) != 1 {
		t.Errorf("fik %d sessioner, ventede 1", len(won))
	}
}

func TestLimits(t *testing.T) {
	s, _ := testService(t)
	for range maxPerQuarter {
		if _, err := s.StartLogin(t.Context(), "gorm@example.com"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.StartLogin(t.Context(), "GORM@example.com"); !errors.Is(err, ErrTooMany) {
		t.Errorf("ventede ErrTooMany, fik %v", err)
	}
	if _, err := s.StartLogin(t.Context(), "thyra@example.com"); err != nil {
		t.Errorf("en anden adresse er også spærret: %v", err)
	}
	exec(t, s, `INSERT INTO login (token_hash, code_hash, email, created_at) SELECT int4send(-n), '', 'sigrid@example.com', now() - interval '2 hours' FROM generate_series(1, 10) n`)
	if _, err := s.StartLogin(t.Context(), "sigrid@example.com"); !errors.Is(err, ErrTooManyToday) {
		t.Errorf("ventede ErrTooManyToday, fik %v", err)
	}
	exec(t, s, fmt.Sprintf(`INSERT INTO login (token_hash, code_hash, email) SELECT int4send(n), '', 'x' || n FROM generate_series(1, %d) n`, maxTotal))
	if _, err := s.StartLogin(t.Context(), "harald@example.com"); !errors.Is(err, ErrQuota) {
		t.Errorf("ventede ErrQuota, fik %v", err)
	}
	exec(t, s, `UPDATE login SET created_at = now() - interval '25 hours'`)
	if _, err := s.StartLogin(t.Context(), "gorm@example.com"); err != nil {
		t.Errorf("grænsen gælder stadig dagen efter: %v", err)
	}
}

func TestEmail(t *testing.T) {
	for _, bad := range []string{"", "gorm", "gorm@jelling", "Gorm <gorm@example.com>", "a@example.com, b@example.com", "a@example.com\r\nBcc: b@example.com", strings.Repeat("a", 250) + "@example.com"} {
		if got, err := normalizeEmail(bad); !errors.Is(err, ErrEmail) {
			t.Errorf("%q blev godtaget som %q", bad, got)
		}
	}
}

func TestMarks(t *testing.T) {
	s, o := testService(t)
	gorm, thyra := login(t, s, o, "gorm@example.com"), login(t, s, o, "thyra@example.com")
	first, later := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC), time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	for _, m := range []Marks{{"saved": {1: first, 2: first}, "visited": {1: first}}, {"saved": {1: later, 3: later}}} {
		if err := s.Add(t.Context(), gorm, m); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Remove(t.Context(), gorm, "saved", 2); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove(t.Context(), thyra, "saved", 1); err != nil {
		t.Fatal(err)
	}
	a, err := s.Get(t.Context(), gorm)
	if err != nil || len(a.Marks["saved"]) != 2 || !a.Marks["saved"][1].Equal(first) || !a.Marks["saved"][3].Equal(later) || len(a.Marks["visited"]) != 1 {
		t.Errorf("fik %+v (fejl %v)", a.Marks, err)
	}
	if a, err := s.Get(t.Context(), thyra); err != nil || len(a.Marks["saved"]) != 0 {
		t.Errorf("Thyra ser Gorms mærker: %+v (fejl %v)", a.Marks, err)
	}
	for _, session := range []string{"", "opdigtet"} {
		if err := s.Add(t.Context(), session, Marks{"saved": {1: first}}); !errors.Is(err, ErrSession) {
			t.Errorf("session %q: %v", session, err)
		}
	}
}

func TestLogoutAndDelete(t *testing.T) {
	s, o := testService(t)
	phone, computer := login(t, s, o, "gorm@example.com"), login(t, s, o, "gorm@example.com")
	if err := s.Add(t.Context(), phone, Marks{"saved": {1: time.Now()}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Logout(t.Context(), phone); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(t.Context(), phone); !errors.Is(err, ErrSession) {
		t.Errorf("sessionen virker efter log ud: %v", err)
	}
	if a, err := s.Get(t.Context(), computer); err != nil || len(a.Marks["saved"]) != 1 {
		t.Errorf("den anden enhed blev også logget ud: %+v (fejl %v)", a, err)
	}
	d, err := s.Data(t.Context(), computer)
	if err != nil || len(d.Sessions) != 1 || !d.Sessions[0].Current || len(d.Logins) != 2 || len(d.Marks["saved"]) != 1 {
		t.Errorf("fik %+v (fejl %v)", d, err)
	}
	if err := s.Delete(t.Context(), computer); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := s.pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM account) + (SELECT count(*) FROM login) + (SELECT count(*) FROM session) + (SELECT count(*) FROM mark)`).Scan(&left); err != nil || left != 0 {
		t.Errorf("%d rækker er tilbage efter sletning (fejl %v)", left, err)
	}
}

func TestDeleteAgainAfterRestore(t *testing.T) {
	s, o := testService(t)
	phone := login(t, s, o, "gorm@example.com")
	login(t, s, o, "thyra@example.com")
	exec(t, s, `DROP TABLE IF EXISTS backup; CREATE TABLE backup AS SELECT * FROM account`)
	t.Cleanup(func() { s.pool.Exec(context.Background(), `DROP TABLE IF EXISTS backup`) })

	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)
	if err := s.Delete(t.Context(), phone); err != nil {
		t.Fatal(err)
	}
	_, entry, ok := strings.Cut(strings.TrimSpace(logged.String()), "konto slettet konto=")
	if !ok || strings.Contains(logged.String(), "gorm") {
		t.Fatalf("loggen skrev %q", logged.String())
	}

	restore := `TRUNCATE account CASCADE; INSERT INTO account OVERRIDING SYSTEM VALUE SELECT * FROM backup`
	emails := func() (all string) {
		t.Helper()
		if err := s.pool.QueryRow(t.Context(), `SELECT coalesce(string_agg(email, ' ' ORDER BY email), '') FROM account`).Scan(&all); err != nil {
			t.Fatal(err)
		}
		return all
	}
	// Serveren startes efter gendannelsen.
	exec(t, s, restore)
	restarted := New(s.pool, o)
	if err := restarted.DeleteAgain(" " + entry + "\n999/2026-01-01T00:00:00Z "); err != nil {
		t.Fatal(err)
	}
	if err := restarted.ready(t.Context()); err != nil || emails() != "thyra@example.com" {
		t.Errorf("efter en genstart: %q (fejl %v)", emails(), err)
	}
	// Databasen gendannes, mens serveren kører.
	exec(t, s, restore)
	if err := restarted.Purge(t.Context()); err != nil || emails() != "thyra@example.com" {
		t.Errorf("efter oprydningen: %q (fejl %v)", emails(), err)
	}
	// En ny konto med samme id er en anden.
	exec(t, s, restore+`; UPDATE account SET created_at = created_at + interval '1 second'`)
	if err := restarted.Purge(t.Context()); err != nil || emails() != "gorm@example.com thyra@example.com" {
		t.Errorf("en ny konto blev slettet: %q (fejl %v)", emails(), err)
	}
	for _, bad := range []string{"17", "x/2026-01-01T00:00:00Z", "17/i går", "gorm@example.com"} {
		if s.DeleteAgain(bad) == nil {
			t.Errorf("%q blev godtaget", bad)
		}
	}
}

func TestLettermint(t *testing.T) {
	status, answer := http.StatusAccepted, `{"message_id":"1","status":"pending"}`
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-lettermint-token") != "nøgle" {
			t.Error("nøglen mangler")
		}
		json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(status)
		w.Write([]byte(answer))
	}))
	defer srv.Close()
	m := Lettermint{URL: srv.URL, Token: "nøgle", From: "log-ind@findfortiden.dk"}
	if err := m.SendCode(t.Context(), "gorm@example.com", "012345"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got["text"].(string), "012345") || strings.Contains(got["subject"].(string), "012345") || got["from"] != "Find Fortiden <log-ind@findfortiden.dk>" {
		t.Errorf("forkert mail: %v", got)
	}
	status, answer = http.StatusUnprocessableEntity, `{"error":{"code":"VALIDATION_ERROR","message":"Recipient 'gorm@example.com' is not a verified team member."}}`
	if err := m.SendCode(t.Context(), "gorm@example.com", "012345"); err == nil || strings.Contains(err.Error(), "gorm") || !strings.Contains(err.Error(), "VALIDATION_ERROR") {
		t.Errorf("ventede en fejl med koden og uden adressen, fik %v", err)
	}
}

func TestPurge(t *testing.T) {
	s, o := testService(t)
	login(t, s, o, "gammel@example.com")
	exec(t, s, `UPDATE login SET created_at = now() - interval '25 hours'`)
	exec(t, s, `UPDATE session SET used_at = now() - interval '181 days'`)
	login(t, s, o, "ny@example.com")
	if err := s.Purge(t.Context()); err != nil {
		t.Fatal(err)
	}
	var logins, sessions int
	if err := s.pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM login), (SELECT count(*) FROM session)`).Scan(&logins, &sessions); err != nil || logins != 1 || sessions != 1 {
		t.Errorf("%d koder og %d sessioner er tilbage, ventede 1 af hver (fejl %v)", logins, sessions, err)
	}
}

func TestLoginIsBriefUnlessRemembered(t *testing.T) {
	s, o := testService(t)
	for _, remember := range []bool{false, true} {
		token, err := s.StartLogin(t.Context(), "gorm@example.com")
		if err != nil {
			t.Fatal(err)
		}
		session, err := s.FinishLogin(t.Context(), token, o.code, remember)
		if err != nil {
			t.Fatal(err)
		}
		exec(t, s, `UPDATE session SET used_at = now() - interval '2 hours'`)
		if a, err := s.Get(t.Context(), session); err != nil || a.Remember != remember {
			t.Errorf("husk %v: fik %v (fejl %v)", remember, a.Remember, err)
		}
		var extended bool
		if err := s.pool.QueryRow(t.Context(), `SELECT used_at > now() - interval '1 minute' FROM session WHERE token_hash = $1`, hashToken(session)).Scan(&extended); err != nil || extended == remember {
			t.Errorf("husk %v: forlænget %v (fejl %v)", remember, extended, err)
		}
		exec(t, s, `UPDATE session SET used_at = now() - interval '25 hours'`)
		if err := s.Purge(t.Context()); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Get(t.Context(), session); (err == nil) != remember {
			t.Errorf("husk %v: efter et døgn gav login fejlen %v", remember, err)
		}
	}
}
