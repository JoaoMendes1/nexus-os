package academia

import (
	"strings"
	"testing"
	"time"
)

// Dados inventados: um PPL de seis treinos, como o do piloto, mas sem números reais.
func pplDeExemplo() []candidato {
	push := map[string]int32{"Peito": 10, "Ombros": 6, "Tríceps": 6}
	pull := map[string]int32{"Costas": 12, "Bíceps": 6, "Antebraço": 3}
	legs := map[string]int32{"Pernas": 13, "Panturrilha": 4, "Abdômen": 6}
	nomes := []string{"Push A", "Pull A", "Legs A", "Push B", "Pull B", "Legs B"}
	grupos := []map[string]int32{push, pull, legs, push, pull, legs}
	cs := make([]candidato, len(nomes))
	for i := range nomes {
		cs[i] = candidato{treino: TreinoDoPlano{ID: int64(i + 1), Nome: nomes[i]}, ordem: i, grupos: grupos[i]}
	}
	return cs
}

func diaDe(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}

// O caso que originou a regra: pernas na segunda da semana passada, costas na terça,
// peito na quarta, três dias parado e peito de novo ontem. A sequência mandaria Pull A.
func TestRecomendaOGrupoParadoHaMaisTempo(t *testing.T) {
	f := fatos{
		hoje:       diaDe("2026-03-17"),
		candidatos: pplDeExemplo(),
		ultimoGrupo: map[string]time.Time{
			"Pernas": diaDe("2026-03-09"), "Panturrilha": diaDe("2026-03-09"), "Abdômen": diaDe("2026-03-09"),
			"Costas": diaDe("2026-03-10"), "Bíceps": diaDe("2026-03-10"), "Antebraço": diaDe("2026-03-10"),
			"Peito": diaDe("2026-03-16"), "Ombros": diaDe("2026-03-16"), "Tríceps": diaDe("2026-03-16"),
		},
		ultimoTreino: map[int64]time.Time{3: diaDe("2026-03-09"), 2: diaDe("2026-03-10"), 4: diaDe("2026-03-11"), 1: diaDe("2026-03-16")},
		sessoes: []sessaoRecente{
			{diaDe("2026-03-16"), "Push A"}, {diaDe("2026-03-11"), "Push B"},
			{diaDe("2026-03-10"), "Pull A"}, {diaDe("2026-03-09"), "Legs A"},
		},
		prioridades: map[string]bool{},
	}
	c := f.candidatos[escolher(f)]
	// Legs A e Legs B empatam nos grupos; vence o feito há mais tempo (o B, nunca feito).
	if c.treino.Nome != "Legs B" {
		t.Fatalf("recomendou %s, esperado Legs B", c.treino.Nome)
	}
	m := motivo(f, c)
	if !strings.Contains(m, "Faz 8 dias que você não treina pernas") || !strings.Contains(m, "Ontem foi Push A") {
		t.Fatalf("motivo: %q", m)
	}
}

func TestNaoRecomendaOGrupoDeOntem(t *testing.T) {
	f := fatos{
		hoje:        diaDe("2026-03-17"),
		candidatos:  pplDeExemplo(),
		ultimoGrupo: map[string]time.Time{"Pernas": diaDe("2026-03-16"), "Panturrilha": diaDe("2026-03-16"), "Abdômen": diaDe("2026-03-16")},
		sessoes:     []sessaoRecente{{diaDe("2026-03-16"), "Legs A"}},
		prioridades: map[string]bool{"pernas": true},
	}
	// Pernas é prioridade, mas foi ontem: o desconto da recuperação pesa mais que o bônus.
	if c := f.candidatos[escolher(f)]; c.treino.Nome != "Push A" {
		t.Fatalf("recomendou %s, esperado Push A (primeiro na ordem entre os descansados)", c.treino.Nome)
	}
}

func TestPrioridadeDesempata(t *testing.T) {
	f := fatos{
		hoje:       diaDe("2026-03-17"),
		candidatos: pplDeExemplo(),
		ultimoGrupo: map[string]time.Time{
			"Pernas": diaDe("2026-03-12"), "Panturrilha": diaDe("2026-03-12"), "Abdômen": diaDe("2026-03-12"),
			"Costas": diaDe("2026-03-12"), "Bíceps": diaDe("2026-03-12"), "Antebraço": diaDe("2026-03-12"),
			"Peito": diaDe("2026-03-12"), "Ombros": diaDe("2026-03-12"), "Tríceps": diaDe("2026-03-12"),
		},
		sessoes:     []sessaoRecente{{diaDe("2026-03-12"), "Full"}},
		prioridades: map[string]bool{"antebraco": true},
	}
	c := f.candidatos[escolher(f)]
	if c.treino.Nome != "Pull A" {
		t.Fatalf("recomendou %s, esperado Pull A (tem antebraço, prioridade)", c.treino.Nome)
	}
	if m := motivo(f, c); !strings.Contains(m, "há 5 dias sem treinar") {
		t.Fatalf("depois de 5 dias parado, o motivo avisa: %q", m)
	}
}

func TestSemHistoricoComecaPeloPrimeiro(t *testing.T) {
	f := fatos{hoje: diaDe("2026-03-17"), candidatos: pplDeExemplo(), ultimoGrupo: map[string]time.Time{}, prioridades: map[string]bool{}}
	c := f.candidatos[escolher(f)]
	if c.treino.Nome != "Push A" || motivo(f, c) != "Primeiro treino registrado: comece por este." {
		t.Fatalf("sem histórico: %s, %q", c.treino.Nome, motivo(f, c))
	}
}

// Ponta a ponta com banco: prioridade gravada pela rota muda a recomendação, e o estado
// traz o motivo e os exercícios com a meta antes de o treino começar.
func TestRecomendacaoNoEstado(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	outro := a.usuario("Outra pessoa")
	peito, costas := ptr("Peito"), ptr("Costas")
	supino := a.exercicio(uid, pedidoExercicio{Nome: "Supino de exemplo", Grupo: peito})
	remada := a.exercicio(uid, pedidoExercicio{Nome: "Remada de exemplo", Grupo: costas})
	a.plano(uid, map[string][]int64{"A": {supino}, "B": {remada}}, []string{"A", "B"})

	var e Estado
	a.pedir(uid, "GET", "/treino-atual", nil, &e)
	if e.Recomendacao == nil || e.Recomendacao.Treino.Nome != "A" || len(e.Recomendacao.Exercicios) != 1 {
		t.Fatalf("sem histórico nem prioridade, o primeiro do plano: %+v", e.Recomendacao)
	}

	var r respostaPlanos
	a.pedir(uid, "GET", "/planos", nil, &r)
	plano := itoa(r.Planos[0].ID)
	if st := a.pedir(uid, "PUT", "/planos/"+plano+"/prioridades", map[string]any{"grupos": []string{"costas", "Costas"}}, &r); st != 200 {
		t.Fatalf("prioridades: %d", st)
	}
	if p := r.Planos[0].Prioridades; len(p) != 1 || p[0] != "Costas" {
		t.Fatalf("prioridade gravada com o nome do exercício, sem repetir: %v", p)
	}
	a.pedir(uid, "GET", "/treino-atual", nil, &e)
	if e.Recomendacao.Treino.Nome != "B" || !strings.Contains(e.Recomendacao.Motivo, "Primeiro treino") {
		t.Fatalf("com costas prioritária, o B: %+v", e.Recomendacao)
	}
	if st := a.pedir(uid, "PUT", "/planos/"+plano+"/prioridades", map[string]any{"grupos": []string{"Pernas"}}, nil); st != 400 {
		t.Fatalf("grupo que não existe: %d", st)
	}
	if st := a.pedir(outro, "PUT", "/planos/"+plano+"/prioridades", map[string]any{"grupos": []string{}}, nil); st != 404 {
		t.Fatalf("outra pessoa mudou prioridades: %d", st)
	}
}

// Ciclo: Pull A tem meio ponto a mais (prioridade), mas o Pull B nunca foi feito. Sem a
// margem, o A ganharia sempre e o B nunca apareceria. Ombros (do B) foram há 2 dias: ainda
// descansados, então o B fica perto o bastante para fechar o ciclo.
func TestQuaseEmpateCompletaOCiclo(t *testing.T) {
	cs := pplDeExemplo()
	cs[4].grupos = map[string]int32{"Costas": 10, "Ombros": 6, "Bíceps": 4}
	f := fatos{
		hoje:       diaDe("2026-03-17"),
		candidatos: cs,
		ultimoGrupo: map[string]time.Time{
			"Costas": diaDe("2026-03-10"), "Bíceps": diaDe("2026-03-10"), "Antebraço": diaDe("2026-03-10"),
			"Peito": diaDe("2026-03-15"), "Ombros": diaDe("2026-03-15"), "Tríceps": diaDe("2026-03-15"),
			"Pernas": diaDe("2026-03-16"), "Panturrilha": diaDe("2026-03-16"), "Abdômen": diaDe("2026-03-16"),
		},
		ultimoTreino: map[int64]time.Time{2: diaDe("2026-03-10"), 1: diaDe("2026-03-15"), 3: diaDe("2026-03-16")},
		sessoes:      []sessaoRecente{{diaDe("2026-03-16"), "Legs A"}, {diaDe("2026-03-15"), "Push A"}, {diaDe("2026-03-10"), "Pull A"}},
		prioridades:  map[string]bool{"antebraco": true},
	}
	if nota(f, cs[1]) <= nota(f, cs[4]) {
		t.Fatalf("o cenário precisa do Pull A com nota maior: A=%.2f B=%.2f", nota(f, cs[1]), nota(f, cs[4]))
	}
	c := f.candidatos[escolher(f)]
	if c.treino.Nome != "Pull B" {
		t.Fatalf("recomendou %s, esperado Pull B (nunca feito, quase empatado com o A)", c.treino.Nome)
	}
	if m := motivo(f, c); !strings.HasPrefix(m, "Você ainda não fez o Pull B.") {
		t.Fatalf("motivo: %q", m)
	}

	// Longe do empate, a nota manda: com costas treinadas ontem, nem A nem B.
	f.ultimoGrupo["Costas"] = diaDe("2026-03-16")
	if c := f.candidatos[escolher(f)]; c.treino.Nome == "Pull B" || c.treino.Nome == "Pull A" {
		t.Fatalf("recomendou %s com costas de ontem", c.treino.Nome)
	}
}
