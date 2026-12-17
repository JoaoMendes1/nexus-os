package academia

import (
	"context"
	"testing"

	"github.com/JoaoMendes1/nexus-os/internal/xp"
)

func TestConcluirRendeXPEUmPorDia(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	ex := a.exercicio(uid, pedidoExercicio{Nome: "Supino de teste"})

	treinar := func(series []pedidoSerie) Estado {
		t.Helper()
		var e Estado
		a.pedir(uid, "POST", "/sessoes", map[string]any{}, &e)
		sessao := e.Sessao.ID
		a.pedir(uid, "POST", "/sessoes/"+itoa(sessao)+"/exercicios", map[string]any{"exercicio_id": ex}, &e)
		item := e.Sessao.Exercicios[0].ID
		for _, s := range series {
			s.SessaoExercicioID = item
			a.pedir(uid, "POST", "/sessoes/"+itoa(sessao)+"/series", s, nil)
		}
		if st := a.pedir(uid, "POST", "/sessoes/"+itoa(sessao)+"/concluir", map[string]any{}, &e); st != 200 {
			t.Fatalf("concluir: %d", st)
		}
		if e.Concluido == nil {
			t.Fatal("resposta de concluir sem o resumo")
		}
		return e
	}

	// Primeiro treino: 100 + 20 (tudo anotado). Sem histórico, nada é recorde.
	e := treinar([]pedidoSerie{{CargaKg: f(60), Reps: n(8)}, {CargaKg: f(60), Reps: n(8)}})
	if soma(e) != 120 || len(e.Concluido.Recordes) != 0 {
		t.Fatalf("primeiro treino: %+v", e.Concluido)
	}

	// Segundo treino no mesmo dia, com recorde: registra o recorde, mas não rende o XP de
	// treino; conta só como a atividade extra do dia (+20, #39).
	e = treinar([]pedidoSerie{{CargaKg: f(62.5), Reps: n(8)}})
	if !temMotivo(e.Concluido.Creditos, xp.MotivoAtividade) || temMotivo(e.Concluido.Creditos, xp.MotivoTreinoConcluido) || len(e.Concluido.Recordes) != 1 || e.Concluido.Recordes[0].Exercicio != "Supino de teste" {
		t.Fatalf("segundo treino do dia: %+v", e.Concluido)
	}

	// Terceiro no mesmo dia: a atividade extra já foi.
	if e = treinar([]pedidoSerie{{CargaKg: f(40), Reps: n(8)}}); temMotivo(e.Concluido.Creditos, xp.MotivoAtividade) {
		t.Fatalf("terceiro treino do dia: %+v", e.Concluido)
	}

	// Muda o primeiro crédito para ontem: o próximo treino volta a render, com o recorde.
	if _, err := a.pool.Exec(context.Background(), "UPDATE events SET occurred_at = occurred_at - interval '1 day'"); err != nil {
		t.Fatal(err)
	}
	e = treinar([]pedidoSerie{{CargaKg: f(65), Reps: n(8)}, {Reps: n(5)}})
	// 100 pelo treino + 50 pelo recorde; sem os 20, porque uma série ficou sem carga.
	if soma(e) != 150 {
		t.Fatalf("treino com recorde e série sem carga: %+v", e.Concluido)
	}

	var total int64
	a.pool.QueryRow(context.Background(), "SELECT sum(amount) FROM xp_ledger WHERE attribute = 'forca'").Scan(&total)
	if total != 290 {
		t.Fatalf("extrato: %d", total)
	}
}

func TestTreinoImportadoRendeXPUmaVezSo(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	ctx := context.Background()
	if st := a.pedir(uid, "POST", "/importacao", arquivoExemplo(t), nil); st != 200 {
		t.Fatalf("importar: %d", st)
	}
	forca := func() int64 {
		var total int64
		a.pool.QueryRow(ctx, "SELECT COALESCE(sum(amount), 0) FROM xp_ledger WHERE attribute = 'forca'").Scan(&total)
		return total
	}
	if forca() != 220 {
		t.Fatalf("XP depois de importar: %d", forca())
	}
	// O evento fica no dia do treino, não no dia da importação.
	var dia string
	a.pool.QueryRow(ctx, "SELECT to_char(min(occurred_at) AT TIME ZONE 'America/Sao_Paulo', 'YYYY-MM-DD') FROM events").Scan(&dia)
	if dia != "2026-12-01" {
		t.Fatalf("XP no dia %s", dia)
	}

	// Reimportar e conferir os pendentes não credita de novo.
	var r respostaImportacao
	a.pedir(uid, "POST", "/importacao", arquivoExemplo(t), &r)
	if err := a.servico.ContabilizarTodosPendentes(ctx); err != nil {
		t.Fatal(err)
	}
	if r.Resumo.XP != 0 || forca() != 220 {
		t.Fatalf("XP repetido: resumo %d, total %d", r.Resumo.XP, forca())
	}

	// Histórico importado antes desta regra (sem eventos) rende na subida do servidor.
	if _, err := a.pool.Exec(ctx, "DELETE FROM events"); err != nil {
		t.Fatal(err)
	}
	if err := a.servico.ContabilizarTodosPendentes(ctx); err != nil {
		t.Fatal(err)
	}
	if forca() != 220 {
		t.Fatalf("XP depois de contar os pendentes: %d", forca())
	}
}

func TestTreinoFechaMetaDaSemana(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	ctx := context.Background()
	// Meta de 2 dias valendo desde a semana dos treinos do exemplo (segunda, 30/11).
	if _, err := a.pool.Exec(ctx, "INSERT INTO weekly_goals (user_id, valid_from, days) VALUES ($1, '2026-11-30', 2)", uid); err != nil {
		t.Fatal(err)
	}
	if st := a.pedir(uid, "POST", "/importacao", arquivoExemplo(t), nil); st != 200 {
		t.Fatalf("importar: %d", st)
	}
	var metas, disciplina int64
	a.pool.QueryRow(ctx, "SELECT count(*) FROM events WHERE type = 'week.goal_met' AND source_key = 'semana:2026-11-30'").Scan(&metas)
	a.pool.QueryRow(ctx, "SELECT COALESCE(sum(amount), 0) FROM xp_ledger WHERE reason = 'meta_semanal' AND attribute = 'disciplina'").Scan(&disciplina)
	if metas != 1 || disciplina != 150 {
		t.Fatalf("meta da semana: %d eventos, %d XP", metas, disciplina)
	}
	// O segundo treino gravou os fatos das missões.
	var grupos, doPlano string
	a.pool.QueryRow(ctx, "SELECT payload->>'grupos', payload->>'grupos_do_plano' FROM events WHERE type = 'workout.session_finished' ORDER BY occurred_at DESC LIMIT 1").Scan(&grupos, &doPlano)
	if grupos != `["Costas"]` || doPlano != `["Abdômen", "Costas", "Peito", "Tríceps"]` {
		t.Fatalf("fatos do treino: %s / %s", grupos, doPlano)
	}
}

func soma(e Estado) int32 {
	var t int32
	for _, c := range e.Concluido.Creditos {
		t += c.XP
	}
	return t
}
