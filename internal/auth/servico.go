package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/jackc/pgx/v5/pgtype"
)

// Config reúne o que o login precisa saber do ambiente.
type Config struct {
	// RPID é o domínio ao qual as passkeys ficam presas (ex.: localhost).
	RPID string
	// Origens são os endereços completos de onde o app é aberto (ex.: http://localhost:8080).
	Origens []string
	// CodigoPrimeiroAcesso libera o cadastro da primeira passkey. Vazio, o primeiro acesso
	// fica desligado.
	CodigoPrimeiroAcesso string
}

// Servico junta as rotas de login e o middleware que exige sessão.
type Servico struct {
	webauthn   *webauthn.WebAuthn
	repo       Repositorio
	cerimonias *cerimonias
	codigo     string
	agora      func() time.Time
	// aoCriarPrimeiro roda depois do primeiro acesso (ex.: importar os dados iniciais).
	aoCriarPrimeiro func(context.Context, pgtype.UUID)
}

// AoCriarPrimeiroUsuario registra o que fazer logo depois do primeiro acesso. Uma falha ali
// não desfaz o cadastro: quem registra decide o que fazer com o erro.
func (s *Servico) AoCriarPrimeiroUsuario(f func(context.Context, pgtype.UUID)) {
	s.aoCriarPrimeiro = f
}

func NovoServico(cfg Config, repo Repositorio) (*Servico, error) {
	w, err := webauthn.New(&webauthn.Config{
		RPID: cfg.RPID,
		// Os navegadores mostram o domínio, não este nome; usar o domínio evita escrever o
		// nome do app num segundo lugar (ele vive em client/src/app/nome.ts).
		RPDisplayName: cfg.RPID,
		RPOrigins:     cfg.Origens,
	})
	if err != nil {
		return nil, err
	}
	return &Servico{
		webauthn:   w,
		repo:       repo,
		cerimonias: novasCerimonias(),
		codigo:     cfg.CodigoPrimeiroAcesso,
		agora:      time.Now,
	}, nil
}

// Rotas devolve as rotas de /api/auth.
func (s *Servico) Rotas() http.Handler {
	r := chi.NewRouter()
	r.Get("/estado", s.estado)
	r.Post("/cadastro/inicio", s.cadastroInicio)
	r.Post("/cadastro/fim", s.cadastroFim)
	r.Post("/entrada/inicio", s.entradaInicio)
	r.Post("/entrada/fim", s.entradaFim)
	r.Post("/sair", s.sair)
	r.Get("/recuperacao", s.estadoCodigos)
	r.Post("/recuperacao/gerar", s.gerarCodigos)
	r.Post("/recuperacao/entrar", s.entrarComCodigo)
	return r
}

type chaveContexto struct{}

// ExigirSessao deixa passar só quem tem sessão válida, e põe o id do usuário no contexto.
func (s *Servico) ExigirSessao(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := s.usuarioDaSessao(w, r)
		if !ok {
			return
		}
		proximo.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), chaveContexto{}, userID)))
	})
}

// UsuarioDoContexto devolve o id de quem está logado. Só existe atrás do ExigirSessao.
func UsuarioDoContexto(ctx context.Context) (pgtype.UUID, bool) {
	id, ok := ctx.Value(chaveContexto{}).(pgtype.UUID)
	return id, ok
}

// Eu responde quem está logado (GET /api/eu).
func (s *Servico) Eu(w http.ResponseWriter, r *http.Request) {
	id, _ := UsuarioDoContexto(r.Context())
	u, err := s.repo.BuscarUsuario(r.Context(), id)
	if err != nil {
		erroInterno(w, "busca do usuário", err)
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{"id": uuidTexto(id), "nome": u.Nome})
}

// usuarioDaSessao lê o cookie e confere a sessão no banco. Responde 401 se não houver.
func (s *Servico) usuarioDaSessao(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	cookie, err := r.Cookie(nomeCookieSessao)
	if err != nil || cookie.Value == "" {
		escreverErro(w, http.StatusUnauthorized, "você não está logado")
		return pgtype.UUID{}, false
	}
	id, err := s.repo.BuscarSessao(r.Context(), hashToken(cookie.Value))
	if errors.Is(err, errNaoEncontrado) {
		http.SetCookie(w, cookieSessaoApagado())
		escreverErro(w, http.StatusUnauthorized, "sessão vencida ou encerrada; entre de novo")
		return pgtype.UUID{}, false
	}
	if err != nil {
		erroInterno(w, "busca da sessão", err)
		return pgtype.UUID{}, false
	}
	return id, true
}

// sessaoOpcional é como usuarioDaSessao, sem responder nada quando não há sessão.
func (s *Servico) sessaoOpcional(r *http.Request) (pgtype.UUID, bool) {
	cookie, err := r.Cookie(nomeCookieSessao)
	if err != nil || cookie.Value == "" {
		return pgtype.UUID{}, false
	}
	id, err := s.repo.BuscarSessao(r.Context(), hashToken(cookie.Value))
	return id, err == nil
}

func (s *Servico) estado(w http.ResponseWriter, r *http.Request) {
	total, err := s.repo.ContarUsuarios(r.Context())
	if err != nil {
		erroInterno(w, "contagem de usuários", err)
		return
	}
	escreverJSON(w, http.StatusOK, map[string]bool{"primeiroAcesso": total == 0})
}

type pedidoCadastro struct {
	Codigo string `json:"codigo"`
	Nome   string `json:"nome"`
}

// cadastroInicio abre o cadastro de uma passkey. Dois casos: quem está logado cadastra
// mais uma (outro aparelho); sem ninguém cadastrado, o primeiro acesso exige o código.
func (s *Servico) cadastroInicio(w http.ResponseWriter, r *http.Request) {
	var pedido pedidoCadastro
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&pedido); err != nil {
		escreverErro(w, http.StatusBadRequest, "pedido mal preenchido")
		return
	}

	var item cerimonia
	if id, logado := s.sessaoOpcional(r); logado {
		u, err := s.repo.BuscarUsuario(r.Context(), id)
		if err != nil {
			erroInterno(w, "busca do usuário", err)
			return
		}
		item = cerimonia{usuario: u}
	} else {
		u, status, msg := s.validarPrimeiroAcesso(r.Context(), pedido)
		if u == nil {
			if status == http.StatusInternalServerError {
				erroInterno(w, "primeiro acesso", errors.New(msg))
				return
			}
			escreverErro(w, status, msg)
			return
		}
		item = cerimonia{usuario: u, primeiroAcesso: true}
	}

	opcoes, dados, err := s.webauthn.BeginRegistration(item.usuario,
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			// Passkey descobrível: a entrada não pede nome de usuário.
			ResidentKey:        protocol.ResidentKeyRequirementRequired,
			RequireResidentKey: protocol.ResidentKeyRequired(),
			// Exige biometria ou PIN no aparelho, não só "alguém tocou".
			UserVerification: protocol.VerificationRequired,
		}),
		webauthn.WithExclusions(item.usuario.descritores()),
	)
	if err != nil {
		erroInterno(w, "início do cadastro", err)
		return
	}
	item.dados = *dados
	if !s.guardarCerimonia(w, item) {
		return
	}
	escreverJSON(w, http.StatusOK, opcoes.Response)
}

// validarPrimeiroAcesso devolve o usuário novo, ou o status e a mensagem da recusa.
func (s *Servico) validarPrimeiroAcesso(ctx context.Context, pedido pedidoCadastro) (*Usuario, int, string) {
	total, err := s.repo.ContarUsuarios(ctx)
	if err != nil {
		return nil, http.StatusInternalServerError, err.Error()
	}
	if total > 0 {
		return nil, http.StatusUnauthorized, "entre com a sua passkey para cadastrar outra"
	}
	if s.codigo == "" {
		return nil, http.StatusForbidden, "primeiro acesso desligado no servidor (BOOTSTRAP_TOKEN vazio)"
	}
	// Comparação em tempo constante: o tempo de resposta não entrega quantos caracteres batem.
	if subtle.ConstantTimeCompare([]byte(pedido.Codigo), []byte(s.codigo)) != 1 {
		return nil, http.StatusForbidden, "código de primeiro acesso inválido"
	}
	nome := strings.TrimSpace(pedido.Nome)
	if nome == "" || utf8.RuneCountInString(nome) > 60 {
		return nil, http.StatusBadRequest, "o nome precisa ter de 1 a 60 caracteres"
	}
	id, err := novoUUID()
	if err != nil {
		return nil, http.StatusInternalServerError, err.Error()
	}
	return &Usuario{ID: id, Nome: nome}, 0, ""
}

func (s *Servico) cadastroFim(w http.ResponseWriter, r *http.Request) {
	item, ok := s.retirarCerimonia(w, r)
	if !ok {
		return
	}
	cred, err := s.webauthn.FinishRegistration(item.usuario, item.dados, r)
	if err != nil {
		slog.Info("cadastro de passkey recusado", "erro", err)
		escreverErro(w, http.StatusBadRequest, "a passkey não foi aceita; tente de novo")
		return
	}

	if item.primeiroAcesso {
		err = s.repo.CriarPrimeiroUsuario(r.Context(), item.usuario, cred)
		if errors.Is(err, errJaExisteUsuario) {
			escreverErro(w, http.StatusConflict, "o primeiro acesso já foi feito")
			return
		}
	} else {
		err = s.repo.AdicionarCredencial(r.Context(), item.usuario.ID, cred)
	}
	if err != nil {
		erroInterno(w, "gravação da passkey", err)
		return
	}

	if item.primeiroAcesso && s.aoCriarPrimeiro != nil {
		s.aoCriarPrimeiro(r.Context(), item.usuario.ID)
	}
	if item.primeiroAcesso && !s.abrirSessao(w, r, item.usuario.ID) {
		return
	}
	escreverJSON(w, http.StatusCreated, map[string]bool{"ok": true})
}

func (s *Servico) entradaInicio(w http.ResponseWriter, _ *http.Request) {
	opcoes, dados, err := s.webauthn.BeginDiscoverableLogin(
		webauthn.WithUserVerification(protocol.VerificationRequired),
	)
	if err != nil {
		erroInterno(w, "início da entrada", err)
		return
	}
	if !s.guardarCerimonia(w, cerimonia{dados: *dados}) {
		return
	}
	escreverJSON(w, http.StatusOK, opcoes.Response)
}

func (s *Servico) entradaFim(w http.ResponseWriter, r *http.Request) {
	item, ok := s.retirarCerimonia(w, r)
	if !ok {
		return
	}

	// A passkey diz de quem ela é (userHandle); o servidor carrega esse usuário e confere a
	// assinatura com a chave pública guardada no cadastro.
	buscar := func(_, userHandle []byte) (webauthn.User, error) {
		var id pgtype.UUID
		if len(userHandle) != len(id.Bytes) {
			return nil, errNaoEncontrado
		}
		copy(id.Bytes[:], userHandle)
		id.Valid = true
		return s.repo.BuscarUsuario(r.Context(), id)
	}
	usuario, cred, err := s.webauthn.FinishPasskeyLogin(buscar, item.dados, r)
	if err != nil {
		slog.Info("entrada com passkey recusada", "erro", err)
		escreverErro(w, http.StatusUnauthorized, "a passkey não foi reconhecida")
		return
	}
	// Contador de uso que voltou para trás sugere passkey copiada: recusa.
	if cred.Authenticator.CloneWarning {
		slog.Warn("passkey com contador inconsistente", "credencial", cred.ID)
		escreverErro(w, http.StatusUnauthorized, "a passkey não foi reconhecida")
		return
	}
	u := usuario.(*Usuario)
	if err := s.repo.AtualizarCredencial(r.Context(), u.ID, cred); err != nil {
		erroInterno(w, "atualização da passkey", err)
		return
	}
	if !s.abrirSessao(w, r, u.ID) {
		return
	}
	escreverJSON(w, http.StatusOK, map[string]string{"nome": u.Nome})
}

func (s *Servico) sair(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(nomeCookieSessao); err == nil && cookie.Value != "" {
		if err := s.repo.ApagarSessao(r.Context(), hashToken(cookie.Value)); err != nil {
			erroInterno(w, "encerramento da sessão", err)
			return
		}
	}
	http.SetCookie(w, cookieSessaoApagado())
	w.WriteHeader(http.StatusNoContent)
}

func (s *Servico) abrirSessao(w http.ResponseWriter, r *http.Request, userID pgtype.UUID) bool {
	token, hash, err := novoToken()
	if err != nil {
		erroInterno(w, "sorteio do token", err)
		return false
	}
	expira := s.agora().Add(duracaoSessao)
	agente := r.UserAgent()
	if len(agente) > 300 {
		agente = agente[:300]
	}
	if err := s.repo.CriarSessao(r.Context(), hash, userID, expira, agente); err != nil {
		erroInterno(w, "gravação da sessão", err)
		return false
	}
	http.SetCookie(w, cookieSessao(token, expira))
	return true
}

func (s *Servico) guardarCerimonia(w http.ResponseWriter, item cerimonia) bool {
	chave, err := s.cerimonias.guardar(item)
	if err != nil {
		erroInterno(w, "sorteio da cerimônia", err)
		return false
	}
	http.SetCookie(w, cookieCerimonia(chave))
	return true
}

func (s *Servico) retirarCerimonia(w http.ResponseWriter, r *http.Request) (cerimonia, bool) {
	cookie, err := r.Cookie(nomeCookieCerimonia)
	if err == nil {
		if item, ok := s.cerimonias.retirar(cookie.Value); ok {
			return item, true
		}
	}
	escreverErro(w, http.StatusBadRequest, "o pedido de passkey expirou; comece de novo")
	return cerimonia{}, false
}

// novoUUID sorteia um UUID versão 4.
func novoUUID() (pgtype.UUID, error) {
	var id pgtype.UUID
	if _, err := rand.Read(id.Bytes[:]); err != nil {
		return id, err
	}
	id.Bytes[6] = (id.Bytes[6] & 0x0f) | 0x40
	id.Bytes[8] = (id.Bytes[8] & 0x3f) | 0x80
	id.Valid = true
	return id, nil
}

func uuidTexto(id pgtype.UUID) string {
	v, _ := id.Value()
	texto, _ := v.(string)
	return texto
}

func escreverJSON(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Error("falha ao escrever resposta JSON", "erro", err)
	}
}

func escreverErro(w http.ResponseWriter, status int, mensagem string) {
	escreverJSON(w, status, map[string]string{"erro": mensagem})
}

// erroInterno registra o detalhe no log e devolve ao navegador só uma mensagem genérica.
func erroInterno(w http.ResponseWriter, etapa string, err error) {
	slog.Error("auth: erro interno", "etapa", etapa, "erro", err)
	escreverErro(w, http.StatusInternalServerError, "erro inesperado no servidor")
}
