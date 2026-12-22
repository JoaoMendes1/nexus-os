package academia

import (
	"context"
	"testing"
	"time"
)

func TestMaisParecido(t *testing.T) {
	costas, triceps := "Costas", "Tríceps"
	cand := func(id int64, nome string, grupo *string, dia int) Parecido {
		return Parecido{
			Exercicio: Exercicio{ID: id, Nome: nome, Grupo: grupo, UnidadeCarga: "kg"},
			UltimaVez: &UltimaVez{Data: time.Date(2026, 12, dia, 12, 0, 0, 0, time.UTC)},
		}
	}
	candidatos := []Parecido{
		cand(1, "Remada curvada com barra", &costas, 16),
		cand(2, "Remada unilateral com halter", &costas, 16),
		cand(3, "Remada sentada articulada", &costas, 9),
		cand(4, "Puxada articulada", &costas, 9),
		cand(5, "Tríceps testa", &triceps, 14),
		cand(6, "Remada alta", nil, 14),
	}
	casos := []struct {
		nome    string
		ex      Exercicio
		ignorar map[int64]bool
		quer    int64 // 0 = nenhum
	}{
		{"mais palavras no começo", Exercicio{ID: 9, Nome: "Remada sentada unilateral", Grupo: &costas, UnidadeCarga: "kg"}, nil, 3},
		{"já está no treino, vai o próximo", Exercicio{ID: 9, Nome: "Remada sentada unilateral", Grupo: &costas, UnidadeCarga: "kg"}, map[int64]bool{3: true}, 2},
		{"uma palavra basta", Exercicio{ID: 9, Nome: "PUXADA frente", Grupo: &costas, UnidadeCarga: "kg"}, nil, 4},
		{"nome diferente", Exercicio{ID: 9, Nome: "Pullover", Grupo: &costas, UnidadeCarga: "kg"}, nil, 0},
		{"primeira palavra é só o músculo", Exercicio{ID: 9, Nome: "Tríceps corda", Grupo: &triceps, UnidadeCarga: "kg"}, nil, 0},
		{"outro grupo", Exercicio{ID: 9, Nome: "Remada sentada", Grupo: &triceps, UnidadeCarga: "kg"}, nil, 0},
		{"sem grupo", Exercicio{ID: 9, Nome: "Remada sentada", UnidadeCarga: "kg"}, nil, 0},
		{"peso do corpo", Exercicio{ID: 9, Nome: "Remada invertida", Grupo: &costas, UnidadeCarga: "peso_corporal"}, nil, 0},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var id int64
			if p := maisParecido(c.ex, candidatos, c.ignorar); p != nil {
				id = p.Exercicio.ID
			}
			if id != c.quer {
				t.Fatalf("parecido = %d, esperado %d", id, c.quer)
			}
		})
	}
}

// O caminho inteiro: o plano pede um cadastro, o histórico está em outro, e o estado traz a
// referência sem inventar última vez. O histórico de outra pessoa nunca aparece.
func TestParecidoNoTreino(t *testing.T) {
	a := novoAmbiente(t)
	costas := "Costas"
	ana, bia := a.usuario("Ana"), a.usuario("Bia")
	preparar := func(carga float64) (pedida int64) {
		uid := ana
		if carga > 100 {
			uid = bia
		}
		feita := a.exercicio(uid, pedidoExercicio{Nome: "Remada sentada articulada", Grupo: &costas, PorLado: true})
		pedida = a.exercicio(uid, pedidoExercicio{Nome: "Remada sentada unilateral", Grupo: &costas})
		ctx := context.Background()
		var sessao, item int64
		if err := a.pool.QueryRow(ctx, `INSERT INTO workout_sessions (user_id, started_at, finished_at)
			VALUES ($1, now() - interval '5 days', now() - interval '5 days' + interval '1 hour') RETURNING id`, uid).Scan(&sessao); err != nil {
			t.Fatal(err)
		}
		if err := a.pool.QueryRow(ctx, `INSERT INTO session_exercises (user_id, session_id, exercise_id, position)
			VALUES ($1, $2, $3, 1) RETURNING id`, uid, sessao, feita).Scan(&item); err != nil {
			t.Fatal(err)
		}
		if _, err := a.pool.Exec(ctx, `INSERT INTO set_logs (user_id, session_exercise_id, set_number, load_kg, reps)
			VALUES ($1, $2, 1, $3, 12)`, uid, item, carga); err != nil {
			t.Fatal(err)
		}
		return pedida
	}
	pedida := preparar(50)
	preparar(200)
	treinos := a.plano(ana, map[string][]int64{"A": {pedida}}, []string{"A"})

	conferir := func(onde string, u *UltimaVez, p *Parecido) {
		t.Helper()
		if u != nil {
			t.Fatalf("%s: última vez inventada: %+v", onde, u)
		}
		if p == nil || p.Exercicio.Nome != "Remada sentada articulada" || !p.Exercicio.PorLado ||
			len(p.UltimaVez.Series) != 1 || *p.UltimaVez.Series[0].CargaKg != 50 {
			t.Fatalf("%s: parecido = %+v", onde, p)
		}
	}
	var e Estado
	if st := a.pedir(ana, "GET", "/treino-atual", nil, &e); st != 200 {
		t.Fatalf("estado: %d", st)
	}
	conferir("antes de começar", e.Recomendacao.Exercicios[0].UltimaVez, e.Recomendacao.Exercicios[0].Parecido)
	if st := a.pedir(ana, "POST", "/sessoes", map[string]any{"treino_id": treinos["A"]}, &e); st >= 300 {
		t.Fatalf("começar: %d", st)
	}
	conferir("treino aberto", e.Sessao.Exercicios[0].UltimaVez, e.Sessao.Exercicios[0].Parecido)
}
