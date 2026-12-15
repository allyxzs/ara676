package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, rota, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, rota, strings.NewReader(corpo))
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	rec := pedir(t, http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("health status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara676" || corpo["porta"] != float64(6760) {
		t.Fatalf("health: %v", corpo)
	}
}

func TestDemoAPI(t *testing.T) {
	rec := pedir(t, http.MethodGet, "/api/demo", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("demo status %d", rec.Code)
	}
	var res Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Aplicados != 10 || res.TotalRegistros != 4 || res.Atraso.MediaMs != 195 {
		t.Fatalf("demo API: %+v", res)
	}
	if strings.Contains(rec.Body.String(), "tok-ficticio") {
		t.Fatal("segredo cru vazou na API da demo")
	}
}

func TestReplicarAPI(t *testing.T) {
	rec := pedir(t, http.MethodPost, "/api/replicar", string(logExemplo))
	if rec.Code != http.StatusOK {
		t.Fatalf("replicar status %d: %s", rec.Code, rec.Body.String())
	}
	var res Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Recebidos != 15 || len(res.Conflitos) != 2 || len(res.Segurados) != 2 {
		t.Fatalf("replicar API: %+v", res)
	}
	// Corpo inválido → 400 com erro; método errado → 405.
	if rec := pedir(t, http.MethodPost, "/api/replicar", "{quebrado"); rec.Code != http.StatusBadRequest {
		t.Fatalf("corpo inválido: status %d", rec.Code)
	}
	if rec := pedir(t, http.MethodGet, "/api/replicar", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET em /api/replicar: status %d", rec.Code)
	}
}

func TestPaginaPapelCarbono(t *testing.T) {
	rec := pedir(t, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("página status %d", rec.Code)
	}
	pagina := rec.Body.String()
	for _, trecho := range []string{
		"ARA 676", "papel carbono", "ORIGINAL", "2ª VIA", "3ª VIA", "4ª VIA",
		"via-rosa", "via-amarela", "via-azul", "carbono", "carimbo",
		"CDC simulado local", "195,00 ms", "data-espelho",
	} {
		if !strings.Contains(pagina, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	if strings.Contains(pagina, "tok-ficticio") {
		t.Fatal("segredo cru vazou na página")
	}
	if !strings.Contains(pagina, "••••9f31") {
		t.Fatal("página deve mostrar o segredo mascarado")
	}
	if rec := pedir(t, http.MethodGet, "/nada", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida: status %d", rec.Code)
	}
}
