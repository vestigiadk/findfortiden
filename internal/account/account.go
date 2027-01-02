// Package account gemmer brugere og de fortidsminder, de har gemt eller besøgt.
// Man logger ind med en engangskode, der sendes på mail.
package account

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schema string

const (
	CodeLifetime    = 10 * time.Minute
	SessionLifetime = 180 * 24 * time.Hour // når brugeren har bedt om at blive husket
	BriefLifetime   = 24 * time.Hour       // ellers. Cookien forsvinder, når browseren lukkes.

	maxAttempts = 5
	// Grænserne beskytter både modtageren mod uønskede mails og os mod regningen.
	maxPerQuarter = 3   // koder til samme adresse på et kvarter
	maxPerDay     = 10  // koder til samme adresse på et døgn
	maxTotal      = 300 // koder i alt på et døgn. Lettermints Starter-plan har 10.000 mails om måneden.
	maxMarks      = 80000
	// Testkontoens adresse er kendt, så andre kunne bruge koderne op og låse testerne ude. Den får derfor flere.
	// Med fem forsøg pr. kode er der højst 200 gæt om dagen blandt en million koder, og kontoen har ingen persondata.
	maxReviewPerQuarter = 20
	maxReviewPerDay     = 40
)

var (
	ErrEmail   = errors.New("ugyldig mailadresse")
	ErrTooMany = errors.New("for mange koder")
	// De to næste er også ErrTooMany, men et kvarters ventetid hjælper ikke.
	ErrTooManyToday = fmt.Errorf("%w til adressen på et døgn", ErrTooMany)
	ErrQuota        = fmt.Errorf("%w i alt på et døgn", ErrTooMany)
	ErrCode         = errors.New("forkert eller udløbet kode")
	ErrSession      = errors.New("ikke logget ind")
	ErrFull         = errors.New("for mange mærker")
)

// Marks er tidspunktet for hvert mærke, først efter slags (saved, visited) og så efter fortidsmindets id.
type Marks map[string]map[int]time.Time

type Account struct {
	Email     string
	CreatedAt time.Time
	Marks     Marks
	Remember  bool // om den session, der spørger, skal huskes
}

// Data er alt, databasen har om en bruger.
type Data struct {
	Account
	Sessions []Session
	Logins   []Login
}

// Session er en browser, der er logget ind.
type Session struct {
	UsedAt   time.Time
	Current  bool
	Remember bool
}

// Login er en kode, der er sendt inden for det seneste døgn.
type Login struct {
	SentAt   time.Time
	Attempts int
}

// Mailer sender en kode til en adresse.
type Mailer interface {
	SendCode(ctx context.Context, to, code string) error
}

type Service struct {
	pool     *pgxpool.Pool
	mailer   Mailer
	review   string // den faste kode til ReviewEmail. Tom, når adgangen er slået fra.
	deleted  []deletedAccount
	mu       sync.Mutex
	migrated bool
}

func New(pool *pgxpool.Pool, mailer Mailer) *Service { return &Service{pool: pool, mailer: mailer} }

// ReviewEmail er testkontoen til app-butikkernes gennemgang. Testerne kan ikke få koden på mail.
const ReviewEmail = "app-test@findfortiden.dk"

var sixDigits = regexp.MustCompile(`^[0-9]{6}$`)

// AllowReview lader ReviewEmail logge ind med en fast kode uden mail. Der er stadig grænser for koder og forsøg,
// og har en tester valgt »Glem mig«, oprettes kontoen igen ved næste login.
func (s *Service) AllowReview(code string) error {
	if !sixDigits.MatchString(code) {
		return errors.New("koden til gennemgang skal være seks cifre")
	}
	s.review = code
	return nil
}

// deletedAccount udpeger en slettet konto uden mailadressen. Efter en gendannelse kan en ny konto få det samme id,
// så tidspunktet skal også passe.
type deletedAccount struct {
	id        int64
	createdAt time.Time
}

func (d deletedAccount) String() string {
	return fmt.Sprintf("%d/%s", d.id, d.createdAt.UTC().Format(time.RFC3339Nano))
}

// DeleteAgain sletter konti, der er kommet tilbage med en sikkerhedskopi. Listen er fra loggens linjer
// »konto slettet« og er adskilt af mellemrum. Ingen kan bruge konti, før de er slettet.
func (s *Service) DeleteAgain(list string) error {
	var all []deletedAccount
	for _, entry := range strings.Fields(list) {
		id, created, _ := strings.Cut(entry, "/")
		n, err1 := strconv.ParseInt(id, 10, 64)
		at, err2 := time.Parse(time.RFC3339Nano, created)
		if err := errors.Join(err1, err2); err != nil {
			return fmt.Errorf("ugyldig konto %q: %w", entry, err)
		}
		all = append(all, deletedAccount{n, at})
	}
	s.deleted = all
	return nil
}

func (s *Service) deleteAgain(ctx context.Context) error {
	if len(s.deleted) == 0 {
		return nil
	}
	ids, times := make([]int64, len(s.deleted)), make([]time.Time, len(s.deleted))
	for i, d := range s.deleted {
		ids[i], times[i] = d.id, d.createdAt
	}
	tag, err := s.pool.Exec(ctx, `WITH gone AS (
			DELETE FROM account USING unnest($1::bigint[], $2::timestamptz[]) AS d (id, created_at)
			WHERE account.id = d.id AND account.created_at = d.created_at RETURNING email),
		codes AS (DELETE FROM login WHERE email IN (SELECT email FROM gone))
		SELECT FROM gone`, ids, times)
	if err == nil && tag.RowsAffected() > 0 {
		slog.Warn("konti fra en sikkerhedskopi er slettet igen", "antal", tag.RowsAffected())
	}
	return err
}

// freeEmail er den adresse, der ikke bliver sendt mail til, og som derfor ikke tæller med i maxTotal.
func (s *Service) freeEmail() string {
	if s.review == "" {
		return ""
	}
	return ReviewEmail
}

// ready opretter tabellerne ved første brug. Så kan guiden starte, selv om databasen er væk.
func (s *Service) ready(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.migrated {
		return nil
	}
	if _, err := s.pool.Exec(ctx, schema); err != nil {
		return err
	}
	if err := s.deleteAgain(ctx); err != nil {
		return err
	}
	s.migrated = true
	return nil
}

func normalizeEmail(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	a, err := mail.ParseAddress(raw)
	// Adressen skal stå alene. Et navn eller to adresser er en fejl.
	if err != nil || a.Address != raw || len(raw) > 254 || strings.ContainsAny(raw, " \t\r\n\"") {
		return "", ErrEmail
	}
	if _, domain, _ := strings.Cut(raw, "@"); !strings.Contains(strings.Trim(domain, "."), ".") {
		return "", ErrEmail
	}
	return strings.ToLower(raw), nil
}

func newToken() string {
	b := make([]byte, 32)
	rand.Read(b) // Fejler aldrig.
	return base64.RawURLEncoding.EncodeToString(b)
}

func hashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

// hashCode bruger det hemmelige token som nøgle. De seks cifre kan derfor ikke gættes ud fra databasen.
func hashCode(token, code string) []byte {
	h := hmac.New(sha256.New, []byte(token))
	h.Write([]byte(code))
	return h.Sum(nil)
}

// StartLogin sender en kode og returnerer det token, som browseren skal vise sammen med koden.
// Svaret er det samme, uanset om adressen har en konto.
func (s *Service) StartLogin(ctx context.Context, email string) (token string, err error) {
	if email, err = normalizeEmail(email); err != nil {
		return "", err
	}
	if err := s.ready(ctx); err != nil {
		return "", err
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	code := fmt.Sprintf("%06d", n)
	review := s.review != "" && email == ReviewEmail
	if review {
		code = s.review
	}
	token = newToken()
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Optællingen og den nye række skal hænge sammen, også ved samtidige kald.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(727002)`); err != nil {
			return err
		}
		var quarter, day, total int
		if err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE email = $1 AND created_at > now() - interval '15 minutes'),
			count(*) FILTER (WHERE email = $1), count(*) FILTER (WHERE email <> $2) FROM login WHERE created_at > now() - interval '1 day'`, email, s.freeEmail()).Scan(&quarter, &day, &total); err != nil {
			return err
		}
		perQuarter, perDay := maxPerQuarter, maxPerDay
		if review {
			perQuarter, perDay = maxReviewPerQuarter, maxReviewPerDay
		}
		switch {
		case day >= perDay:
			return ErrTooManyToday
		case quarter >= perQuarter:
			return ErrTooMany
		case !review && total >= maxTotal:
			// Ingen kan logge ind, før de ældste koder er et døgn gamle.
			slog.Error("loftet over koder er nået, så ingen kan logge ind", "koder", total)
			return ErrQuota
		case !review && total+1 == maxTotal*3/4:
			slog.Warn("tre fjerdedele af døgnets koder er brugt", "koder", total+1, "loft", maxTotal)
		}
		_, err := tx.Exec(ctx, `INSERT INTO login (token_hash, code_hash, email) VALUES ($1, $2, $3)`, hashToken(token), hashCode(token, code), email)
		return err
	})
	if err != nil {
		return "", err
	}
	if review {
		return token, nil
	}
	if err := s.mailer.SendCode(ctx, email, code); err != nil {
		return "", fmt.Errorf("mail: %w", err)
	}
	return token, nil
}

// Purge sletter koder, der er mere end et døgn gamle, og udløbne sessioner. Det sletter også konti fra listen i
// DeleteAgain, hvis databasen er gendannet, mens serveren kørte.
func (s *Service) Purge(ctx context.Context) error {
	if err := s.ready(ctx); err != nil {
		return err
	}
	if err := s.deleteAgain(ctx); err != nil {
		return err
	}
	if _, err := s.pool.Exec(ctx, `DELETE FROM login WHERE created_at < now() - interval '1 day'`); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `DELETE FROM session WHERE used_at < now() - CASE WHEN remember THEN $1::interval ELSE $2::interval END`, SessionLifetime, BriefLifetime)
	return err
}

// PurgeHourly holder det, privatlivsteksten lover, også når ingen logger ind.
func (s *Service) PurgeHourly(ctx context.Context) {
	for {
		purgeCtx, cancel := context.WithTimeout(ctx, time.Minute)
		if err := s.Purge(purgeCtx); err != nil && ctx.Err() == nil {
			slog.Error("oprydning i konti", "fejl", err)
		}
		cancel()
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Hour):
		}
	}
}

// FinishLogin bytter tokenet og den rigtige kode til en session. Kontoen oprettes ved første login.
func (s *Service) FinishLogin(ctx context.Context, token, code string, remember bool) (session string, err error) {
	if err := s.ready(ctx); err != nil {
		return "", err
	}
	var email string
	var want []byte
	// Forsøget tælles, før koden sammenlignes, så samtidige gæt ikke kan snyde grænsen.
	err = s.pool.QueryRow(ctx, `UPDATE login SET attempts = attempts + 1
		WHERE token_hash = $1 AND attempts < $2 AND created_at > now() - $3::interval RETURNING email, code_hash`,
		hashToken(token), maxAttempts, CodeLifetime).Scan(&email, &want)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrCode
	}
	if err != nil {
		return "", err
	}
	if subtle.ConstantTimeCompare(want, hashCode(token, strings.Join(strings.Fields(code), ""))) != 1 {
		return "", ErrCode
	}
	session = newToken()
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Koden virker kun én gang. Rækken bliver liggende, så den stadig tæller med i grænserne.
		tag, err := tx.Exec(ctx, `UPDATE login SET attempts = $2, code_hash = '' WHERE token_hash = $1 AND code_hash = $3`, hashToken(token), maxAttempts, want)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrCode
		}
		_, err = tx.Exec(ctx, `WITH a AS (INSERT INTO account (email) VALUES ($1) ON CONFLICT (email) DO UPDATE SET email = excluded.email RETURNING id)
			INSERT INTO session (token_hash, account_id, remember) SELECT $2, id, $3 FROM a`, email, hashToken(session), remember)
		return err
	})
	if err != nil {
		return "", err
	}
	return session, nil
}

// accountID finder brugeren bag en session og forlænger den højst én gang i døgnet, eller i timen, hvis den er kort.
func (s *Service) accountID(ctx context.Context, session string) (id int64, remember bool, err error) {
	if session == "" {
		return 0, false, ErrSession
	}
	if err := s.ready(ctx); err != nil {
		return 0, false, err
	}
	var stale bool
	err = s.pool.QueryRow(ctx, `SELECT account_id, remember, used_at < now() - CASE WHEN remember THEN interval '1 day' ELSE interval '1 hour' END
		FROM session WHERE token_hash = $1 AND used_at > now() - CASE WHEN remember THEN $2::interval ELSE $3::interval END`,
		hashToken(session), SessionLifetime, BriefLifetime).Scan(&id, &remember, &stale)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, ErrSession
	}
	if err == nil && stale {
		_, err = s.pool.Exec(ctx, `UPDATE session SET used_at = now() WHERE token_hash = $1`, hashToken(session))
	}
	return id, remember, err
}

func (s *Service) Get(ctx context.Context, session string) (a Account, err error) {
	id, remember, err := s.accountID(ctx, session)
	if err != nil {
		return a, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT email, created_at FROM account WHERE id = $1`, id).Scan(&a.Email, &a.CreatedAt); err != nil {
		return a, err
	}
	a.Remember = remember
	a.Marks = Marks{"saved": {}, "visited": {}}
	rows, err := s.pool.Query(ctx, `SELECT kind, monument_id, marked_at FROM mark WHERE account_id = $1`, id)
	if err != nil {
		return a, err
	}
	var kind string
	var monument int
	var at time.Time
	_, err = pgx.ForEachRow(rows, []any{&kind, &monument, &at}, func() error {
		a.Marks[kind][monument] = at.UTC()
		return nil
	})
	return a, err
}

// Data henter alt, der er gemt om brugeren.
func (s *Service) Data(ctx context.Context, session string) (d Data, err error) {
	if d.Account, err = s.Get(ctx, session); err != nil {
		return d, err
	}
	rows, err := s.pool.Query(ctx, `SELECT used_at, token_hash = $2, remember FROM session JOIN account ON account.id = account_id WHERE email = $1 ORDER BY used_at DESC`, d.Email, hashToken(session))
	if err != nil {
		return d, err
	}
	if d.Sessions, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Session]); err != nil {
		return d, err
	}
	if rows, err = s.pool.Query(ctx, `SELECT created_at, attempts FROM login WHERE email = $1 ORDER BY created_at DESC`, d.Email); err != nil {
		return d, err
	}
	d.Logins, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Login])
	return d, err
}

// Add tilføjer mærker. De, der findes i forvejen, beholder deres tidspunkt.
func (s *Service) Add(ctx context.Context, session string, marks Marks) error {
	id, _, err := s.accountID(ctx, session)
	if err != nil {
		return err
	}
	var kinds []string
	var monuments []int32
	var times []time.Time
	for kind, all := range marks {
		for monument, at := range all {
			kinds, monuments, times = append(kinds, kind), append(monuments, int32(monument)), append(times, at)
		}
	}
	if len(kinds) == 0 {
		return nil
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Låser kontoen, så samtidige kald ikke tilsammen kommer over grænsen.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM account WHERE id = $1 FOR UPDATE`, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO mark (account_id, kind, monument_id, marked_at)
			SELECT $1, * FROM unnest($2::text[], $3::int[], $4::timestamptz[]) ON CONFLICT DO NOTHING`, id, kinds, monuments, times); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM mark WHERE account_id = $1`, id).Scan(&count); err != nil {
			return err
		}
		if count > maxMarks {
			return ErrFull
		}
		return nil
	})
}

func (s *Service) Remove(ctx context.Context, session, kind string, monument int) error {
	id, _, err := s.accountID(ctx, session)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `DELETE FROM mark WHERE account_id = $1 AND kind = $2 AND monument_id = $3`, id, kind, monument)
	return err
}

func (s *Service) Logout(ctx context.Context, session string) error {
	if err := s.ready(ctx); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `DELETE FROM session WHERE token_hash = $1`, hashToken(session))
	return err
}

// Delete sletter kontoen og alt, der hører til den, på alle enheder. Loggen er den eneste liste over sletninger uden
// for databasen og skal derfor gemmes mindst lige så længe som sikkerhedskopierne.
func (s *Service) Delete(ctx context.Context, session string) error {
	id, _, err := s.accountID(ctx, session)
	if err != nil {
		return err
	}
	gone := deletedAccount{id: id}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM login WHERE email = (SELECT email FROM account WHERE id = $1)`, id); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `DELETE FROM account WHERE id = $1 RETURNING created_at`, id).Scan(&gone.createdAt)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // Et samtidigt kald har allerede slettet den.
	}
	if err == nil {
		slog.Info("konto slettet", "konto", gone)
	}
	return err
}
