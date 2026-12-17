package xp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/testebanco"
)

type chaveUsuario struct{}

func TestResumoEMeta(t *testing.T) {
	pool := testebanco.Novo(t)
	ctx := context.Background()
	m := motorDeTeste(t)
	var uid pgtype.UUID
	if err := pool.QueryRow(ctx, "INSERT INTO users (display_name) VALUES ('Teste') RETURNING id").Scan(&uid); err != nil {
		t.Fatal(err)
	}
	s := NovoServico(pool, m, func(ctx context.Context) (pgtype.UUID, bool) {
		id, ok := ctx.Value(chaveUsuario{}).(pgtype.UUID)
		return id, ok
	})
	rotas := s.Rotas()
	pedir := func(metodo, caminho string, corpo any) Resumo {
		t.Helper()
		var buf bytes.Buffer
		if corpo != nil {
			json.NewEncoder(&buf).Encode(corpo)
		}
		r := httptest.NewRequest(metodo, caminho, &buf).WithContext(context.WithValue(ctx, chaveUsuario{}, uid))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		rotas.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("%s %s: %d %s", metodo, caminho, w.Code, w.Body)
		}
		var res Resumo
		json.Unmarshal(w.Body.Bytes(), &res)
		return res
	}

	// Um treino hoje (com tudo anotado) e um há três semanas: a liga tem semanas fechadas.
	q := db.New(pool)
	agora := time.Now()
	for i, quando := range []time.Time{agora.AddDate(0, 0, -21), agora} {
		if _, err := m.Emitir(ctx, q, uid, TreinoConcluido, "sessao:"+string(rune('1'+i)), quando,
			TreinoConcluidoPayload{SessaoID: int64(i + 1), Series: 8, RegistroExato: true}); err != nil {
			t.Fatal(err)
		}
	}

	res := pedir("GET", "/", nil)
	if res.Geral.XP != 240 || res.Patente.Rank != "F" || res.Patente.Proxima == nil {
		t.Fatalf("geral e patente: %+v %+v", res.Geral, res.Patente)
	}
	if res.Semana.Dias != 1 || res.Semana.Meta != 4 || res.Semana.MetaCumprida || len(res.Semana.Missoes) != 3 {
		t.Fatalf("semana: %+v", res.Semana)
	}
	if len(res.Liga.Historico) < 3 || res.Liga.Divisao != "Bronze" {
		t.Fatalf("liga: %+v", res.Liga)
	}

	// Meta de 1 dia: a semana já bateu, e o XP entra na hora (uma vez só).
	pedir("PUT", "/meta", map[string]int{"dias": 1})
	res = pedir("PUT", "/meta", map[string]int{"dias": 1})
	if res.Semana.Meta != 1 || !res.Semana.MetaCumprida {
		t.Fatalf("meta nova: %+v", res.Semana)
	}
	var disciplina int64
	pool.QueryRow(ctx, "SELECT sum(amount) FROM xp_ledger WHERE attribute = 'disciplina' AND reason = 'meta_semanal'").Scan(&disciplina)
	if disciplina != 150 {
		t.Fatalf("XP da meta: %d", disciplina)
	}
	// A meta nova não reescreve as semanas passadas.
	for _, h := range res.Liga.Historico {
		if h.Meta != 4 {
			t.Fatalf("semana passada com meta %d", h.Meta)
		}
	}
}
