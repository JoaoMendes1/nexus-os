package academia

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/xp"
)

// TreinoDeHoje resume o que já foi treinado hoje. Sai do banco a cada leitura, e não da resposta
// de concluir, para a tela continuar igual quando a pessoa fecha o app e volta. Com mais de um
// treino no dia, soma todos.
type TreinoDeHoje struct {
	// Treinos são os nomes, o do plano primeiro; vazio quando só houve treino livre.
	Treinos []string `json:"treinos"`
	// Grupos vão do que teve mais séries ao que teve menos.
	Grupos  []string `json:"grupos"`
	Minutos *int     `json:"minutos"` // nil quando registrado depois (sem duração real)
	Series  int      `json:"series"`
	// Creditos é todo o XP do dia, com o de atividades e missões.
	Creditos []xp.Credito `json:"creditos"`
	Recordes []Recorde    `json:"recordes"`
}

// treinoDeHoje lê os treinos concluídos hoje; nil quando não houve nenhum.
func (s *Servico) treinoDeHoje(ctx context.Context, uid pgtype.UUID, agora time.Time) (*TreinoDeHoje, error) {
	hoje := diaLocal(agora, s.emissor.Fuso())
	treinos, err := s.q.TreinosDoPeriodo(ctx, db.TreinosDoPeriodoParams{
		UserID: uid, De: pgtype.Timestamptz{Time: hoje, Valid: true}, Ate: pgtype.Timestamptz{Time: hoje.AddDate(0, 0, 1), Valid: true},
	})
	if err != nil || len(treinos) == 0 {
		return nil, err
	}
	t := TreinoDeHoje{Treinos: []string{}, Recordes: []Recorde{}}
	grupos := map[string]int32{}
	minutos := 0
	for _, l := range treinos {
		if nome := nomeDaSessao(l.Treino, l.Variation); nome.Valid {
			t.Treinos = append(t.Treinos, nome.String)
		}
		t.Series += int(l.Series)
		if l.FinishedAt.Valid {
			minutos += int(l.FinishedAt.Time.Sub(l.StartedAt.Time).Round(time.Minute).Minutes())
		}

		itens, err := s.q.ListarExerciciosDaSessao(ctx, db.ListarExerciciosDaSessaoParams{SessionID: l.ID, UserID: uid})
		if err != nil {
			return nil, err
		}
		series, err := s.q.ListarSeriesDaSessao(ctx, db.ListarSeriesDaSessaoParams{SessionID: l.ID, UserID: uid})
		if err != nil {
			return nil, err
		}
		anteriores, err := s.q.SeriesAnterioresDosExerciciosDaSessao(ctx, db.SeriesAnterioresDosExerciciosDaSessaoParams{UserID: uid, SessionID: l.ID})
		if err != nil {
			return nil, err
		}
		porItem := map[int64]db.ListarExerciciosDaSessaoRow{}
		for _, it := range itens {
			porItem[it.ID] = it
		}
		var validas []serieComparavel
		for _, sr := range series {
			it := porItem[sr.SessionExerciseID]
			if sr.Warmup {
				continue
			}
			if it.MuscleGroup.Valid {
				grupos[it.MuscleGroup.String]++
			}
			validas = append(validas, serieComparavel{exercicio: it.ExerciseID, carga: decimal(sr.LoadKg), reps: inteiro(sr.Reps)})
		}
		t.Recordes = append(t.Recordes, acharRecordes(itens, validas, anteriores)...)
	}
	if minutos > 0 {
		t.Minutos = &minutos
	}
	t.Grupos = gruposEmOrdem(fatos{}, candidato{grupos: grupos})
	if t.Creditos, err = s.emissor.CreditosDoDia(ctx, s.q, uid, hoje); err != nil {
		return nil, err
	}
	return &t, nil
}
