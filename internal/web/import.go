package web

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"

	"github.com/vestigiadk/findfortiden/internal/store"
	"github.com/vestigiadk/findfortiden/internal/wfs"
)

const maxUpload = 8 << 20

// NewImport starter importen over HTTP: POST henter data fra kilden, og PUT
// modtager et datasæt, der er hentet et andet sted. run får nil ved POST og
// returnerer antallet af poster. Endepunktet har ingen adgangskontrol og må kun
// køre i en privat container.
func NewImport(run func(context.Context, []wfs.Monument) (int, error)) http.Handler {
	var busy sync.Mutex
	handle := func(w http.ResponseWriter, r *http.Request) {
		if !busy.TryLock() {
			http.Error(w, "En import er allerede i gang.", http.StatusConflict)
			return
		}
		defer busy.Unlock()
		var ms []wfs.Monument
		if r.Method == http.MethodPut {
			var err error
			if ms, err = wfs.Read(http.MaxBytesReader(w, r.Body, maxUpload)); err != nil {
				slog.Error("import", "fejl", err)
				http.Error(w, "Datasættet blev afvist: "+err.Error(), http.StatusBadRequest)
				return
			}
		}
		n, err := run(r.Context(), ms)
		if err != nil {
			slog.Error("import", "fejl", err)
			if r.Method == http.MethodPut && (errors.Is(err, store.ErrTooFew) || errors.Is(err, wfs.ErrIncomplete)) {
				http.Error(w, "Datasættet blev afvist: "+err.Error(), http.StatusBadRequest)
				return
			}
			http.Error(w, "Importen fejlede. Se loggen.", http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "%d fortidsminder importeret\n", n)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("POST /import", handle)
	mux.HandleFunc("PUT /import", handle)
	return mux
}

func healthz(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok\n")) }
