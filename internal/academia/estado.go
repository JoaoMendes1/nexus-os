package academia

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
)

// montarEstado lê o treino em andamento (se houver) e o próximo treino do plano.
func (s *Servico) montarEstado(ctx context.Context, uid pgtype.UUID) (Estado, error) {
	estado := Estado{Treinos: []TreinoDoPlano{}}

	treinos, err := s.q.ListarTreinosDoPlanoAtivo(ctx, uid)
	if err != nil {
		return estado, err
	}
	for _, t := range treinos {
		estado.Treinos = append(estado.Treinos, TreinoDoPlano{ID: t.ID, Nome: t.Name, Plano: t.PlanName})
	}
	if len(estado.Treinos) > 0 {
		ultimo, err := s.q.UltimoTreinoFeitoDoPlanoAtivo(ctx, uid)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return estado, err
		}
		estado.Proximo = &estado.Treinos[proximoDaSequencia(estado.Treinos, ultimo)]
	}

	aberta, err := s.q.BuscarSessaoAberta(ctx, uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return estado, nil
	}
	if err != nil {
		return estado, err
	}
	sessao, err := s.montarSessao(ctx, uid, aberta)
	if err != nil {
		return estado, err
	}
	estado.Sessao = &sessao
	return estado, nil
}

// proximoDaSequencia devolve o índice do treino seguinte ao último feito, voltando ao
// primeiro depois do último. Sem treino feito (ou se o último saiu do plano), o primeiro.
func proximoDaSequencia(treinos []TreinoDoPlano, ultimoFeito int64) int {
	for i, t := range treinos {
		if t.ID == ultimoFeito {
			return (i + 1) % len(treinos)
		}
	}
	return 0
}

func (s *Servico) montarSessao(ctx context.Context, uid pgtype.UUID, aberta db.BuscarSessaoAbertaRow) (SessaoAtual, error) {
	sessao := SessaoAtual{
		ID: aberta.ID, IniciadaEm: aberta.StartedAt.Time, Treino: texto(aberta.PlanWorkoutName),
		Exercicios: []ExercicioDaSessao{},
	}

	itens, err := s.q.ListarExerciciosDaSessao(ctx, db.ListarExerciciosDaSessaoParams{SessionID: aberta.ID, UserID: uid})
	if err != nil {
		return sessao, err
	}
	series, err := s.q.ListarSeriesDaSessao(ctx, db.ListarSeriesDaSessaoParams{SessionID: aberta.ID, UserID: uid})
	if err != nil {
		return sessao, err
	}
	anteriores, err := s.q.UltimaVezDosExerciciosDaSessao(ctx, db.UltimaVezDosExerciciosDaSessaoParams{SessionID: aberta.ID, UserID: uid})
	if err != nil {
		return sessao, err
	}

	seriesPorItem := map[int64][]Serie{}
	for _, l := range series {
		seriesPorItem[l.SessionExerciseID] = append(seriesPorItem[l.SessionExerciseID], Serie{
			ID: l.ID, Numero: l.SetNumber, CargaKg: decimal(l.LoadKg), Reps: inteiro(l.Reps), RIR: inteiro(l.Rir),
		})
	}
	ultimaPorExercicio := map[int64]*UltimaVez{}
	for _, l := range anteriores {
		u := ultimaPorExercicio[l.ExerciseID]
		if u == nil {
			u = &UltimaVez{Data: l.StartedAt.Time}
			ultimaPorExercicio[l.ExerciseID] = u
		}
		u.Series = append(u.Series, SerieAnterior{
			Numero: l.SetNumber, CargaKg: decimal(l.LoadKg), Reps: inteiro(l.Reps), RIR: inteiro(l.Rir),
		})
	}

	for _, it := range itens {
		e := ExercicioDaSessao{
			ID: it.ID, Posicao: it.Position,
			Exercicio: Exercicio{
				ID: it.ExerciseID, Nome: it.Name, UnidadeCarga: it.LoadUnit, UnidadeReps: it.RepsUnit,
				IncrementoKg: decimal(it.LoadStepKg), PorLado: it.PerSide,
			},
			Series:    seriesPorItem[it.ID],
			UltimaVez: ultimaPorExercicio[it.ExerciseID],
		}
		if e.Series == nil {
			e.Series = []Serie{}
		}
		if it.SubstitutedFromExerciseID.Valid {
			e.Substituiu = &Referencia{ID: it.SubstitutedFromExerciseID.Int64, Nome: it.SubstitutedFromName.String}
		}
		if it.TargetSets.Valid {
			e.Alvo = &Alvo{
				Series: it.TargetSets.Int32, RepsMin: it.TargetRepsMin.Int32, RepsMax: it.TargetRepsMax.Int32,
				DescansoS: inteiro(it.TargetRestSeconds), Notas: texto(it.TargetNotes),
			}
			// A carga alvo é do exercício original: com substituto, ela não vale.
			if !it.SubstitutedFromExerciseID.Valid {
				e.Alvo.CargaKg = decimal(it.TargetLoadKg)
			}
			// Com substituto, o histórico é de outro exercício e a faixa do plano pode não servir.
			if it.TargetSuggestProgression.Valid && it.TargetSuggestProgression.Bool && !it.SubstitutedFromExerciseID.Valid {
				e.Progressao = progressaoDupla(e.Exercicio, *e.Alvo, e.UltimaVez)
			}
		}
		sessao.Exercicios = append(sessao.Exercicios, e)
	}
	return sessao, nil
}
