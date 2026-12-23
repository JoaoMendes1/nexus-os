package academia

import (
	"context"
	"slices"
	"testing"
	"time"
)

func nomesDasTrocas(l []Troca) []string {
	n := []string{}
	for _, t := range l {
		n = append(n, t.Nome)
	}
	return n
}

// A lista é escrita à mão: confere o que um erro de digitação quebraria sem avisar.
func TestListaDeTrocas(t *testing.T) {
	for de, por := range trocasAprovadas.por {
		if len(por) == 0 || len(por) > 3 {
			t.Errorf("%q tem %d opções; o painel é para 1 a 3", de, len(por))
		}
		vistos := map[string]bool{de: true}
		for _, p := range por {
			n := normalizarNome(p.Nome)
			if vistos[n] || p.Motivo == "" {
				t.Errorf("%q -> %q: repetido ou sem motivo", de, p.Nome)
			}
			vistos[n] = true
			// Sem músculo reconhecido, o substituto sumiria da conta de excesso.
			c := trocasAprovadas.exercicios[n]
			if usoDe(c.Nome, c.Grupo, nil).principal == "" {
				t.Errorf("%q: músculo não reconhecido", c.Nome)
			}
			// Mesma faixa de repetições do plano: um não pode contar segundos.
			if c.UnidadeReps == "segundos" {
				t.Errorf("%q conta segundos", c.Nome)
			}
		}
	}
	for _, ruim := range []string{`{`, `{"exercicios":[{"nome":"X"}]}`, `{"trocas":[{"de":"A","por":[{"nome":"B","motivo":"m"}]}]}`} {
		if _, err := lerTrocas([]byte(ruim)); err == nil {
			t.Errorf("deveria recusar %s", ruim)
		}
	}
}

func TestTrocarPorAprovado(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	pernas, pant := "Pernas", "Panturrilha"
	leg := a.exercicio(uid, pedidoExercicio{Nome: "Leg press", Grupo: &pernas})
	smith := a.exercicio(uid, pedidoExercicio{Nome: "agachamento no smith", Grupo: &pernas})
	maquina := a.exercicio(uid, pedidoExercicio{Nome: "Panturrilha na máquina", Grupo: &pant})
	outro := a.exercicio(uid, pedidoExercicio{Nome: "Exercício sem lista"})
	treinos := a.plano(uid, map[string][]int64{"A": {leg, smith, maquina, outro}}, []string{"A"})
	if _, err := a.pool.Exec(context.Background(), "UPDATE plan_exercises SET notes = 'pés altos' WHERE exercise_id = $1", maquina); err != nil {
		t.Fatal(err)
	}

	var e Estado
	a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": treinos["A"], "sem_enxugar": true}, &e)
	itens := e.Sessao.Exercicios
	// O Smith já está no treino, então não é oferecido no lugar do leg press.
	if got := nomesDasTrocas(itens[0].Trocas); !slices.Equal(got, []string{"Agachamento no hack", "Afundo com halteres"}) {
		t.Fatalf("leg press: %v", got)
	}
	if len(itens[3].Trocas) != 0 {
		t.Fatalf("sem lista: %+v", itens[3].Trocas)
	}
	if itens[2].Trocas[0].ExercicioID != nil {
		t.Fatalf("ainda não está no catálogo: %+v", itens[2].Trocas[0])
	}

	base := "/sessoes/" + itoa(e.Sessao.ID)
	url := base + "/exercicios/" + itoa(itens[2].ID) + "/trocar"
	if st := a.pedir(uid, "POST", url, map[string]any{"aprovado": "Exercício inventado"}, nil); st != 404 {
		t.Fatalf("fora da lista: %d", st)
	}
	e = Estado{}
	if st := a.pedir(uid, "POST", url, map[string]any{"aprovado": "Panturrilha em pé no Smith"}, &e); st != 200 {
		t.Fatalf("trocar: %d", st)
	}
	it := e.Sessao.Exercicios[2]
	if it.Exercicio.Nome != "Panturrilha em pé no Smith" || *it.Exercicio.Grupo != pant || it.Alvo.CargaKg != nil || it.Alvo.Notas != nil || it.Alvo.Series != 3 {
		t.Fatalf("trocado: %+v %+v", it.Exercicio, it.Alvo)
	}
	// O original vem primeiro, para desfazer; o que entrou não se oferece de novo.
	if got := nomesDasTrocas(it.Trocas); !slices.Equal(got, []string{"Panturrilha na máquina", "Panturrilha no leg press"}) {
		t.Fatalf("depois da troca: %v", got)
	}

	// Desfeita e refeita, a troca não cadastra de novo.
	e = Estado{}
	a.pedir(uid, "POST", url, map[string]any{"exercicio_id": maquina}, &e)
	if it := e.Sessao.Exercicios[2]; it.Substituiu != nil || it.Alvo.Notas == nil || it.Trocas[0].ExercicioID == nil {
		t.Fatalf("desfeita: %+v", it)
	}
	if st := a.pedir(uid, "POST", url, map[string]any{"aprovado": "Panturrilha em pé no Smith"}, nil); st != 200 {
		t.Fatalf("trocar de novo: %d", st)
	}

	// Lombar em pausa: nada de agachamento no lugar do leg press.
	if err := a.servico.pausar(context.Background(), a.servico.q, uid, Dor{Onde: "Lombar"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	e = Estado{}
	a.pedir(uid, "GET", "/treino-atual", nil, &e)
	if got := nomesDasTrocas(e.Sessao.Exercicios[0].Trocas); !slices.Equal(got, []string{"Afundo com halteres"}) {
		t.Fatalf("com dor na lombar: %v", got)
	}

	// Com série, não há mais o que trocar.
	e = Estado{}
	a.pedir(uid, "POST", base+"/series", pedidoSerie{SessaoExercicioID: itens[0].ID, CargaKg: f(100), Reps: n(10)}, &e)
	if len(e.Sessao.Exercicios[0].Trocas) != 0 {
		t.Fatalf("com série: %+v", e.Sessao.Exercicios[0].Trocas)
	}
}
