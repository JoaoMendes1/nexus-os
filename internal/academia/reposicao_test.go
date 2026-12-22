package academia

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Dados inventados: um plano de costas, peito e pernas, com a segunda-feira parada no meio.
func semanaIncompleta() entradaDaReposicao {
	push := map[string]int32{"Peito": 10, "Tríceps": 8}
	pull := map[string]int32{"Costas": 10, "Bíceps": 3, "Antebraço": 3}
	legs := map[string]int32{"Pernas": 13, "Abdômen": 5}
	dia := func(data, nome string, id int64, g map[string]int32, ex ...int64) treinoPorVir {
		t := treinoPorVir{data: diaDe(data), treino: TreinoDoPlano{ID: id, Nome: nome}, grupos: g, exercicios: map[int64]bool{}}
		for _, x := range ex {
			t.exercicios[x] = true
		}
		return t
	}
	falta := func(id int64, nome, grupo string) ExercicioFaltando {
		return ExercicioFaltando{ExercicioID: id, Nome: nome, Grupo: grupo, Treino: "Pull A", Data: "2026-03-16", Pedidas: 3, Faltam: 3, treinoID: 2}
	}
	return entradaDaReposicao{
		faltas: []ExercicioFaltando{
			falta(1, "Voador invertido", "Costas"), falta(2, "Rosca martelo", "Bíceps"),
			falta(3, "Rosca inversa", "Antebraço"), falta(4, "Rosca de punho", "Antebraço"), falta(5, "Remada abdominal", "Abdômen"),
		},
		volume: map[string]VolumeDoGrupo{
			"Costas": {Series: 10, PrevistoNoPlano: 19}, "Bíceps": {Series: 3, PrevistoNoPlano: 8},
			"Antebraço": {Series: 0, PrevistoNoPlano: 8, Prioridade: true}, "Abdômen": {Series: 0, PrevistoNoPlano: 10},
		},
		treinado: map[string]map[string]bool{"Costas": {"2026-03-16": true}, "Bíceps": {"2026-03-16": true}},
		porVir: []treinoPorVir{
			dia("2026-03-17", "Push B", 4, push), dia("2026-03-18", "Legs A", 3, legs),
			dia("2026-03-19", "Pull B", 5, pull, 6), dia("2026-03-20", "Legs B", 6, legs),
		},
		pausado: func(_, _ string) bool { return false },
	}
}

func destinos(r *Reposicao) string {
	var s []string
	for _, f := range r.Exercicios {
		d := f.Destino
		if f.Em != nil {
			d += " " + f.Em.Treino + " " + itoa(int64(f.Em.Series))
		}
		s = append(s, d)
	}
	return strings.Join(s, ", ")
}

func TestReporSoOQueFazFalta(t *testing.T) {
	r := planejarReposicao(semanaIncompleta())
	// Costas e abdômen já fecham; o antebraço é prioridade e fica com as vagas, primeiro no dia
	// que já o treina; o bíceps encostaria em outro dia de bíceps.
	if got := destinos(r); got != "coberto, passar, repor Pull B 3, repor Push B 2, coberto" {
		t.Fatalf("destinos: %s", got)
	}
	if r.Frase != "2 voltam nesta semana, em poucas séries. Os outros 3 podem passar. Não troque nem dobre nenhum treino." {
		t.Fatalf("frase: %q", r.Frase)
	}
	for i, trecho := range []string{"20 séries de costas, e a meta é 19", "6 de 8 séries de bíceps", "3 de 8 séries de antebraço. É prioridade sua.", "antebraço", "10 séries de abdômen"} {
		if !strings.Contains(r.Exercicios[i].Porque, trecho) {
			t.Fatalf("porquê de %s: %q", r.Exercicios[i].Nome, r.Exercicios[i].Porque)
		}
	}
}

func TestReporRespeitaDescansoDorEFimDaSemana(t *testing.T) {
	// Antebraço treinado na véspera: a terça deixa de servir.
	e := semanaIncompleta()
	e.treinado["Antebraço"] = map[string]bool{"2026-03-16": true}
	if got := destinos(planejarReposicao(e)); got != "coberto, passar, repor Pull B 3, passar, coberto" {
		t.Fatalf("véspera: %s", got)
	}
	// O exercício que já está no Pull B não entra duas vezes nele.
	e = semanaIncompleta()
	e.porVir[2].exercicios[3] = true
	if got := destinos(planejarReposicao(e)); got != "coberto, passar, repor Push B 3, repor Pull B 2, coberto" {
		t.Fatalf("repetido: %s", got)
	}
	// Treino que já está no teto do grupo não recebe mais séries dele.
	e = semanaIncompleta()
	e.porVir[2].grupos = map[string]int32{"Costas": 10, "Antebraço": 7}
	e.volume["Antebraço"] = VolumeDoGrupo{PrevistoNoPlano: 12}
	if got := destinos(planejarReposicao(e)); strings.Contains(got, "Pull B") {
		t.Fatalf("teto: %s", got)
	}
	e = semanaIncompleta()
	e.faltas[2].motivo = "Dor no punho"
	e.faltas[3].motivo = "Computador tocou"
	e.pausado = func(_, g string) bool { return g == "Bíceps" }
	if got := destinos(planejarReposicao(e)); got != "coberto, dor, dor, repor Pull B 3, coberto" {
		t.Fatalf("dor: %s", got)
	}
	// Sem mais treino na semana, nada é reposto e nada vira dívida.
	e = semanaIncompleta()
	e.porVir = nil
	r := planejarReposicao(e)
	if got := destinos(r); got != "passar, passar, passar, passar, passar" || !strings.HasPrefix(r.Frase, "Siga o plano") {
		t.Fatalf("fim da semana: %s %q", got, r.Frase)
	}
	e.faltas = nil
	if planejarReposicao(e) != nil {
		t.Fatal("sem falta não há reposição")
	}
}

// O caminho inteiro no banco: treino parado no meio ontem, reposição entrando no treino de hoje.
func TestReposicaoEntraNoTreinoDeHoje(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	criar := func(nome, grupo string) int64 {
		return a.exercicio(uid, pedidoExercicio{Nome: nome, Grupo: &grupo})
	}
	remada, rosca, supino, triceps := criar("Remada de teste", "Costas"), criar("Rosca de teste", "Bíceps"), criar("Supino de teste", "Peito"), criar("Tríceps de teste", "Tríceps")
	ids := a.plano(uid, map[string][]int64{"Pull": {remada, rosca}, "Push": {supino, triceps}}, []string{"Pull", "Push"})
	ctx := context.Background()

	var e Estado
	a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": ids["Pull"]}, &e)
	for range 3 {
		a.pedir(uid, "POST", "/sessoes/"+itoa(e.Sessao.ID)+"/series", pedidoSerie{SessaoExercicioID: e.Sessao.Exercicios[0].ID, CargaKg: f(40), Reps: n(10)}, nil)
	}
	sessao := e.Sessao.ID
	a.pedir(uid, "POST", "/sessoes/"+itoa(sessao)+"/concluir", map[string]any{}, &e)
	if e.Reposicao == nil || len(e.Reposicao.Exercicios) != 1 || e.Reposicao.Exercicios[0].Nome != "Rosca de teste" || e.Reposicao.Exercicios[0].Faltam != 3 {
		t.Fatalf("a conclusão diz o que faltou: %+v", e.Reposicao)
	}
	ag, err := a.servico.AgendaDoMes(ctx, uid, "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range ag.Dias {
		if d.Hoje && (len(d.Treinos[0].Pulados) != 1 || d.Treinos[0].Pulados[0].Motivo != "") {
			t.Fatalf("agenda: %+v", d.Treinos[0])
		}
	}

	// Numa quarta-feira fixa, com o treino na segunda: a conta não pode depender do dia do teste.
	fuso := a.motor.Fuso()
	quarta := time.Date(2026, 3, 18, 12, 0, 0, 0, fuso)
	if _, err := a.pool.Exec(ctx, "UPDATE workout_sessions SET started_at = $1, finished_at = $1 WHERE id = $2", quarta.AddDate(0, 0, -2), sessao); err != nil {
		t.Fatal(err)
	}
	r, err := a.servico.Repor(ctx, uid, quarta)
	if err != nil {
		t.Fatal(err)
	}
	x := r.Exercicios[0]
	if x.Destino != destinoRepor || x.Em == nil || x.Data != "2026-03-16" {
		t.Fatalf("reposição: %+v", x)
	}
	dia, _ := time.ParseInLocation(formatoData, x.Em.Data, fuso)
	item, err := a.servico.itemParaRepor(ctx, uid, r, x.Em.treinoID, dia.Add(12*time.Hour))
	if err != nil || item == nil || item.Exercicio.ID != rosca || int(item.Alvo.Series) != x.Em.Series || item.Repor.Treino != "Pull" {
		t.Fatalf("item: %+v %v", item, err)
	}
	if outro, _ := a.servico.itemParaRepor(ctx, uid, r, x.Em.treinoID, dia.AddDate(0, 0, -1)); outro != nil {
		t.Fatal("reposição só entra no dia dela")
	}
}

// O exercício reposto, e o que sobra depois de um corte, mantêm a meta do plano.
func TestMetaNaoDependeDaPosicao(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	x, y, z := a.exercicio(uid, pedidoExercicio{Nome: "X"}), a.exercicio(uid, pedidoExercicio{Nome: "Y"}), a.exercicio(uid, pedidoExercicio{Nome: "Z"})
	ids := a.plano(uid, map[string][]int64{"A": {x, y}, "B": {z}}, []string{"A", "B"})
	var e Estado
	a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": ids["A"]}, &e)
	ctx := context.Background()
	if _, err := a.pool.Exec(ctx, "DELETE FROM session_exercises WHERE id = $1", e.Sessao.Exercicios[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := a.pool.Exec(ctx, "UPDATE session_exercises SET position = 1 WHERE id = $1", e.Sessao.Exercicios[1].ID); err != nil {
		t.Fatal(err)
	}
	for _, ex := range []struct {
		id    int64
		repor any
	}{{z, 2}, {z, nil}} {
		if _, err := a.pool.Exec(ctx, `INSERT INTO session_exercises (user_id, session_id, exercise_id, position, makeup_sets)
			SELECT $1, $2, $3, max(position) + 1, $4 FROM session_exercises WHERE session_id = $2`, uid, e.Sessao.ID, ex.id, ex.repor); err != nil {
			t.Fatal(err)
		}
	}
	a.pedir(uid, "GET", "/treino-atual", nil, &e)
	it := e.Sessao.Exercicios
	if it[0].Alvo == nil || it[0].Alvo.Series != 3 {
		t.Fatalf("fora da posição do plano: %+v", it[0].Alvo)
	}
	if it[1].Alvo == nil || it[1].Alvo.Series != 2 || it[1].Alvo.RepsMax != 12 || !it[1].Reposicao {
		t.Fatalf("reposto: %+v", it[1])
	}
	if it[2].Alvo != nil {
		t.Fatalf("adicionado na hora não tem meta: %+v", it[2].Alvo)
	}
}

func TestEncaixarNoGrupoOuNoFim(t *testing.T) {
	item := func(nome, grupo string) ItemDoDia { return ItemDoDia{Exercicio: Exercicio{Nome: nome, Grupo: &grupo}} }
	treino := []ItemDoDia{item("a", "Costas"), item("b", "Antebraço"), item("c", "Abdômen")}
	if l := encaixar(treino, item("novo", "Antebraço")); l[2].Exercicio.Nome != "novo" || len(l) != 4 {
		t.Fatalf("junto do grupo: %+v", l)
	}
	if l := encaixar(treino, item("novo", "Bíceps")); l[3].Exercicio.Nome != "novo" {
		t.Fatal("sem o grupo, no fim")
	}
}

// Trocou um exercício na hora e depois o plano adotou o substituto: ele foi feito, não faltou.
func TestSubstitutoAdotadoPeloPlanoNaoFalta(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	antigo, novo := a.exercicio(uid, pedidoExercicio{Nome: "Remada antiga"}), a.exercicio(uid, pedidoExercicio{Nome: "Remada nova"})
	ids := a.plano(uid, map[string][]int64{"A": {antigo}}, []string{"A"})
	var e Estado
	a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": ids["A"]}, &e)
	base := "/sessoes/" + itoa(e.Sessao.ID)
	item := e.Sessao.Exercicios[0].ID
	a.pedir(uid, "POST", base+"/exercicios/"+itoa(item)+"/trocar", map[string]any{"exercicio_id": novo}, nil)
	for range 3 {
		a.pedir(uid, "POST", base+"/series", pedidoSerie{SessaoExercicioID: item, CargaKg: f(40), Reps: n(10)}, nil)
	}
	a.pedir(uid, "POST", base+"/concluir", map[string]any{}, &e)
	if e.Reposicao != nil {
		t.Fatalf("substituto feito: %+v", e.Reposicao)
	}
	if _, err := a.pool.Exec(context.Background(), "UPDATE plan_exercises SET exercise_id = $1 WHERE exercise_id = $2", novo, antigo); err != nil {
		t.Fatal(err)
	}
	if r, err := a.servico.Repor(context.Background(), uid, time.Now()); err != nil || r != nil {
		t.Fatalf("plano com o substituto: %+v %v", r, err)
	}
}
