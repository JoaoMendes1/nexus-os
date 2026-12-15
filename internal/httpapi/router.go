// Package httpapi monta as rotas HTTP do servidor.
package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Pinger é o que o /health precisa do banco. Uma interface pequena permite testar sem banco.
type Pinger interface {
	Ping(ctx context.Context) error
}

// tempoMaximoPing limita a espera do /health, para um banco travado não travar a resposta.
const tempoMaximoPing = 2 * time.Second

// NewRouter devolve o roteador com os middlewares e as rotas do app. Com dirEstatico
// preenchido, também serve o build do frontend; vazio, só a API (desenvolvimento com o Vite).
func NewRouter(db Pinger, dirEstatico string) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	r.Get("/health", health(db))

	if dirEstatico != "" {
		r.Handle("/*", estaticos(dirEstatico))
	}
	return r
}

// health responde 200 com o banco no ar e 503 quando ele não responde: a falha é de uma
// dependência, não do código.
func health(db Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), tempoMaximoPing)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			slog.Warn("health: banco não respondeu", "erro", err)
			escreverJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status": "indisponivel",
				"motivo": "o banco de dados não respondeu",
			})
			return
		}
		escreverJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func escreverJSON(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Error("falha ao escrever resposta JSON", "erro", err)
	}
}
