package corpo

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/testebanco"
)

// Medidas inventadas.

type chaveTeste struct{}

func TestConferir(t *testing.T) {
	n := func(v float64) *float64 { return &v }
	for _, c := range []struct {
		chave string
		v     *float64
		ok    bool
	}{
		{"braco_d", n(36.5), true}, {"braco_d", nil, true}, {"braco_d", n(365), false},
		{"peso", n(80), true}, {"peso", n(math.NaN()), false}, {"orelha", n(6), false},
	} {
		if err := conferir(c.chave, c.v); (err == nil) != c.ok {
			t.Errorf("%s: %v, esperado ok=%v", c.chave, err, c.ok)
		}
	}
}

func TestMedidasPelaAPI(t *testing.T) {
	pool := testebanco.Novo(t)
	s := NovoServico(pool, func(ctx context.Context) (pgtype.UUID, bool) {
		id, ok := ctx.Value(chaveTeste{}).(pgtype.UUID)
		return id, ok
	}, time.UTC)
	usuario := func() (id pgtype.UUID) {
		if err := pool.QueryRow(context.Background(), "INSERT INTO users (display_name) VALUES ('Teste') RETURNING id").Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	ana, bia := usuario(), usuario()
	chamar := func(uid pgtype.UUID, metodo, caminho, corpo string) (int, []Registro) {
		t.Helper()
		req := httptest.NewRequest(metodo, caminho, bytes.NewBufferString(corpo))
		req = req.WithContext(context.WithValue(req.Context(), chaveTeste{}, uid))
		rec := httptest.NewRecorder()
		s.Rotas().ServeHTTP(rec, req)
		var r respostaLista
		_ = json.Unmarshal(rec.Body.Bytes(), &r)
		return rec.Code, r.Registros
	}

	if code, r := chamar(ana, "GET", "/", ""); code != http.StatusOK || r == nil || len(r) != 0 {
		t.Fatalf("lista vazia: %d %v", code, r)
	}
	if code, _ := chamar(ana, "PUT", "/2026-12-01", `{"valores":{"peso":80.25,"altura":176,"braco_d":36.5}}`); code != http.StatusOK {
		t.Fatalf("salvar: %d", code)
	}
	// No mesmo dia: corrige uma, apaga outra com nulo, e a que não veio fica.
	code, r := chamar(ana, "PUT", "/2026-12-01", `{"valores":{"braco_d":37,"altura":null}}`)
	if code != http.StatusOK || len(r) != 1 || len(r[0].Valores) != 2 || r[0].Valores["braco_d"] != 37 || r[0].Valores["peso"] != 80.25 {
		t.Fatalf("corrigir: %d %+v", code, r)
	}
	// Uma medida inválida derruba o pedido inteiro.
	if code, _ := chamar(ana, "PUT", "/2026-12-02", `{"valores":{"cintura":82,"braco_d":370}}`); code != http.StatusBadRequest {
		t.Fatalf("fora do intervalo: %d", code)
	}
	for caminho, corpo := range map[string]string{
		"/2026-12-02": `{"valores":{}}`, "/02-12-2026": `{"valores":{"peso":80}}`,
		"/" + time.Now().AddDate(0, 0, 2).Format(formatoData): `{"valores":{"peso":80}}`,
	} {
		if code, _ := chamar(ana, "PUT", caminho, corpo); code != http.StatusBadRequest {
			t.Errorf("%s %s: %d, esperado 400", caminho, corpo, code)
		}
	}
	chamar(ana, "PUT", "/2026-11-01", `{"valores":{"cintura":84}}`)
	if _, r := chamar(ana, "GET", "/", ""); len(r) != 2 || r[0].Data != "2026-11-01" {
		t.Fatalf("ordem: %+v", r)
	}

	// Outro usuário não vê nem apaga.
	if _, r := chamar(bia, "GET", "/", ""); len(r) != 0 {
		t.Fatalf("bia vê: %+v", r)
	}
	if code, _ := chamar(bia, "DELETE", "/2026-12-01", ""); code != http.StatusNotFound {
		t.Fatalf("bia apaga: %d", code)
	}
	if code, r := chamar(ana, "DELETE", "/2026-12-01", ""); code != http.StatusOK || len(r) != 1 {
		t.Fatalf("apagar: %d %+v", code, r)
	}
}
