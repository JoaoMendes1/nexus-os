package academia

import (
	"testing"
	"time"
)

func serieH(sessao int64, dia int, carga *float64, reps int32) serieDoHistorico {
	return serieDoHistorico{
		sessao: sessao, data: time.Date(2026, 1, dia, 12, 0, 0, 0, time.UTC),
		SerieFeita: SerieFeita{CargaKg: carga, Reps: reps},
	}
}

func TestMontarHistorico(t *testing.T) {
	// Dados inventados.
	series := []serieDoHistorico{
		serieH(1, 1, f(40), 10), serieH(1, 1, f(40), 8),
		serieH(2, 3, f(42.5), 10), serieH(2, 3, f(40), 12), // recorde de carga (42,5 × 10)
		serieH(3, 5, f(40), 9),  // nada novo
		serieH(4, 7, f(45), 12), // 45 × 12 supera 40 × 12 e 42,5 × 10
	}
	treinos, quadro := montarHistorico(series)
	if len(treinos) != 4 {
		t.Fatalf("treinos: %d", len(treinos))
	}
	if treinos[0].Recorde != nil || treinos[2].Recorde != nil {
		t.Fatalf("recorde onde não há: %+v %+v", treinos[0].Recorde, treinos[2].Recorde)
	}
	if r := treinos[1].Recorde; r == nil || *r.CargaKg != 42.5 || r.Reps != 10 {
		t.Fatalf("recorde do treino 2: %+v", r)
	}
	if m := treinos[1].Melhor; *m.CargaKg != 42.5 || m.Reps != 10 || len(treinos[1].Series) != 2 {
		t.Fatalf("melhor do treino 2: %+v", treinos[1])
	}
	// Quadro: só o que nenhuma marca supera. 45 × 12 domina tudo que tem até 12 reps e ≤ 45 kg.
	if len(quadro) != 1 || quadro[0].Reps != 12 || *quadro[0].CargaKg != 45 || quadro[0].Data.Day() != 7 {
		t.Fatalf("quadro: %+v", quadro)
	}
}

func TestQuadroDeRecordesEscada(t *testing.T) {
	quadro := quadroDeRecordes([]serieDoHistorico{
		serieH(1, 1, f(100), 5), serieH(1, 1, f(90), 8), serieH(1, 1, f(80), 8), serieH(2, 2, f(70), 12),
		serieH(3, 3, f(100), 5), // empate: a data continua a da primeira vez
	})
	esperado := []struct {
		reps  int32
		carga float64
	}{{5, 100}, {8, 90}, {12, 70}}
	if len(quadro) != len(esperado) {
		t.Fatalf("quadro: %+v", quadro)
	}
	for i, e := range esperado {
		if quadro[i].Reps != e.reps || *quadro[i].CargaKg != e.carga {
			t.Fatalf("linha %d: %+v", i, quadro[i])
		}
	}
	if quadro[0].Data.Day() != 1 {
		t.Fatalf("data do empate: %v", quadro[0].Data)
	}
}

func TestQuadroPesoDoCorpo(t *testing.T) {
	quadro := quadroDeRecordes([]serieDoHistorico{serieH(1, 1, nil, 8), serieH(2, 2, nil, 11), serieH(3, 3, nil, 10)})
	if len(quadro) != 1 || quadro[0].Reps != 11 || quadro[0].CargaKg != nil {
		t.Fatalf("quadro: %+v", quadro)
	}
	treinos, _ := montarHistorico([]serieDoHistorico{serieH(1, 1, nil, 8), serieH(2, 2, nil, 11)})
	if treinos[1].Recorde == nil || treinos[1].Recorde.Tipo != "reps" {
		t.Fatalf("recorde de reps: %+v", treinos[1].Recorde)
	}
}

func TestProgressoPelaAPI(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	outro := a.usuario("Outra pessoa")
	ex := a.exercicio(uid, pedidoExercicio{Nome: "Remada de teste"})
	nunca := a.exercicio(uid, pedidoExercicio{Nome: "Nunca feito"})

	var e Estado
	a.pedir(uid, "POST", "/sessoes", map[string]any{}, &e)
	sessao := e.Sessao.ID
	a.pedir(uid, "POST", "/sessoes/"+itoa(sessao)+"/exercicios", map[string]any{"exercicio_id": ex}, &e)
	item := e.Sessao.Exercicios[0].ID
	for _, s := range []pedidoSerie{{CargaKg: f(50), Reps: n(10)}, {CargaKg: f(55), Reps: n(8)}, {CargaKg: f(60)}} {
		s.SessaoExercicioID = item
		a.pedir(uid, "POST", "/sessoes/"+itoa(sessao)+"/series", s, nil)
	}

	// Treino aberto ainda não conta.
	var lista struct{ Exercicios []ItemDoProgresso }
	a.pedir(uid, "GET", "/progresso", nil, &lista)
	if len(lista.Exercicios) != 0 {
		t.Fatalf("treino aberto entrou no progresso: %+v", lista)
	}

	a.pedir(uid, "POST", "/sessoes/"+itoa(sessao)+"/concluir", map[string]any{}, nil)
	a.pedir(uid, "GET", "/progresso", nil, &lista)
	if len(lista.Exercicios) != 1 || lista.Exercicios[0].Treinos != 1 || *lista.Exercicios[0].Melhor.CargaKg != 55 ||
		*lista.Exercicios[0].PrimeiraCargaKg != 55 {
		t.Fatalf("lista: %+v", lista)
	}

	var p ProgressoDoExercicio
	if st := a.pedir(uid, "GET", "/progresso/"+itoa(ex), nil, &p); st != 200 {
		t.Fatalf("detalhe: %d", st)
	}
	// A série sem reps fica de fora; as outras duas entram.
	if len(p.Treinos) != 1 || len(p.Treinos[0].Series) != 2 || len(p.Recordes) != 2 {
		t.Fatalf("detalhe: %+v", p)
	}

	if st := a.pedir(uid, "GET", "/progresso/"+itoa(nunca), nil, &p); st != 200 || len(p.Treinos) != 0 {
		t.Fatalf("exercício nunca feito: %d %+v", st, p)
	}
	if st := a.pedir(outro, "GET", "/progresso/"+itoa(ex), nil, nil); st != 404 {
		t.Fatalf("outra pessoa viu o progresso: %d", st)
	}
	a.pedir(outro, "GET", "/progresso", nil, &lista)
	if len(lista.Exercicios) != 0 {
		t.Fatalf("outra pessoa viu a lista: %+v", lista)
	}
}

// Mesmo peso com mais reps é evolução, na lista, no geral e no detalhe.
func TestEvolucaoPelaAPI(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	ex := a.exercicio(uid, pedidoExercicio{Nome: "Desenvolvimento de teste"})

	// Dados inventados.
	for _, series := range [][]pedidoSerie{
		{{CargaKg: f(30), Reps: n(12)}},
		{{CargaKg: f(30), Reps: n(9)}, {CargaKg: f(40), Reps: n(4)}, {CargaKg: f(40), Reps: n(5)}},
		{{CargaKg: f(40), Reps: n(10)}, {CargaKg: f(40), Reps: n(8)}},
	} {
		var e Estado
		a.pedir(uid, "POST", "/sessoes", map[string]any{}, &e)
		sessao := "/sessoes/" + itoa(e.Sessao.ID)
		a.pedir(uid, "POST", sessao+"/exercicios", map[string]any{"exercicio_id": ex}, &e)
		for _, s := range series {
			s.SessaoExercicioID = e.Sessao.Exercicios[0].ID
			a.pedir(uid, "POST", sessao+"/series", s, nil)
		}
		a.pedir(uid, "POST", sessao+"/concluir", map[string]any{}, nil)
	}

	var lista struct {
		Exercicios []ItemDoProgresso
		Geral      EvolucaoGeral
	}
	a.pedir(uid, "GET", "/progresso", nil, &lista)
	// 30 × 12 vale 42; 40 × 5, 46,7; 40 × 10, 53,3: +27% do primeiro ao último.
	if len(lista.Exercicios) != 1 || lista.Exercicios[0].EvolucaoPct == nil || *lista.Exercicios[0].EvolucaoPct != 27 {
		t.Fatalf("lista: %+v", lista)
	}
	if g := lista.Geral; g.Exercicios != 1 || len(g.Pontos) != 1 || g.Pontos[0].Pct != 27 {
		t.Fatalf("geral: %+v", g)
	}
	var p ProgressoDoExercicio
	a.pedir(uid, "GET", "/progresso/"+itoa(ex), nil, &p)
	if len(p.Treinos) != 3 || p.Treinos[1].Evolucao.Pct != 11.1 || p.Treinos[2].Evolucao.Pct != 27 {
		t.Fatalf("detalhe: %+v", p.Treinos)
	}
}
