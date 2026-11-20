package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func estaticosTeste() fstest.MapFS {
	return fstest.MapFS{
		"web/index.html": {Data: []byte("<h1>Ingressos</h1>")},
	}
}

func TestSaude(t *testing.T) {
	rec := httptest.NewRecorder()
	New(nil, estaticosTeste()).Routes().ServeHTTP(rec, httptest.NewRequest("GET", "/api/saude", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q", ct)
	}
	if corpo := strings.TrimSpace(rec.Body.String()); corpo != `{"status":"ok"}` {
		t.Errorf("corpo = %s", corpo)
	}
}

func TestServeIndex(t *testing.T) {
	rec := httptest.NewRecorder()
	New(nil, estaticosTeste()).Routes().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "<h1>Ingressos</h1>") {
		t.Errorf("index não servido: %s", rec.Body.String())
	}
}

func TestBancoConecta(t *testing.T) {
	ts, _ := novoServidor(t)
	resp, corpo := req(t, novoCliente(t, ts), "GET", ts.URL+"/api/saude", nil)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if corpo["status"] != "ok" {
		t.Errorf("corpo = %v", corpo)
	}
}
