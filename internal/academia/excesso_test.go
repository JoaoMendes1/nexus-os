package academia

import (
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
)

// Dados inventados: um dia de empurrar com tríceps demais.
func naConta(nome, grupo string, series int) itemNaConta {
	return itemNaConta{nome: nome, uso: usoDe(nome, &grupo, nil), series: series}
}

func diaDeEmpurrar() []itemNaConta {
	return []itemNaConta{
		naConta("Desenvolvimento", "Ombros", 4), naConta("Supino reto", "Peito", 4), naConta("Crucifixo", "Peito", 2),
		naConta("Tríceps corda", "Tríceps", 3), naConta("Tríceps francês", "Tríceps", 3), naConta("Tríceps coice", "Tríceps", 2),
	}
}

func TestUsoDoExercicio(t *testing.T) {
	for _, c := range []struct{ nome, grupo, principal, ajuda string }{
		{"Supino inclinado com halteres", "Peito", peito, triceps},
		{"Remada curvada", "Costas", costasMeio, biceps},
		{"Dorsal voador", "Costas", ombroTras, costasMeio},
		{"Puxada frente", "Costas", dorsais, biceps},
		{"Mesa flexora", "Pernas", posterior, ""},
		{"Agachamento no Smith", "Quadríceps", quadriceps, gluteos},
		{"Elevação lateral no cabo", "Ombros", ombroLado, ""},
		{"Rosca de punho inversa", "Antebraço", antebraco, ""},
		{"Aparelho novo", "Pernas", "", ""}, // grupo largo e nome desconhecido: fora da conta
		{"Aparelho novo", "Peito", peito, ""},
	} {
		u := usoDe(c.nome, &c.grupo, nil)
		if u.principal != c.principal || (c.ajuda != "" && u.pesos[c.ajuda] != pesoDeAjuda) {
			t.Errorf("%s: %+v", c.nome, u)
		}
	}
	grupo := "Peito"
	if u := usoDe("Crucifixo", &grupo, []string{"Bíceps"}); u.pesos[biceps] != pesoDeAjuda {
		t.Errorf("secundário cadastrado: %+v", u)
	}
	if u := usoDe("Qualquer", nil, nil); len(u.pesos) != 0 {
		t.Errorf("sem grupo: %+v", u)
	}
}

func TestEnxugarTiraOQueRepete(t *testing.T) {
	cortes, excessos := enxugar(diaDeEmpurrar(), nil)
	c, ok := cortes[5]
	if len(cortes) != 1 || !ok || len(excessos) != 0 {
		t.Fatalf("cortes: %+v %+v", cortes, excessos)
	}
	for _, trecho := range []string{"12 séries de tríceps", "metade das 8 de Desenvolvimento e Supino reto", "repete o movimento de Tríceps corda"} {
		if !strings.Contains(c.Porque, trecho) {
			t.Errorf("faltou %q em %q", trecho, c.Porque)
		}
	}

	// No limite exato, nada sai.
	itens := diaDeEmpurrar()
	itens[5].series = 1
	if cortes, excessos = enxugar(itens, nil); len(cortes)+len(excessos) != 0 {
		t.Errorf("no limite: %+v %+v", cortes, excessos)
	}
	// O que repete sai antes do último da lista.
	itens = diaDeEmpurrar()
	itens[4], itens[5] = itens[5], itens[4]
	if cortes, _ = enxugar(itens, nil); cortes[4].Musculo != triceps {
		t.Errorf("ordem: %+v", cortes)
	}
}

func TestEnxugarSoAvisaQuandoNaoDeveTirar(t *testing.T) {
	soAviso := func(nome string, mudar func([]itemNaConta), trecho string) {
		t.Helper()
		itens := diaDeEmpurrar()
		mudar(itens)
		cortes, excessos := enxugar(itens, nil)
		if len(cortes) != 0 || len(excessos) != 1 || !strings.Contains(excessos[0].Texto, trecho) {
			t.Errorf("%s: %+v %+v", nome, cortes, excessos)
		}
	}
	soAviso("prioridade", func(l []itemNaConta) { l[3].prioridade, l[4].prioridade, l[5].prioridade = true, true, true }, "É prioridade sua")
	soAviso("mantido", func(l []itemNaConta) { l[5].mantido = true }, "Você preferiu fazer Tríceps coice")
	soAviso("já começados", func(l []itemNaConta) { l[3].fixo, l[4].fixo, l[5].fixo = true, true, true }, "pode parar antes")
	// Tirar levaria o músculo muito abaixo do limite.
	soAviso("corte grande demais", func(l []itemNaConta) {
		l[3].series, l[4].series, l[5].series = 5, 5, 0
		l[0].series, l[1].series = 2, 2
	}, "12 séries")
}

func TestEnxugarPelaSemana(t *testing.T) {
	cortes, _ := enxugar(diaDeEmpurrar(), map[string]float64{triceps: 22})
	if c := cortes[5]; !strings.Contains(c.Porque, "Esta semana já teve 22 séries de tríceps") {
		t.Fatalf("semana cheia: %+v", cortes)
	}
	// Mesmo com a semana estourada, o dia não fica sem o músculo.
	cortes, _ = enxugar(diaDeEmpurrar(), map[string]float64{triceps: 60})
	if len(cortes) >= 3 {
		t.Fatalf("cortou tudo: %+v", cortes)
	}
}

func TestExcessosDaSemana(t *testing.T) {
	segunda := diaDe("2026-03-16")
	var linhas []db.SeriesValidasNoPeriodoRow
	somar := func(dia time.Time, n int) {
		for range n {
			linhas = append(linhas, db.SeriesValidasNoPeriodoRow{StartedAt: pgtype.Timestamptz{Time: dia, Valid: true}, Grupo: "Bíceps", Exercicio: "Rosca direta"})
		}
	}
	somar(segunda.AddDate(0, 0, -1), 20) // semana passada não conta
	somar(segunda, 11)
	if l := excessosDaSemana(linhas, segunda, segunda.Location()); len(l) != 0 {
		t.Fatalf("no limite: %+v", l)
	}
	somar(segunda, 1)
	if l := excessosDaSemana(linhas, segunda, segunda.Location()); len(l) != 1 || !strings.Contains(l[0].Texto, "12 séries num dia só (segunda") {
		t.Fatalf("dia: %+v", l)
	}
	somar(segunda.AddDate(0, 0, 2), 10)
	somar(segunda.AddDate(0, 0, 4), 10)
	if l := excessosDaSemana(linhas, segunda, segunda.Location()); len(l) != 1 || l[0].Limite != limiteNaSemana {
		t.Fatalf("semana: %+v", l)
	}
}

// O caminho inteiro: sai antes de começar, não vira falta, e "quero fazer" é lembrado.
func TestExcessoNoTreinoDoDia(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	criar := func(nome, grupo string) int64 {
		return a.exercicio(uid, pedidoExercicio{Nome: nome, Grupo: &grupo})
	}
	// Três séries cada: 9 de tríceps e 4,5 dos três que ajudam.
	ids := a.plano(uid, map[string][]int64{"Push": {
		criar("Desenvolvimento", "Ombros"), criar("Supino reto", "Peito"), criar("Supino inclinado", "Peito"),
		criar("Tríceps corda", "Tríceps"), criar("Tríceps francês", "Tríceps"), criar("Tríceps coice", "Tríceps"),
	}}, []string{"Push"})

	var e Estado
	a.pedir(uid, "GET", "/treino-atual", nil, &e)
	if r := e.Recomendacao; r.Exercicios[5].Tirar == nil || r.Exercicios[3].Tirar != nil {
		t.Fatalf("recomendação: %+v", r.Exercicios[5])
	}
	comecar := func(corpo map[string]any) (string, []ExercicioDaSessao) {
		t.Helper()
		corpo["treino_id"] = ids["Push"]
		e = Estado{}
		if st := a.pedir(uid, "POST", "/sessoes", corpo, &e); st != 201 {
			t.Fatalf("começar: %d", st)
		}
		return "/sessoes/" + itoa(e.Sessao.ID), e.Sessao.Exercicios
	}

	// Leve: com menos séries não há excesso.
	if _, l := comecar(map[string]any{"leve": true}); l[5].Pulado != nil {
		t.Fatalf("leve: %+v", l[5])
	}
	// Mesmo assim: fica, e o app não insiste.
	if _, l := comecar(map[string]any{"sem_enxugar": true}); l[5].Pulado != nil || l[5].Tirar != nil || l[4].Excesso != nil {
		t.Fatalf("mesmo assim: %+v", l[5])
	}
	base, l := comecar(map[string]any{})
	if !l[5].Tirado || l[5].Pulado == nil || l[4].Tirar != nil {
		t.Fatalf("tirado: %+v", l[5])
	}
	// "Vou fazer" traz de volta, sem nova sugestão.
	coice := base + "/exercicios/" + itoa(l[5].ID)
	e = Estado{}
	a.pedir(uid, "DELETE", coice+"/pulo", nil, &e)
	if x := e.Sessao.Exercicios[5]; x.Tirado || x.Pulado != nil || x.Tirar != nil {
		t.Fatalf("de volta: %+v", x)
	}
	if st := a.pedir(uid, "PUT", coice+"/excesso", map[string]any{"tirar": true}, nil); st != 409 {
		t.Fatalf("sem sugestão: %d", st)
	}

	base, l = comecar(map[string]any{})
	for _, it := range l[:5] {
		for range 3 {
			a.pedir(uid, "POST", base+"/series", pedidoSerie{SessaoExercicioID: it.ID, CargaKg: f(20), Reps: n(10)}, nil)
		}
	}
	e = Estado{}
	a.pedir(uid, "POST", base+"/concluir", map[string]any{}, &e)
	if e.Reposicao != nil {
		t.Fatalf("tirado não é falta: %+v", e.Reposicao)
	}
	if e.Concluido == nil {
		t.Fatal("sem conclusão")
	}
	var completo bool
	if err := a.pool.QueryRow(t.Context(), "SELECT (payload->>'completo')::bool FROM events WHERE type = 'workout.session_finished'").Scan(&completo); err != nil || !completo {
		t.Fatalf("treino completo: %v %v", completo, err)
	}

	// Quem preferiu fazer da última vez não é contrariado: fica só o aviso.
	if _, err := a.pool.Exec(t.Context(), "UPDATE session_exercises SET trim_choice = 'mantido' WHERE trim_choice = 'tirado'"); err != nil {
		t.Fatal(err)
	}
	e = Estado{}
	a.pedir(uid, "GET", "/treino-atual", nil, &e)
	if r := e.Recomendacao; r.Exercicios[5].Tirar != nil || len(r.Excessos) != 1 || !strings.Contains(r.Excessos[0].Texto, "Você preferiu fazer Tríceps coice") {
		t.Fatalf("lembrar a escolha: %+v", r.Excessos)
	}
}

// Com o treino aberto o app só sugere, e aceitar ou recusar fica gravado.
func TestExcessoComTreinoAberto(t *testing.T) {
	a := novoAmbiente(t)
	uid, outro := a.usuario("Teste"), a.usuario("Outra")
	criar := func(nome, grupo string) int64 {
		return a.exercicio(uid, pedidoExercicio{Nome: nome, Grupo: &grupo})
	}
	supino := criar("Supino reto", "Peito")
	ids := a.plano(uid, map[string][]int64{"Push": {
		criar("Desenvolvimento", "Ombros"), criar("Tríceps corda", "Tríceps"), criar("Tríceps francês", "Tríceps"), criar("Tríceps coice", "Tríceps"),
	}}, []string{"Push"})
	var e Estado
	a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": ids["Push"]}, &e)
	if e.Sessao.Exercicios[3].Pulado != nil {
		t.Fatal("ainda não havia excesso")
	}
	base := "/sessoes/" + itoa(e.Sessao.ID)
	a.pedir(uid, "POST", base+"/exercicios", map[string]any{"exercicio_id": supino}, &e)
	for range 4 {
		a.pedir(uid, "POST", base+"/series", pedidoSerie{SessaoExercicioID: e.Sessao.Exercicios[4].ID, CargaKg: f(40), Reps: n(10)}, nil)
	}
	e = Estado{}
	a.pedir(uid, "GET", "/treino-atual", nil, &e)
	coice := e.Sessao.Exercicios[3]
	if coice.Tirar == nil || coice.Pulado != nil {
		t.Fatalf("sugestão: %+v", coice)
	}
	caminho := base + "/exercicios/" + itoa(coice.ID) + "/excesso"
	if st := a.pedir(outro, "PUT", caminho, map[string]any{"tirar": true}, nil); st != 404 {
		t.Fatalf("outra pessoa: %d", st)
	}
	e = Estado{}
	a.pedir(uid, "PUT", caminho, map[string]any{"tirar": true}, &e)
	if x := e.Sessao.Exercicios[3]; !x.Tirado || x.Tirar != nil {
		t.Fatalf("aceitou: %+v", x)
	}
}
