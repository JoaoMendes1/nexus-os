package academia

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// "Quantas repetições ainda sobravam" respondido depois do treino. Só a sobra (rir) muda:
// carga, repetições e o resto do treino ficam como estão, ao contrário da edição, que regrava
// o treino inteiro.

// SobrasDoExercicio são as séries de um exercício num treino concluído, sem as de aquecimento.
type SobrasDoExercicio struct {
	Exercicio Exercicio       `json:"exercicio"`
	Data      time.Time       `json:"data"`
	Series    []SerieComSobra `json:"series"`
}

type SerieComSobra struct {
	ID      int64    `json:"id"`
	CargaKg *float64 `json:"carga_kg"`
	Reps    *int32   `json:"reps"`
	RIR     *int32   `json:"rir"`
}

type SobraPedido struct {
	ID  int64  `json:"id"`
	RIR *int32 `json:"rir"`
}

// Sobras lê as séries de um exercício num treino concluído do usuário.
func (s *Servico) Sobras(ctx context.Context, uid pgtype.UUID, sessao, exercicio int64) (SobrasDoExercicio, error) {
	r := SobrasDoExercicio{Series: []SerieComSobra{}}
	ws, err := s.q.BuscarTreinoConcluido(ctx, db.BuscarTreinoConcluidoParams{ID: sessao, UserID: uid})
	if errors.Is(err, pgx.ErrNoRows) {
		return r, naoEncontrado("treino concluído não encontrado")
	}
	if err != nil {
		return r, err
	}
	itens, err := s.q.ItensDoTreinoConcluido(ctx, db.ItensDoTreinoConcluidoParams{SessionID: sessao, UserID: uid})
	if err != nil {
		return r, err
	}
	series, err := s.q.ListarSeriesDaSessao(ctx, db.ListarSeriesDaSessaoParams{SessionID: sessao, UserID: uid})
	if err != nil {
		return r, err
	}
	r.Data = ws.StartedAt.Time
	// O mesmo exercício pode aparecer mais de uma vez no treino.
	doExercicio := map[int64]bool{}
	for _, it := range itens {
		if it.ExerciseID != exercicio {
			continue
		}
		doExercicio[it.ID] = true
		r.Exercicio = Exercicio{
			ID: it.ExerciseID, Nome: it.Name, Grupo: texto(it.MuscleGroup), MusculosSecundarios: it.SecondaryMuscles,
			Equipamento: texto(it.Equipment), UnidadeCarga: it.LoadUnit, UnidadeReps: it.RepsUnit,
			IncrementoKg: decimal(it.LoadStepKg), PorLado: it.PerSide, VideoURL: texto(it.VideoUrl),
			NotasSetup: texto(it.SetupNotes), Instrucoes: texto(it.Instructions), TemFoto: it.HasPhoto,
		}
	}
	for _, l := range series {
		if doExercicio[l.SessionExerciseID] && !l.Warmup {
			r.Series = append(r.Series, SerieComSobra{ID: l.ID, CargaKg: decimal(l.LoadKg), Reps: inteiro(l.Reps), RIR: inteiro(l.Rir)})
		}
	}
	if len(r.Series) == 0 {
		return r, naoEncontrado("este exercício não tem série nesse treino")
	}
	return r, nil
}

// AnotarSobras grava as respostas. Ou todas entram, ou nenhuma.
func (s *Servico) AnotarSobras(ctx context.Context, uid pgtype.UUID, sessao, exercicio int64, respostas []SobraPedido) error {
	if len(respostas) == 0 || len(respostas) > seriesPorExercicioMax {
		return invalido("responda pelo menos uma série")
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		for _, resp := range respostas {
			rir, msg := inteiroOpcional(resp.RIR, rirMaximo, "repetições que sobravam")
			if msg != "" {
				return invalido(msg)
			}
			if !rir.Valid {
				return invalido("diga quantas repetições ainda sobravam")
			}
			n, err := q.AnotarSobra(ctx, db.AnotarSobraParams{Rir: rir, ID: resp.ID, UserID: uid, SessionID: sessao, ExerciseID: exercicio})
			if err != nil {
				return err
			}
			if n == 0 {
				return naoEncontrado("série não encontrada nesse treino")
			}
		}
		return nil
	})
}

func (s *Servico) idsDaSobra(w http.ResponseWriter, r *http.Request) (uid pgtype.UUID, sessao, exercicio int64, ok bool) {
	if uid, ok = s.quem(w, r); !ok {
		return
	}
	if sessao, ok = idDaURL(w, r, "sessao"); !ok {
		return
	}
	exercicio, ok = idDaURL(w, r, "exercicio")
	return
}

func (s *Servico) lerSobras(w http.ResponseWriter, r *http.Request) {
	uid, sessao, exercicio, ok := s.idsDaSobra(w, r)
	if !ok {
		return
	}
	sobras, err := s.Sobras(r.Context(), uid, sessao, exercicio)
	if err != nil {
		responderErro(w, err, "ler séries do exercício")
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, sobras)
}

func (s *Servico) anotarSobras(w http.ResponseWriter, r *http.Request) {
	uid, sessao, exercicio, ok := s.idsDaSobra(w, r)
	if !ok {
		return
	}
	var p struct {
		Series []SobraPedido `json:"series"`
	}
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if err := s.AnotarSobras(r.Context(), uid, sessao, exercicio, p.Series); err != nil {
		responderErro(w, err, "anotar repetições que sobravam")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
