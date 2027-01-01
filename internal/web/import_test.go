package web

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vestigiadk/findfortiden/internal/store"
	"github.com/vestigiadk/findfortiden/internal/wfs"
)

func call(h http.Handler, method, path string) *httptest.ResponseRecorder {
	return send(h, method, path, nil)
}

func send(h http.Handler, method, path string, body io.Reader) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, body))
	return w
}

func TestImport(t *testing.T) {
	var result error
	h := NewImport(func(context.Context, []wfs.Monument) (int, error) { return 1, result })
	if w := call(h, "POST", "/import"); w.Code != 200 {
		t.Errorf("succes gav %d", w.Code)
	}
	result = errors.New("hemmelig detalje")
	if w := call(h, "POST", "/import"); w.Code != 500 || strings.Contains(w.Body.String(), "hemmelig") {
		t.Errorf("fejl gav %d: %s", w.Code, w.Body)
	}
	if w := call(h, "GET", "/import"); w.Code != 405 {
		t.Errorf("GET gav %d", w.Code)
	}
	if w := call(h, "GET", "/healthz"); w.Code != 200 {
		t.Errorf("/healthz gav %d", w.Code)
	}
}

func TestImportRejectsConcurrentCalls(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	h := NewImport(func(context.Context, []wfs.Monument) (int, error) { close(started); <-release; return 1, nil })
	first := make(chan int)
	go func() { first <- call(h, "POST", "/import").Code }()
	<-started
	if w := call(h, "POST", "/import"); w.Code != 409 {
		t.Errorf("samtidigt kald gav %d", w.Code)
	}
	close(release)
	if code := <-first; code != 200 {
		t.Errorf("første kald gav %d", code)
	}
}

func TestImportUpload(t *testing.T) {
	var got []wfs.Monument
	var result error
	h := NewImport(func(_ context.Context, ms []wfs.Monument) (int, error) { got = ms; return len(ms), result })
	var data bytes.Buffer
	if err := wfs.Write(&data, []wfs.Monument{{ID: 7, X: 1, Y: 2}}); err != nil {
		t.Fatal(err)
	}
	upload := func(body []byte) *httptest.ResponseRecorder {
		got = nil
		return send(h, "PUT", "/import", bytes.NewReader(body))
	}
	if w := upload(data.Bytes()); w.Code != 200 || len(got) != 1 || got[0].ID != 7 || !strings.HasPrefix(w.Body.String(), "1 ") {
		t.Errorf("upload gav %d %q med %+v", w.Code, w.Body, got)
	}
	for name, body := range map[string][]byte{"tom": nil, "ugyldig": []byte("x"), "for stor": append(data.Bytes(), make([]byte, maxUpload)...)} {
		if w := upload(body); w.Code != 400 || got != nil {
			t.Errorf("%s upload gav %d med %+v", name, w.Code, got)
		}
	}
	result = fmt.Errorf("%w: fik 1", store.ErrTooFew)
	if w := upload(data.Bytes()); w.Code != 400 {
		t.Errorf("for få poster gav %d", w.Code)
	}
	result = fmt.Errorf("%w: uden navne", wfs.ErrIncomplete)
	if w := upload(data.Bytes()); w.Code != 400 || !strings.Contains(w.Body.String(), "uden navne") {
		t.Errorf("et ufuldstændigt datasæt gav %d: %s", w.Code, w.Body)
	}
	// En planlagt opgave kan sende en krop med; POST henter altid fra kilden.
	result = nil
	if w := send(h, "POST", "/import", strings.NewReader("{}")); w.Code != 200 || got != nil {
		t.Errorf("POST med krop gav %d med %+v", w.Code, got)
	}
}
