package academia

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
)

// montarEstado lê o treino em andamento (se houver) e o treino recomendado para hoje.
func (s *Servico) montarEstado(ctx context.Context, uid pgtype.UUID) (Estado, error) {
	estado := Estado{Treinos: []TreinoDoPlano{}, Semana: []TreinoDaSemana{}}

	treinos, err := s.q.ListarTreinosDoPlanoAtivo(ctx, uid)
	if err != nil {
		return estado, err
	}
	for _, t := range treinos {
		estado.Treinos = append(estado.Treinos, TreinoDoPlano{ID: t.ID, Nome: t.Name, Plano: t.PlanName})
	}
	agora := time.Now()
	rec, semana, err := s.Recomendar(ctx, uid, agora)
	if err != nil {
		return estado, err
	}
	estado.Semana = semana
	if rec != nil {
		estado.Proximo = &rec.Treino
	}

	aberta, err := s.q.BuscarSessaoAberta(ctx, uid)
	if errors.Is(err, pgx.ErrNoRows) {
		if estado.Reposicao, err = s.Repor(ctx, uid, agora); err != nil {
			return estado, err
		}
		if rec != nil {
			t, err := s.Treinador(ctx, uid, agora)
			if err != nil {
				return estado, err
			}
			dia, err := time.ParseInLocation(formatoData, rec.Data, s.emissor.Fuso())
			if err != nil {
				return estado, err
			}
			rec.Prontidao = t.Hoje
			hoje := diaLocal(agora, s.emissor.Fuso())
			if dia.After(hoje) {
				rec.Prontidao = avaliarProntidao(entradaDaProntidao{amanha: true})
				if t.Amanha != nil && dia.Equal(hoje.AddDate(0, 0, 1)) {
					rec.Prontidao = *t.Amanha
				}
			}
			item, err := s.itemParaRepor(ctx, uid, estado.Reposicao, rec.Treino.ID, dia)
			if err != nil {
				return estado, err
			}
			if item != nil && !cabeRepor(rec.Exercicios, *item) {
				estado.Reposicao.naoCabe(item.Exercicio.ID)
				item = nil
			}
			if item != nil {
				rec.Exercicios = encaixar(rec.Exercicios, *item)
			}
		}
		estado.Recomendacao = rec
		estado.Feito, err = s.treinoDeHoje(ctx, uid, agora)
		return estado, err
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

func (s *Servico) montarSessao(ctx context.Context, uid pgtype.UUID, aberta db.BuscarSessaoAbertaRow) (SessaoAtual, error) {
	sessao := SessaoAtual{
		ID: aberta.ID, IniciadaEm: aberta.StartedAt.Time, Treino: texto(nomeDaSessao(aberta.PlanWorkoutName, aberta.Variation)),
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
			Aquecimento: l.Warmup,
		})
	}
	ultimaPorExercicio := map[int64]*UltimaVez{}
	for _, l := range anteriores {
		u := ultimaPorExercicio[l.ExerciseID]
		if u == nil {
			u = &UltimaVez{Data: l.StartedAt.Time, Importado: l.Imported, Notas: texto(l.NotasExercicio)}
			ultimaPorExercicio[l.ExerciseID] = u
		}
		u.Series = append(u.Series, SerieAnterior{
			Numero: l.SetNumber, CargaKg: decimal(l.LoadKg), Reps: inteiro(l.Reps), RIR: inteiro(l.Rir),
			Aquecimento: l.Warmup,
		})
	}

	fuso := s.emissor.Fuso()
	memoriasCache := map[int64][]MemoriaCurta{}
	for _, it := range itens {
		if _, ok := memoriasCache[it.ExerciseID]; !ok {
			mems, err := s.q.MemoriasRecentesDoExercicio(ctx, db.MemoriasRecentesDoExercicioParams{
				UserID: uid, ExerciseID: pgtype.Int8{Int64: it.ExerciseID, Valid: true},
			})
			if err == nil && len(mems) > 0 {
				lista := make([]MemoriaCurta, 0, len(mems))
				for _, m := range mems {
					lista = append(lista, MemoriaCurta{
						ID: m.ID, Tipo: m.Kind, Titulo: m.Title, Texto: m.Content,
						Data: diaLocal(m.OccurredAt.Time, fuso).Format(formatoData),
					})
				}
				memoriasCache[it.ExerciseID] = lista
			} else {
				memoriasCache[it.ExerciseID] = nil
			}
		}

		e := ExercicioDaSessao{
			ID: it.ID, Posicao: it.Position,
			Exercicio: Exercicio{
				ID: it.ExerciseID, Nome: it.Name, Grupo: texto(it.MuscleGroup), MusculosSecundarios: it.SecondaryMuscles,
				Equipamento: texto(it.Equipment), UnidadeCarga: it.LoadUnit, UnidadeReps: it.RepsUnit,
				IncrementoKg: decimal(it.LoadStepKg), PorLado: it.PerSide, VideoURL: texto(it.VideoUrl),
				NotasSetup: texto(it.SetupNotes), Instrucoes: texto(it.Instructions), TemFoto: it.HasPhoto,
			},
			Series:     seriesPorItem[it.ID],
			UltimaVez:  ultimaPorExercicio[it.ExerciseID],
			Memorias:   memoriasCache[it.ExerciseID],
			Pulado:     texto(it.SkipReason),
			Observacao: texto(it.Notes),
			Reposicao:  it.MakeupSets.Valid,
			Leve:       it.HoldLoad,
			Tirado:     it.TrimChoice.String == enxugoTirado,
			mantido:    it.TrimChoice.String == enxugoMantido,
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
				DescansoS: inteiro(it.TargetRestSeconds),
			}
			if it.MakeupSets.Valid {
				e.Alvo.Series = int32(it.MakeupSets.Int16)
			}
			if it.OwnTargetSets.Valid {
				e.Alvo.Series = int32(it.OwnTargetSets.Int16)
			}
			// A carga alvo e a nota ("banco a 30°") são do exercício original: com substituto, não valem.
			if !it.SubstitutedFromExerciseID.Valid {
				e.Alvo.CargaKg = decimal(it.TargetLoadKg)
				e.Alvo.Notas = texto(it.TargetNotes)
			}
			// Com substituto, o histórico é de outro exercício e a faixa do plano pode não servir.
			if it.TargetSuggestProgression.Valid && it.TargetSuggestProgression.Bool && !it.SubstitutedFromExerciseID.Valid {
				e.Progressao = progressaoDupla(e.Exercicio, *e.Alvo, e.UltimaVez)
				if it.HoldLoad {
					e.Progressao = segurar(e.Progressao)
				}
			}
		}
		sessao.Exercicios = append(sessao.Exercicios, e)
	}

	if err := s.avaliarSessao(ctx, uid, sessao.Exercicios); err != nil {
		return sessao, err
	}

	if err := s.porTrocas(ctx, uid, sessao.Exercicios); err != nil {
		return sessao, err
	}

	parados, err := s.platos(ctx, uid, diaLocal(time.Now(), fuso))
	if err != nil {
		return sessao, err
	}
	for i := range sessao.Exercicios {
		for j := range parados {
			if parados[j].ExercicioID == sessao.Exercicios[i].Exercicio.ID {
				sessao.Exercicios[i].Parado = &parados[j]
			}
		}
	}

	noTreino, faltaPeso := map[int64]bool{}, false
	for _, e := range sessao.Exercicios {
		noTreino[e.Exercicio.ID] = true
		faltaPeso = faltaPeso || !temCarga(e.UltimaVez)
	}
	if faltaPeso {
		candidatos, err := s.exerciciosComCarga(ctx, uid)
		if err != nil {
			return sessao, err
		}
		for i := range sessao.Exercicios {
			if e := &sessao.Exercicios[i]; !temCarga(e.UltimaVez) {
				e.Parecido = maisParecido(e.Exercicio, candidatos, noTreino)
			}
		}
	}
	return sessao, nil
}
