package academia

import (
	"context"
	"testing"
	"time"
)

func TestEditarTreino(t *testing.T) {
	a := novoAmbiente(t)
	ctx := context.Background()
	uid := a.usuario("Teste")
	agach := a.exercicio(uid, pedidoExercicio{Nome: "Agachamento de teste"})
	leg := a.exercicio(uid, pedidoExercicio{Nome: "Leg press de teste"})
	cadeira := a.exercicio(uid, pedidoExercicio{Nome: "Cadeira extensora de teste"})
	ids := a.plano(uid, map[string][]int64{"Pernas": {agach, leg}, "Outro": {cadeira}}, []string{"Pernas", "Outro"})

	fuso := a.motor.Fuso()
	dia := func(d int) string { return time.Now().In(fuso).AddDate(0, 0, d).Format(formatoData) }
	treino := ids["Pernas"]
	var feito TreinoFeito
	if st := a.pedir(uid, "POST", "/treinos-feitos", TreinoFeitoPedido{
		TreinoID: &treino, Data: dia(-3),
		Exercicios: []ExercicioFeitoPedido{
			{ExercicioID: agach, Series: []SerieFeitaPedido{{CargaKg: f(60), Reps: n(10)}, {CargaKg: f(60), Reps: n(10)}}},
			{ExercicioID: leg, Series: []SerieFeitaPedido{{CargaKg: f(180), Reps: n(10)}}},
		},
	}, &feito); st != 201 {
		t.Fatalf("registrar: %d", st)
	}
	url := "/treinos-feitos/" + itoa(feito.SessaoID)
	// Nota do exercício (vinda, por exemplo, da importação) precisa sobreviver à edição.
	if _, err := a.pool.Exec(ctx, "UPDATE session_exercises SET notes = 'nota de teste' WHERE exercise_id = $1", agach); err != nil {
		t.Fatal(err)
	}
	var xpAntes int
	a.pool.QueryRow(ctx, "SELECT COALESCE(sum(amount), 0) FROM xp_ledger").Scan(&xpAntes)

	var lido TreinoParaEditar
	if st := a.pedir(uid, "GET", url, nil, &lido); st != 200 {
		t.Fatalf("ler: %d", st)
	}
	if lido.Data != dia(-3) || lido.TreinoID == nil || *lido.TreinoID != treino || len(lido.Exercicios) != 2 ||
		len(lido.Exercicios[0].Series) != 2 || *lido.Exercicios[0].Series[0].CargaKg != 60 || lido.Exercicios[1].Exercicio.ID != leg {
		t.Fatalf("lido: %+v", lido)
	}

	// Troca a ordem, corrige a carga, tira o leg press, põe a cadeira, muda o dia e as notas.
	outro := ids["Outro"]
	notas := "corrigido"
	var editado TreinoEditado
	if st := a.pedir(uid, "PUT", url, TreinoFeitoPedido{
		TreinoID: &outro, Data: dia(-2), Notas: &notas,
		Exercicios: []ExercicioFeitoPedido{
			{ExercicioID: cadeira, Series: []SerieFeitaPedido{{CargaKg: f(40), Reps: n(12)}}},
			{ExercicioID: agach, Series: []SerieFeitaPedido{{CargaKg: f(62.5), Reps: n(8)}, {CargaKg: f(62.5), Reps: n(8)}, {Reps: n(6)}}},
		},
	}, &editado); st != 200 {
		t.Fatalf("editar: %d", st)
	}
	if editado.Series != 4 || editado.Data != dia(-2) {
		t.Fatalf("editado: %+v", editado)
	}
	if st := a.pedir(uid, "GET", url, nil, &lido); st != 200 {
		t.Fatal(st)
	}
	if lido.Data != dia(-2) || *lido.TreinoID != outro || *lido.Notas != "corrigido" || len(lido.Exercicios) != 2 ||
		lido.Exercicios[0].Exercicio.ID != cadeira || lido.Exercicios[1].Exercicio.ID != agach ||
		lido.Exercicios[1].Notas == nil || *lido.Exercicios[1].Notas != "nota de teste" ||
		len(lido.Exercicios[1].Series) != 3 || lido.Exercicios[1].Series[2].CargaKg != nil {
		t.Fatalf("depois: %+v", lido)
	}
	var restantes int
	a.pool.QueryRow(ctx, "SELECT count(*) FROM session_exercises WHERE exercise_id = $1", leg).Scan(&restantes)
	if restantes != 0 {
		t.Fatalf("o leg press ficou no treino")
	}

	// Data vazia mantém o dia; o XP não muda com a edição.
	if st := a.pedir(uid, "PUT", url, TreinoFeitoPedido{
		Exercicios: []ExercicioFeitoPedido{{ExercicioID: agach, Series: []SerieFeitaPedido{{CargaKg: f(70), Reps: n(5)}}}},
	}, &editado); st != 200 || editado.Data != dia(-2) {
		t.Fatalf("sem data: %d %+v", st, editado)
	}
	var xpDepois int
	a.pool.QueryRow(ctx, "SELECT COALESCE(sum(amount), 0) FROM xp_ledger").Scan(&xpDepois)
	if xpDepois != xpAntes {
		t.Fatalf("XP mudou: %d -> %d", xpAntes, xpDepois)
	}

	// Recusas: outro usuário (404), treino aberto (404), sem exercício e data futura (400).
	intruso := a.usuario("Outro")
	if st := a.pedir(intruso, "GET", url, nil, nil); st != 404 {
		t.Fatalf("outro usuário lendo: %d", st)
	}
	valido := TreinoFeitoPedido{Exercicios: []ExercicioFeitoPedido{{ExercicioID: agach, Series: []SerieFeitaPedido{{Reps: n(5)}}}}}
	if st := a.pedir(intruso, "PUT", url, valido, nil); st != 404 {
		t.Fatalf("outro usuário editando: %d", st)
	}
	var e Estado
	if st := a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": treino}, &e); st >= 300 {
		t.Fatalf("começar: %d", st)
	}
	if st := a.pedir(uid, "PUT", "/treinos-feitos/"+itoa(e.Sessao.ID), valido, nil); st != 404 {
		t.Fatalf("treino aberto: %d", st)
	}
	if st := a.pedir(uid, "PUT", url, TreinoFeitoPedido{}, nil); st != 400 {
		t.Fatalf("vazio: %d", st)
	}
	futuro := valido
	futuro.Data = dia(1)
	if st := a.pedir(uid, "PUT", url, futuro, nil); st != 400 {
		t.Fatalf("futuro: %d", st)
	}
}
