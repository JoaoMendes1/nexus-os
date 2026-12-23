package academia

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
)

// Dados inventados em todos os testes.

func TestEvolucaoDoExercicio(t *testing.T) {
	serie := func(carga *float64, reps int32) SerieFeita { return SerieFeita{CargaKg: carga, Reps: reps} }
	pontos := evolucaoDoExercicio([][]SerieFeita{
		{serie(f(30), 10), {CargaKg: f(90), Reps: 10, Aquecimento: true}}, // aquecimento não conta
		{serie(nil, 12)},                    // carga não anotada: sem ponto
		{serie(f(30), 15)},                  // mesmo peso, mais reps: sobe
		{serie(f(30), 20)},                  // continua subindo acima de 15 reps
		{serie(f(33), 5), serie(f(30), 15)}, // a melhor série não é a mais pesada
	})
	esperado := []float64{0, -1, 12.5, 25, 12.5}
	for i, e := range esperado {
		if e == -1 {
			if pontos[i] != nil {
				t.Fatalf("treino %d devia ficar sem ponto: %+v", i, pontos[i])
			}
			continue
		}
		if pontos[i] == nil || pontos[i].Pct != e {
			t.Fatalf("treino %d: %+v, esperado %v", i, pontos[i], e)
		}
	}
	if s := pontos[4].Serie; *s.CargaKg != 30 || s.Reps != 15 {
		t.Fatalf("melhor série: %+v", s)
	}
	if p := evolucaoDoExercicio([][]SerieFeita{{serie(nil, 8)}, {serie(nil, 10)}}); p[1].Pct != 25 {
		t.Fatalf("peso do corpo: %+v", p[1])
	}
}

func TestEvolucaoGeral(t *testing.T) {
	linha := func(sessao int64, dia int, ex int64, carga float64, reps int32) db.SeriesValidasNoPeriodoRow {
		return db.SeriesValidasNoPeriodoRow{
			SessaoID: sessao, ExerciseID: ex,
			StartedAt: pgtype.Timestamptz{Time: time.Date(2026, 1, dia, 12, 0, 0, 0, time.UTC), Valid: true},
			LoadKg:    pgtype.Float8{Float64: carga, Valid: true}, Reps: pgtype.Int4{Int32: reps, Valid: true},
		}
	}
	geral, atual := evolucaoGeral([]db.SeriesValidasNoPeriodoRow{
		linha(1, 1, 10, 40, 10), linha(1, 1, 11, 20, 10),
		linha(2, 3, 10, 48, 10),                          // exercício 10: +20%
		linha(3, 3, 11, 18, 10),                          // exercício 11: -10%, no mesmo dia
		linha(4, 5, 12, 99, 10), linha(4, 5, 10, 44, 10), // o 12 só tem um treino: fora da média
	}, time.UTC)
	if geral.Exercicios != 2 || len(atual) != 2 || atual[10] != 10 || atual[11] != -10 {
		t.Fatalf("atual: %+v %+v", geral, atual)
	}
	esperado := []PontoGeral{{"2026-01-01", 0}, {"2026-01-03", 5}, {"2026-01-05", 0}}
	if len(geral.Pontos) != len(esperado) {
		t.Fatalf("pontos: %+v", geral.Pontos)
	}
	for i, e := range esperado {
		if geral.Pontos[i] != e {
			t.Fatalf("ponto %d: %+v", i, geral.Pontos[i])
		}
	}
	if vazio, _ := evolucaoGeral(nil, time.UTC); vazio.Exercicios != 0 || len(vazio.Pontos) != 0 {
		t.Fatalf("sem treino: %+v", vazio)
	}
}
