// Package servidormcp é o servidor MCP do NexusOS: o Claude consulta e registra treino por
// conversa, com as mesmas regras do app (pacote academia), token próprio, escopo limitado e
// registro de cada ação. Detalhes em docs/ARQUITETURA.md ("Servidor MCP").
package servidormcp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Escopos de um token. "registrar" muda dados (começar treino, registrar série); "ler" só
// consulta. Token só de leitura serve para um cliente em que se confia menos.
const (
	EscopoLer       = "ler"
	EscopoRegistrar = "registrar"
)

// prefixoToken deixa o token reconhecível num vazamento (busca em log, aviso de segredo).
const prefixoToken = "nxs_"

// gerarToken sorteia 32 bytes (256 bits): adivinhar é inviável, então basta o SHA-256 no
// banco, sem hash lento.
func gerarToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefixoToken + strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)), nil
}

func hashDoToken(token string) []byte {
	h := sha256.Sum256([]byte("mcp:" + token))
	return h[:]
}

// Usuario diz quem está logado no app (auth.UsuarioDoContexto).
type Usuario func(context.Context) (pgtype.UUID, bool)

// Tokens são as rotas de Ajustes para criar, listar e revogar tokens, atrás do login.
type Tokens struct {
	q       *db.Queries
	usuario Usuario
}

func NovosTokens(pool *pgxpool.Pool, usuario Usuario) *Tokens {
	return &Tokens{q: db.New(pool), usuario: usuario}
}

func (t *Tokens) Rotas() http.Handler {
	r := chi.NewRouter()
	r.Get("/", t.listar)
	r.Post("/tokens", t.criar)
	r.Delete("/tokens/{id}", t.revogar)
	return r
}

type TokenInfo struct {
	ID       int64      `json:"id"`
	Nome     string     `json:"nome"`
	Escopos  []string   `json:"escopos"`
	CriadoEm time.Time  `json:"criado_em"`
	UsadoEm  *time.Time `json:"usado_em"`
	// AppClaude diz se é a conexão do app do Claude (celular, claude.ai, Desktop).
	AppClaude bool `json:"app_claude"`
}

type Acao struct {
	Ferramenta string    `json:"ferramenta"`
	Token      string    `json:"token"`
	Ok         bool      `json:"ok"`
	Erro       *string   `json:"erro"`
	Quando     time.Time `json:"quando"`
}

// listar devolve os tokens válidos e as últimas ações feitas por eles.
func (t *Tokens) listar(w http.ResponseWriter, r *http.Request) {
	uid, ok := t.quem(w, r)
	if !ok {
		return
	}
	linhas, err := t.q.ListarTokensMCP(r.Context(), db.ListarTokensMCPParams{CallbackDoClaude: callbackDoClaude, UserID: uid})
	if err != nil {
		jsonhttp.ErroInterno(w, "listar tokens", err)
		return
	}
	tokens := make([]TokenInfo, 0, len(linhas))
	for _, l := range linhas {
		ti := TokenInfo{ID: l.ID, Nome: l.Name, Escopos: l.Scopes, CriadoEm: l.CreatedAt.Time, AppClaude: l.AppClaude}
		if l.LastUsedAt.Valid {
			u := l.LastUsedAt.Time
			ti.UsadoEm = &u
		}
		tokens = append(tokens, ti)
	}
	acoesDB, err := t.q.UltimasAcoesMCP(r.Context(), db.UltimasAcoesMCPParams{UserID: uid, Limit: 20})
	if err != nil {
		jsonhttp.ErroInterno(w, "listar ações", err)
		return
	}
	acoes := make([]Acao, 0, len(acoesDB))
	for _, a := range acoesDB {
		ac := Acao{Ferramenta: a.Tool, Token: a.TokenName, Ok: a.Ok, Quando: a.CreatedAt.Time}
		if a.Error.Valid {
			e := a.Error.String
			ac.Erro = &e
		}
		acoes = append(acoes, ac)
	}
	jsonhttp.Escrever(w, http.StatusOK, map[string]any{"tokens": tokens, "acoes": acoes})
}

type pedidoToken struct {
	Nome    string   `json:"nome"`
	Escopos []string `json:"escopos"`
}

// criar devolve o token uma vez só: o banco guarda o hash, e ninguém consegue mostrá-lo de novo.
func (t *Tokens) criar(w http.ResponseWriter, r *http.Request) {
	uid, ok := t.quem(w, r)
	if !ok {
		return
	}
	var p pedidoToken
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	nome := strings.TrimSpace(p.Nome)
	if nome == "" || utf8.RuneCountInString(nome) > 60 {
		jsonhttp.Erro(w, http.StatusBadRequest, "dê um nome ao token, com até 60 letras (ex.: Claude Code no PC)")
		return
	}
	escopos := []string{}
	for _, e := range p.Escopos {
		if e != EscopoLer && e != EscopoRegistrar {
			jsonhttp.Erro(w, http.StatusBadRequest, `escopo desconhecido: use "ler" e "registrar"`)
			return
		}
		if !slices.Contains(escopos, e) {
			escopos = append(escopos, e)
		}
	}
	// Quem registra também precisa ler (ver o treino antes de registrar).
	if slices.Contains(escopos, EscopoRegistrar) && !slices.Contains(escopos, EscopoLer) {
		escopos = append(escopos, EscopoLer)
	}
	if len(escopos) == 0 {
		jsonhttp.Erro(w, http.StatusBadRequest, "escolha pelo menos um escopo")
		return
	}
	slices.Sort(escopos)

	token, err := gerarToken()
	if err != nil {
		jsonhttp.ErroInterno(w, "gerar token", err)
		return
	}
	linha, err := t.q.CriarTokenMCP(r.Context(), db.CriarTokenMCPParams{UserID: uid, Name: nome, TokenHash: hashDoToken(token), Scopes: escopos})
	if err != nil {
		jsonhttp.ErroInterno(w, "criar token", err)
		return
	}
	jsonhttp.Escrever(w, http.StatusCreated, map[string]any{
		"token": token,
		"info":  TokenInfo{ID: linha.ID, Nome: nome, Escopos: escopos, CriadoEm: linha.CreatedAt.Time},
	})
}

func (t *Tokens) revogar(w http.ResponseWriter, r *http.Request) {
	uid, ok := t.quem(w, r)
	if !ok {
		return
	}
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		jsonhttp.Erro(w, http.StatusNotFound, "token não encontrado")
		return
	}
	n, err := t.q.RevogarTokenMCP(r.Context(), db.RevogarTokenMCPParams{ID: id, UserID: uid})
	if err != nil {
		jsonhttp.ErroInterno(w, "revogar token", err)
		return
	}
	if n == 0 {
		jsonhttp.Erro(w, http.StatusNotFound, "token não encontrado")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (t *Tokens) quem(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	uid, ok := t.usuario(r.Context())
	if !ok {
		jsonhttp.Erro(w, http.StatusUnauthorized, "faça login")
	}
	return uid, ok
}
