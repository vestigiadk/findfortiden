package web

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func call(h http.Handler, method, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
	return w
}

func TestImport(t *testing.T) {
	var result error
	h := NewImport(func(context.Context) error { return result })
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
	h := NewImport(func(context.Context) error { close(started); <-release; return nil })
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
