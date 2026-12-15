package academia

import "testing"

func s(ex int64, carga float64, reps int32) serieComparavel {
	return serieComparavel{exercicio: ex, carga: &carga, reps: &reps}
}

func corpo(ex int64, reps int32) serieComparavel {
	return serieComparavel{exercicio: ex, reps: &reps}
}

func TestRecordes(t *testing.T) {
	anteriores := []serieComparavel{
		s(1, 60, 8), s(1, 60, 7), s(1, 55, 10),
		s(2, 21.6, 10),
		corpo(3, 10),
	}
	casos := []struct {
		nome    string
		atuais  []serieComparavel
		esperar []Recorde
	}{
		{"igual não é recorde", []serieComparavel{s(1, 60, 8)}, nil},
		{"mais carga nas mesmas reps", []serieComparavel{s(1, 62.5, 8)}, []Recorde{{ExercicioID: 1, Reps: 8, Tipo: "carga"}}},
		{"mais reps na mesma carga", []serieComparavel{s(1, 60, 9)}, []Recorde{{ExercicioID: 1, Reps: 9, Tipo: "reps"}}},
		{"reps nunca feitas antes não contam", []serieComparavel{s(1, 70, 3)}, nil},
		{"carga com centavos (pino de 2,3)", []serieComparavel{s(2, 23.9, 10)}, []Recorde{{ExercicioID: 2, Reps: 10, Tipo: "carga"}}},
		{"peso do corpo: mais reps", []serieComparavel{corpo(3, 11)}, []Recorde{{ExercicioID: 3, Reps: 11, Tipo: "reps"}}},
		{"primeira vez do exercício", []serieComparavel{s(9, 100, 10)}, nil},
		{"um por exercício, o de maior carga", []serieComparavel{s(1, 60, 9), s(1, 62.5, 8), s(1, 55, 11)}, []Recorde{{ExercicioID: 1, Reps: 8, Tipo: "carga"}}},
		{"série sem reps é ignorada", []serieComparavel{{exercicio: 1, carga: ptr(80.0)}}, nil},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got := recordes(c.atuais, anteriores)
			if len(got) != len(c.esperar) {
				t.Fatalf("recordes %+v, esperado %+v", got, c.esperar)
			}
			for i := range got {
				if got[i].ExercicioID != c.esperar[i].ExercicioID || got[i].Reps != c.esperar[i].Reps || got[i].Tipo != c.esperar[i].Tipo {
					t.Fatalf("recorde %+v, esperado %+v", got[i], c.esperar[i])
				}
			}
		})
	}
}

func ptr[T any](v T) *T { return &v }
