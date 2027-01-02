package main

import (
	"fmt"
	"log"
	"os"
)

var (
	googleAPI    = "https://androidpublisher.googleapis.com/androidpublisher/v3/applications/" + appID
	googleUpload = "https://androidpublisher.googleapis.com/upload/androidpublisher/v3/applications/" + appID
)

const googleLanguage = "da-DK"

// google skifter billederne i en samlet ændring (»edit«). Går noget galt, bliver intet ændret.
func google(replace bool) error {
	token := os.Getenv("TOKEN")
	kinds := []struct {
		name, pattern string
		width, height int
		alpha         bool
		pictures      []picture
	}{
		{name: "phoneScreenshots", pattern: "android/*.png", width: 1080, height: 2400},
		{name: "icon", pattern: "google-play/ikon.png", width: 512, height: 512, alpha: true},
		{name: "featureGraphic", pattern: "google-play/banner.png", width: 1024, height: 500},
	}
	for i := range kinds {
		k := &kinds[i]
		var err error
		if k.pictures, err = load(k.pattern, k.width, k.height, k.alpha); err != nil {
			return err
		}
	}

	var edit struct{ ID string }
	if err := send("POST", googleAPI+"/edits", token, "application/json", []byte("{}"), &edit); err != nil {
		return err
	}
	base, committed := googleAPI+"/edits/"+edit.ID, false
	defer func() {
		if !committed {
			_ = send("DELETE", base, token, "", nil, nil)
		}
	}()
	if err := send("GET", base+"/listings/"+googleLanguage, token, "", nil, nil); err != nil {
		return err
	}
	for _, k := range kinds {
		path := "/edits/" + edit.ID + "/listings/" + googleLanguage + "/" + k.name
		var now struct{ Images []struct{ ID string } }
		if err := send("GET", googleAPI+path, token, "", nil, &now); err != nil {
			return err
		}
		log.Printf("%s: %d nu, %d nye", k.name, len(now.Images), len(k.pictures))
		if !replace {
			continue
		}
		if err := send("DELETE", googleAPI+path, token, "", nil, nil); err != nil {
			return err
		}
		for _, p := range k.pictures {
			if err := send("POST", googleUpload+path+"?uploadType=media", token, "image/png", p.data, nil); err != nil {
				return fmt.Errorf("%s: %w", p.name, err)
			}
		}
	}
	if !replace {
		log.Print("Google Play: Alt er klar. Intet er ændret.")
		return nil
	}

	commit := base + ":commit?changesInReviewBehavior=ERROR_IF_IN_REVIEW"
	public, err := released(base, token)
	if err != nil {
		return err
	}
	if public {
		commit += "&changesNotSentForReview=true" // Ellers sender Google billederne til godkendelse med det samme.
	}
	if err := send("POST", commit, token, "", nil, nil); err != nil {
		return err
	}
	committed = true
	log.Print("Google Play: Billederne er skiftet.")
	return nil
}

// released fortæller, om appen er udgivet til andre end den interne test.
func released(base, token string) (bool, error) {
	var tracks struct {
		Tracks []struct {
			Track    string
			Releases []struct{ Status string }
		}
	}
	if err := send("GET", base+"/tracks", token, "", nil, &tracks); err != nil {
		return false, err
	}
	for _, t := range tracks.Tracks {
		for _, r := range t.Releases {
			if t.Track != "internal" && r.Status != "draft" {
				return true, nil
			}
		}
	}
	return false, nil
}
