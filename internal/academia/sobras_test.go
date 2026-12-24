package academia

import (
	"net/http"
	"testing"
	"time"
)

// Do aviso à correção: o exercício parou, falta a sobra, a resposta entra e o conselho muda.
func TestSobrasRespondidasDepoisMudamOConselho(t *testing.T) {
	a := novoAmbiente(t)
	uid, outro := a.usuario("Teste"), a.usuario("Outro")
	grupo := "Tríceps"
	testa := a.exercicio(uid, pedidoExercicio{Nome: "Tríceps de teste", Grupo: &grupo})
	ids := a.plano(uid, map[string][]int64{"Push": {testa}}, []string{"Push"})
	treino := ids["Push"]
	hoje := time.Now().In(a.motor.Fuso())
	for i, reps := range []int32{12, 10, 7} {
		p := TreinoFeitoPedido{TreinoID: &treino, Data: hoje.AddDate(0, 0, i-3).Format(formatoData),
			Exercicios: []ExercicioFeitoPedido{{ExercicioID: testa, Series: []SerieFeitaPedido{
				{CargaKg: f(10), Reps: n(15), Aquecimento: true}, {CargaKg: f(20), Reps: n(reps)}, {CargaKg: f(20), Reps: n(reps - 1)},
			}}}}
		if st := a.pedir(uid, "POST", "/treinos-feitos", p, nil); st != 201 {
			t.Fatalf("registrar: %d", st)
		}
	}

	parado := func() Plato {
		t.Helper()
		var an Analise
		if st := a.pedir(uid, "GET", "/analise", nil, &an); st != 200 || len(an.Platos) != 1 {
			t.Fatalf("análise: %d %+v", st, an.Platos)
		}
		return an.Platos[0]
	}
	p := parado()
	if p.Causa != causaSemSobra || !p.Caiu || !p.NoPlano || p.AFazer || p.De.Reps != 12 || p.Para.Reps != 7 || *p.Para.CargaKg != 20 {
		t.Fatalf("aviso: %+v", p)
	}

	url := "/treinos-feitos/" + itoa(p.SessaoID) + "/sobras/" + itoa(testa)
	var sobras SobrasDoExercicio
	if st := a.pedir(uid, "GET", url, nil, &sobras); st != 200 || len(sobras.Series) != 2 {
		t.Fatalf("aquecimento não se pergunta: %d %+v", st, sobras.Series)
	}
	resposta := map[string]any{"series": []SobraPedido{{ID: sobras.Series[0].ID, RIR: n(4)}, {ID: sobras.Series[1].ID, RIR: n(3)}}}
	if st := a.pedir(outro, "PUT", url, resposta, nil); st != http.StatusNotFound {
		t.Fatalf("treino de outro usuário deveria dar 404, veio %d", st)
	}
	if st := a.pedir(uid, "PUT", url, map[string]any{"series": []SobraPedido{{ID: sobras.Series[0].ID}}}, nil); st != http.StatusBadRequest {
		t.Fatalf("resposta vazia deveria dar 400, veio %d", st)
	}
	if st := a.pedir(uid, "PUT", url, resposta, nil); st != http.StatusNoContent {
		t.Fatalf("anotar: %d", st)
	}
	if p = parado(); p.Causa != causaSobraForca || p.Para.Reps != 7 {
		t.Fatalf("a resposta deveria mudar só o conselho: %+v", p)
	}
}

// O treino aberto conta nas séries do músculo, não como treino feito, e o aviso leva até ele.
func TestAnaliseContaOTreinoAberto(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	grupo := "Pernas"
	agach := a.exercicio(uid, pedidoExercicio{Nome: "Agachamento de teste", Grupo: &grupo})
	ids := a.plano(uid, map[string][]int64{"Pernas": {agach}}, []string{"Pernas"})
	treino := ids["Pernas"]
	hoje := time.Now().In(a.motor.Fuso())
	for _, dias := range []int{12, 11, 10} {
		p := TreinoFeitoPedido{TreinoID: &treino, Data: hoje.AddDate(0, 0, -dias).Format(formatoData),
			Exercicios: []ExercicioFeitoPedido{{ExercicioID: agach, Series: []SerieFeitaPedido{{CargaKg: f(60), Reps: n(10)}}}}}
		if st := a.pedir(uid, "POST", "/treinos-feitos", p, nil); st != 201 {
			t.Fatalf("registrar: %d", st)
		}
	}
	var e Estado
	if st := a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": treino}, &e); st >= 300 || e.Sessao == nil {
		t.Fatalf("começar: %d", st)
	}
	item := e.Sessao.Exercicios[0]
	if item.Parado == nil || item.Parado.Causa != causaSemSobra {
		t.Fatalf("o treino ao vivo deveria dizer que o exercício parou: %+v", item.Parado)
	}
	serie := map[string]any{"sessao_exercicio_id": item.ID, "carga_kg": 60, "reps": 10}
	if st := a.pedir(uid, "POST", "/sessoes/"+itoa(e.Sessao.ID)+"/series", serie, nil); st >= 300 {
		t.Fatalf("série: %d", st)
	}
	var an Analise
	a.pedir(uid, "GET", "/analise", nil, &an)
	if an.Semana.Treinos != 0 || an.Semana.SeriesValidas != 1 || !an.Semana.TreinoAberto || an.Volume[0].Series != 1 {
		t.Fatalf("semana com treino aberto: %+v %+v", an.Semana, an.Volume)
	}
	if len(an.Platos) != 1 || !an.Platos[0].AFazer {
		t.Fatalf("ainda há série por fazer: %+v", an.Platos)
	}
}
