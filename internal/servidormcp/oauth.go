package servidormcp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/oauthex"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Login OAuth 2.1 para o app do Claude (celular, web, Desktop) usar o /mcp. O app do Claude
// não aceita colar token: ele descobre o servidor de autorização pelos metadados (RFC 9728 e
// 8414), registra-se sozinho (RFC 7591), manda o usuário à tela de consentimento do NexusOS
// e troca o código por tokens, com PKCE S256. O NexusOS é o próprio servidor de autorização:
// o login continua sendo a passkey.
//
// Uma conexão autorizada vira uma linha de mcp_tokens, igual a um token de Ajustes: aparece
// na mesma lista, revoga-se do mesmo jeito, e as ações do Claude ficam no mesmo registro.

const (
	// Único endereço de retorno dos apps do Claude na nuvem; o Claude Code usa loopback.
	callbackDoClaude = "https://claude.ai/api/mcp/auth_callback"

	vidaDoCodigo    = 5 * time.Minute
	vidaDoAcesso    = time.Hour
	vidaDaRenovacao = 60 * 24 * time.Hour

	prefixoAcesso    = "nxa_"
	prefixoRenovacao = "nxr_"
	prefixoCodigo    = "nxc_"

	// Registro é anônimo: o teto impede encher o banco de clientes.
	clientesMaximos = 100
)

// O desafio do PKCE S256 é o SHA-256 do verificador em base64url sem "=": 43 caracteres.
var (
	formatoDoDesafio     = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	formatoDoVerificador = regexp.MustCompile(`^[A-Za-z0-9._~-]{43,128}$`)
)

type OAuth struct {
	q       *db.Queries
	pool    *pgxpool.Pool
	usuario Usuario
	base    string
}

// NovoOAuth monta o servidor de autorização. base é o endereço público do app, sem barra no
// fim (ex.: https://nexus.exemplo.com): o emissor dos tokens e o dono do /mcp.
func NovoOAuth(pool *pgxpool.Pool, usuario Usuario, base string) *OAuth {
	return &OAuth{q: db.New(pool), pool: pool, usuario: usuario, base: strings.TrimRight(base, "/")}
}

// Recurso é o identificador do /mcp, igual ao endereço que se cola no Claude.
func (o *OAuth) Recurso() string { return o.base + "/mcp" }

// EnderecoDosMetadados vai no WWW-Authenticate do 401 do /mcp: é por ele que o Claude começa.
func (o *OAuth) EnderecoDosMetadados() string {
	return o.base + "/.well-known/oauth-protected-resource"
}

// Descoberta são as rotas em /.well-known.
func (o *OAuth) Descoberta() http.Handler {
	r := chi.NewRouter()
	recurso := auth.ProtectedResourceMetadataHandler(&oauthex.ProtectedResourceMetadata{
		Resource:               o.Recurso(),
		AuthorizationServers:   []string{o.base},
		ScopesSupported:        []string{EscopoLer, EscopoRegistrar},
		BearerMethodsSupported: []string{"header"},
		ResourceName:           "NexusOS",
	})
	r.Handle("/oauth-protected-resource", recurso)
	r.Handle("/oauth-protected-resource/mcp", recurso)
	r.Get("/oauth-authorization-server", o.metadadosDoServidor)
	return r
}

// Fluxo são as rotas públicas do OAuth, em /oauth. Nenhuma usa o cookie do app.
func (o *OAuth) Fluxo() http.Handler {
	r := chi.NewRouter()
	r.Post("/registrar", o.registrar)
	r.Get("/autorizar", o.autorizar)
	r.Post("/token", o.token)
	return r
}

// Consentimento são as rotas da tela "Conectar o Claude", atrás do login do app.
func (o *OAuth) Consentimento() http.Handler {
	r := chi.NewRouter()
	r.Get("/pedido", o.verPedido)
	r.Post("/consentir", o.consentir)
	return r
}

func (o *OAuth) metadadosDoServidor(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	jsonhttp.Escrever(w, http.StatusOK, map[string]any{
		"issuer":                                         o.base,
		"authorization_endpoint":                         o.base + "/oauth/autorizar",
		"token_endpoint":                                 o.base + "/oauth/token",
		"registration_endpoint":                          o.base + "/oauth/registrar",
		"scopes_supported":                               []string{EscopoLer, EscopoRegistrar},
		"response_types_supported":                       []string{"code"},
		"grant_types_supported":                          []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":               []string{"S256"},
		"token_endpoint_auth_methods_supported":          []string{"none"},
		"authorization_response_iss_parameter_supported": true,
	})
}

// Endereços de retorno

// loopback diz se o endereço é de um app no próprio computador (Claude Code), que escolhe a
// porta na hora.
func loopback(u *url.URL) bool {
	h := u.Hostname()
	return u.Scheme == "http" && (h == "localhost" || h == "127.0.0.1") && u.User == nil && u.Fragment == ""
}

// retornoAceito: só o Claude pode receber o código. Outro endereço deixaria qualquer site
// registrar um cliente e pedir o consentimento do usuário em nome próprio.
func retornoAceito(endereco string) bool {
	if endereco == callbackDoClaude {
		return true
	}
	u, err := url.Parse(endereco)
	return err == nil && loopback(u) && u.Path == "/callback" && u.RawQuery == ""
}

// mesmoRetorno compara o endereço pedido com um registrado; em loopback, sem a porta.
func mesmoRetorno(registrado, pedido string) bool {
	if registrado == pedido {
		return true
	}
	r, err1 := url.Parse(registrado)
	p, err2 := url.Parse(pedido)
	if err1 != nil || err2 != nil || !loopback(r) || !loopback(p) {
		return false
	}
	return r.Hostname() == p.Hostname() && r.Path == p.Path && r.RawQuery == p.RawQuery
}

// Registro dinâmico (RFC 7591)

type pedidoRegistro struct {
	ClientName   string   `json:"client_name"`
	RedirectURIs []string `json:"redirect_uris"`
}

func (o *OAuth) registrar(w http.ResponseWriter, r *http.Request) {
	var p pedidoRegistro
	// Campos extras do RFC 7591 (grant_types, logo_uri...) são aceitos e ignorados.
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, jsonhttp.LimitePadrao)).Decode(&p); err != nil {
		erroOAuth(w, http.StatusBadRequest, "invalid_client_metadata", "corpo inválido")
		return
	}
	if len(p.RedirectURIs) == 0 || len(p.RedirectURIs) > 10 {
		erroOAuth(w, http.StatusBadRequest, "invalid_redirect_uri", "informe de 1 a 10 redirect_uris")
		return
	}
	for _, u := range p.RedirectURIs {
		if !retornoAceito(u) {
			erroOAuth(w, http.StatusBadRequest, "invalid_redirect_uri", "este servidor só aceita o retorno do Claude")
			return
		}
	}
	nome := strings.TrimSpace(p.ClientName)
	if nome == "" {
		nome = "Claude"
	}
	if utf8.RuneCountInString(nome) > 60 {
		nome = string([]rune(nome)[:60])
	}

	ctx := r.Context()
	if err := o.q.LimparClientesOAuthParados(ctx); err != nil {
		slog.Error("oauth: limpar clientes", "erro", err)
	}
	n, err := o.q.ContarClientesOAuth(ctx)
	if err != nil {
		erroInterno(w, "contar clientes", err)
		return
	}
	if n >= clientesMaximos {
		erroOAuth(w, http.StatusTooManyRequests, "temporarily_unavailable", "clientes demais registrados; tente amanhã")
		return
	}
	id, err := sortear("nxcl_")
	if err != nil {
		erroInterno(w, "sortear cliente", err)
		return
	}
	if err := o.q.RegistrarClienteOAuth(ctx, db.RegistrarClienteOAuthParams{ID: id, Name: nome, RedirectUris: p.RedirectURIs}); err != nil {
		erroInterno(w, "registrar cliente", err)
		return
	}
	jsonhttp.Escrever(w, http.StatusCreated, map[string]any{
		"client_id":                  id,
		"client_id_issued_at":        time.Now().Unix(),
		"client_name":                nome,
		"redirect_uris":              p.RedirectURIs,
		"grant_types":                []string{"authorization_code", "refresh_token"},
		"response_types":             []string{"code"},
		"token_endpoint_auth_method": "none",
	})
}

// Pedido de autorização

type pedidoAutorizacao struct {
	ResponseType        string `json:"response_type"`
	ClientID            string `json:"client_id"`
	RedirectURI         string `json:"redirect_uri"`
	State               string `json:"state"`
	CodeChallenge       string `json:"code_challenge"`
	CodeChallengeMethod string `json:"code_challenge_method"`
	Scope               string `json:"scope"`
	Resource            string `json:"resource"`
}

func pedidoDaURL(v url.Values) pedidoAutorizacao {
	return pedidoAutorizacao{
		ResponseType: v.Get("response_type"), ClientID: v.Get("client_id"), RedirectURI: v.Get("redirect_uri"),
		State: v.Get("state"), CodeChallenge: v.Get("code_challenge"), CodeChallengeMethod: v.Get("code_challenge_method"),
		Scope: v.Get("scope"), Resource: v.Get("resource"),
	}
}

func (p pedidoAutorizacao) query() url.Values {
	v := url.Values{}
	for k, s := range map[string]string{
		"response_type": p.ResponseType, "client_id": p.ClientID, "redirect_uri": p.RedirectURI, "state": p.State,
		"code_challenge": p.CodeChallenge, "code_challenge_method": p.CodeChallengeMethod, "scope": p.Scope, "resource": p.Resource,
	} {
		if s != "" {
			v.Set(k, s)
		}
	}
	return v
}

// pedidoValido é um pedido conferido: o cliente, o retorno e os escopos que serão dados.
type pedidoValido struct {
	pedidoAutorizacao
	cliente db.BuscarClienteOAuthRow
	escopos []string
}

// errRetornoDesconhecido: cliente ou retorno inválidos. Aí não se redireciona para lugar
// nenhum, porque o endereço pode ser de quem quer roubar o código.
type errRetornoDesconhecido struct{ msg string }

func (e errRetornoDesconhecido) Error() string { return e.msg }

// errDoPedido: o resto dos erros, que voltam para o Claude no endereço de retorno.
type errDoPedido struct{ codigo, msg string }

func (e errDoPedido) Error() string { return e.msg }

func (o *OAuth) validar(ctx context.Context, p pedidoAutorizacao) (pedidoValido, error) {
	v := pedidoValido{pedidoAutorizacao: p}
	cliente, err := o.q.BuscarClienteOAuth(ctx, p.ClientID)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, errRetornoDesconhecido{"cliente desconhecido: conecte de novo pelo Claude"}
	}
	if err != nil {
		return v, err
	}
	v.cliente = cliente
	if !slices.ContainsFunc(cliente.RedirectUris, func(r string) bool { return mesmoRetorno(r, p.RedirectURI) }) {
		return v, errRetornoDesconhecido{"endereço de retorno não registrado para este cliente"}
	}
	if p.ResponseType != "code" {
		return v, errDoPedido{"unsupported_response_type", "só response_type=code"}
	}
	if p.CodeChallengeMethod != "S256" || !formatoDoDesafio.MatchString(p.CodeChallenge) {
		return v, errDoPedido{"invalid_request", "PKCE com S256 é obrigatório"}
	}
	if p.Resource != "" && strings.TrimRight(p.Resource, "/") != o.Recurso() && strings.TrimRight(p.Resource, "/") != o.base {
		return v, errDoPedido{"invalid_target", "recurso desconhecido"}
	}
	if len(p.State) > 500 {
		return v, errDoPedido{"invalid_request", "state longo demais"}
	}
	v.escopos = escoposPedidos(p.Scope)
	return v, nil
}

// escoposPedidos: "ler" sempre (sem ele o Claude não vê o treino); "registrar" se pedido.
// Sem scope, os dois. Escopo desconhecido (ex.: offline_access) é ignorado.
func escoposPedidos(scope string) []string {
	campos := strings.Fields(scope)
	if len(campos) == 0 || slices.Contains(campos, EscopoRegistrar) {
		return []string{EscopoLer, EscopoRegistrar}
	}
	return []string{EscopoLer}
}

func (p pedidoValido) retorno(campos url.Values) string {
	if p.State != "" {
		campos.Set("state", p.State)
	}
	sep := "?"
	if strings.Contains(p.RedirectURI, "?") {
		sep = "&"
	}
	return p.RedirectURI + sep + campos.Encode()
}

// autorizar confere o pedido e manda o navegador para a tela de consentimento do app, que
// pede o login (passkey) se preciso.
func (o *OAuth) autorizar(w http.ResponseWriter, r *http.Request) {
	p := pedidoDaURL(r.URL.Query())
	v, err := o.validar(r.Context(), p)
	var semRetorno errRetornoDesconhecido
	var doPedido errDoPedido
	switch {
	case errors.As(err, &semRetorno):
		http.Error(w, "Não foi possível conectar: "+semRetorno.msg, http.StatusBadRequest)
		return
	case errors.As(err, &doPedido):
		http.Redirect(w, r, v.retorno(url.Values{"error": {doPedido.codigo}, "error_description": {doPedido.msg}}), http.StatusFound)
		return
	case err != nil:
		slog.Error("oauth: validar pedido", "erro", err)
		http.Error(w, "erro inesperado no servidor", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/conectar?"+p.query().Encode(), http.StatusFound)
}

// verPedido mostra à tela de consentimento quem pede e o que pede.
func (o *OAuth) verPedido(w http.ResponseWriter, r *http.Request) {
	if _, ok := o.usuario(r.Context()); !ok {
		jsonhttp.Erro(w, http.StatusUnauthorized, "você não está logado")
		return
	}
	v, err := o.validar(r.Context(), pedidoDaURL(r.URL.Query()))
	if err != nil {
		responderErroDoPedido(w, err)
		return
	}
	destino, _ := url.Parse(v.RedirectURI)
	jsonhttp.Escrever(w, http.StatusOK, map[string]any{
		"cliente":    v.cliente.Name,
		"destino":    destino.Host,
		"no_proprio": loopback(destino),
		"escopos":    v.escopos,
	})
}

type pedidoConsentimento struct {
	pedidoAutorizacao
	Permitir bool `json:"permitir"`
}

// consentir cria o código (ou a recusa) e devolve para onde o navegador vai.
func (o *OAuth) consentir(w http.ResponseWriter, r *http.Request) {
	uid, ok := o.usuario(r.Context())
	if !ok {
		jsonhttp.Erro(w, http.StatusUnauthorized, "você não está logado")
		return
	}
	var p pedidoConsentimento
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	v, err := o.validar(r.Context(), p.pedidoAutorizacao)
	if err != nil {
		responderErroDoPedido(w, err)
		return
	}
	if !p.Permitir {
		jsonhttp.Escrever(w, http.StatusOK, map[string]string{"redirecionar": v.retorno(url.Values{"error": {"access_denied"}})})
		return
	}
	codigo, err := sortear(prefixoCodigo)
	if err != nil {
		jsonhttp.ErroInterno(w, "sortear código", err)
		return
	}
	if err := o.q.CriarCodigoOAuth(r.Context(), db.CriarCodigoOAuthParams{
		CodeHash: hashOAuth(codigo), UserID: uid, ClientID: v.cliente.ID, RedirectUri: v.RedirectURI,
		CodeChallenge: v.CodeChallenge, Scopes: v.escopos, ExpiresAt: quando(vidaDoCodigo),
	}); err != nil {
		jsonhttp.ErroInterno(w, "criar código", err)
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, map[string]string{
		"redirecionar": v.retorno(url.Values{"code": {codigo}, "iss": {o.base}}),
	})
}

func responderErroDoPedido(w http.ResponseWriter, err error) {
	var semRetorno errRetornoDesconhecido
	var doPedido errDoPedido
	switch {
	case errors.As(err, &semRetorno):
		jsonhttp.Erro(w, http.StatusBadRequest, semRetorno.msg)
	case errors.As(err, &doPedido):
		jsonhttp.Erro(w, http.StatusBadRequest, doPedido.msg)
	default:
		jsonhttp.ErroInterno(w, "validar pedido OAuth", err)
	}
}

// Troca de código e renovação

func (o *OAuth) token(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	r.Body = http.MaxBytesReader(w, r.Body, jsonhttp.LimitePadrao)
	if err := r.ParseForm(); err != nil {
		erroOAuth(w, http.StatusBadRequest, "invalid_request", "formulário inválido")
		return
	}
	switch r.PostForm.Get("grant_type") {
	case "authorization_code":
		o.trocarCodigo(w, r)
	case "refresh_token":
		o.renovar(w, r)
	default:
		erroOAuth(w, http.StatusBadRequest, "unsupported_grant_type", "use authorization_code ou refresh_token")
	}
}

func (o *OAuth) trocarCodigo(w http.ResponseWriter, r *http.Request) {
	f := r.PostForm
	ctx := r.Context()
	cod, err := o.q.UsarCodigoOAuth(ctx, hashOAuth(f.Get("code")))
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && cod.ExpiresAt.Time.Before(time.Now())) {
		erroOAuth(w, http.StatusBadRequest, "invalid_grant", "código inválido, já usado ou vencido")
		return
	}
	if err != nil {
		erroInterno(w, "usar código", err)
		return
	}
	// O código saiu do banco: daqui em diante, qualquer erro o perde de vez, como deve ser.
	if f.Get("client_id") != cod.ClientID || f.Get("redirect_uri") != cod.RedirectUri {
		erroOAuth(w, http.StatusBadRequest, "invalid_grant", "o código é de outro cliente ou outro retorno")
		return
	}
	if !pkceConfere(f.Get("code_verifier"), cod.CodeChallenge) {
		erroOAuth(w, http.StatusBadRequest, "invalid_grant", "code_verifier não confere")
		return
	}
	if rec := strings.TrimRight(f.Get("resource"), "/"); rec != "" && rec != o.Recurso() && rec != o.base {
		erroOAuth(w, http.StatusBadRequest, "invalid_target", "recurso desconhecido")
		return
	}
	cliente, err := o.q.BuscarClienteOAuth(ctx, cod.ClientID)
	if err != nil {
		erroInterno(w, "buscar cliente", err)
		return
	}
	var resposta map[string]any
	err = pgx.BeginFunc(ctx, o.pool, func(tx pgx.Tx) error {
		q := o.q.WithTx(tx)
		conexao, err := q.CriarConexaoOAuth(ctx, db.CriarConexaoOAuthParams{
			UserID: cod.UserID, Name: cliente.Name, Scopes: cod.Scopes,
			OauthClientID: pgtype.Text{String: cliente.ID, Valid: true},
		})
		if err != nil {
			return err
		}
		resposta, err = emitirTokens(ctx, q, cod.UserID, conexao, cod.Scopes)
		return err
	})
	if err != nil {
		erroInterno(w, "criar conexão", err)
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, resposta)
}

func (o *OAuth) renovar(w http.ResponseWriter, r *http.Request) {
	f := r.PostForm
	ctx := r.Context()
	var resposta map[string]any
	err := pgx.BeginFunc(ctx, o.pool, func(tx pgx.Tx) error {
		q := o.q.WithTx(tx)
		linha, err := q.UsarTokenDeRenovacaoOAuth(ctx, db.UsarTokenDeRenovacaoOAuthParams{
			Hash: hashOAuth(f.Get("refresh_token")), ClientID: f.Get("client_id"),
		})
		if err != nil {
			return err
		}
		resposta, err = emitirTokens(ctx, q, linha.UserID, linha.ID, linha.Scopes)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		erroOAuth(w, http.StatusBadRequest, "invalid_grant", "token de renovação inválido, vencido ou revogado")
		return
	}
	if err != nil {
		erroInterno(w, "renovar", err)
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, resposta)
}

// emitirTokens cria um par novo (acesso e renovação) para a conexão.
func emitirTokens(ctx context.Context, q *db.Queries, uid pgtype.UUID, conexao int64, escopos []string) (map[string]any, error) {
	// Aproveita a ida ao banco para tirar o que já venceu.
	if err := q.ApagarTokensVencidosOAuth(ctx); err != nil {
		return nil, err
	}
	if err := q.ApagarCodigosVencidosOAuth(ctx); err != nil {
		return nil, err
	}
	acesso, err := sortear(prefixoAcesso)
	if err != nil {
		return nil, err
	}
	renovacao, err := sortear(prefixoRenovacao)
	if err != nil {
		return nil, err
	}
	for _, t := range []struct {
		valor, tipo string
		vida        time.Duration
	}{{acesso, "acesso", vidaDoAcesso}, {renovacao, "renovacao", vidaDaRenovacao}} {
		if err := q.CriarTokenOAuth(ctx, db.CriarTokenOAuthParams{
			TokenHash: hashOAuth(t.valor), UserID: uid, ConnectionID: conexao, Kind: t.tipo, ExpiresAt: quando(t.vida),
		}); err != nil {
			return nil, err
		}
	}
	return map[string]any{
		"access_token":  acesso,
		"token_type":    "Bearer",
		"expires_in":    int(vidaDoAcesso.Seconds()),
		"refresh_token": renovacao,
		"scope":         strings.Join(escopos, " "),
	}, nil
}

// verificarAcesso confere um token de acesso do OAuth para o /mcp.
func verificarAcesso(ctx context.Context, q *db.Queries, token string) (*auth.TokenInfo, error) {
	linha, err := q.UsarTokenDeAcessoOAuth(ctx, hashOAuth(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, auth.ErrInvalidToken
	}
	if err != nil {
		return nil, err
	}
	return &auth.TokenInfo{
		Scopes:     linha.Scopes,
		UserID:     linha.UserID.String(),
		Expiration: linha.ExpiresAt.Time,
		Extra:      map[string]any{extraUID: linha.UserID, extraToken: linha.ID},
	}, nil
}

// Peças comuns

func pkceConfere(verificador, desafio string) bool {
	if !formatoDoVerificador.MatchString(verificador) {
		return false
	}
	h := sha256.Sum256([]byte(verificador))
	calculado := base64.RawURLEncoding.EncodeToString(h[:])
	return subtle.ConstantTimeCompare([]byte(calculado), []byte(desafio)) == 1
}

// sortear gera um valor de 256 bits com prefixo, como os tokens de Ajustes.
func sortear(prefixo string) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefixo + strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)), nil
}

// hashOAuth: o banco guarda só o SHA-256 de códigos e tokens, com domínio próprio.
func hashOAuth(valor string) []byte {
	h := sha256.Sum256([]byte("oauth:" + valor))
	return h[:]
}

func quando(d time.Duration) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: time.Now().Add(d), Valid: true}
}

// erroOAuth responde no formato do RFC 6749 ({"error": ...}), que o Claude entende.
func erroOAuth(w http.ResponseWriter, status int, codigo, descricao string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": codigo, "error_description": descricao})
}

func erroInterno(w http.ResponseWriter, onde string, err error) {
	slog.Error("oauth: erro interno", "onde", onde, "erro", err)
	erroOAuth(w, http.StatusInternalServerError, "server_error", "erro inesperado no servidor")
}
