package academia

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// entradaPPL é um Push/Pull/Legs de seis treinos, com dois exercícios por grupo grande.
func entradaPPL(dias int, datas ...string) entradaDaAdaptacao {
	e := entradaDaAdaptacao{dias: dias, noPlano: 6, porGrupo: map[string]int{}, porExerc: map[int64]int{}}
	e.fatos = fatos{candidatos: pplDeExemplo(), ultimoGrupo: map[string]time.Time{}, prioridades: map[string]bool{}}
	for _, d := range datas {
		e.datas = append(e.datas, diaDe(d))
	}
	e.fatos.hoje = e.datas[0]
	for i, x := range []struct {
		nome, grupo string
		series      int
	}{
		{"Supino", "Peito", 8}, {"Crucifixo", "Peito", 8}, {"Desenvolvimento", "Ombros", 8}, {"Tríceps corda", "Tríceps", 6},
		{"Remada", "Costas", 8}, {"Puxada", "Costas", 8}, {"Rosca direta", "Bíceps", 6},
		{"Agachamento", "Pernas", 8}, {"Leg press", "Pernas", 8}, {"Panturrilha em pé", "Panturrilha", 6}, {"Prancha", "Abdômen", 6},
	} {
		it := ItemDoDia{Exercicio: Exercicio{ID: int64(i + 1), Nome: x.nome, Grupo: textoP(x.grupo)}}
		it.Alvo.Series = 4
		e.exercicios = append(e.exercicios, exercicioDoCiclo{item: it, grupo: x.grupo, series: x.series, posicao: i % 4})
	}
	return e
}

func nomesEDias(treinos []treinoAdaptado) (nomes, dias []string) {
	for _, t := range treinos {
		nomes = append(nomes, t.nome)
		dias = append(dias, t.data.Format(formatoData))
	}
	return
}

func seriesDaSemana(treinos []treinoAdaptado) map[string]int32 {
	soma := map[string]int32{}
	for _, t := range treinos {
		for g, n := range t.grupos {
			soma[g] += n
		}
	}
	return soma
}

// Três treinos em seis dão metade das séries de cada grupo, e nenhum fica de fora.
func TestSemanaDeTresVaiDeCorpoTodo(t *testing.T) {
	treinos := montarTreinosAdaptados(entradaPPL(3, "2026-03-16", "2026-03-18", "2026-03-20"))
	if nomes, _ := nomesEDias(treinos); !slices.Equal(nomes, []string{"Corpo todo A", "Corpo todo B", "Corpo todo C"}) {
		t.Fatalf("nomes: %v", nomes)
	}
	soma := seriesDaSemana(treinos)
	for g, quer := range map[string]int32{"Peito": 8, "Costas": 8, "Pernas": 8, "Ombros": 4, "Tríceps": 3, "Bíceps": 3, "Panturrilha": 3, "Abdômen": 3} {
		if soma[g] != quer {
			t.Errorf("%s: %d séries, quer %d", g, soma[g], quer)
		}
	}
	for _, tr := range treinos {
		vistos := map[int64]bool{}
		for _, it := range tr.itens {
			if vistos[it.Exercicio.ID] {
				t.Errorf("%s repete %s", tr.nome, it.Exercicio.Nome)
			}
			vistos[it.Exercicio.ID] = true
		}
	}
}

func TestSemanaDeQuatroAlternaSuperiorEInferior(t *testing.T) {
	e := entradaPPL(4, "2026-03-16", "2026-03-17", "2026-03-19", "2026-03-21")
	for _, g := range []string{"Peito", "Ombros", "Tríceps", "Costas", "Bíceps"} {
		e.fatos.ultimoGrupo[g] = diaDe("2026-03-14")
	}
	for _, g := range []string{"Pernas", "Panturrilha", "Abdômen"} {
		e.fatos.ultimoGrupo[g] = diaDe("2026-03-10") // paradas há mais tempo: começam
	}
	treinos := montarTreinosAdaptados(e)
	if nomes, _ := nomesEDias(treinos); !slices.Equal(nomes, []string{"Inferior A", "Superior A", "Inferior B", "Superior B"}) {
		t.Fatalf("nomes: %v", nomes)
	}
	for _, tr := range treinos {
		for g := range tr.grupos {
			if deBaixo(g) != strings.HasPrefix(tr.nome, tipoInferior) {
				t.Errorf("%s com %s", tr.nome, g)
			}
		}
	}
}

// O que já foi feito na semana desconta, músculo em pausa não entra e a letra continua.
func TestSemanaAdaptadaOlhaOQueJaFoiFeito(t *testing.T) {
	e := entradaPPL(3, "2026-03-18", "2026-03-20")
	e.feitos = []string{"Corpo todo A"}
	e.porGrupo["Peito"], e.porExerc[1] = 8, 8
	e.porGrupo["Costas"], e.porExerc[5] = 4, 4
	e.fatos.pausas = map[string]time.Time{"pernas": diaDe("2026-04-30")}
	treinos := montarTreinosAdaptados(e)
	if nomes, _ := nomesEDias(treinos); !slices.Equal(nomes, []string{"Corpo todo B", "Corpo todo C"}) {
		t.Fatalf("nomes: %v", nomes)
	}
	soma := seriesDaSemana(treinos)
	if soma["Peito"] != 0 || soma["Pernas"] != 0 || soma["Costas"] != 4 {
		t.Fatalf("séries: %v", soma)
	}
	for _, tr := range treinos {
		for _, it := range tr.itens {
			if it.Exercicio.Nome == "Remada" {
				t.Error("remada já foi feita: a vez é da puxada")
			}
		}
	}
}

// Depois do futebol, as pernas vão para o treino mais longe do jogo.
func TestSemanaAdaptadaAfastaAsPernasDoJogo(t *testing.T) {
	e := entradaPPL(3, "2026-03-16", "2026-03-18", "2026-03-20")
	e.fatos.cansacos = montarCansacos(gruposDosCandidatos(e.fatos.candidatos), []atividadeNoDia{jogo("2026-03-15", "futebol", 90, "forte", false)})
	treinos := montarTreinosAdaptados(e)
	if treinos[0].grupos["Pernas"] != 0 || seriesDaSemana(treinos)["Pernas"] != 8 {
		t.Fatalf("pernas na segunda: %v; na semana: %v", treinos[0].grupos, seriesDaSemana(treinos))
	}
}

func TestDistribuirDias(t *testing.T) {
	var semana []time.Time
	for d := diaDe("2026-03-16"); len(semana) < 7; d = d.AddDate(0, 0, 1) {
		semana = append(semana, d)
	}
	casos := []struct {
		nome      string
		possiveis []time.Time
		quantos   int
		ultimo    string
		quer      []int // dia do mês
	}{
		{"um sim, um não", semana, 3, "2026-03-13", []int{16, 18, 20}},
		{"treinou ontem", semana, 3, "2026-03-15", []int{17, 19, 21}},
		{"quatro em sete", semana, 4, "2026-03-13", []int{16, 18, 20, 22}},
		{"sem folga sobrando", semana[5:], 2, "2026-03-20", []int{21, 22}},
		{"não cabe tudo", semana[6:], 3, "2026-03-20", []int{22}},
		{"nada a fazer", semana, 0, "2026-03-13", nil},
	}
	for _, c := range casos {
		var dias []int
		for _, d := range distribuirDias(c.possiveis, c.quantos, diaDe(c.ultimo)) {
			dias = append(dias, d.Day())
		}
		if !slices.Equal(dias, c.quer) {
			t.Errorf("%s: %v, quer %v", c.nome, dias, c.quer)
		}
	}
}

// Meta de cinco: a previsão treina até cinco e folga no fim, em vez de seguir o ciclo de seis.
func TestPrevisaoRespeitaAMeta(t *testing.T) {
	e := entradaDeDezembro(diaDe("2026-12-14"), map[string]string{"2026-12-11": "Push A"}, map[string]*string{})
	e.metaPadrao = 5
	e.fatos.diasEscolhidos = map[string]int{"2026-12-21": 3}
	a := montarAgenda(e)
	contar := func(de string) (treinos, folgas int) {
		for i := range 7 {
			d := diaNaAgenda(t, a, diaDe(de).AddDate(0, 0, i).Format(formatoData))
			if d.Estado == estadoPrevisto {
				treinos++
			} else if d.Descanso != nil && d.Descanso.DaSemana {
				folgas++
			}
		}
		return
	}
	if tr, fo := contar("2026-12-14"); tr != 5 || fo != 2 {
		t.Errorf("semana de 5: %d treinos e %d folgas", tr, fo)
	}
	if tr, fo := contar("2026-12-21"); tr != 3 || fo != 4 {
		t.Errorf("semana de 3: %d treinos e %d folgas", tr, fo)
	}
}

func TestSugerirSemanaSoQuandoFicaMusculoDeFora(t *testing.T) {
	segunda := diaDe("2026-03-16")
	f := fatos{hoje: diaDe("2026-03-20"), candidatos: pplDeExemplo(), ultimoGrupo: map[string]time.Time{}}
	dia := func(nome string) DiaDaSemana { return DiaDaSemana{Estado: estadoTreino, Treino: &nome} }
	s := sugerirSemana(f, SemanaDoTreinador{Dias: []DiaDaSemana{dia("Push A"), dia("Pull A")}}, segunda)
	if s == nil || s.Dias != 2 || !strings.Contains(s.Porque, "pernas") {
		t.Fatalf("sem pernas: %+v", s)
	}
	if s := sugerirSemana(f, SemanaDoTreinador{Dias: []DiaDaSemana{dia("Push A"), dia("Pull A"), dia("Legs A")}}, segunda); s != nil {
		t.Fatalf("os três cobrem tudo: %+v", s)
	}
	f.pausas = map[string]time.Time{"pernas": diaDe("2026-04-30")}
	if s := sugerirSemana(f, SemanaDoTreinador{Dias: []DiaDaSemana{dia("Push A"), dia("Pull A")}}, segunda); s != nil {
		t.Fatalf("pernas em pausa não pedem sugestão: %+v", s)
	}
}

// O caminho inteiro: escolher, começar, anotar, concluir e voltar ao plano.
func TestSemanaAdaptadaComBanco(t *testing.T) {
	a := novoAmbiente(t)
	uid, outro := a.usuario("Teste"), a.usuario("Outra pessoa")
	treinos, ordem := map[string][]int64{}, []string{"Peito", "Costas", "Pernas", "Ombros"}
	for _, g := range ordem {
		treinos[g] = []int64{a.exercicio(uid, pedidoExercicio{Nome: "Exercício de " + g, Grupo: textoP(g)})}
	}
	ids := a.plano(uid, treinos, ordem)

	if st := a.pedir(uid, "PUT", "/semana", map[string]any{"dias": 8}, nil); st != 400 {
		t.Fatalf("oito dias: %d", st)
	}
	if st := a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": idAdaptado}, nil); st != 404 {
		t.Fatalf("começar sem semana adaptada: %d", st)
	}
	var tr Treinador
	if st := a.pedir(uid, "PUT", "/semana", map[string]any{"dias": 1}, &tr); st != 200 || !tr.Semana.Adaptada || tr.Semana.Meta != 1 || tr.Semana.Escolhidos != 1 {
		t.Fatalf("escolher: %d %+v", st, tr.Semana)
	}
	var e Estado
	a.pedir(outro, "GET", "/treinador", nil, &tr)
	if tr.Semana.Escolhidos != 0 {
		t.Fatal("a escolha vazou para outra pessoa")
	}
	a.pedir(uid, "GET", "/treino-atual", nil, &e)
	if e.Recomendacao.Treino.Nome != "Corpo todo A" || len(e.Recomendacao.Exercicios) != 4 {
		t.Fatalf("recomendação: %+v", e.Recomendacao)
	}

	if st := a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": idAdaptado}, &e); st != 201 && st != 200 {
		t.Fatalf("começar: %d", st)
	}
	if e.Sessao.Treino == nil || *e.Sessao.Treino != "Corpo todo A" || len(e.Sessao.Exercicios) != 4 {
		t.Fatalf("sessão: %+v", e.Sessao)
	}
	for _, x := range e.Sessao.Exercicios {
		if x.Alvo == nil || x.Alvo.Series < seriesLevesMin {
			t.Fatalf("%s sem meta: %+v", x.Exercicio.Nome, x.Alvo)
		}
		for range x.Alvo.Series {
			if st := a.pedir(uid, "POST", "/sessoes/"+itoa(e.Sessao.ID)+"/series", map[string]any{"sessao_exercicio_id": x.ID, "carga_kg": 20, "reps": 10}, nil); st >= 300 {
				t.Fatalf("série: %d", st)
			}
		}
	}
	if st := a.pedir(uid, "POST", "/sessoes/"+itoa(e.Sessao.ID)+"/concluir", map[string]any{}, nil); st >= 300 {
		t.Fatalf("concluir: %d", st)
	}
	hoje := diaLocal(time.Now(), a.motor.Fuso()).Format(formatoData)
	var ag Agenda
	a.pedir(uid, "GET", "/agenda?mes="+hoje[:7], nil, &ag)
	if d := diaNaAgenda(t, ag, hoje); d.Estado != estadoFeito || d.Treinos[0].Treino == nil || *d.Treinos[0].Treino != "Corpo todo A" {
		t.Fatalf("agenda de hoje: %+v", d)
	}

	if st := a.pedir(uid, "PUT", "/semana", map[string]any{"dias": 0}, &tr); st != 200 || tr.Semana.Adaptada || tr.Semana.Escolhidos != 0 {
		t.Fatalf("voltar: %d %+v", st, tr.Semana)
	}
	a.pedir(uid, "GET", "/treino-atual", nil, &e)
	if e.Recomendacao.Treino.ID == idAdaptado || ids[e.Recomendacao.Treino.Nome] == 0 {
		t.Fatalf("de volta ao plano: %+v", e.Recomendacao.Treino)
	}
}
