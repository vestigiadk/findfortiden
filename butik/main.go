// Butik skifter billederne af Find Fortiden i App Store Connect og Google Play.
//
//	butik [-erstat] apple|google
//
// Uden -erstat tjekker den kun billederne og adgangen og ændrer ikke noget.
// Den sender aldrig appen til godkendelse og udgiver ikke noget.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image/color"
	"image/png"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const appID = "dk.vestigia.findfortiden"

type picture struct {
	name string // Fx "iphone/1-kort.png".
	data []byte
}

var client = &http.Client{Timeout: 2 * time.Minute}

// load læser billederne i navnets rækkefølge og afviser dem, butikkerne ikke tager imod.
func load(pattern string, width, height int, alpha bool) ([]picture, error) {
	files, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 || len(files) > 8 {
		return nil, fmt.Errorf("%s: %d billeder, der skal være 1-8", pattern, len(files))
	}
	var pictures []picture
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		img, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		if img.Width != width || img.Height != height {
			return nil, fmt.Errorf("%s er %dx%d, skal være %dx%d", f, img.Width, img.Height, width, height)
		}
		if !alpha && (img.ColorModel == color.NRGBAModel || img.ColorModel == color.NRGBA64Model) {
			return nil, fmt.Errorf("%s har en alfakanal", f)
		}
		pictures = append(pictures, picture{f, data})
	}
	return pictures, nil
}

type statusError struct {
	code int
	text string
}

func (e *statusError) Error() string { return e.text }

func hasStatus(err error, code int) bool {
	var s *statusError
	return errors.As(err, &s) && s.code == code
}

// send kalder et API med JSON eller rå data og læser svaret ind i out.
func send(method, url, token, contentType string, body []byte, out any) error {
	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	answer, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return &statusError{resp.StatusCode, fmt.Sprintf("%s %s: %s: %s", method, req.URL.Path, resp.Status, answer)}
	}
	if out == nil || len(answer) == 0 {
		return nil
	}
	return json.Unmarshal(answer, out)
}

func main() {
	log.SetFlags(0)
	replace := flag.Bool("erstat", false, "skift billederne; ellers tjekkes der kun")
	flag.Parse()
	var err error
	switch flag.Arg(0) {
	case "apple":
		err = apple(*replace)
	case "google":
		err = google(*replace)
	default:
		err = errors.New("brug: butik [-erstat] apple|google")
	}
	if err != nil {
		log.Fatal(err)
	}
}
