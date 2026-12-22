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

// Auth é o que o roteador precisa do login: as rotas de /api/auth, o middleware que exige
// sessão e a rota /api/eu.
type Auth interface {
	Rotas() http.Handler
	ExigirSessao(http.Handler) http.Handler
	Eu(http.ResponseWriter, *http.Request)
}

// Modulo é um módulo do app (academia...): rotas montadas atrás do login.
type Modulo interface {
	Rotas() http.Handler
}

// OAuth é o login do app do Claude no MCP: descoberta em /.well-known, fluxo público em
// /oauth e a tela de consentimento em /api/oauth (atrás do login).
type OAuth interface {
	Descoberta() http.Handler
	Fluxo() http.Handler
	Consentimento() http.Handler
}

// Deps reúne as peças que o roteador liga.
type Deps struct {
	Banco    Pinger
	Auth     Auth
	Academia Modulo
	XP       Modulo
	IA       Modulo
	Corpo    Modulo
	Avisos   Modulo
	// TokensMCP são as rotas de Ajustes que criam e revogam tokens do MCP (atrás do login).
	TokensMCP Modulo
	// MCP é o servidor MCP, em /mcp. Autentica pelo próprio token, não pela sessão do app.
	MCP   http.Handler
	OAuth OAuth
	// DirEstatico, preenchido, faz o servidor servir o build do frontend; vazio, só a API
	// (desenvolvimento com o Vite).
	DirEstatico string
}

// NewRouter devolve o roteador com os middlewares e as rotas do app.
func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	r.Get("/health", health(d.Banco))

	r.Route("/api", func(r chi.Router) {
		r.Use(somenteJSON)
		if d.Auth != nil {
			r.Mount("/auth", d.Auth.Rotas())
			// Daqui para baixo, toda rota exige sessão: o user_id sai dela.
			r.Group(func(r chi.Router) {
				r.Use(d.Auth.ExigirSessao)
				r.Get("/eu", d.Auth.Eu)
				if d.Academia != nil {
					r.Mount("/academia", d.Academia.Rotas())
				}
				if d.XP != nil {
					r.Mount("/xp", d.XP.Rotas())
				}
				if d.IA != nil {
					r.Mount("/ia", d.IA.Rotas())
				}
				if d.Corpo != nil {
					r.Mount("/corpo", d.Corpo.Rotas())
				}
				if d.Avisos != nil {
					r.Mount("/avisos", d.Avisos.Rotas())
				}
				if d.TokensMCP != nil {
					r.Mount("/mcp", d.TokensMCP.Rotas())
				}
				if d.OAuth != nil {
					r.Mount("/oauth", d.OAuth.Consentimento())
				}
			})
		}
		// Rota de API que não existe é 404 em JSON, nunca a página do app.
		r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
			escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota não encontrada"})
		})
	})

	if d.MCP != nil {
		r.Handle("/mcp", d.MCP)
	}
	if d.OAuth != nil {
		r.Mount("/.well-known", d.OAuth.Descoberta())
		r.Mount("/oauth", d.OAuth.Fluxo())
	}

	if d.DirEstatico != "" {
		r.Handle("/*", estaticos(d.DirEstatico))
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
