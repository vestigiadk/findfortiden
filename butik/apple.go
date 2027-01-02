package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Billederne ligger i Apples App Asset Library: Et billede lægges i biblioteket og får så en plads på butikssiden.
// https://developer.apple.com/documentation/appstoreconnectapi/app-asset-library
var (
	appleAPI  = "https://api.appstoreconnect.apple.com"
	applePoll = 3 * time.Second
)

const appleLocale = "da"

type appleScreen struct {
	dir, family, platform, inches string
	width, height                 int
	pictures                      []picture
	group                         string   // Apples navn for pladserne til skærmen.
	old, oldImages                []string // Det, der står der nu.
	images                        []string // De nye i biblioteket.
}

type resource struct {
	Type          string                  `json:"type"`
	ID            string                  `json:"id,omitempty"`
	Attributes    map[string]any          `json:"attributes,omitempty"`
	Relationships map[string]relationship `json:"relationships,omitempty"`
}
type relationship struct {
	Data any `json:"data,omitempty"`
}

func link(kind, id string) relationship { return relationship{resource{Type: kind, ID: id}} }

// one er id'et i en relation til én ting.
func (r relationship) one() string {
	m, _ := r.Data.(map[string]any)
	id, _ := m["id"].(string)
	return id
}

func (r resource) text(name string) string { s, _ := r.Attributes[name].(string); return s }

// connect er adgangen til App Store Connect. Et token må højst gælde i 20 minutter.
type connect struct {
	key         *ecdsa.PrivateKey
	id, issuer  string
	token       string
	tokenExpiry time.Time
}

func newConnect() (*connect, error) {
	block, _ := pem.Decode([]byte(os.Getenv("ASC_KEY")))
	if block == nil {
		return nil, errors.New("ASC_KEY er ikke en nøgle")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, errors.New("ASC_KEY kan ikke læses")
	}
	ec, ok := key.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("ASC_KEY er ikke en ECDSA-nøgle")
	}
	return &connect{key: ec, id: os.Getenv("ASC_KEY_ID"), issuer: os.Getenv("ASC_ISSUER_ID")}, nil
}

func (c *connect) auth() (string, error) {
	if time.Until(c.tokenExpiry) > 3*time.Minute {
		return c.token, nil
	}
	now := time.Now()
	c.tokenExpiry = now.Add(15 * time.Minute)
	part := func(v any) string { b, _ := json.Marshal(v); return base64.RawURLEncoding.EncodeToString(b) }
	unsigned := part(map[string]string{"alg": "ES256", "kid": c.id, "typ": "JWT"}) + "." +
		part(map[string]any{"iss": c.issuer, "iat": now.Unix(), "exp": c.tokenExpiry.Unix(), "aud": "appstoreconnect-v1"})
	sum := sha256.Sum256([]byte(unsigned))
	r, s, err := ecdsa.Sign(rand.Reader, c.key, sum[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	c.token = unsigned + "." + base64.RawURLEncoding.EncodeToString(sig)
	return c.token, nil
}

func (c *connect) call(method, path string, body *resource, out any) error {
	token, err := c.auth()
	if err != nil {
		return err
	}
	var data []byte
	if body != nil {
		if data, err = json.Marshal(map[string]any{"data": body}); err != nil {
			return err
		}
	}
	var answer struct{ Data json.RawMessage }
	if err := send(method, appleAPI+path, token, "application/json", data, &answer); err != nil || out == nil {
		return err
	}
	return json.Unmarshal(answer.Data, out)
}

func apple(replace bool) error {
	screens := []*appleScreen{
		{dir: "iphone", family: "IPHONE", platform: "IPHONE_APP_STORE", inches: "6.9", width: 1320, height: 2868},
		{dir: "iphone-mellem", family: "IPHONE", platform: "IPHONE_APP_STORE", inches: "6.3", width: 1206, height: 2622},
		{dir: "ipad", family: "IPAD", platform: "IPAD_APP_STORE", inches: "13", width: 2064, height: 2752},
	}
	for _, s := range screens {
		var err error
		if s.pictures, err = load(filepath.Join(s.dir, "*.png"), s.width, s.height, false); err != nil {
			return err
		}
	}
	c, err := newConnect()
	if err != nil {
		return err
	}
	library, page, err := c.find()
	if err != nil {
		return err
	}
	if err := c.groups(screens); err != nil {
		return err
	}
	for _, s := range screens {
		placed, err := c.placements(page, s.group)
		if err != nil {
			return err
		}
		for _, p := range placed {
			s.old = append(s.old, p.ID)
			if id := p.Relationships["image"].one(); id != "" {
				s.oldImages = append(s.oldImages, id)
			}
		}
		log.Printf("%s (%s): %d nu, %d nye", s.dir, s.group, len(s.old), len(s.pictures))
	}
	if !replace {
		log.Print("App Store: Alt er klar. Intet er ændret.")
		return nil
	}

	// De nye skal være godkendt af Apples kontrol, før de gamle fjernes.
	done := false
	defer func() {
		if done {
			return
		}
		for _, s := range screens {
			for _, id := range s.images {
				_ = c.call("DELETE", "/v1/appAssetLibraryImages/"+id, nil, nil) // Afvises, hvis billedet har fået en plads.
			}
		}
	}()
	for _, s := range screens {
		for _, p := range s.pictures {
			id, err := c.upload(library, p)
			if id != "" {
				s.images = append(s.images, id)
			}
			if err != nil {
				return fmt.Errorf("%s: %w", p.name, err)
			}
		}
	}
	for _, s := range screens {
		for i, id := range s.images {
			if err := c.ready(id); err != nil {
				return fmt.Errorf("%s: %w", s.pictures[i].name, err)
			}
		}
	}
	for _, s := range screens {
		if err := c.place(page, s); err != nil {
			return fmt.Errorf("%s: %w", s.dir, err)
		}
		log.Printf("%s: %d billeder er på plads", s.dir, len(s.images))
	}
	done = true
	for _, s := range screens {
		for _, id := range s.oldImages {
			if err := c.call("DELETE", "/v1/appAssetLibraryImages/"+id, nil, nil); err != nil && !hasStatus(err, http.StatusConflict) && !hasStatus(err, http.StatusNotFound) {
				log.Printf("::warning::Et gammelt billede ligger stadig i biblioteket: %v", err)
			}
		}
	}
	log.Print("App Store: Billederne er skiftet.")
	return nil
}

// find finder appens bibliotek og den danske butiksside i den version, der kan rettes.
func (c *connect) find() (library, page string, err error) {
	var apps, versions, pages []resource
	if err := c.call("GET", "/v1/apps?filter[bundleId]="+appID, nil, &apps); err != nil {
		return "", "", err
	}
	// Filteret tager også id'er, der bare begynder ens.
	apps = slices.DeleteFunc(apps, func(a resource) bool { return a.text("bundleId") != appID })
	if len(apps) != 1 {
		return "", "", fmt.Errorf("fandt %d apps med id %s", len(apps), appID)
	}
	var lib resource
	if err := c.call("GET", "/v1/apps/"+apps[0].ID+"/assetLibrary", nil, &lib); err != nil {
		return "", "", err
	}
	if err := c.call("GET", "/v1/apps/"+apps[0].ID+"/appStoreVersions?limit=50", nil, &versions); err != nil {
		return "", "", err
	}
	editable := []string{"PREPARE_FOR_SUBMISSION", "DEVELOPER_REJECTED", "REJECTED", "METADATA_REJECTED", "INVALID_BINARY"}
	versions = slices.DeleteFunc(versions, func(v resource) bool {
		return v.text("platform") != "IOS" || !slices.Contains(editable, v.text("appVersionState"))
	})
	if len(versions) != 1 {
		return "", "", fmt.Errorf("fandt %d versioner, der kan rettes, skal være 1", len(versions))
	}
	if err := c.call("GET", "/v1/appStoreVersions/"+versions[0].ID+"/appStoreVersionLocalizations?limit=50", nil, &pages); err != nil {
		return "", "", err
	}
	for _, p := range pages {
		if p.text("locale") == appleLocale {
			log.Printf("Version %s, %s", versions[0].text("versionString"), versions[0].text("appVersionState"))
			return lib.ID, p.ID, nil
		}
	}
	return "", "", errors.New("version " + versions[0].text("versionString") + " har ingen dansk butiksside")
}

// groups slår op, hvad Apple kalder pladserne til hver skærm. Navnene er ikke en fast liste.
func (c *connect) groups(screens []*appleScreen) error {
	type refData struct {
		Attributes struct {
			DisplayClasses []struct {
				DisplayClassID   string
				DeviceFamily     string
				ScreenDimensions []string
			}
			PlacementProfileGroups []struct{ PlacementProfileGroupID, Platform, DisplayClassID string }
		}
	}
	var raw json.RawMessage
	if err := c.call("GET", "/v1/appAssetLibraryRefData?filter[features]=APP_STORE_VERSIONS&fields[appAssetLibraryRefData]=displayClasses,placementProfileGroups", nil, &raw); err != nil {
		return err
	}
	var all []refData
	if bytes.HasPrefix(bytes.TrimSpace(raw), []byte("[")) {
		if err := json.Unmarshal(raw, &all); err != nil {
			return err
		}
	} else {
		all = make([]refData, 1)
		if err := json.Unmarshal(raw, &all[0]); err != nil {
			return err
		}
	}
	for _, s := range screens {
		var found, known []string
		for _, d := range all {
			for _, class := range d.Attributes.DisplayClasses {
				known = append(known, fmt.Sprintf("%s %s %q", class.DeviceFamily, class.DisplayClassID, class.ScreenDimensions))
				if class.DeviceFamily != s.family || !slices.Contains(class.ScreenDimensions, s.inches) {
					continue
				}
				for _, g := range d.Attributes.PlacementProfileGroups {
					if g.DisplayClassID == class.DisplayClassID && g.Platform == s.platform && !slices.Contains(found, g.PlacementProfileGroupID) {
						found = append(found, g.PlacementProfileGroupID)
					}
				}
			}
		}
		if len(found) != 1 {
			for _, d := range all {
				for _, g := range d.Attributes.PlacementProfileGroups {
					known = append(known, fmt.Sprintf("%s: %s på %s", g.PlacementProfileGroupID, g.DisplayClassID, g.Platform))
				}
			}
			return fmt.Errorf("fandt %d slags pladser til %s %s\": %s\nApple kender:\n%s", len(found), s.family, s.inches, strings.Join(found, ", "), strings.Join(known, "\n"))
		}
		s.group = found[0]
	}
	return nil
}

func (c *connect) placements(page, group string) ([]resource, error) {
	q := url.Values{"filter[placementType]": {"APP_SCREENSHOT"}, "filter[placementGroup]": {group}, "sort": {"placementGroupPosition"}, "include": {"image"}, "limit": {"50"}}
	var placed []resource
	err := c.call("GET", "/v1/appStoreVersionLocalizations/"+page+"/placements?"+q.Encode(), nil, &placed)
	return placed, err
}

func (c *connect) upload(library string, p picture) (id string, err error) {
	var img struct {
		ID         string
		Attributes struct {
			UploadOperations []struct {
				Method, URL    string
				Offset, Length int
				RequestHeaders []struct{ Name, Value string }
			}
		}
	}
	if err := c.call("POST", "/v1/appAssetLibraryImages", &resource{
		Type:          "appAssetLibraryImages",
		Attributes:    map[string]any{"fileName": strings.ReplaceAll(p.name, "/", "-"), "fileSize": len(p.data), "category": "APP_SCREENSHOTS_AND_PREVIEWS", "referenceName": p.name},
		Relationships: map[string]relationship{"assetLibrary": link("appAssetLibraries", library)},
	}, &img); err != nil {
		return "", err
	}
	for _, op := range img.Attributes.UploadOperations {
		if op.Offset < 0 || op.Length < 0 || op.Offset+op.Length > len(p.data) {
			return img.ID, errors.New("Apple bad om en del, der ikke findes")
		}
		// Adressen har sin egen adgang, så vores token skal ikke med.
		req, err := http.NewRequest(op.Method, op.URL, bytes.NewReader(p.data[op.Offset:op.Offset+op.Length]))
		if err != nil {
			return img.ID, err
		}
		for _, h := range op.RequestHeaders {
			req.Header.Set(h.Name, h.Value)
		}
		resp, err := client.Do(req)
		if err != nil {
			return img.ID, err
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 300 {
			return img.ID, errors.New("upload: " + resp.Status)
		}
	}
	return img.ID, c.call("PATCH", "/v1/appAssetLibraryImages/"+img.ID, &resource{Type: "appAssetLibraryImages", ID: img.ID, Attributes: map[string]any{"uploaded": true}}, nil)
}

// ready venter, til Apple har kontrolleret billedet.
func (c *connect) ready(id string) error {
	for range 100 {
		var img resource
		if err := c.call("GET", "/v1/appAssetLibraryImages/"+id, nil, &img); err != nil {
			return err
		}
		switch state := img.text("state"); state {
		case "AWAITING_UPLOAD", "UPLOAD_COMPLETE", "COMPLETE":
			time.Sleep(applePoll)
		case "PREPARE_FOR_SUBMISSION":
			return nil
		default:
			return fmt.Errorf("%s: %v", state, img.Attributes["stateDetails"])
		}
	}
	return errors.New("Apple blev ikke færdig med at kontrollere billedet")
}

// place bytter de gamle billeder ud. Der er kun ti pladser, så de gamle skal væk først.
func (c *connect) place(page string, s *appleScreen) error {
	for _, id := range s.old {
		if err := c.call("DELETE", "/v1/appAssetLibraryPlacements/"+id, nil, nil); err != nil {
			return err
		}
	}
	target := link("appStoreVersionLocalizations", page)
	var order []resource
	for _, id := range s.images {
		var p resource
		if err := c.call("POST", "/v1/appAssetLibraryPlacements", &resource{
			Type:          "appAssetLibraryPlacements",
			Attributes:    map[string]any{"placementType": "APP_SCREENSHOT", "placementGroup": s.group},
			Relationships: map[string]relationship{"image": link("appAssetLibraryImages", id), "appStoreVersionLocalization": target},
		}, &p); err != nil {
			return err
		}
		order = append(order, resource{Type: p.Type, ID: p.ID})
	}
	if err := c.call("POST", "/v1/appAssetLibraryPlacementOrderingRequests", &resource{
		Type:          "appAssetLibraryPlacementOrderingRequests",
		Attributes:    map[string]any{"placementGroup": s.group},
		Relationships: map[string]relationship{"orderedPlacements": {order}, "appStoreVersionLocalization": target},
	}, nil); err != nil {
		return err
	}
	placed, err := c.placements(page, s.group)
	if err != nil {
		return err
	}
	var now []string
	for _, p := range placed {
		now = append(now, p.Relationships["image"].one())
	}
	if !slices.Equal(now, s.images) {
		return fmt.Errorf("%d billeder står ikke i den rigtige rækkefølge", len(now))
	}
	return nil
}
