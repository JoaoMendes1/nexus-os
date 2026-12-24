package academia

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Editar um treino já registrado: ao vivo, contado depois ou importado. A edição troca
// o conteúdo inteiro do treino pelo que veio no pedido, com o mesmo corpo do registro
// (TreinoFeitoPedido), numa transação só.
//
//   - Exercício que continua no treino mantém o item, com as notas e a marca de
//     substituição; o que saiu some com as séries. Um exercício repetido casa com a primeira
//     ocorrência ainda livre.
//   - As séries são regravadas do zero, na ordem do pedido: set_logs é a fonte da verdade, e
//     recordes, progresso e "última vez" saem dele, então se corrigem sozinhos.
//   - O XP não muda: o evento do treino já existe (chave sessao:N) e o motor nunca credita o
//     mesmo fato duas vezes. Editar corrige o dado; não é um treino novo.
//   - Data vazia mantém o dia. Dia diferente vira meio-dia do dia novo, como no registro.

// TreinoParaEditar é o treino concluído como a tela de edição precisa.
type TreinoParaEditar struct {
	SessaoID   int64                 `json:"sessao_id"`
	Data       string                `json:"data"` // AAAA-MM-DD no fuso do usuário
	TreinoID   *int64                `json:"treino_id"`
	Treino     *string               `json:"treino"`
	Importado  bool                  `json:"importado"`
	Notas      *string               `json:"notas"`
	Exercicios []ExercicioParaEditar `json:"exercicios"`
}

type ExercicioParaEditar struct {
	Exercicio Exercicio       `json:"exercicio"`
	Notas     *string         `json:"notas"`
	Series    []SerieAnterior `json:"series"`
}

// TreinoEditado é a resposta da edição.
type TreinoEditado struct {
	SessaoID int64  `json:"sessao_id"`
	Data     string `json:"data"`
	Series   int    `json:"series"`
}

const posicaoAfastada = 100000

func idDoTreino(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "sessao"), 10, 64)
	return id, err == nil && id > 0
}

// TreinoConcluido lê um treino concluído do usuário para editar.
func (s *Servico) TreinoConcluido(ctx context.Context, uid pgtype.UUID, sessao int64) (TreinoParaEditar, error) {
	var t TreinoParaEditar
	ws, err := s.q.BuscarTreinoConcluido(ctx, db.BuscarTreinoConcluidoParams{ID: sessao, UserID: uid})
	if errors.Is(err, pgx.ErrNoRows) {
		return t, naoEncontrado("treino concluído não encontrado")
	}
	if err != nil {
		return t, err
	}
	itens, err := s.q.ItensDoTreinoConcluido(ctx, db.ItensDoTreinoConcluidoParams{SessionID: sessao, UserID: uid})
	if err != nil {
		return t, err
	}
	series, err := s.q.ListarSeriesDaSessao(ctx, db.ListarSeriesDaSessaoParams{SessionID: sessao, UserID: uid})
	if err != nil {
		return t, err
	}
	t = TreinoParaEditar{
		SessaoID: ws.ID, Data: diaLocal(ws.StartedAt.Time, s.emissor.Fuso()).Format(formatoData),
		Treino: texto(nomeDaSessao(ws.Treino, ws.Variation)), Importado: ws.Imported, Notas: texto(ws.Notes),
		Exercicios: make([]ExercicioParaEditar, 0, len(itens)),
	}
	if ws.PlanWorkoutID.Valid {
		t.TreinoID = &ws.PlanWorkoutID.Int64
	}
	posicao := map[int64]int{}
	for _, it := range itens {
		if it.SkipReason.Valid && it.TotalSeries == 0 {
			continue // pulado: nada a corrigir, e a edição o mantém
		}
		posicao[it.ID] = len(t.Exercicios)
		t.Exercicios = append(t.Exercicios, ExercicioParaEditar{
			Exercicio: Exercicio{
				ID: it.ExerciseID, Nome: it.Name, Grupo: texto(it.MuscleGroup), MusculosSecundarios: it.SecondaryMuscles,
				Equipamento: texto(it.Equipment), UnidadeCarga: it.LoadUnit, UnidadeReps: it.RepsUnit,
				IncrementoKg: decimal(it.LoadStepKg), PorLado: it.PerSide, VideoURL: texto(it.VideoUrl),
				NotasSetup: texto(it.SetupNotes), Instrucoes: texto(it.Instructions), TemFoto: it.HasPhoto,
			},
			Notas: texto(it.Notes), Series: []SerieAnterior{},
		})
	}
	for _, l := range series {
		e := &t.Exercicios[posicao[l.SessionExerciseID]]
		e.Series = append(e.Series, SerieAnterior{
			Numero: l.SetNumber, CargaKg: decimal(l.LoadKg), Reps: inteiro(l.Reps), RIR: inteiro(l.Rir),
			Aquecimento: l.Warmup,
		})
	}
	return t, nil
}

// EditarTreino troca o conteúdo de um treino concluído pelo do pedido. Ou tudo muda, ou nada.
func (s *Servico) EditarTreino(ctx context.Context, uid pgtype.UUID, sessao int64, p TreinoFeitoPedido, agora time.Time) (TreinoEditado, error) {
	r := TreinoEditado{SessaoID: sessao}
	conteudo, err := s.validarConteudo(ctx, uid, p)
	if err != nil {
		return r, err
	}
	fuso := s.emissor.Fuso()
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		ws, err := q.BuscarTreinoConcluido(ctx, db.BuscarTreinoConcluidoParams{ID: sessao, UserID: uid})
		if errors.Is(err, pgx.ErrNoRows) {
			return naoEncontrado("treino concluído não encontrado")
		}
		if err != nil {
			return err
		}
		inicio, fim := ws.StartedAt, ws.FinishedAt
		r.Data = diaLocal(inicio.Time, fuso).Format(formatoData)
		if p.Data != "" && p.Data != r.Data {
			quando, data, err := horaDoTreino(p.Data, agora, fuso)
			if err != nil {
				return err
			}
			inicio = pgtype.Timestamptz{Time: quando, Valid: true}
			fim, r.Data = inicio, data
		}
		if err := exerciciosExistem(ctx, q, uid, p.Exercicios); err != nil {
			return err
		}

		antigos, err := q.ItensDoTreinoConcluido(ctx, db.ItensDoTreinoConcluidoParams{SessionID: sessao, UserID: uid})
		if err != nil {
			return err
		}
		if err := q.ApagarSeriesDaSessao(ctx, db.ApagarSeriesDaSessaoParams{SessionID: sessao, UserID: uid}); err != nil {
			return err
		}
		if err := q.AfastarPosicoesDaSessao(ctx, db.AfastarPosicoesDaSessaoParams{SessionID: sessao, UserID: uid}); err != nil {
			return err
		}
		usado := make([]bool, len(antigos))
		for i, ex := range p.Exercicios {
			posicao := int32(i + 1)
			item, feitoAgora := int64(0), false
			for j, a := range antigos {
				if !usado[j] && a.ExerciseID == ex.ExercicioID {
					usado[j], item, feitoAgora = true, a.ID, a.TotalSeries == 0
					break
				}
			}
			if item != 0 {
				err = q.PosicionarItemDaSessao(ctx, db.PosicionarItemDaSessaoParams{Position: posicao, ID: item, UserID: uid})
			} else {
				item, err = q.InserirExercicioNaPosicao(ctx, db.InserirExercicioNaPosicaoParams{
					UserID: uid, SessionID: sessao, ExerciseID: ex.ExercicioID, Position: posicao,
				})
			}
			if err != nil {
				return err
			}
			// Pulado que ganhou séries na edição acabou sendo feito.
			if feitoAgora && len(conteudo.series[i]) > 0 {
				if err := q.LimparMotivoDePular(ctx, db.LimparMotivoDePularParams{ID: item, UserID: uid}); err != nil {
					return err
				}
			}
			for _, v := range conteudo.series[i] {
				if _, err := q.RegistrarSerie(ctx, db.RegistrarSerieParams{
					UserID: uid, SessionExerciseID: item, LoadKg: v.carga, Reps: v.reps, Rir: v.rir, Warmup: v.aquecimento,
				}); err != nil {
					return err
				}
				r.Series++
			}
		}
		// Exercício pulado, sem séries, não aparece na edição: continua no fim, com o motivo.
		posicao := int32(len(p.Exercicios))
		for j, a := range antigos {
			if usado[j] || !a.SkipReason.Valid || a.TotalSeries > 0 {
				continue
			}
			posicao++
			if err := q.PosicionarItemDaSessao(ctx, db.PosicionarItemDaSessaoParams{Position: posicao, ID: a.ID, UserID: uid}); err != nil {
				return err
			}
		}
		if err := q.ApagarItensAfastados(ctx, db.ApagarItensAfastadosParams{SessionID: sessao, UserID: uid}); err != nil {
			return err
		}
		if err := q.AtualizarTreinoConcluido(ctx, db.AtualizarTreinoConcluidoParams{
			PlanWorkoutID: conteudo.treino, Notes: conteudo.notas, StartedAt: inicio, FinishedAt: fim, ID: sessao, UserID: uid,
		}); err != nil {
			return err
		}
		return s.gravarMemoriaSessaoTx(ctx, q, uid, sessao, conteudo.notas, inicio.Time)
	})
	if err != nil {
		return TreinoEditado{}, err
	}
	return r, nil
}

func (s *Servico) treinoParaEditar(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	id, ok := idDoTreino(r)
	if !ok {
		jsonhttp.Erro(w, http.StatusNotFound, "treino concluído não encontrado")
		return
	}
	t, err := s.TreinoConcluido(r.Context(), uid, id)
	if err != nil {
		responderErro(w, err, "ler treino para editar")
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, t)
}

func (s *Servico) editarTreino(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	id, ok := idDoTreino(r)
	if !ok {
		jsonhttp.Erro(w, http.StatusNotFound, "treino concluído não encontrado")
		return
	}
	var p TreinoFeitoPedido
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	editado, err := s.EditarTreino(r.Context(), uid, id, p, time.Now())
	if err != nil {
		responderErro(w, err, "editar treino")
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, editado)
}
