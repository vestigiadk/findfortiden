package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestGoogle(t *testing.T) {
	for _, test := range []struct {
		name            string
		replace, public bool
		uploads         int
		commits         []string
		fails           bool
	}{
		{name: "tjek"},
		{name: "erstat", replace: true, uploads: 8, commits: []string{"true", ""}},
		{name: "udgivet", replace: true, public: true, uploads: 8, commits: []string{"true"}, fails: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var uploads, deleted, discarded int
			var commits []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch p := r.URL.Path; {
				case r.Header.Get("Authorization") != "Bearer hemmelig":
					http.Error(w, "adgang", 401)
				case p == "/api/edits":
					fmt.Fprint(w, `{"id":"e"}`)
				case strings.HasPrefix(p, "/upload/edits/e/listings/da-DK/") && r.Header.Get("Content-Type") == "image/png":
					uploads++
				case p == "/api/edits/e:commit":
					v := r.URL.Query().Get("changesNotSentForReview")
					commits = append(commits, v)
					if v != "" {
						http.Error(w, "changesNotSentForReview must not be set", 400)
					}
				case p == "/api/edits/e/tracks":
					status := "draft"
					if test.public {
						status = "completed"
					}
					fmt.Fprintf(w, `{"tracks":[{"track":"internal","releases":[{"status":"completed"}]},{"track":"production","releases":[{"status":%q}]}]}`, status)
				case r.Method == "DELETE" && p == "/api/edits/e":
					discarded++
				case r.Method == "DELETE":
					deleted++
				case r.Method == "GET":
					fmt.Fprint(w, `{}`)
				default:
					http.Error(w, p, 404)
				}
			}))
			defer srv.Close()
			googleAPI, googleUpload = srv.URL+"/api", srv.URL+"/upload"
			t.Setenv("TOKEN", "hemmelig")
			if err := google(test.replace); (err != nil) != test.fails {
				t.Fatal(err)
			}
			if uploads != test.uploads || !slices.Equal(commits, test.commits) {
				t.Errorf("%d uploads, commits %q", uploads, commits)
			}
			if saved := test.replace && !test.fails; (discarded == 0) != saved || (deleted > 0) != test.replace {
				t.Errorf("kasseret %d, slettet %d", discarded, deleted)
			}
		})
	}
}

func TestApple(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("ASC_KEY", string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})))
	t.Setenv("ASC_KEY_ID", "k")
	t.Setenv("ASC_ISSUER_ID", "i")
	applePoll = 0

	type placement struct{ id, group, image string }
	for _, test := range []struct {
		name            string
		replace, broken bool
	}{{"tjek", false, false}, {"erstat", true, false}, {"afvist billede", true, true}} {
		t.Run(test.name, func(t *testing.T) {
			next, writes := 0, 0
			names := map[string]string{"gammel": "gammel"}
			received := map[string]int{}
			placed := []placement{{"p0", "STOR", "gammel"}}
			var srv *httptest.Server
			srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				p := r.URL.Path
				if id, ok := strings.CutPrefix(p, "/fil/"); ok {
					if r.Header.Get("Authorization") != "" {
						t.Error("token er sendt til upload-adressen")
					}
					n, _ := io.Copy(io.Discard, r.Body)
					received[id] += int(n)
					return
				}
				parts := strings.Split(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), ".")
				if len(parts) != 3 {
					http.Error(w, "token", 401)
					return
				}
				sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
				sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
				if len(sig) != 64 || !ecdsa.Verify(&key.PublicKey, sum[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
					http.Error(w, "signatur", 401)
					return
				}
				var in struct{ Data resource }
				_ = json.NewDecoder(r.Body).Decode(&in)
				if r.Method != "GET" {
					writes++
				}
				id := p[strings.LastIndex(p, "/")+1:]
				switch {
				case p == "/v1/apps":
					fmt.Fprintf(w, `{"data":[{"id":"x","attributes":{"bundleId":"%s.andet"}},{"id":"a","attributes":{"bundleId":%q}}]}`, appID, appID)
				case p == "/v1/apps/a/assetLibrary":
					fmt.Fprint(w, `{"data":{"id":"lib"}}`)
				case p == "/v1/apps/a/appStoreVersions":
					fmt.Fprint(w, `{"data":[{"id":"v","attributes":{"platform":"IOS","appVersionState":"PREPARE_FOR_SUBMISSION","versionString":"1.0"}}]}`)
				case p == "/v1/appStoreVersions/v/appStoreVersionLocalizations":
					fmt.Fprint(w, `{"data":[{"id":"en","attributes":{"locale":"en-US"}},{"id":"da","attributes":{"locale":"da"}}]}`)
				case p == "/v1/appAssetLibraryRefData" && r.URL.Query().Get("fields[appAssetLibraryRefData]") == "displayClasses,placementProfileGroups":
					fmt.Fprint(w, `{"data":[{"attributes":{"displayClasses":[
						{"displayClassId":"L","deviceFamily":"IPHONE","screenDimensions":["2796x1290","2868x1320"]},{"displayClassId":"M","deviceFamily":"IPHONE","screenDimensions":["2556x1179","2622x1206"]},{"displayClassId":"P","deviceFamily":"IPAD","screenDimensions":["2732x2048","2752x2064"]}],
						"placementProfileGroups":[{"placementProfileGroupId":"STOR","platform":"IPHONE_APP_STORE","displayClassId":"L"},{"placementProfileGroupId":"BESKED","platform":"IMESSAGE_APP_STORE","displayClassId":"L"},
						{"placementProfileGroupId":"MELLEM","platform":"IPHONE_APP_STORE","displayClassId":"M"},{"placementProfileGroupId":"IPAD","platform":"IPAD_APP_STORE","displayClassId":"P"}]}}]}`)
				case p == "/v1/appStoreVersionLocalizations/da/placements":
					list := []string{}
					for _, x := range placed {
						if x.group == r.URL.Query().Get("filter[placementGroup]") {
							list = append(list, fmt.Sprintf(`{"type":"appAssetLibraryPlacements","id":%q,"relationships":{"image":{"data":{"type":"appAssetLibraryImages","id":%q}}}}`, x.id, x.image))
						}
					}
					fmt.Fprintf(w, `{"data":[%s]}`, strings.Join(list, ","))
				case r.Method == "POST" && p == "/v1/appAssetLibraryImages":
					next++
					id, size := fmt.Sprint("i", next), int(in.Data.Attributes["fileSize"].(float64))
					names[id] = in.Data.text("referenceName")
					fmt.Fprintf(w, `{"data":{"id":%q,"attributes":{"uploadOperations":[{"method":"PUT","url":"%[2]s/fil/%[1]s","offset":0,"length":100},{"method":"PUT","url":"%[2]s/fil/%[1]s","offset":100,"length":%[3]d}]}}}`, id, srv.URL, size-100)
				case r.Method == "PATCH":
					fmt.Fprint(w, `{"data":{}}`)
				case r.Method == "GET" && strings.HasPrefix(p, "/v1/appAssetLibraryImages/"):
					state := "PREPARE_FOR_SUBMISSION"
					if test.broken && names[id] == "ipad/6-moerkt.png" {
						state = "FAILED"
					}
					fmt.Fprintf(w, `{"data":{"id":%q,"attributes":{"state":%q}}}`, id, state)
				case r.Method == "POST" && p == "/v1/appAssetLibraryPlacements":
					next++
					id := fmt.Sprint("p", next)
					// Lægges forrest, så rækkefølgen kun passer, hvis der bliver bedt om den.
					placed = append([]placement{{id, in.Data.text("placementGroup"), in.Data.Relationships["image"].one()}}, placed...)
					fmt.Fprintf(w, `{"data":{"type":"appAssetLibraryPlacements","id":%q}}`, id)
				case p == "/v1/appAssetLibraryPlacementOrderingRequests":
					var sorted []placement
					for _, o := range in.Data.Relationships["orderedPlacements"].Data.([]any) {
						i := slices.IndexFunc(placed, func(x placement) bool { return x.id == o.(map[string]any)["id"] })
						sorted = append(sorted, placed[i])
						placed = slices.Delete(placed, i, i+1)
					}
					placed = append(placed, sorted...)
					fmt.Fprint(w, `{"data":{}}`)
				case r.Method == "DELETE" && strings.HasPrefix(p, "/v1/appAssetLibraryPlacements/"):
					placed = slices.DeleteFunc(placed, func(x placement) bool { return x.id == id })
					w.WriteHeader(204)
				case r.Method == "DELETE" && strings.HasPrefix(p, "/v1/appAssetLibraryImages/"):
					if slices.ContainsFunc(placed, func(x placement) bool { return x.image == id }) {
						http.Error(w, "STATE_ERROR.ASSET_HAS_PLACEMENTS", 409)
						return
					}
					delete(names, id)
					w.WriteHeader(204)
				default:
					http.Error(w, p, 404)
				}
			}))
			defer srv.Close()
			appleAPI = srv.URL
			if err := apple(test.replace); (err != nil) != test.broken {
				t.Fatal(err)
			}
			if !test.replace && writes > 0 {
				t.Errorf("et tjek ændrede noget %d gange", writes)
			}
			if !test.replace || test.broken {
				if len(placed) != 1 || placed[0].image != "gammel" || len(names) != 1 {
					t.Errorf("det gamle skal stå urørt: %v %v", placed, names)
				}
				return
			}
			var got []string
			for _, x := range placed {
				got = append(got, x.group+" "+names[x.image])
			}
			if len(got) != 18 || got[0] != "STOR iphone/1-kort.png" || got[5] != "STOR iphone/6-moerkt.png" || got[17] != "IPAD ipad/6-moerkt.png" {
				t.Errorf("forkert rækkefølge: %q", got)
			}
			if _, ok := names["gammel"]; ok || len(names) != 18 {
				t.Errorf("biblioteket er ikke ryddet op: %v", names)
			}
		})
	}
}
