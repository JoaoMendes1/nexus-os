package academia

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"
)

func jogo(dia, tipo string, minutos int, esforco string, marcada bool) atividadeNoDia {
	return atividadeNoDia{dia: diaDe(dia), tipo: tipo, minutos: minutos, esforco: &esforco, marcada: marcada}
}

// Quarta de futebol: as pernas, paradas há mais tempo, deixam de ser o treino de quinta.
func fatosComPernaParada(atividades ...atividadeNoDia) fatos {
	cs := pplDeExemplo()
	return fatos{
		hoje: diaDe("2026-03-19"), candidatos: cs,
		ultimoGrupo: map[string]time.Time{
			"Costas": diaDe("2026-03-16"), "Bíceps": diaDe("2026-03-16"), "Antebraço": diaDe("2026-03-16"), "Ombros": diaDe("2026-03-17"),
			"Peito": diaDe("2026-03-17"), "Tríceps": diaDe("2026-03-17"),
			"Pernas": diaDe("2026-03-11"), "Panturrilha": diaDe("2026-03-11"), "Abdômen": diaDe("2026-03-11"),
		},
		ultimoTreino: map[int64]time.Time{},
		sessoes:      []sessaoRecente{{diaDe("2026-03-17"), "Push A"}},
		cansacos:     montarCansacos(gruposDosCandidatos(cs), atividades),
	}
}

func TestEsporteMudaOTreinoDoDiaSeguinte(t *testing.T) {
	if f := fatosComPernaParada(); !strings.HasPrefix(f.candidatos[escolher(f)].treino.Nome, "Legs") {
		t.Fatal("sem futebol, é dia de perna")
	}
	f := fatosComPernaParada(jogo("2026-03-18", "futebol", 60, esforcoMedio, false))
	c := f.candidatos[escolher(f)]
	if strings.HasPrefix(c.treino.Nome, "Legs") {
		t.Fatalf("perna no dia seguinte ao futebol: %s", c.treino.Nome)
	}
	if m := motivo(f, c); !strings.HasPrefix(m, "Ontem teve futebol, que cansou") || !strings.Contains(m, "este treino poupa") {
		t.Fatalf("motivo: %q", m)
	}
	f.hoje = diaDe("2026-03-23")
	if c := f.candidatos[escolher(f)]; !strings.HasPrefix(c.treino.Nome, "Legs") {
		t.Fatalf("passado o cansaço, a perna volta: %s", c.treino.Nome)
	}

	// Jogo marcado para amanhã: a perna espera; natação não mexe com ela.
	if f := fatosComPernaParada(jogo("2026-03-20", "futebol", 90, esforcoForte, true)); cansacoDe(f, "Pernas") == nil || !cansacoDe(f, "Pernas").vespera {
		t.Fatal("véspera de jogo poupa a perna")
	}
	if f := fatosComPernaParada(jogo("2026-03-18", "natacao", 60, esforcoForte, false)); !strings.HasPrefix(f.candidatos[escolher(f)].treino.Nome, "Legs") {
		t.Fatal("natação cansa ombro e costas, não perna")
	}
}

func TestDiasCansado(t *testing.T) {
	for _, c := range []struct {
		tipo    string
		minutos int
		esforco string
		volta   bool
		quer    int
	}{
		{"futebol", 20, esforcoMedio, true, 0}, // pouco demais para pesar
		{"futebol", 60, esforcoLeve, false, 1},
		{"futebol", 60, esforcoMedio, false, 2},
		{"futebol", 60, esforcoMedio, true, 3},
		{"futebol", 90, esforcoForte, true, 3}, // nunca passa de três
		{"bicicleta", 60, esforcoMedio, true, 0},
		{"bicicleta", 60, esforcoForte, true, 1}, // sem impacto, a volta não pesa mais
		{"caminhada", 90, esforcoLeve, false, 0},
		{"outro", 90, esforcoForte, false, 0}, // sem saber o músculo, não chuta
	} {
		if got := diasCansado(c.tipo, c.minutos, &c.esforco, c.volta, "Pernas"); got != c.quer {
			t.Errorf("%+v: %d dias", c, got)
		}
	}
	antigo := "futebol · com os amigos"
	if tipoEfetivo("outro", &antigo) != "futebol" {
		t.Error("futebol escrito à mão em registro antigo ainda é futebol")
	}
}

func TestProntidao(t *testing.T) {
	treinoEJogo := []string{"treino", "Futebol"}
	for nome, c := range map[string]struct {
		e    entradaDaProntidao
		quer string
	}{
		"dia comum":                    {entradaDaProntidao{carga: 300}, nivelNormal},
		"só dormiu mal":                {entradaDaProntidao{checkin: &Checkin{1, 2}}, nivelNormal},
		"dormiu mal e sem disposição":  {entradaDaProntidao{checkin: &Checkin{1, 1}}, nivelLeve},
		"treino e jogo":                {entradaDaProntidao{carga: 700, nomes: treinoEJogo}, nivelLeve},
		"treino e jogo, mas bem":       {entradaDaProntidao{carga: 700, nomes: treinoEJogo, checkin: &Checkin{3, 3}}, nivelNormal},
		"dia muito puxado, com folga":  {entradaDaProntidao{carga: 1000, nomes: treinoEJogo, folgaPossivel: true}, nivelDescansar},
		"dia muito puxado, sem folga":  {entradaDaProntidao{carga: 1000, nomes: treinoEJogo}, nivelLeve},
		"muito puxado e noite ruim":    {entradaDaProntidao{carga: 1000, nomes: treinoEJogo, checkin: &Checkin{1, 2}}, nivelDescansar},
		"músculos do treino cansados":  {entradaDaProntidao{parteCansada: 0.8}, nivelLeve},
		"seis dias seguidos, sem mais": {entradaDaProntidao{seguidos: 6}, nivelNormal},
	} {
		p := avaliarProntidao(c.e)
		if p.Nivel != c.quer || (p.Nivel != nivelNormal) != (p.Porque != "") {
			t.Errorf("%s: %+v", nome, p)
		}
	}
	if p := avaliarProntidao(entradaDaProntidao{carga: 700, nomes: treinoEJogo, amanha: true}); !strings.HasPrefix(p.Porque, "Hoje foi puxado (treino e futebol).") {
		t.Errorf("a frase de amanhã fala de hoje: %q", p.Porque)
	}
	for series, quer := range map[int32]int32{1: 1, 2: 2, 3: 2, 4: 3, 5: 4, 6: 4} {
		if got := seriesLeves(series); got != quer {
			t.Errorf("%d séries viram %d", series, got)
		}
	}
}

// Ponta a ponta: esporte, noite ruim, treino leve, esporte marcado e confirmado.
func TestCorpoDoDiaComBanco(t *testing.T) {
	a := novoAmbiente(t)
	uid, outro := a.usuario("Teste"), a.usuario("Outra pessoa")
	agacha := a.exercicio(uid, pedidoExercicio{Nome: "Agachamento de exemplo", Grupo: ptr("Pernas")})
	supino := a.exercicio(uid, pedidoExercicio{Nome: "Supino de exemplo", Grupo: ptr("Peito")})
	a.plano(uid, map[string][]int64{"Pernas": {agacha}, "Peito": {supino}}, []string{"Pernas", "Peito"})
	hoje := diaLocal(time.Now(), a.motor.Fuso())
	ontem := hoje.AddDate(0, 0, -1).Format(formatoData)

	var c Cardio
	if st := a.pedir(uid, "POST", "/cardio", map[string]any{"data": ontem, "tipo": "pelada", "minutos": 90, "esforco": "forte"}, &c); st != 201 || c.Tipo != "futebol" || *c.Esforco != "forte" || c.Kcal != nil {
		t.Fatalf("futebol: %d %+v", st, c)
	}
	if st := a.pedir(uid, "POST", "/cardio", map[string]any{"data": ontem, "tipo": "futebol", "minutos": 90, "esforco": "absurdo"}, nil); st != 400 {
		t.Fatalf("esforço inválido: %d", st)
	}
	var e Estado
	a.pedir(uid, "GET", "/treino-atual", nil, &e)
	if e.Recomendacao.Treino.Nome != "Peito" || e.Recomendacao.Prontidao.Nivel != nivelLeve {
		t.Fatalf("depois do futebol, peito e leve: %+v", e.Recomendacao)
	}

	if st := a.pedir(uid, "PUT", "/checkin", map[string]any{"sono": 0, "disposicao": 2}, nil); st != 400 {
		t.Fatalf("sono fora da escala: %d", st)
	}
	var tr Treinador
	if st := a.pedir(uid, "PUT", "/checkin", map[string]any{"sono": 1, "disposicao": 1}, &tr); st != 200 || tr.Hoje.Nivel != nivelDescansar || tr.Checkin == nil {
		t.Fatalf("noite ruim: %d %+v", st, tr)
	}

	// A versão leve grava a própria meta: três séries do plano viram duas.
	a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": e.Recomendacao.Treino.ID, "leve": true}, &e)
	if ex := e.Sessao.Exercicios[0]; !ex.Leve || ex.Alvo.Series != seriesLeves(3) {
		t.Fatalf("treino leve: %+v %+v", ex, ex.Alvo)
	}
	a.pedir(uid, "DELETE", "/sessoes/"+itoa(e.Sessao.ID), nil, nil)

	// Esporte de toda semana, no dia da semana de ontem, e um de hoje.
	semanal := int(hoje.AddDate(0, 0, -1).Weekday())
	if semanal == 0 {
		semanal = 7
	}
	for _, p := range []map[string]any{
		{"tipo": "volei", "minutos": 60},
		{"tipo": "volei", "minutos": 60, "dia_da_semana": 3, "data": hoje.Format(formatoData)},
		{"tipo": "volei", "minutos": 60, "data": ontem},
		{"tipo": "xadrez", "minutos": 60, "dia_da_semana": 3},
	} {
		if st := a.pedir(uid, "POST", "/atividades-marcadas", p, nil); st != 400 {
			t.Fatalf("%v: %d", p, st)
		}
	}
	if st := a.pedir(uid, "POST", "/atividades-marcadas", map[string]any{"tipo": "volei", "minutos": 60, "dia_da_semana": semanal}, &tr); st != 200 || len(tr.Marcadas) != 1 || len(tr.Confirmar) != 0 {
		t.Fatalf("marcado hoje não pergunta de ontem: %d %+v", st, tr)
	}
	id := tr.Marcadas[0].ID
	if _, err := a.pool.Exec(context.Background(), "UPDATE planned_activities SET created_at = now() - interval '9 days'"); err != nil {
		t.Fatal(err)
	}
	a.pedir(uid, "GET", "/treinador", nil, &tr)
	if len(tr.Confirmar) != 1 || tr.Confirmar[0].Dia != ontem {
		t.Fatalf("pergunta sobre ontem: %+v", tr.Confirmar)
	}
	if st := a.pedir(outro, "POST", "/atividades-marcadas/"+itoa(id)+"/resposta", map[string]any{"dia": ontem, "fez": true}, nil); st != 404 {
		t.Fatalf("outra pessoa: %d", st)
	}
	if st := a.pedir(uid, "POST", "/atividades-marcadas/"+itoa(id)+"/resposta", map[string]any{"dia": ontem, "fez": false}, &tr); st != 200 || len(tr.Confirmar) != 0 || len(tr.Marcadas) != 1 {
		t.Fatalf("não aconteceu: %d %+v", st, tr)
	}
	if st := a.pedir(outro, "DELETE", "/atividades-marcadas/"+itoa(id), nil, nil); st != 404 {
		t.Fatalf("outra pessoa não apaga: %d", st)
	}
	if st := a.pedir(uid, "DELETE", "/atividades-marcadas/"+itoa(id), nil, &tr); st != 200 || len(tr.Marcadas) != 0 {
		t.Fatalf("desmarcar: %d", st)
	}
}

func TestLesaoTiraARegiaoEVoltaAosPoucos(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	agacha := a.exercicio(uid, pedidoExercicio{Nome: "Agachamento de exemplo", Grupo: ptr("Pernas")})
	remada := a.exercicio(uid, pedidoExercicio{Nome: "Remada curvada de exemplo", Grupo: ptr("Costas")})
	puxada := a.exercicio(uid, pedidoExercicio{Nome: "Puxada de exemplo", Grupo: ptr("Costas")})
	a.plano(uid, map[string][]int64{"Único": {agacha, remada, puxada}}, []string{"Único"})
	hoje := diaLocal(time.Now(), a.motor.Fuso())

	pausar := func(corpo map[string]any) (tr Treinador) {
		t.Helper()
		if st := a.pedir(uid, "PUT", "/treinador/pausas", corpo, &tr); st != 200 || len(tr.Pausas) != 1 {
			t.Fatalf("%v: %d %+v", corpo, st, tr.Pausas)
		}
		return tr
	}
	if st := a.pedir(uid, "PUT", "/treinador/pausas", map[string]any{"grupo": "lombar", "tipo": "grave"}, nil); st != 400 {
		t.Fatalf("tipo desconhecido: %d", st)
	}
	tr := pausar(map[string]any{"grupo": "lombar", "tipo": "lesao_leve"})
	if tr.Pausas[0].Ate != hoje.AddDate(0, 0, 6).Format(formatoData) || tr.Pausas[0].Voltando {
		t.Fatalf("lesão leve: %+v", tr.Pausas[0])
	}
	var e Estado
	a.pedir(uid, "GET", "/treino-atual", nil, &e)
	if len(e.Recomendacao.Exercicios) != 1 || e.Recomendacao.Exercicios[0].Exercicio.ID != puxada || !slices.Contains(e.Recomendacao.Cortados, "Remada curvada de exemplo") {
		t.Fatalf("a lombar tira agachamento e remada curvada, o resto fica: %+v", e.Recomendacao)
	}

	// Sentiu melhora: volta com menos séries, não de uma vez.
	if st := a.pedir(uid, "POST", "/treinador/retomar", map[string]any{"grupo": "Lombar"}, &tr); st != 200 || len(tr.Pausas) != 1 || !tr.Pausas[0].Voltando {
		t.Fatalf("volta aos poucos: %d %+v", st, tr.Pausas)
	}
	a.pedir(uid, "GET", "/treino-atual", nil, &e)
	if it := e.Recomendacao.Exercicios; len(it) != 3 || !it[0].SegurarCarga || it[0].Alvo.Series != 2 || it[2].SegurarCarga || it[2].Alvo.Series != 3 {
		t.Fatalf("aliviados só os da lombar: %+v", it)
	}
	if st := a.pedir(uid, "POST", "/treinador/retomar", map[string]any{"grupo": "Lombar"}, &tr); st != 200 || len(tr.Pausas) != 0 {
		t.Fatalf("de novo, volta tudo: %d %+v", st, tr.Pausas)
	}

	tr = pausar(map[string]any{"grupo": "Joelho", "tipo": "lesao_leve", "alerta": true})
	if !tr.Pausas[0].Alerta || !strings.Contains(tr.Pausas[0].Conselho, "procure atendimento") {
		t.Fatalf("sinal de alerta: %+v", tr.Pausas[0])
	}
}
