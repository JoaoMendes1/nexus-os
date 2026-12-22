package avisos

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/testebanco"
)

// Dados inventados. O serviço de push é falso: guarda os pedidos e responde o que o teste mandar.

type pushFalso struct {
	status  int
	erro    error
	pedidos []*http.Request
}

func (p *pushFalso) Do(r *http.Request) (*http.Response, error) {
	p.pedidos = append(p.pedidos, r)
	if p.erro != nil {
		return nil, p.erro
	}
	return &http.Response{StatusCode: p.status, Body: http.NoBody}, nil
}

type mensageiroFalso struct{ calado bool }

func (m *mensageiroFalso) AvisoDeHoje(context.Context, pgtype.UUID, time.Time) (string, string, bool, error) {
	return "Hoje é dia de Treino A", "Falta 1 treino.", !m.calado, nil
}

func TestEnderecoValido(t *testing.T) {
	for endereco, certo := range map[string]bool{
		"https://fcm.googleapis.com/fcm/send/abc":              true,
		"https://updates.push.services.mozilla.com/wpush/v2/x": true,
		"https://web.push.apple.com/abc":                       true,
		"http://fcm.googleapis.com/fcm/send/abc":               false,
		"https://fcm.googleapis.com:8443/x":                    false,
		"https://localhost/x":                                  false,
		"https://db:5432/x":                                    false,
		"https://169.254.169.254/latest":                       false,
		"https://fcm.googleapis.com.exemplo.net/x":             false,
		"https://eu@fcm.googleapis.com/x":                      false,
	} {
		if enderecoValido(endereco) != certo {
			t.Errorf("%s: esperado %v", endereco, certo)
		}
	}
}

func TestAvisoUmaVezPorDiaNoHorario(t *testing.T) {
	pool := testebanco.Novo(t)
	ctx := context.Background()
	fuso, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	var uid pgtype.UUID
	if err := pool.QueryRow(ctx, "INSERT INTO users (display_name) VALUES ('Teste') RETURNING id").Scan(&uid); err != nil {
		t.Fatal(err)
	}
	msg, push := &mensageiroFalso{}, &pushFalso{status: 201}
	quem := func(context.Context) (pgtype.UUID, bool) { return uid, true }
	s, err := Novo(ctx, pool, quem, msg, fuso, "https://nexus.teste")
	if err != nil {
		t.Fatal(err)
	}
	s.cliente = push
	outra, err := Novo(ctx, pool, quem, msg, fuso, "https://nexus.teste")
	if err != nil || outra.chaves != s.chaves || s.chaves.PublicKey == "" {
		t.Fatalf("as chaves têm de sobreviver ao reinício: %v", err)
	}

	pedir := func(metodo, caminho string, corpo any) (int, resposta) {
		b, _ := json.Marshal(corpo)
		rec := httptest.NewRecorder()
		s.Rotas().ServeHTTP(rec, httptest.NewRequest(metodo, caminho, bytes.NewReader(b)))
		if strings.Contains(rec.Body.String(), s.chaves.PrivateKey) {
			t.Fatal("a chave privada não pode sair do servidor")
		}
		var r resposta
		_ = json.Unmarshal(rec.Body.Bytes(), &r)
		return rec.Code, r
	}
	chave, _ := ecdh.P256().GenerateKey(rand.Reader)
	aparelho := pedidoAparelho{
		Endereco: "https://fcm.googleapis.com/fcm/send/teste",
		P256dh:   base64.RawURLEncoding.EncodeToString(chave.PublicKey().Bytes()),
		Auth:     base64.RawURLEncoding.EncodeToString([]byte("0123456789abcdef")),
	}
	if st, _ := pedir("POST", "/aparelhos", pedidoAparelho{Endereco: "https://localhost/x", P256dh: "a", Auth: "b"}); st != 400 {
		t.Fatalf("endereço de fora dos serviços de push: %d", st)
	}
	if st, r := pedir("POST", "/aparelhos", aparelho); st != 200 || r.Aparelhos != 1 || r.Hora != "18:00" {
		t.Fatalf("cadastrar: %d %+v", st, r)
	}
	if st, r := pedir("PUT", "/", map[string]string{"hora": "20:30"}); st != 200 || r.Hora != "20:30" {
		t.Fatalf("hora: %d %+v", st, r)
	}
	if st, _ := pedir("PUT", "/", map[string]string{"hora": "25:00"}); st != 400 {
		t.Fatalf("hora inválida: %d", st)
	}

	passo := func(quando string, esperados int, porque string) {
		t.Helper()
		agora, err := time.ParseInLocation("2006-01-02 15:04", quando, fuso)
		if err != nil {
			t.Fatal(err)
		}
		_ = s.enviarPendentes(ctx, agora)
		if len(push.pedidos) != esperados {
			t.Fatalf("%s (%s): %d envios, esperado %d", quando, porque, len(push.pedidos), esperados)
		}
	}
	passo("2026-03-10 20:29", 0, "antes da hora")
	msg.calado = true
	passo("2026-03-10 20:30", 0, "nada a dizer")
	msg.calado = false
	push.erro = errors.New("rede fora")
	passo("2026-03-10 20:31", 1, "falhou")
	push.erro = nil
	passo("2026-03-10 20:32", 2, "tenta de novo")
	passo("2026-03-10 20:33", 2, "um por dia")
	passo("2026-03-11 23:45", 2, "fora da janela")
	passo("2026-03-11 21:00", 3, "dia seguinte")

	r := push.pedidos[0]
	if r.Header.Get("Content-Encoding") != "aes128gcm" || !strings.HasPrefix(r.Header.Get("Authorization"), "vapid t=") || r.Header.Get("TTL") != "10800" {
		t.Fatalf("cabeçalhos: %v", r.Header)
	}

	push.status = http.StatusGone
	if st, _ := pedir("POST", "/teste", nil); st != 503 {
		t.Fatalf("teste sem aparelho que aceite: %d", st)
	}
	if _, r := pedir("GET", "/", nil); r.Aparelhos != 0 {
		t.Fatalf("aparelho que desligou os avisos sai do cadastro: %+v", r)
	}
}
