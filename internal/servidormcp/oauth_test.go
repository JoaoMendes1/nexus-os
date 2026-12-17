package servidormcp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// O fluxo inteiro do app do Claude, com dados inventados: descoberta, registro, consentimento,
// troca do código, uso no /mcp, renovação e revogação.

func semRedirecionar() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

// consentimento chama a tela "Conectar o Claude" como o usuário uid.
func (a *ambiente) consentimento(uid pgtype.UUID, metodo, caminho string, corpo any, destino any) int {
	a.t.Helper()
	b, _ := json.Marshal(corpo)
	req := httptest.NewRequest(metodo, caminho, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(context.WithValue(req.Context(), chaveTeste{}, uid))
	rec := httptest.NewRecorder()
	a.oauth.Consentimento().ServeHTTP(rec, req)
	if destino != nil {
		_ = json.Unmarshal(rec.Body.Bytes(), destino)
	}
	return rec.Code
}

func (a *ambiente) postarForm(caminho string, v url.Values) (int, map[string]any) {
	a.t.Helper()
	resp, err := http.PostForm(a.base+caminho, v)
	if err != nil {
		a.t.Fatal(err)
	}
	defer resp.Body.Close()
	var corpo map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&corpo)
	return resp.StatusCode, corpo
}

func desafio(verificador string) string {
	h := sha256.Sum256([]byte(verificador))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

func TestConexaoDoAppDoClaude(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario()
	ctx := context.Background()

	// 1. Sem token, o /mcp responde 401 apontando os metadados.
	resp, err := http.Post(a.url, "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 401 || !strings.Contains(resp.Header.Get("WWW-Authenticate"), `resource_metadata="https://nexus.teste/.well-known/oauth-protected-resource"`) {
		t.Fatalf("401 do /mcp: %d %q", resp.StatusCode, resp.Header.Get("WWW-Authenticate"))
	}
	var meta map[string]any
	r, _ := http.Get(a.base + "/.well-known/oauth-protected-resource")
	_ = json.NewDecoder(r.Body).Decode(&meta)
	r.Body.Close()
	if meta["resource"] != "https://nexus.teste/mcp" {
		t.Fatalf("metadados do recurso: %v", meta)
	}
	r, _ = http.Get(a.base + "/.well-known/oauth-authorization-server")
	_ = json.NewDecoder(r.Body).Decode(&meta)
	r.Body.Close()
	if meta["registration_endpoint"] != "https://nexus.teste/oauth/registrar" {
		t.Fatalf("metadados do servidor: %v", meta)
	}

	// 2. Registro: só aceita o retorno do Claude.
	registrar := func(retorno string) (int, map[string]any) {
		b, _ := json.Marshal(map[string]any{"client_name": "Claude", "redirect_uris": []string{retorno}})
		r, err := http.Post(a.base+"/oauth/registrar", "application/json", bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		var c map[string]any
		_ = json.NewDecoder(r.Body).Decode(&c)
		return r.StatusCode, c
	}
	if st, _ := registrar("https://site-malicioso.exemplo/callback"); st != 400 {
		t.Fatalf("retorno estranho aceito: %d", st)
	}
	st, cliente := registrar(callbackDoClaude)
	clientID, _ := cliente["client_id"].(string)
	if st != 201 || clientID == "" {
		t.Fatalf("registro: %d %v", st, cliente)
	}

	// 3. Autorizar manda para a tela de consentimento; retorno não registrado não redireciona.
	verificador := strings.Repeat("v", 50)
	pedido := url.Values{
		"response_type": {"code"}, "client_id": {clientID}, "redirect_uri": {callbackDoClaude}, "state": {"xyz"},
		"code_challenge": {desafio(verificador)}, "code_challenge_method": {"S256"},
		"scope": {"ler registrar"}, "resource": {"https://nexus.teste/mcp"},
	}
	r, _ = semRedirecionar().Get(a.base + "/oauth/autorizar?" + pedido.Encode())
	r.Body.Close()
	if r.StatusCode != 302 || !strings.HasPrefix(r.Header.Get("Location"), "/conectar?") {
		t.Fatalf("autorizar: %d %s", r.StatusCode, r.Header.Get("Location"))
	}
	ruim := url.Values{}
	for k, v := range pedido {
		ruim[k] = v
	}
	ruim.Set("redirect_uri", "https://site-malicioso.exemplo/callback")
	r, _ = semRedirecionar().Get(a.base + "/oauth/autorizar?" + ruim.Encode())
	r.Body.Close()
	if r.StatusCode != 400 {
		t.Fatalf("retorno não registrado: %d %s", r.StatusCode, r.Header.Get("Location"))
	}

	// 4. A tela mostra quem pede; recusar volta com access_denied; permitir volta com o código.
	var visto map[string]any
	if st := a.consentimento(uid, "GET", "/pedido?"+pedido.Encode(), nil, &visto); st != 200 || visto["destino"] != "claude.ai" {
		t.Fatalf("pedido: %d %v", st, visto)
	}
	corpo := map[string]any{}
	for k := range pedido {
		corpo[k] = pedido.Get(k)
	}
	var ida map[string]string
	corpo["permitir"] = false
	a.consentimento(uid, "POST", "/consentir", corpo, &ida)
	if !strings.Contains(ida["redirecionar"], "error=access_denied") || !strings.Contains(ida["redirecionar"], "state=xyz") {
		t.Fatalf("recusa: %v", ida)
	}
	corpo["permitir"] = true
	if st := a.consentimento(uid, "POST", "/consentir", corpo, &ida); st != 200 {
		t.Fatalf("consentir: %d %v", st, ida)
	}
	volta, _ := url.Parse(ida["redirecionar"])
	codigo := volta.Query().Get("code")
	if !strings.HasPrefix(ida["redirecionar"], callbackDoClaude+"?") || codigo == "" || volta.Query().Get("state") != "xyz" {
		t.Fatalf("retorno: %v", ida)
	}

	// 5. Troca do código: sem o verificador certo, perde o código; com ele, só uma vez.
	troca := url.Values{"grant_type": {"authorization_code"}, "code": {codigo}, "client_id": {clientID},
		"redirect_uri": {callbackDoClaude}, "code_verifier": {verificador}, "resource": {"https://nexus.teste/mcp"}}
	st, tokens := a.postarForm("/oauth/token", troca)
	acesso, _ := tokens["access_token"].(string)
	renovacao, _ := tokens["refresh_token"].(string)
	if st != 200 || !strings.HasPrefix(acesso, "nxa_") || !strings.HasPrefix(renovacao, "nxr_") {
		t.Fatalf("troca: %d %v", st, tokens)
	}
	if st, e := a.postarForm("/oauth/token", troca); st != 400 || e["error"] != "invalid_grant" {
		t.Fatalf("código reusado: %d %v", st, e)
	}

	// 6. O token de acesso abre o /mcp, com as mesmas ferramentas e o registro de ações.
	s := a.conectar(acesso)
	if txt, erro := chamar(t, s, "listar_exercicios", nil); erro {
		t.Fatalf("ferramenta pelo OAuth: %s", txt)
	}

	// 7. Renovar troca o par; o token de renovação antigo deixa de valer.
	st, novos := a.postarForm("/oauth/token", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {renovacao}, "client_id": {clientID}})
	if st != 200 || novos["access_token"] == acesso {
		t.Fatalf("renovar: %d %v", st, novos)
	}
	if st, e := a.postarForm("/oauth/token", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {renovacao}, "client_id": {clientID}}); st != 400 || e["error"] != "invalid_grant" {
		t.Fatalf("renovação reusada: %d %v", st, e)
	}

	// 8. A conexão aparece em Ajustes como um token; revogada, o acesso cai na hora.
	var lista struct {
		Tokens []TokenInfo `json:"tokens"`
	}
	a.pedirTokens(uid, "GET", "/", nil, &lista)
	if len(lista.Tokens) != 1 || lista.Tokens[0].Nome != "Claude" || !lista.Tokens[0].AppClaude {
		t.Fatalf("lista de Ajustes: %+v", lista)
	}
	if st := a.pedirTokens(uid, "DELETE", "/tokens/"+itoa(lista.Tokens[0].ID), nil, nil); st != 204 {
		t.Fatalf("revogar: %d", st)
	}
	req, _ := http.NewRequest("POST", a.url, strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+novos["access_token"].(string))
	r, _ = http.DefaultClient.Do(req)
	r.Body.Close()
	if r.StatusCode != 401 {
		t.Fatalf("acesso depois de revogar: %d", r.StatusCode)
	}
	var acoes int
	a.pool.QueryRow(ctx, "SELECT count(*) FROM mcp_actions").Scan(&acoes)
	if acoes != 1 {
		t.Fatalf("ações registradas: %d", acoes)
	}
}

func TestRetornoDoClaudeCode(t *testing.T) {
	// Claude Code registra "http://localhost/callback" e volta numa porta qualquer.
	if !retornoAceito("http://localhost:3118/callback") || !retornoAceito("http://127.0.0.1/callback") {
		t.Fatal("loopback recusado")
	}
	for _, ruim := range []string{"http://localhost.exemplo.com/callback", "https://claude.ai/outra", "http://localhost/callback#x", "javascript:alert(1)"} {
		if retornoAceito(ruim) {
			t.Fatalf("%s aceito", ruim)
		}
	}
	if !mesmoRetorno("http://localhost/callback", "http://localhost:51234/callback") || mesmoRetorno("http://localhost/callback", "http://127.0.0.1:5/callback") {
		t.Fatal("comparação de loopback")
	}
}
