package academia

import "testing"

type respostaPlanos struct{ Planos []Plano }

func nomes(t TreinoComExercicios) []string {
	var lista []string
	for _, e := range t.Exercicios {
		lista = append(lista, e.Exercicio.Nome)
	}
	return lista
}

func TestEditarPlano(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	outro := a.usuario("Outra pessoa")
	ex1 := a.exercicio(uid, pedidoExercicio{Nome: "Um"})
	ex2 := a.exercicio(uid, pedidoExercicio{Nome: "Dois"})
	ex3 := a.exercicio(uid, pedidoExercicio{Nome: "Três"})
	treinos := a.plano(uid, map[string][]int64{"A": {ex1, ex2}}, []string{"A"})
	base := "/plano-treinos/" + itoa(treinos["A"]) + "/exercicios"

	var r respostaPlanos
	novo := pedidoItemDoPlano{ExercicioID: ex3, Series: 3, RepsMin: 10, RepsMax: 12, SugerirProgressao: true}
	if st := a.pedir(uid, "POST", base, novo, &r); st != 201 {
		t.Fatalf("adicionar: %d", st)
	}
	treino := r.Planos[0].Treinos[0]
	if got := nomes(treino); len(got) != 3 || got[2] != "Três" {
		t.Fatalf("depois de adicionar: %v", got)
	}

	// Sobe o "Três" para o topo, em dois passos; no topo, subir de novo não muda nada.
	tres := treino.Exercicios[2].ID
	for i := 0; i < 3; i++ {
		a.pedir(uid, "POST", "/plano-exercicios/"+itoa(tres)+"/mover", map[string]string{"direcao": "cima"}, &r)
	}
	if got := nomes(r.Planos[0].Treinos[0]); got[0] != "Três" || got[1] != "Um" || got[2] != "Dois" {
		t.Fatalf("depois de mover: %v", got)
	}

	// Editar: carga, descanso, progressão desligada e nota.
	edicao := pedidoItemDoPlano{Series: 4, RepsMin: 6, RepsMax: 8, CargaKg: f(42.5), DescansoS: n(150), Notas: ptr("  foco na execução ")}
	if st := a.pedir(uid, "PUT", "/plano-exercicios/"+itoa(tres), edicao, &r); st != 200 {
		t.Fatalf("editar: %d", st)
	}
	e := r.Planos[0].Treinos[0].Exercicios[0]
	if e.Series != 4 || *e.CargaKg != 42.5 || *e.DescansoS != 150 || e.SugerirProgressao || *e.Notas != "foco na execução" {
		t.Fatalf("editado: %+v", e)
	}

	// Remover o do meio fecha o buraco nas posições.
	um := r.Planos[0].Treinos[0].Exercicios[1].ID
	a.pedir(uid, "DELETE", "/plano-exercicios/"+itoa(um), nil, &r)
	t0 := r.Planos[0].Treinos[0]
	if got := nomes(t0); len(got) != 2 || got[1] != "Dois" || t0.Exercicios[1].Posicao != 2 {
		t.Fatalf("depois de remover: %+v", t0.Exercicios)
	}

	// Validação e dono.
	ruim := edicao
	ruim.RepsMax = 2
	if st := a.pedir(uid, "PUT", "/plano-exercicios/"+itoa(tres), ruim, nil); st != 400 {
		t.Fatalf("faixa invertida: %d", st)
	}
	if st := a.pedir(outro, "PUT", "/plano-exercicios/"+itoa(tres), edicao, nil); st != 404 {
		t.Fatalf("outra pessoa editou: %d", st)
	}
	if st := a.pedir(outro, "POST", base, pedidoItemDoPlano{ExercicioID: ex1, Series: 1, RepsMin: 1, RepsMax: 1}, nil); st != 404 {
		t.Fatalf("outra pessoa adicionou: %d", st)
	}
	if st := a.pedir(uid, "POST", "/plano-exercicios/"+itoa(tres)+"/mover", map[string]string{"direcao": "lado"}, nil); st != 400 {
		t.Fatalf("direção inválida: %d", st)
	}
	a.pedir(outro, "GET", "/planos", nil, &r)
	if len(r.Planos) != 0 {
		t.Fatalf("outra pessoa viu planos: %+v", r)
	}
}
