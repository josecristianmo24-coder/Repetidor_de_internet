package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// El frontend no lleva version en la URL: si /static/ se cachea, un movil
// sigue usando app.js/network.js/styles.css viejos despues de desplegar.
// La cabecera no-store debe salir siempre, incluso en un 404.
func TestSinCachePoneNoStore(t *testing.T) {
	h := sinCache(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/static/network.js", nil))
	if got := rr.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, esperado no-store", got)
	}

	h404 := sinCache(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	rr404 := httptest.NewRecorder()
	h404.ServeHTTP(rr404, httptest.NewRequest(http.MethodGet, "/static/no-existe.js", nil))
	if got := rr404.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("404: Cache-Control = %q, esperado no-store", got)
	}
}
