package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type pingerFalso struct{ err error }

func (p pingerFalso) Ping(context.Context) error { return p.err }

func chamarHealth(t *testing.T, db Pinger) (int, map[string]string) {
	t.Helper()
	rec := httptest.NewRecorder()
	NewRouter(Deps{Banco: db}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	var corpo map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("corpo não é JSON: %v (%q)", err, rec.Body.String())
	}
	return rec.Code, corpo
}

func TestHealthComBancoNoAr(t *testing.T) {
	status, corpo := chamarHealth(t, pingerFalso{})
	if status != http.StatusOK || corpo["status"] != "ok" {
		t.Fatalf("esperado 200/ok, veio %d/%v", status, corpo)
	}
}

func TestHealthComBancoForaResponde503(t *testing.T) {
	status, corpo := chamarHealth(t, pingerFalso{err: errors.New("conexão recusada")})
	if status != http.StatusServiceUnavailable {
		t.Fatalf("esperado 503, veio %d", status)
	}
	if corpo["motivo"] == "" {
		t.Fatalf("503 deve dizer o motivo no corpo: %v", corpo)
	}
}
