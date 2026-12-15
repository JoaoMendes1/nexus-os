package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSomenteJSON(t *testing.T) {
	alcancou := false
	h := somenteJSON(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		alcancou = true
		w.WriteHeader(http.StatusNoContent)
	}))

	casos := []struct {
		nome, metodo, tipo string
		passa              bool
	}{
		{"GET sem tipo", http.MethodGet, "", true},
		{"DELETE sem tipo", http.MethodDelete, "", true},
		{"POST JSON", http.MethodPost, "application/json", true},
		{"PUT JSON com charset", http.MethodPut, "application/json; charset=utf-8", true},
		// O que um formulário de outro site consegue mandar sem pedir licença:
		{"POST formulário", http.MethodPost, "application/x-www-form-urlencoded", false},
		{"POST texto puro", http.MethodPost, "text/plain", false},
		{"POST multipart", http.MethodPost, "multipart/form-data; boundary=x", false},
		{"POST sem tipo", http.MethodPost, "", false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			alcancou = false
			req := httptest.NewRequest(c.metodo, "/api/x", strings.NewReader(`{}`))
			if c.tipo != "" {
				req.Header.Set("Content-Type", c.tipo)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if alcancou != c.passa {
				t.Fatalf("passou=%v, esperado %v (status %d)", alcancou, c.passa, rec.Code)
			}
			if !c.passa && rec.Code != http.StatusUnsupportedMediaType {
				t.Fatalf("recusa deveria ser 415, veio %d", rec.Code)
			}
		})
	}
}
