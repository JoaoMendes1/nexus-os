package academia

import (
	"net/http"
	"testing"
	"time"

	"github.com/JoaoMendes1/nexus-os/internal/xp"
)

func TestTipoDeCardio(t *testing.T) {
	casos := map[string]string{
		"Bicicleta": "bicicleta", "bike": "bicicleta", " Spinning ": "bicicleta", "natação": "natacao",
		"ELÍPTICO": "eliptico", "esteira": "corrida", "pelada": "futebol", "Correr na praia": "corrida_praia", "vôlei de praia": "volei_praia", "outro": "outro",
	}
	for dito, tipo := range casos {
		if got, ok := TipoDeCardio(dito); !ok || got != tipo {
			t.Errorf("%q: %q %v, esperado %q", dito, got, ok, tipo)
		}
	}
	if _, ok := TipoDeCardio("xadrez"); ok {
		t.Fatal("xadrez aceito como tipo")
	}
}

func TestDiaDito(t *testing.T) {
	fuso := time.FixedZone("BRT", -3*3600)
	agora := time.Date(2026, 12, 17, 0, 30, 0, 0, time.UTC) // 21h30 de quarta, 16/12, no fuso
	casos := map[string]string{
		"": "2026-12-16", "hoje": "2026-12-16", "Ontem": "2026-12-15", "anteontem": "2026-12-14",
		"domingo": "2026-12-13", "no domingo": "2026-12-13", "sábado passado": "2026-12-12",
		"quarta": "2026-12-16", "segunda-feira": "2026-12-14", "2026-12-01": "2026-12-01",
	}
	for dito, data := range casos {
		if got, err := DiaDito(dito, agora, fuso); err != nil || got != data {
			t.Errorf("%q: %q %v, esperado %s", dito, got, err, data)
		}
	}
	if _, err := DiaDito("semana que vem", agora, fuso); err == nil {
		t.Fatal("dia sem sentido aceito")
	}
}

// Cardio num dia sem musculação é atividade (descanso ativo): não é falta, e quebra a
// sequência que leva ao descanso automático, como um descanso marcado.
func TestCardioNaAgendaEDescansoAtivo(t *testing.T) {
	hoje := diaDe("2026-12-16")
	historico := map[string]string{
		"2026-12-05": "Push A", "2026-12-08": "Legs A", "2026-12-09": "Pull A",
		"2026-12-10": "Push B", "2026-12-14": "Push A", "2026-12-15": "Legs A",
	}
	e := entradaDeDezembro(hoje, historico, map[string]*string{})
	e.cardio = map[string][]Cardio{
		"2026-12-13": {{ID: 1, Data: "2026-12-13", Tipo: "bicicleta", Minutos: 60}},
		"2026-12-15": {{ID: 2, Data: "2026-12-15", Tipo: "caminhada", Minutos: 30}},
	}
	a := montarAgenda(e)

	if d := diaNaAgenda(t, a, "2026-12-13"); d.Estado != estadoAtividade || len(d.Cardio) != 1 || d.Cardio[0].Minutos != 60 {
		t.Fatalf("domingo: %+v", d)
	}
	// Dia com treino e cardio continua feito, com o cardio junto.
	if d := diaNaAgenda(t, a, "2026-12-15"); d.Estado != estadoFeito || len(d.Cardio) != 1 {
		t.Fatalf("dia 15: %+v", d)
	}
	if d := diaNaAgenda(t, a, "2026-12-11"); len(d.Cardio) != 0 || d.Cardio == nil {
		t.Fatalf("dia sem cardio deve ter lista vazia: %+v", d)
	}
	// Meta de 6: os dias 6 e 7 são as folgas das suas semanas; 11 e 12 passam delas.
	if a.Resumo.Atividades != 1 || a.Resumo.Faltas != 2 {
		t.Fatalf("resumo: %+v", a.Resumo)
	}

	// Seis dias seguidos com cardio no meio: sem descanso automático depois deles.
	hoje = diaDe("2026-12-01")
	e = entradaDeDezembro(hoje, map[string]string{"2026-11-30": "Push A"}, map[string]*string{})
	sem := montarAgenda(e)
	if d := diaNaAgenda(t, sem, "2026-12-06"); d.Estado != estadoDescanso {
		t.Fatalf("sem cardio, dia 6 é descanso automático: %+v", d)
	}
	e.cardio = map[string][]Cardio{"2026-12-01": {{ID: 3, Data: "2026-12-01", Tipo: "corrida", Minutos: 20}}}
	com := montarAgenda(e)
	if d := diaNaAgenda(t, com, "2026-12-01"); d.Estado != estadoAtividade || d.Previsto == nil {
		t.Fatalf("hoje com cardio ainda sugere treino: %+v", d)
	}
	if d := diaNaAgenda(t, com, "2026-12-06"); d.Estado != estadoPrevisto {
		t.Fatalf("com cardio no dia 1, a sequência recomeça: %+v", d)
	}
}

func TestCardioPelaAPI(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	ontem := time.Now().In(a.motor.Fuso()).AddDate(0, 0, -1).Format(formatoData)
	amanha := time.Now().In(a.motor.Fuso()).AddDate(0, 0, 1).Format(formatoData)

	var c Cardio
	if st := a.pedir(uid, "POST", "/cardio", map[string]any{"data": ontem, "tipo": "Bike", "minutos": 60, "notas": " leve "}, &c); st != http.StatusCreated {
		t.Fatalf("registrar: %d", st)
	}
	if c.Tipo != "bicicleta" || c.Data != ontem || c.Minutos != 60 || c.Notas == nil || *c.Notas != "leve" {
		t.Fatalf("registrado: %+v", c)
	}
	// A primeira atividade do dia rende o XP de atividade (#39); as outras do mesmo dia, não.
	if len(c.Creditos) != 1 || c.Creditos[0].Motivo != xp.MotivoAtividade || c.Creditos[0].XP <= 0 {
		t.Fatalf("XP da atividade: %+v", c.Creditos)
	}
	var ag Agenda
	if st := a.pedir(uid, "GET", "/agenda?mes="+ontem[:7], nil, &ag); st != http.StatusOK {
		t.Fatalf("agenda: %d", st)
	}
	if d := diaNaAgenda(t, ag, ontem); d.Estado != estadoAtividade || len(d.Cardio) != 1 || d.Cardio[0].ID != c.ID {
		t.Fatalf("ontem: %+v", d)
	}

	ruins := []map[string]any{
		{"data": amanha, "tipo": "bicicleta", "minutos": 30},
		{"data": ontem, "tipo": "outro", "minutos": 30},
		{"data": ontem, "tipo": "outro", "minutos": 30, "notas": "  "},
		{"data": ontem, "tipo": " ", "minutos": 30},
		{"data": ontem, "tipo": "bicicleta", "minutos": 0},
		{"data": ontem, "tipo": "bicicleta", "minutos": 1441},
		{"data": "13/12/2026", "tipo": "bicicleta", "minutos": 30},
	}
	for _, p := range ruins {
		if st := a.pedir(uid, "POST", "/cardio", p, nil); st != http.StatusBadRequest {
			t.Errorf("%v: %d", p, st)
		}
	}

	// Atividade livre (#39): "outro" com o que a pessoa escreveu, ou um tipo que o app não
	// conhece, que vira "outro" com o nome dito como descrição.
	livres := []struct {
		pedido map[string]any
		notas  string
	}{
		{map[string]any{"data": ontem, "tipo": "outro", "minutos": 15, "notas": " Abdominal "}, "Abdominal"},
		{map[string]any{"data": ontem, "tipo": "escalada", "minutos": 90}, "escalada"},
		{map[string]any{"data": ontem, "tipo": "Alongamento", "minutos": 10, "notas": "de manhã"}, "Alongamento · de manhã"},
	}
	for _, l := range livres {
		var r Cardio
		if st := a.pedir(uid, "POST", "/cardio", l.pedido, &r); st != http.StatusCreated {
			t.Fatalf("%v: %d", l.pedido, st)
		}
		if r.Tipo != "outro" || r.Notas == nil || *r.Notas != l.notas || len(r.Creditos) != 0 {
			t.Fatalf("%v: %+v", l.pedido, r)
		}
		if st := a.pedir(uid, "DELETE", "/cardio/"+itoa(r.ID), nil, nil); st != http.StatusNoContent {
			t.Fatalf("apagar livre: %d", st)
		}
	}

	outro := a.usuario("Outro")
	if st := a.pedir(outro, "DELETE", "/cardio/"+itoa(c.ID), nil, nil); st != http.StatusNotFound {
		t.Fatalf("apagar alheio: %d", st)
	}
	if st := a.pedir(uid, "DELETE", "/cardio/"+itoa(c.ID), nil, nil); st != http.StatusNoContent {
		t.Fatalf("apagar: %d", st)
	}
	if st := a.pedir(uid, "DELETE", "/cardio/"+itoa(c.ID), nil, nil); st != http.StatusNotFound {
		t.Fatalf("apagar de novo: %d", st)
	}
}
