package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/go-webauthn/webauthn/webauthn"
)

func TestNovoCodigoTemFormatoEAlfabeto(t *testing.T) {
	formato := regexp.MustCompile(`^[` + alfabetoCodigo + `]{4}(-[` + alfabetoCodigo + `]{4}){3}$`)
	vistos := map[string]bool{}
	for range 200 {
		c, err := novoCodigo()
		if err != nil {
			t.Fatal(err)
		}
		if !formato.MatchString(c) {
			t.Fatalf("formato inesperado: %q", c)
		}
		if vistos[c] {
			t.Fatalf("código repetido em 200 sorteios: %q", c)
		}
		vistos[c] = true
	}
	if got := normalizarCodigo(" abcd efgh-jkmn pqrs "); got != "ABCDEFGHJKMNPQRS" {
		t.Fatalf("normalização: %q", got)
	}
}

func TestCodigosDeRecuperacao(t *testing.T) {
	s, repo := novoServicoTeste(t, "")
	_, token := comUsuarioLogado(t, repo)
	sessao := &http.Cookie{Name: nomeCookieSessao, Value: token}
	rotas := s.Rotas()

	// Sem sessão não gera.
	if rec := post(rotas, "/recuperacao/gerar", `{}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("gerar sem sessão: %d", rec.Code)
	}
	rec := post(rotas, "/recuperacao/gerar", `{}`, sessao)
	if rec.Code != http.StatusCreated {
		t.Fatalf("gerar: %d %s", rec.Code, rec.Body.String())
	}
	var r struct{ Codigos []string }
	json.Unmarshal(rec.Body.Bytes(), &r)
	if len(r.Codigos) != quantidadeCodigos {
		t.Fatalf("vieram %d códigos", len(r.Codigos))
	}
	// O repositório nunca vê o código, só o hash.
	for h := range repo.codigos {
		if strings.Contains(h, r.Codigos[0]) {
			t.Fatal("código em texto puro no repositório")
		}
	}

	// Entrar com um código, digitado em minúsculas e sem hífen: abre a sessão.
	digitado := strings.ToLower(strings.ReplaceAll(r.Codigos[3], "-", " "))
	rec = post(rotas, "/recuperacao/entrar", `{"codigo":"`+digitado+`"}`)
	if rec.Code != http.StatusOK || cookie(rec, nomeCookieSessao) == nil {
		t.Fatalf("entrar com código: %d %s", rec.Code, rec.Body.String())
	}
	// O mesmo código não vale de novo; código inventado também não.
	for _, c := range []string{r.Codigos[3], "AAAA-BBBB-CCCC-DDDD", "curto"} {
		if rec := post(rotas, "/recuperacao/entrar", `{"codigo":"`+c+`"}`); rec.Code != http.StatusUnauthorized {
			t.Fatalf("código %q: %d", c, rec.Code)
		}
	}

	// Estado: 9 de 10.
	req := httptest.NewRequest(http.MethodGet, "/recuperacao", nil)
	req.AddCookie(sessao)
	rec = httptest.NewRecorder()
	rotas.ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `"restantes":9`) || !strings.Contains(rec.Body.String(), `"total":10`) {
		t.Fatalf("estado: %s", rec.Body.String())
	}

	// Gerar de novo invalida todos os anteriores.
	post(rotas, "/recuperacao/gerar", `{}`, sessao)
	if rec := post(rotas, "/recuperacao/entrar", `{"codigo":"`+r.Codigos[0]+`"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("código antigo depois de gerar novos: %d", rec.Code)
	}
}

func TestRepositorioCodigoValeUmaVez(t *testing.T) {
	repo := repoDeTeste(t)
	ctx := context.Background()
	id, _ := novoUUID()
	if err := repo.CriarPrimeiroUsuario(ctx, &Usuario{ID: id, Nome: "Teste"}, &webauthn.Credential{ID: []byte("c")}); err != nil {
		t.Fatal(err)
	}
	h1, h2 := hashCodigo("AAAABBBBCCCCDDDD"), hashCodigo("EEEEFFFFGGGGHHHH")
	if err := repo.SubstituirCodigos(ctx, id, [][]byte{h1, h2}); err != nil {
		t.Fatal(err)
	}
	if got, err := repo.UsarCodigo(ctx, h1); err != nil || got != id {
		t.Fatalf("primeiro uso: %v %v", got, err)
	}
	if _, err := repo.UsarCodigo(ctx, h1); err != errNaoEncontrado {
		t.Fatalf("segundo uso deveria falhar: %v", err)
	}
	if r, total, err := repo.ContarCodigos(ctx, id); err != nil || r != 1 || total != 2 {
		t.Fatalf("contagem: %d/%d %v", r, total, err)
	}
	if err := repo.SubstituirCodigos(ctx, id, [][]byte{h1}); err != nil {
		t.Fatal(err)
	}
	if r, total, _ := repo.ContarCodigos(ctx, id); r != 1 || total != 1 {
		t.Fatalf("substituir deveria apagar os antigos: %d/%d", r, total)
	}
}
