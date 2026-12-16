package auth

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/jackc/pgx/v5/pgtype"
)

// repoFalso guarda tudo em memória, para testar as regras sem banco.
type repoFalso struct {
	usuarios map[pgtype.UUID]*Usuario
	sessoes  map[string]pgtype.UUID
	codigos  map[string]*codigoFalso
}

type codigoFalso struct {
	dono  pgtype.UUID
	usado bool
}

func novoRepoFalso() *repoFalso {
	return &repoFalso{usuarios: map[pgtype.UUID]*Usuario{}, sessoes: map[string]pgtype.UUID{}, codigos: map[string]*codigoFalso{}}
}

func (r *repoFalso) SubstituirCodigos(_ context.Context, id pgtype.UUID, hashes [][]byte) error {
	for h, c := range r.codigos {
		if c.dono == id {
			delete(r.codigos, h)
		}
	}
	for _, h := range hashes {
		r.codigos[string(h)] = &codigoFalso{dono: id}
	}
	return nil
}
func (r *repoFalso) UsarCodigo(_ context.Context, hash []byte) (pgtype.UUID, error) {
	c, ok := r.codigos[string(hash)]
	if !ok || c.usado {
		return pgtype.UUID{}, errNaoEncontrado
	}
	c.usado = true
	return c.dono, nil
}
func (r *repoFalso) ContarCodigos(_ context.Context, id pgtype.UUID) (int64, int64, error) {
	var restantes, total int64
	for _, c := range r.codigos {
		if c.dono == id {
			total++
			if !c.usado {
				restantes++
			}
		}
	}
	return restantes, total, nil
}

func (r *repoFalso) ContarUsuarios(context.Context) (int64, error) {
	return int64(len(r.usuarios)), nil
}
func (r *repoFalso) BuscarUsuario(_ context.Context, id pgtype.UUID) (*Usuario, error) {
	if u, ok := r.usuarios[id]; ok {
		return u, nil
	}
	return nil, errNaoEncontrado
}
func (r *repoFalso) CriarPrimeiroUsuario(_ context.Context, u *Usuario, _ *webauthn.Credential) error {
	if len(r.usuarios) > 0 {
		return errJaExisteUsuario
	}
	r.usuarios[u.ID] = u
	return nil
}
func (r *repoFalso) AdicionarCredencial(context.Context, pgtype.UUID, *webauthn.Credential) error {
	return nil
}
func (r *repoFalso) AtualizarCredencial(context.Context, pgtype.UUID, *webauthn.Credential) error {
	return nil
}
func (r *repoFalso) CriarSessao(_ context.Context, hash []byte, id pgtype.UUID, _ time.Time, _ string) error {
	r.sessoes[string(hash)] = id
	return nil
}
func (r *repoFalso) BuscarSessao(_ context.Context, hash []byte) (pgtype.UUID, error) {
	if id, ok := r.sessoes[string(hash)]; ok {
		return id, nil
	}
	return pgtype.UUID{}, errNaoEncontrado
}
func (r *repoFalso) ApagarSessao(_ context.Context, hash []byte) error {
	delete(r.sessoes, string(hash))
	return nil
}

func novoServicoTeste(t *testing.T, codigo string) (*Servico, *repoFalso) {
	t.Helper()
	repo := novoRepoFalso()
	s, err := NovoServico(Config{RPID: "localhost", Origens: []string{"http://localhost:8080"}, CodigoPrimeiroAcesso: codigo}, repo)
	if err != nil {
		t.Fatal(err)
	}
	return s, repo
}

// comUsuarioLogado cadastra um usuário e devolve o token de uma sessão dele.
func comUsuarioLogado(t *testing.T, repo *repoFalso) (pgtype.UUID, string) {
	t.Helper()
	id, _ := novoUUID()
	repo.usuarios[id] = &Usuario{ID: id, Nome: "Teste"}
	token, hash, err := novoToken()
	if err != nil {
		t.Fatal(err)
	}
	repo.sessoes[string(hash)] = id
	return id, token
}

func post(h http.Handler, caminho, corpo string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, caminho, bytes.NewBufferString(corpo))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func cookie(rec *httptest.ResponseRecorder, nome string) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == nome {
			return c
		}
	}
	return nil
}

func TestPrimeiroAcesso(t *testing.T) {
	casos := []struct {
		nome, codigoServidor, corpo string
		jaTemUsuario                bool
		status                      int
	}{
		{"código certo abre o cadastro", "segredo", `{"codigo":"segredo","nome":"João"}`, false, http.StatusOK},
		{"código errado", "segredo", `{"codigo":"chute","nome":"João"}`, false, http.StatusForbidden},
		{"servidor sem código desliga", "", `{"codigo":"","nome":"João"}`, false, http.StatusForbidden},
		{"nome vazio", "segredo", `{"codigo":"segredo","nome":"  "}`, false, http.StatusBadRequest},
		{"já existe usuário", "segredo", `{"codigo":"segredo","nome":"João"}`, true, http.StatusUnauthorized},
		{"corpo que não é JSON", "segredo", `nada`, false, http.StatusBadRequest},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			s, repo := novoServicoTeste(t, c.codigoServidor)
			if c.jaTemUsuario {
				comUsuarioLogado(t, repo)
			}
			rec := post(s.Rotas(), "/cadastro/inicio", c.corpo)
			if rec.Code != c.status {
				t.Fatalf("status %d, esperado %d (%s)", rec.Code, c.status, rec.Body.String())
			}
			temCerimonia := cookie(rec, nomeCookieCerimonia) != nil
			if temCerimonia != (c.status == http.StatusOK) {
				t.Fatalf("cookie de cerimônia só deve existir quando o cadastro abre")
			}
			if c.status == http.StatusOK && !strings.Contains(rec.Body.String(), `"challenge"`) {
				t.Fatalf("as opções da passkey deveriam ter o desafio: %s", rec.Body.String())
			}
		})
	}
}

func TestLogadoPodeCadastrarOutraPasskeySemCodigo(t *testing.T) {
	s, repo := novoServicoTeste(t, "")
	_, token := comUsuarioLogado(t, repo)
	rec := post(s.Rotas(), "/cadastro/inicio", `{}`, &http.Cookie{Name: nomeCookieSessao, Value: token})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
}

func TestFimSemCerimoniaRecusa(t *testing.T) {
	s, _ := novoServicoTeste(t, "segredo")
	for _, caminho := range []string{"/cadastro/fim", "/entrada/fim"} {
		if rec := post(s.Rotas(), caminho, `{}`); rec.Code != http.StatusBadRequest {
			t.Fatalf("%s: status %d, esperado 400", caminho, rec.Code)
		}
	}
}

func TestEntradaInicioDevolveDesafio(t *testing.T) {
	s, _ := novoServicoTeste(t, "")
	rec := post(s.Rotas(), "/entrada/inicio", ``)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"challenge"`) {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if cookie(rec, nomeCookieCerimonia) == nil {
		t.Fatal("faltou o cookie da cerimônia")
	}
}

func TestEstado(t *testing.T) {
	s, repo := novoServicoTeste(t, "")
	ver := func() string {
		rec := httptest.NewRecorder()
		s.Rotas().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/estado", nil))
		return strings.TrimSpace(rec.Body.String())
	}
	if got := ver(); got != `{"primeiroAcesso":true}` {
		t.Fatalf("banco vazio: %s", got)
	}
	comUsuarioLogado(t, repo)
	if got := ver(); got != `{"primeiroAcesso":false}` {
		t.Fatalf("com usuário: %s", got)
	}
}

func TestExigirSessao(t *testing.T) {
	s, repo := novoServicoTeste(t, "")
	id, token := comUsuarioLogado(t, repo)

	var visto pgtype.UUID
	protegido := s.ExigirSessao(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		visto, _ = UsuarioDoContexto(r.Context())
		w.WriteHeader(http.StatusOK)
	}))
	chamar := func(c *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if c != nil {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		protegido.ServeHTTP(rec, req)
		return rec
	}

	if rec := chamar(nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem cookie: %d", rec.Code)
	}
	rec := chamar(&http.Cookie{Name: nomeCookieSessao, Value: "inventado"})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("token inventado: %d", rec.Code)
	}
	if c := cookie(rec, nomeCookieSessao); c == nil || c.MaxAge >= 0 {
		t.Fatal("sessão inválida deveria apagar o cookie")
	}
	if rec := chamar(&http.Cookie{Name: nomeCookieSessao, Value: token}); rec.Code != http.StatusOK || visto != id {
		t.Fatalf("sessão válida: %d, usuário %v", rec.Code, visto)
	}
}

func TestSairRevogaASessao(t *testing.T) {
	s, repo := novoServicoTeste(t, "")
	_, token := comUsuarioLogado(t, repo)
	c := &http.Cookie{Name: nomeCookieSessao, Value: token}

	rec := post(s.Rotas(), "/sair", ``, c)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d", rec.Code)
	}
	if len(repo.sessoes) != 0 {
		t.Fatal("a sessão deveria ter sido apagada do banco")
	}
	if apagado := cookie(rec, nomeCookieSessao); apagado == nil || apagado.MaxAge >= 0 {
		t.Fatal("o cookie deveria ser apagado")
	}
}

func TestCookieDeSessaoProtegido(t *testing.T) {
	c := cookieSessao("x", time.Now().Add(time.Hour))
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie sem as proteções: %+v", c)
	}
}

func TestCerimoniaValeUmaVezEVence(t *testing.T) {
	c := novasCerimonias()
	agora := time.Now()
	c.agora = func() time.Time { return agora }

	chave, err := c.guardar(cerimonia{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := c.retirar(chave); !ok {
		t.Fatal("primeira retirada deveria funcionar")
	}
	if _, ok := c.retirar(chave); ok {
		t.Fatal("segunda retirada deveria falhar: o desafio vale uma vez")
	}

	chave, _ = c.guardar(cerimonia{})
	agora = agora.Add(validadeCerimonia + time.Second)
	if _, ok := c.retirar(chave); ok {
		t.Fatal("cerimônia vencida deveria ser recusada")
	}
}

func TestNovoUUIDVersao4(t *testing.T) {
	id, err := novoUUID()
	if err != nil {
		t.Fatal(err)
	}
	if id.Bytes[6]>>4 != 4 || id.Bytes[8]>>6 != 2 || !id.Valid {
		t.Fatalf("UUID fora da versão 4: %s", uuidTexto(id))
	}
}
