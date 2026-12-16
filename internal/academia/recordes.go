package academia

import "math"

// Recorde pessoal (docs/GAMIFICACAO.md): maior carga com as mesmas reps, ou mais reps com a
// mesma carga, comparando com todas as séries anteriores do exercício (importadas também).
// Fazer pela primeira vez não é recorde: não há com o que comparar. Exercício de peso do
// corpo (carga não informada) conta só as reps.

type serieComparavel struct {
	exercicio int64
	carga     *float64
	reps      *int32
}

type Recorde struct {
	ExercicioID int64    `json:"exercicio_id"`
	Exercicio   string   `json:"exercicio"`
	CargaKg     *float64 `json:"carga_kg"`
	Reps        int32    `json:"reps"`
	// "carga": mais carga nas mesmas reps; "reps": mais reps na mesma carga.
	Tipo string `json:"tipo"`
}

func centavos(v float64) int64 { return int64(math.Round(v * 100)) }

// recordes devolve no máximo um recorde por exercício (o de maior carga, depois o de mais
// reps), na ordem em que os exercícios aparecem em "atuais".
func recordes(atuais, anteriores []serieComparavel) []Recorde {
	type chave struct {
		exercicio int64
		semCarga  bool
		valor     int64 // reps (para comparar carga) ou carga em centavos (para comparar reps)
	}
	maiorCargaPorReps := map[chave]int64{} // exercício + reps -> maior carga (centavos)
	maisRepsPorCarga := map[chave]int32{}  // exercício + carga -> mais reps
	for _, s := range anteriores {
		if s.reps == nil {
			continue
		}
		if s.carga == nil {
			k := chave{exercicio: s.exercicio, semCarga: true}
			maisRepsPorCarga[k] = max(maisRepsPorCarga[k], *s.reps)
			continue
		}
		c := centavos(*s.carga)
		kr := chave{exercicio: s.exercicio, valor: int64(*s.reps)}
		if v, ok := maiorCargaPorReps[kr]; !ok || c > v {
			maiorCargaPorReps[kr] = c
		}
		kc := chave{exercicio: s.exercicio, valor: c}
		maisRepsPorCarga[kc] = max(maisRepsPorCarga[kc], *s.reps)
	}

	melhor := map[int64]*Recorde{}
	var ordem []int64
	for _, s := range atuais {
		if s.reps == nil {
			continue
		}
		var r *Recorde
		if s.carga == nil {
			if v, ok := maisRepsPorCarga[chave{exercicio: s.exercicio, semCarga: true}]; ok && *s.reps > v {
				r = &Recorde{ExercicioID: s.exercicio, Reps: *s.reps, Tipo: "reps"}
			}
		} else {
			c := centavos(*s.carga)
			if v, ok := maiorCargaPorReps[chave{exercicio: s.exercicio, valor: int64(*s.reps)}]; ok && c > v {
				r = &Recorde{ExercicioID: s.exercicio, CargaKg: s.carga, Reps: *s.reps, Tipo: "carga"}
			} else if v, ok := maisRepsPorCarga[chave{exercicio: s.exercicio, valor: c}]; ok && *s.reps > v {
				r = &Recorde{ExercicioID: s.exercicio, CargaKg: s.carga, Reps: *s.reps, Tipo: "reps"}
			}
		}
		if r == nil {
			continue
		}
		atual, existe := melhor[s.exercicio]
		if !existe {
			ordem = append(ordem, s.exercicio)
			melhor[s.exercicio] = r
			continue
		}
		if melhorQue(r, atual) {
			melhor[s.exercicio] = r
		}
	}
	lista := make([]Recorde, 0, len(ordem))
	for _, id := range ordem {
		lista = append(lista, *melhor[id])
	}
	return lista
}

func melhorQue(a, b *Recorde) bool {
	ca, cb := int64(-1), int64(-1)
	if a.CargaKg != nil {
		ca = centavos(*a.CargaKg)
	}
	if b.CargaKg != nil {
		cb = centavos(*b.CargaKg)
	}
	if ca != cb {
		return ca > cb
	}
	return a.Reps > b.Reps
}
