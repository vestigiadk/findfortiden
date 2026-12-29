package web

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
)

// NewImport lader en planlagt opgave starte importen over HTTP. Endepunktet har
// ingen adgangskontrol og må kun køre i en privat container.
func NewImport(run func(context.Context) error) http.Handler {
	var busy sync.Mutex
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("POST /import", func(w http.ResponseWriter, r *http.Request) {
		if !busy.TryLock() {
			http.Error(w, "En import er allerede i gang.", http.StatusConflict)
			return
		}
		defer busy.Unlock()
		if err := run(r.Context()); err != nil {
			slog.Error("import", "fejl", err)
			http.Error(w, "Importen fejlede. Se loggen.", http.StatusInternalServerError)
			return
		}
		w.Write([]byte("ok\n"))
	})
	return mux
}

func healthz(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok\n")) }
