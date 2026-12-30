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

const LettermintURL = "https://api.lettermint.co/v1/send"

// Lettermint sender mails med Lettermint, som sletter dem og modtagerens adresse efter 28 dage.
type Lettermint struct {
	URL, Token, From string
}

var mailClient = &http.Client{Timeout: 8 * time.Second}

func (m Lettermint) SendCode(ctx context.Context, to, code string) error {
	// Koden står ikke i emnet, som indgår i leverandørens logge og i notifikationer på låste skærme.
	body, err := json.Marshal(map[string]any{
		"from": "Find Fortiden <" + m.From + ">", "to": []string{to},
		"subject": "Din kode til Find Fortiden", "text": text(code),
		"settings": map[string]bool{"track_opens": false, "track_clicks": false},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-lettermint-token", m.Token)
	res, err := mailClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	answer, _ := io.ReadAll(io.LimitReader(res.Body, 1<<16))
	if res.StatusCode/100 != 2 {
		// Beskeden kan gentage modtagerens adresse, så kun fejlkoden må komme i loggen.
		var problem struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		json.Unmarshal(answer, &problem)
		return fmt.Errorf("Lettermint svarede %s %.40q", res.Status, problem.Error.Code)
	}
	return nil
}

func text(code string) string {
	return "Din kode til Find Fortiden er " + code + ".\n\n" +
		"Skriv den på siden, hvor du er ved at logge ind. Koden virker i 10 minutter.\n\n" +
		"Har du ikke bedt om en kode, kan du se bort fra denne mail. Ingen kan logge ind uden koden, så giv den ikke videre.\n"
}

// Log skriver koden i loggen i stedet for at sende den. Kun til udvikling.
type Log struct{}

func (Log) SendCode(_ context.Context, to, code string) error {
	slog.Warn("mail sendes ikke, kun til udvikling", "til", to, "kode", code)
	return nil
}
