package academia

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestObservacaoDoExercicio(t *testing.T) {
	a := novoAmbiente(t)
	ctx := context.Background()
	uid, intruso := a.usuario("Teste"), a.usuario("Intruso")
	leg := a.exercicio(uid, pedidoExercicio{Nome: "Leg press de teste"})
	flexora := a.exercicio(uid, pedidoExercicio{Nome: "Flexora de teste"})
	ids := a.plano(uid, map[string][]int64{"A": {leg, flexora}}, []string{"A"})

	// Nota de um treino importado: explica a transcrição, então não vira lembrete.
	var importada int64
	if err := a.pool.QueryRow(ctx, `INSERT INTO workout_sessions (user_id, started_at, finished_at, imported)
		VALUES ($1, now() - interval '9 days', now() - interval '9 days', true) RETURNING id`, uid).Scan(&importada); err != nil {
		t.Fatal(err)
	}
	if _, err := a.pool.Exec(ctx, `INSERT INTO session_exercises (user_id, session_id, exercise_id, position, notes)
		VALUES ($1, $2, $3, 1, 'Informado como N x M')`, uid, importada, leg); err != nil {
		t.Fatal(err)
	}
	if err := a.servico.SincronizarMemoriasPendentes(ctx); err != nil {
		t.Fatal(err)
	}

	var e Estado
	a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": ids["A"]}, &e)
	sessao := e.Sessao.ID
	if m := e.Sessao.Exercicios[0].Memorias; len(m) != 0 {
		t.Fatalf("nota importada virou lembrete: %+v", m)
	}
	url := func(i int) string {
		return "/sessoes/" + itoa(sessao) + "/exercicios/" + itoa(e.Sessao.Exercicios[i].ID) + "/observacao"
	}
	anotar := func(texto string) map[string]any { return map[string]any{"observacao": texto} }
	url0, url1 := url(0), url(1)
	if st := a.pedir(intruso, "PUT", url0, anotar("x"), nil); st != http.StatusNotFound {
		t.Fatalf("intruso: %d", st)
	}
	if st := a.pedir(uid, "PUT", url0, anotar(strings.Repeat("a", 501)), nil); st != 400 {
		t.Fatalf("texto longo: %d", st)
	}
	if st := a.pedir(uid, "PUT", url0, anotar("  Pés mais altos "), &e); st != 200 || e.Sessao.Exercicios[0].Observacao == nil || *e.Sessao.Exercicios[0].Observacao != "Pés mais altos" {
		t.Fatalf("anotar: %d %+v", st, e.Sessao.Exercicios[0])
	}
	// Texto vazio apaga; anotar de novo vale.
	if st := a.pedir(uid, "PUT", url0, anotar(" "), &e); st != 200 || e.Sessao.Exercicios[0].Observacao != nil {
		t.Fatalf("apagar: %d", st)
	}
	a.pedir(uid, "PUT", url0, anotar("Pés mais altos"), nil)
	a.pedir(uid, "PUT", url1, anotar("Aparelho quebrado"), nil)
	if st := a.pedir(uid, "POST", "/sessoes/"+itoa(sessao)+"/series", pedidoSerie{SessaoExercicioID: e.Sessao.Exercicios[0].ID, CargaKg: f(100), Reps: n(10)}, nil); st != 201 {
		t.Fatalf("série: %d", st)
	}
	a.pedir(uid, "POST", "/sessoes/"+itoa(sessao)+"/concluir", map[string]any{}, nil)
	if st := a.pedir(uid, "PUT", url0, anotar("tarde"), nil); st != http.StatusNotFound {
		t.Fatalf("anotar em treino concluído: %d", st)
	}

	// Na agenda aparecem as duas, e o exercício só anotado continua como não feito.
	ag, err := a.servico.AgendaDoMes(ctx, uid, "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range ag.Dias {
		if d.Hoje {
			tr := d.Treinos[0]
			if len(tr.Observacoes) != 2 || tr.Observacoes[0].Texto != "Pés mais altos" || len(tr.Pulados) != 1 {
				t.Fatalf("agenda: %+v", tr)
			}
		}
	}

	// Na próxima vez do exercício, volta como lembrete, e a de hoje começa vazia.
	a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": ids["A"]}, &e)
	ex := e.Sessao.Exercicios[0]
	if ex.Observacao != nil || len(ex.Memorias) != 1 || ex.Memorias[0].Texto != "Pés mais altos" {
		t.Fatalf("próxima vez: %+v", ex)
	}
}
