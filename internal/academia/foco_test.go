package academia

import (
	"context"
	"testing"
	"time"
)

// Dados inventados: Push A é o dia do supino; Push B treina peito, mas o foco é ombro.
func semanaComSupinoParado() fatos {
	cs := pplDeExemplo()
	cs[0].exercicios = []exercicioDoPlano{{1, "Supino de teste", "Peito"}, {2, "Desenvolvimento de teste", "Ombros"}}
	cs[1].exercicios = []exercicioDoPlano{{3, "Puxada de teste", "Costas"}}
	cs[2].exercicios = []exercicioDoPlano{{4, "Agachamento no Smith", "Pernas"}, {5, "Leg press de teste", "Pernas"}}
	cs[3].grupos = map[string]int32{"Peito": 6, "Ombros": 8, "Tríceps": 6}
	cs[3].exercicios = []exercicioDoPlano{{6, "Chest press de teste", "Peito"}, {2, "Desenvolvimento de teste", "Ombros"}}
	cs[4].grupos = map[string]int32{"Costas": 10, "Ombros": 6, "Bíceps": 3, "Antebraço": 3, "Abdômen": 3}
	cs[4].exercicios = []exercicioDoPlano{{7, "Remada de teste", "Costas"}}
	cs[5].exercicios = []exercicioDoPlano{{5, "Leg press de teste", "Pernas"}}
	seg, ter, qua := diaDe("2026-03-16"), diaDe("2026-03-17"), diaDe("2026-03-18")
	return fatos{
		hoje: diaDe("2026-03-19"), lendo: qua, candidatos: cs,
		ultimoGrupo: map[string]time.Time{
			"Costas": seg, "Bíceps": seg, "Antebraço": seg, "Peito": ter, "Ombros": ter, "Tríceps": ter,
			"Pernas": qua, "Panturrilha": qua, "Abdômen": qua,
		},
		ultimoTreino:    map[int64]time.Time{1: diaDe("2026-03-09"), 2: seg, 3: qua, 4: ter, 5: diaDe("2026-03-11"), 6: diaDe("2026-03-13")},
		ultimoExercicio: map[int64]time.Time{1: diaDe("2026-03-09"), 2: ter, 3: seg, 4: qua, 5: qua, 6: ter, 7: diaDe("2026-03-11")},
		sessoes:         []sessaoRecente{{qua, "Legs A"}, {ter, "Push B"}, {seg, "Pull A"}},
		prioridades:     map[string]bool{"pernas": true, "antebraco": true},
	}
}

func TestFocoDoTreino(t *testing.T) {
	f := copiarFatos(semanaComSupinoParado())
	if p, _ := principal(f.candidatos[3]); p.nome != "Desenvolvimento de teste" {
		t.Fatalf("o foco do Push B é ombro, mesmo com o peito primeiro na lista: %s", p.nome)
	}

	// O peito foi anteontem: um dia a mais de descanso antes do supino. O motivo responde a dúvida.
	c := f.candidatos[escolher(f)]
	if c.treino.Nome != "Pull B" {
		t.Fatalf("quinta: %s, esperado Pull B", c.treino.Nome)
	}
	if m := motivoDoProximo(f, c); m != "Você treinou costas na segunda e peito ontem." {
		t.Fatalf("motivo na véspera: %q", m)
	}
	f.lendo = time.Time{}
	if m := motivo(f, c); m != "Você treinou costas na segunda e peito na terça." {
		t.Fatalf("motivo no dia: %q", m)
	}

	// No dia seguinte, o supino parado passa na frente das pernas de anteontem, mesmo sendo
	// pernas a prioridade.
	treinarNoDia(&f, c, f.hoje)
	f.hoje = diaDe("2026-03-20")
	c = f.candidatos[escolher(f)]
	if c.treino.Nome != "Push A" {
		t.Fatalf("sexta: %s, esperado Push A", c.treino.Nome)
	}
	if m := motivo(f, c); m != "Faz 11 dias que você não faz supino de teste." {
		t.Fatalf("motivo do supino parado: %q", m)
	}

	// Supino parado não passa por cima da recuperação: com peito ontem, nada de Push.
	f.ultimoGrupo["Peito"], f.ultimoGrupo["Ombros"], f.ultimoGrupo["Tríceps"] = diaDe("2026-03-19"), diaDe("2026-03-19"), diaDe("2026-03-19")
	if c := f.candidatos[escolher(f)]; c.treino.Nome == "Push A" || c.treino.Nome == "Push B" {
		t.Fatalf("recomendou %s com peito de ontem", c.treino.Nome)
	}
}

// Dez semanas de cinco treinos: com o bônus do foco, todo treino aparece ao menos a cada duas semanas.
func TestFocoMantemORodizio(t *testing.T) {
	f := copiarFatos(semanaComSupinoParado())
	vezes := map[string]int{}
	segunda := diaDe("2026-03-23")
	for n := range 70 {
		if n%7 >= 5 {
			continue
		}
		c := f.candidatos[escolherNoDia(&f, segunda.AddDate(0, 0, n))]
		vezes[c.treino.Nome]++
		treinarNoDia(&f, c, f.hoje)
	}
	for _, c := range f.candidatos {
		if vezes[c.treino.Nome] < 5 {
			t.Fatalf("rodízio desequilibrado: %v", vezes)
		}
	}
}

// O exercício vem do banco com a última vez; o substituto feito no lugar dele conta.
func TestUltimaVezDoPrincipal(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	peito := "Peito"
	supino := a.exercicio(uid, pedidoExercicio{Nome: "Supino de teste", Grupo: &peito})
	maquina := a.exercicio(uid, pedidoExercicio{Nome: "Máquina de teste", Grupo: &peito})
	ids := a.plano(uid, map[string][]int64{"A": {supino}}, []string{"A"})

	var e Estado
	a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": ids["A"]}, &e)
	sessao, item := e.Sessao.ID, e.Sessao.Exercicios[0].ID
	ctx := context.Background()
	if _, err := a.pool.Exec(ctx, "UPDATE session_exercises SET exercise_id = $1, substituted_from_exercise_id = $2 WHERE id = $3", maquina, supino, item); err != nil {
		t.Fatal(err)
	}
	feito := func() bool {
		f, _, err := a.servico.carregarFatos(ctx, uid, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if p, ok := principal(f.candidatos[0]); !ok || p.id != supino {
			t.Fatalf("principal: %+v", p)
		}
		_, ok := f.ultimoExercicio[supino]
		return ok
	}
	a.pedir(uid, "POST", "/sessoes/"+itoa(sessao)+"/series", pedidoSerie{SessaoExercicioID: item, CargaKg: f(30), Reps: n(10)}, nil)
	if feito() {
		t.Fatal("treino aberto ainda não conta")
	}
	if st := a.pedir(uid, "POST", "/sessoes/"+itoa(sessao)+"/concluir", map[string]any{}, nil); st != 200 {
		t.Fatalf("concluir: %d", st)
	}
	if !feito() {
		t.Fatal("o substituto faz o papel do principal")
	}
}
