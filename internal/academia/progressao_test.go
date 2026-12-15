package academia

import (
	"context"
	"testing"
)

func ultimaCom(series ...[2]float64) *UltimaVez {
	u := &UltimaVez{}
	for i, s := range series {
		c, r := s[0], int32(s[1])
		u.Series = append(u.Series, SerieAnterior{Numero: int32(i + 1), CargaKg: &c, Reps: &r})
	}
	return u
}

func TestProgressaoDupla(t *testing.T) {
	alvo := Alvo{Series: 3, RepsMin: 8, RepsMax: 12}
	barra := Exercicio{UnidadeCarga: "kg", IncrementoKg: f(2.5)}

	// Todas no topo: sobe 2,5 e volta para 8.
	p := progressaoDupla(barra, alvo, ultimaCom([2]float64{40, 12}, [2]float64{40, 12}, [2]float64{40, 13}))
	if p == nil || p.Acao != "subir" || *p.CargaKg != 42.5 || p.RepsAlvo != 8 {
		t.Fatalf("subir: %+v", p)
	}

	// Uma série abaixo do topo: mantém 40 e busca 12.
	p = progressaoDupla(barra, alvo, ultimaCom([2]float64{40, 12}, [2]float64{40, 11}, [2]float64{40, 10}))
	if p == nil || p.Acao != "manter" || *p.CargaKg != 40 || p.RepsAlvo != 12 {
		t.Fatalf("manter: %+v", p)
	}

	// Menos séries que o plano na carga de trabalho: ainda não sobe.
	p = progressaoDupla(barra, alvo, ultimaCom([2]float64{40, 12}, [2]float64{40, 12}, [2]float64{35, 12}))
	if p.Acao != "manter" || p.CargaAnteriorKg != 40 {
		t.Fatalf("série com carga menor: %+v", p)
	}

	// Uma série mais pesada isolada não vira a carga de trabalho.
	p = progressaoDupla(barra, alvo, ultimaCom([2]float64{40, 5}, [2]float64{36, 8}, [2]float64{36, 8}))
	if p.Acao != "manter" || p.CargaAnteriorKg != 36 {
		t.Fatalf("carga mais repetida: %+v", p)
	}

	// Por lado: o incremento é por lado, então o total sobe o dobro.
	halter := Exercicio{UnidadeCarga: "kg", IncrementoKg: f(1.25), PorLado: true}
	p = progressaoDupla(halter, alvo, ultimaCom([2]float64{40, 12}, [2]float64{40, 12}, [2]float64{40, 12}))
	if *p.CargaKg != 42.5 {
		t.Fatalf("por lado: %+v", p)
	}

	// Sem incremento cadastrado: diz para subir, mas não inventa o peso.
	p = progressaoDupla(Exercicio{UnidadeCarga: "kg"}, alvo, ultimaCom([2]float64{40, 12}, [2]float64{40, 12}, [2]float64{40, 12}))
	if p.Acao != "subir" || p.CargaKg != nil {
		t.Fatalf("sem incremento: %+v", p)
	}

	// Sem histórico, peso do corpo ou só séries incompletas: nada a sugerir.
	if progressaoDupla(barra, alvo, nil) != nil {
		t.Fatal("sem histórico")
	}
	if progressaoDupla(Exercicio{UnidadeCarga: "peso_corporal"}, alvo, ultimaCom([2]float64{0, 12})) != nil {
		t.Fatal("peso do corpo")
	}
	r := int32(10)
	if progressaoDupla(barra, alvo, &UltimaVez{Series: []SerieAnterior{{Reps: &r}}}) != nil {
		t.Fatal("série sem carga")
	}
}

func TestProgressaoNoTreino(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	ex := a.exercicio(uid, pedidoExercicio{Nome: "Supino de teste", IncrementoKg: f(2.5)})
	treinos := a.plano(uid, map[string][]int64{"A": {ex}}, []string{"A"})

	fazer := func(reps ...int32) Estado {
		t.Helper()
		var e Estado
		a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": treinos["A"]}, &e)
		item := e.Sessao.Exercicios[0].ID
		for _, r := range reps {
			a.pedir(uid, "POST", "/sessoes/"+itoa(e.Sessao.ID)+"/series", pedidoSerie{SessaoExercicioID: item, CargaKg: f(40), Reps: n(r)}, nil)
		}
		return e
	}

	// Primeira vez: sem histórico, sem sugestão.
	e := fazer(12, 12, 12)
	if e.Sessao.Exercicios[0].Progressao != nil {
		t.Fatalf("sugestão sem histórico: %+v", e.Sessao.Exercicios[0].Progressao)
	}
	a.pedir(uid, "POST", "/sessoes/"+itoa(e.Sessao.ID)+"/concluir", map[string]any{}, nil)

	// Plano 3 × 8–12 e as 3 séries chegaram a 12: sobe para 42,5.
	e = fazer()
	p := e.Sessao.Exercicios[0].Progressao
	if p == nil || p.Acao != "subir" || *p.CargaKg != 42.5 {
		t.Fatalf("progressão: %+v", p)
	}
	a.pedir(uid, "DELETE", "/sessoes/"+itoa(e.Sessao.ID), nil, nil)

	// Desligada no plano: some.
	if _, err := a.pool.Exec(context.Background(), "UPDATE plan_exercises SET suggest_progression = false"); err != nil {
		t.Fatal(err)
	}
	e = fazer()
	if e.Sessao.Exercicios[0].Progressao != nil {
		t.Fatal("sugestão com a progressão desligada")
	}
}
