package account

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

const ScalewayURL = "https://api.scaleway.com/transactional-email/v1alpha1/regions/fr-par/emails"

// Scaleway sender mails med Scaleways Transactional Email.
type Scaleway struct {
	URL, SecretKey, ProjectID, From string
}

type address struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

var mailClient = &http.Client{Timeout: 8 * time.Second}

func (m Scaleway) SendCode(ctx context.Context, to, code string) error {
	body, err := json.Marshal(struct {
		From      address   `json:"from"`
		To        []address `json:"to"`
		Subject   string    `json:"subject"`
		Text      string    `json:"text"`
		ProjectID string    `json:"project_id"`
	}{address{m.From, "Find fortiden"}, []address{{Email: to}}, code + " er din kode til Find fortiden", text(code), m.ProjectID})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Auth-Token", m.SecretKey)
	res, err := mailClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	io.Copy(io.Discard, io.LimitReader(res.Body, 1<<16))
	if res.StatusCode/100 != 2 {
		// Svaret kan gentage modtagerens adresse og skal derfor ikke i loggen.
		return fmt.Errorf("Scaleway svarede %s", res.Status)
	}
	return nil
}

func text(code string) string {
	return "Din kode til Find fortiden er " + code + ".\n\n" +
		"Skriv den på siden, hvor du er ved at logge ind. Koden virker i 10 minutter.\n\n" +
		"Har du ikke bedt om en kode, kan du se bort fra denne mail. Ingen kan logge ind uden koden, så giv den ikke videre.\n"
}

// Log skriver koden i loggen i stedet for at sende den. Kun til udvikling.
type Log struct{}

func (Log) SendCode(_ context.Context, to, code string) error {
	slog.Warn("mail sendes ikke, kun til udvikling", "til", to, "kode", code)
	return nil
}
