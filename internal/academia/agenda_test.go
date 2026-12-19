package academia

import (
	"net/http"
	"testing"
	"time"
)

// Dados inventados: o PPL de exemplo de recomendacao_test.go, num dezembro qualquer.

func treinoFeito(nome string) []TreinoDaAgenda {
	return []TreinoDaAgenda{{Treino: &nome, Exercicios: []string{}}}
}

// fatosDoHistorico monta os fatos da recomendação a partir de uma lista dia -> treino.
func fatosDoHistorico(hoje time.Time, historico map[string]string) fatos {
	f := fatos{hoje: hoje, candidatos: pplDeExemplo(), ultimoGrupo: map[string]time.Time{},
		ultimoTreino: map[int64]time.Time{}, prioridades: map[string]bool{}}
	porNome := map[string]candidato{}
	for _, c := range f.candidatos {
		porNome[c.treino.Nome] = c
	}
	for d := diaDe("2026-11-01"); d.Before(hoje); d = d.AddDate(0, 0, 1) {
		if nome, ok := historico[d.Format(formatoData)]; ok {
			treinarNoDia(&f, porNome[nome], d)
		}
	}
	return f
}

func entradaDeDezembro(hoje time.Time, historico map[string]string, marcados map[string]*string) entradaDaAgenda {
	inicio, fim := gridDoMes(2026, time.December, time.UTC)
	e := entradaDaAgenda{inicio: inicio, fim: fim, mes: time.December, hoje: hoje,
		feitos: map[string][]TreinoDaAgenda{}, marcados: marcados, fatos: fatosDoHistorico(hoje, historico)}
	for d, nome := range historico {
		e.feitos[d] = treinoFeito(nome)
		if e.primeiro.IsZero() || diaDe(d).Before(e.primeiro) {
			e.primeiro = diaDe(d)
		}
	}
	return e
}

func diaNaAgenda(t *testing.T, a Agenda, data string) DiaDaAgenda {
	t.Helper()
	for _, d := range a.Dias {
		if d.Data == data {
			return d
		}
	}
	t.Fatalf("%s fora da agenda", data)
	return DiaDaAgenda{}
}

func TestGridDoMesVaiDeSegundaADomingo(t *testing.T) {
	inicio, fim := gridDoMes(2026, time.December, time.UTC)
	if inicio.Format(formatoData) != "2026-11-30" || fim.Format(formatoData) != "2027-01-03" {
		t.Fatalf("grid: %s a %s", inicio.Format(formatoData), fim.Format(formatoData))
	}
	// Mês que começa numa segunda não puxa a semana anterior.
	inicio, _ = gridDoMes(2026, time.June, time.UTC)
	if inicio.Format(formatoData) != "2026-06-01" {
		t.Fatalf("junho: %s", inicio.Format(formatoData))
	}
}

func TestAgendaMarcaFeitoFaltouDescansoEPrevisto(t *testing.T) {
	hoje := diaDe("2026-12-16")
	historico := map[string]string{
		"2026-12-05": "Push A", "2026-12-08": "Legs A", "2026-12-09": "Pull A",
		"2026-12-10": "Push B", "2026-12-14": "Push A", "2026-12-15": "Legs A",
	}
	natal := "Natal"
	marcados := map[string]*string{"2026-12-07": nil, "2026-12-25": &natal}
	a := montarAgenda(entradaDeDezembro(hoje, historico, marcados))

	if a.Mes != "2026-12" || a.Hoje != "2026-12-16" || len(a.Dias) != 35 {
		t.Fatalf("cabeçalho: %s %s %d dias", a.Mes, a.Hoje, len(a.Dias))
	}
	casos := map[string]string{
		"2026-11-30": estadoVazio,    // antes do primeiro treino
		"2026-12-05": estadoFeito,    // primeiro treino
		"2026-12-06": estadoFaltou,   // depois dele, sem treino
		"2026-12-07": estadoDescanso, // marcado, sem motivo
		"2026-12-11": estadoFaltou,
		"2026-12-16": estadoPrevisto, // hoje sem treino
		"2026-12-25": estadoDescanso, // marcado no futuro
	}
	for data, estado := range casos {
		if d := diaNaAgenda(t, a, data); d.Estado != estado {
			t.Errorf("%s: %s, esperado %s", data, d.Estado, estado)
		}
	}
	if d := diaNaAgenda(t, a, "2026-12-16"); !d.Hoje || d.Previsto == nil {
		t.Fatalf("hoje: %+v", d)
	}
	if d := diaNaAgenda(t, a, "2026-12-25"); d.Previsto != nil || d.Descanso == nil || *d.Descanso.Motivo != "Natal" || !d.Descanso.Marcado {
		t.Fatalf("natal: %+v", d)
	}
	// Os primeiros dias de janeiro aparecem no grid, mas não entram no resumo do mês.
	if d := diaNaAgenda(t, a, "2027-01-01"); d.DoMes {
		t.Fatal("1º de janeiro contado como dezembro")
	}
	if a.Resumo.Feitos != 6 || a.Resumo.Faltas != 4 || a.Resumo.Descansos < 2 || a.Resumo.Previstos == 0 {
		t.Fatalf("resumo: %+v", a.Resumo)
	}
}

// A previsão é a recomendação rodada dia a dia: completa o ciclo (os treinos que faltam
// primeiro), nunca repete o grupo do dia anterior e descansa depois de seis dias seguidos.
func TestPrevisaoCompletaOCicloEDescansa(t *testing.T) {
	hoje := diaDe("2026-12-16")
	historico := map[string]string{
		"2026-12-05": "Push A", "2026-12-08": "Legs A", "2026-12-09": "Pull A",
		"2026-12-10": "Push B", "2026-12-14": "Push A", "2026-12-15": "Legs A",
	}
	a := montarAgenda(entradaDeDezembro(hoje, historico, map[string]*string{}))

	var seguidos []string
	for _, data := range []string{"2026-12-16", "2026-12-17", "2026-12-18", "2026-12-19"} {
		d := diaNaAgenda(t, a, data)
		if d.Previsto == nil {
			t.Fatalf("%s sem previsto: %+v", data, d)
		}
		seguidos = append(seguidos, *d.Previsto)
	}
	// Pull B e Legs B nunca foram feitos: entram antes de repetir A.
	vistos := map[string]bool{}
	for _, n := range seguidos {
		vistos[n] = true
	}
	if !vistos["Pull B"] || !vistos["Legs B"] {
		t.Fatalf("ciclo não completou: %v", seguidos)
	}
	grupo := func(nome string) string { return nome[:len(nome)-2] }
	for i := 1; i < len(seguidos); i++ {
		if grupo(seguidos[i]) == grupo(seguidos[i-1]) {
			t.Fatalf("mesmo grupo em dias seguidos: %v", seguidos)
		}
	}
	// 14 e 15 feitos, 16 a 19 previstos = seis seguidos; dia 20 é descanso automático.
	if d := diaNaAgenda(t, a, "2026-12-20"); d.Estado != estadoDescanso || d.Descanso == nil || !d.Descanso.Automatico {
		t.Fatalf("dia 20: %+v", d)
	}
	if d := diaNaAgenda(t, a, "2026-12-21"); d.Estado != estadoPrevisto {
		t.Fatalf("dia 21: %+v", d)
	}
}

// Marcar descanso num dia futuro empurra a previsão: o treino daquele dia vai para o seguinte.
func TestDescansoMarcadoEmpurraAPrevisao(t *testing.T) {
	hoje := diaDe("2026-12-16")
	historico := map[string]string{"2026-12-14": "Push A", "2026-12-15": "Legs A"}
	sem := montarAgenda(entradaDeDezembro(hoje, historico, map[string]*string{}))
	com := montarAgenda(entradaDeDezembro(hoje, historico, map[string]*string{"2026-12-17": nil}))

	previsto17 := *diaNaAgenda(t, sem, "2026-12-17").Previsto
	if d := diaNaAgenda(t, com, "2026-12-17"); d.Estado != estadoDescanso || d.Previsto != nil {
		t.Fatalf("17 com descanso: %+v", d)
	}
	if d := diaNaAgenda(t, com, "2026-12-18"); d.Previsto == nil || *d.Previsto != previsto17 {
		t.Fatalf("18 deveria ser %s: %+v", previsto17, d)
	}
}

func TestMesPassadoNaoPreveNada(t *testing.T) {
	hoje := diaDe("2027-02-10")
	historico := map[string]string{"2026-12-14": "Push A"}
	e := entradaDeDezembro(hoje, historico, map[string]*string{})
	a := montarAgenda(e)
	if a.Resumo.Previstos != 0 || diaNaAgenda(t, a, "2026-12-31").Estado != estadoFaltou {
		t.Fatalf("dezembro visto de fevereiro: %+v", a.Resumo)
	}
}

func TestSemPlanoNaoPreve(t *testing.T) {
	hoje := diaDe("2026-12-16")
	e := entradaDeDezembro(hoje, map[string]string{"2026-12-14": "Push A"}, map[string]*string{})
	e.fatos.candidatos = nil
	a := montarAgenda(e)
	if d := diaNaAgenda(t, a, "2026-12-16"); d.Estado != estadoVazio || d.Previsto != nil {
		t.Fatalf("sem plano: %+v", d)
	}
}

func TestAgendaPelaAPI(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	agach := a.exercicio(uid, pedidoExercicio{Nome: "Agachamento de teste", Grupo: textoP("Pernas")})
	remada := a.exercicio(uid, pedidoExercicio{Nome: "Remada de teste", Grupo: textoP("Costas")})
	ids := a.plano(uid, map[string][]int64{"Pernas": {agach}, "Costas": {remada}}, []string{"Pernas", "Costas"})

	fuso := a.motor.Fuso()
	agora := time.Now().In(fuso)
	ontem := agora.AddDate(0, 0, -1).Format(formatoData)
	amanha := agora.AddDate(0, 0, 1).Format(formatoData)
	treino := ids["Pernas"]
	pedido := TreinoFeitoPedido{TreinoID: &treino, Data: ontem, Exercicios: []ExercicioFeitoPedido{
		{ExercicioID: agach, Series: []SerieFeitaPedido{{CargaKg: f(60), Reps: n(10)}, {CargaKg: f(60), Reps: n(10)}}},
	}}
	if st := a.pedir(uid, "POST", "/treinos-feitos", pedido, nil); st != http.StatusCreated {
		t.Fatalf("registrar: %d", st)
	}

	if st := a.pedir(uid, "PUT", "/descansos/"+amanha, map[string]any{"motivo": "  Feriado de teste  "}, nil); st != http.StatusNoContent {
		t.Fatalf("marcar: %d", st)
	}
	// O mês de amanhã: pode ser o seguinte, na virada do mês.
	var ag Agenda
	if st := a.pedir(uid, "GET", "/agenda?mes="+amanha[:7], nil, &ag); st != http.StatusOK {
		t.Fatalf("agenda: %d", st)
	}
	d := diaNaAgenda(t, ag, amanha)
	if d.Estado != estadoDescanso || d.Descanso == nil || d.Descanso.Motivo == nil || *d.Descanso.Motivo != "Feriado de teste" {
		t.Fatalf("amanhã: %+v", d)
	}
	if st := a.pedir(uid, "GET", "/agenda?mes="+ontem[:7], nil, &ag); st != http.StatusOK {
		t.Fatalf("agenda: %d", st)
	}
	o := diaNaAgenda(t, ag, ontem)
	if o.Estado != estadoFeito || len(o.Treinos) != 1 || o.Treinos[0].Series != 2 ||
		len(o.Treinos[0].Exercicios) != 1 || o.Treinos[0].Exercicios[0] != "Agachamento de teste" || o.Treinos[0].Minutos != nil {
		t.Fatalf("ontem: %+v", o)
	}

	// Outro usuário não vê o treino nem o descanso, e não desmarca o descanso alheio.
	outro := a.usuario("Outro")
	var dele Agenda
	a.pedir(outro, "GET", "/agenda?mes="+ontem[:7], nil, &dele)
	if diaNaAgenda(t, dele, ontem).Estado == estadoFeito {
		t.Fatal("outro usuário viu o treino")
	}
	if st := a.pedir(outro, "DELETE", "/descansos/"+amanha, nil, nil); st != http.StatusNotFound {
		t.Fatalf("desmarcar alheio: %d", st)
	}

	if st := a.pedir(uid, "DELETE", "/descansos/"+amanha, nil, nil); st != http.StatusNoContent {
		t.Fatalf("desmarcar: %d", st)
	}
	for caminho, metodo := range map[string]string{
		"/agenda?mes=2026-13": "GET", "/agenda?mes=dez": "GET", "/descansos/16-12-2026": "PUT", "/descansos/1999-01-01": "PUT",
	} {
		if st := a.pedir(uid, metodo, caminho, map[string]any{}, nil); st != http.StatusBadRequest {
			t.Errorf("%s %s: %d", metodo, caminho, st)
		}
	}
	longo := make([]byte, 81)
	for i := range longo {
		longo[i] = 'a'
	}
	if st := a.pedir(uid, "PUT", "/descansos/"+amanha, map[string]any{"motivo": string(longo)}, nil); st != http.StatusBadRequest {
		t.Fatalf("motivo longo: %d", st)
	}
}

func TestAgendaCompensaFaltaQuandoBateMetaDaSemana(t *testing.T) {
	// Meta de 6 dias: faltou na quarta (16/12), mas treinou seg, ter, qui, sex, sáb e
	// compensou no domingo (20/12). A quarta vira descanso automático compensado, sem falta.
	hoje := diaDe("2026-12-21")
	historico := map[string]string{
		"2026-12-14": "Push A",
		"2026-12-15": "Pull A",
		"2026-12-17": "Legs A",
		"2026-12-18": "Push B",
		"2026-12-19": "Pull B",
		"2026-12-20": "Legs B",
	}
	e := entradaDeDezembro(hoje, historico, map[string]*string{})
	e.metaPadrao = 6
	a := montarAgenda(e)

	quarta := diaNaAgenda(t, a, "2026-12-16")
	if quarta.Estado != estadoDescanso || quarta.Descanso == nil || !quarta.Descanso.Automatico || !quarta.Descanso.Compensado {
		t.Fatalf("quarta deveria ser descanso compensado: %+v (%+v)", quarta, quarta.Descanso)
	}
	if a.Resumo.Faltas != 0 {
		t.Fatalf("semana com meta 6/6 cumprida não pode ter falta: %+v", a.Resumo)
	}

	// Se faltou quarta e sexta (só 5 treinos com meta 6), ainda não compensou: continuam faltas.
	delete(historico, "2026-12-18")
	eNaoCompensou := entradaDeDezembro(hoje, historico, map[string]*string{})
	eNaoCompensou.metaPadrao = 6
	a2 := montarAgenda(eNaoCompensou)
	if d := diaNaAgenda(t, a2, "2026-12-16"); d.Estado != estadoFaltou {
		t.Fatalf("quarta sem bater meta deveria ser faltou: %+v", d)
	}
	if d := diaNaAgenda(t, a2, "2026-12-18"); d.Estado != estadoFaltou {
		t.Fatalf("sexta sem bater meta deveria ser faltou: %+v", d)
	}

	// Virada de mês: quarta 30/12 compensada no domingo 03/01 (meta 6).
	hojeJan := diaDe("2027-01-04")
	virada := map[string]string{
		"2026-12-28": "Push A",
		"2026-12-29": "Pull A",
		"2026-12-31": "Legs A",
		"2027-01-01": "Push B",
		"2027-01-02": "Pull B",
		"2027-01-03": "Legs B",
	}
	ev := entradaDeDezembro(hojeJan, virada, map[string]*string{})
	ev.metaPadrao = 6
	av := montarAgenda(ev)
	if d := diaNaAgenda(t, av, "2026-12-30"); d.Estado != estadoDescanso || d.Descanso == nil || !d.Descanso.Compensado {
		t.Fatalf("30/12 na virada deveria ser descanso compensado: %+v", d)
	}
}

func textoP(s string) *string { return &s }
