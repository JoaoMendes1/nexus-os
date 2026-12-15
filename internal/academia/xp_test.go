package academia

import (
	"context"
	"testing"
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

	// Segundo treino no mesmo dia, com recorde: registra o recorde, mas não rende XP.
	e = treinar([]pedidoSerie{{CargaKg: f(62.5), Reps: n(8)}})
	if soma(e) != 0 || len(e.Concluido.Recordes) != 1 || e.Concluido.Recordes[0].Exercicio != "Supino de teste" {
		t.Fatalf("segundo treino do dia: %+v", e.Concluido)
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
	if total != 270 {
		t.Fatalf("extrato: %d", total)
	}
}

func TestTreinoImportadoNaoRendeXP(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	if st := a.pedir(uid, "POST", "/importacao", arquivoExemplo(t), nil); st != 200 {
		t.Fatalf("importar: %d", st)
	}
	var n int
	a.pool.QueryRow(context.Background(), "SELECT count(*) FROM events").Scan(&n)
	if n != 0 {
		t.Fatalf("importação gerou %d eventos", n)
	}
}

func soma(e Estado) int32 {
	var t int32
	for _, c := range e.Concluido.Creditos {
		t += c.XP
	}
	return t
}
