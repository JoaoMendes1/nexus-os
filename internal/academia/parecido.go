package academia

import (
	"context"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// Exercício parecido: quando falta histórico de peso, a tela mostra o que já foi feito num
// exercício de nome e músculo próximos ("Remada sentada unilateral" -> "Remada sentada
// articulada"). É só referência: o peso muda de um aparelho para outro, então ele nunca
// preenche o formulário nem entra na progressão.

// Parecido é o exercício próximo, com as séries da última vez em que teve peso registrado.
type Parecido struct {
	Exercicio Exercicio  `json:"exercicio"`
	UltimaVez *UltimaVez `json:"ultima_vez"`
}

// temCarga diz se alguma série de trabalho da última vez teve o peso anotado.
func temCarga(u *UltimaVez) bool {
	return u != nil && slices.ContainsFunc(u.Series, func(s SerieAnterior) bool { return !s.Aquecimento && s.CargaKg != nil })
}

// maisParecido escolhe, entre os candidatos do mesmo grupo muscular, o que divide mais
// palavras seguidas no começo do nome; no empate, mais palavras no total, depois o mais
// recente. Devolve nil quando nem a primeira palavra bate. ignorar são os exercícios que já
// estão no treino.
func maisParecido(ex Exercicio, candidatos []Parecido, ignorar map[int64]bool) *Parecido {
	if ex.UnidadeCarga != "kg" || ex.Grupo == nil {
		return nil
	}
	grupo := normalizar(*ex.Grupo)
	nome := strings.Fields(normalizar(ex.Nome))
	// "Tríceps corda" e "Tríceps testa": a primeira palavra é só o músculo, não o movimento.
	if len(nome) == 0 || nome[0] == grupo {
		return nil
	}
	var melhor *Parecido
	melhorInicio, melhorComuns := 0, 0
	for i := range candidatos {
		c := &candidatos[i]
		if c.Exercicio.ID == ex.ID || ignorar[c.Exercicio.ID] || c.Exercicio.Grupo == nil || normalizar(*c.Exercicio.Grupo) != grupo {
			continue
		}
		outro := strings.Fields(normalizar(c.Exercicio.Nome))
		inicio := 0
		for inicio < len(nome) && inicio < len(outro) && nome[inicio] == outro[inicio] {
			inicio++
		}
		if inicio == 0 {
			continue
		}
		comuns := 0
		for _, p := range nome {
			if len(p) > 3 && slices.Contains(outro, p) { // "com", "na" e "de" não contam
				comuns++
			}
		}
		if melhor == nil || inicio > melhorInicio ||
			(inicio == melhorInicio && (comuns > melhorComuns ||
				(comuns == melhorComuns && c.UltimaVez.Data.After(melhor.UltimaVez.Data)))) {
			melhor, melhorInicio, melhorComuns = c, inicio, comuns
		}
	}
	return melhor
}

// exerciciosComCarga lista os exercícios que já tiveram peso registrado, com a última vez.
func (s *Servico) exerciciosComCarga(ctx context.Context, uid pgtype.UUID) ([]Parecido, error) {
	linhas, err := s.q.UltimaVezComCarga(ctx, uid)
	if err != nil {
		return nil, err
	}
	lista := []Parecido{}
	for _, l := range linhas {
		if n := len(lista); n == 0 || lista[n-1].Exercicio.ID != l.ExerciseID {
			lista = append(lista, Parecido{
				Exercicio: Exercicio{
					ID: l.ExerciseID, Nome: l.Name, Grupo: texto(l.MuscleGroup), Equipamento: texto(l.Equipment),
					UnidadeCarga: l.LoadUnit, UnidadeReps: l.RepsUnit, PorLado: l.PerSide,
				},
				UltimaVez: &UltimaVez{Data: l.StartedAt.Time, Importado: l.Imported, Notas: texto(l.NotasExercicio)},
			})
		}
		u := lista[len(lista)-1].UltimaVez
		u.Series = append(u.Series, SerieAnterior{
			Numero: l.SetNumber, CargaKg: decimal(l.LoadKg), Reps: inteiro(l.Reps), RIR: inteiro(l.Rir),
			Aquecimento: l.Warmup,
		})
	}
	return lista, nil
}
