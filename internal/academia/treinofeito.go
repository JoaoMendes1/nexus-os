package academia

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Treino registrado depois de feito (#15). Em vez de abrir o treino e mandar série por série,
// o usuário conta o treino inteiro de uma vez: pela tela "Registrar treino que já fiz" ou pelo
// Claude ("agachamento 4x10 com 60 kg, leg press 3x10 com 180 kg..."). O treino já nasce
// concluído, e recordes e XP contam como num treino ao vivo, no dia em que foi feito.

const (
	exerciciosPorTreinoMax = 40
	seriesPorExercicioMax  = 20
	formatoData            = "2006-01-02"
)

// SerieFeitaPedido é uma série contada depois: carga e reps (pelo menos um dos dois).
type SerieFeitaPedido struct {
	CargaKg     *float64 `json:"carga_kg"`
	Reps        *int32   `json:"reps"`
	RIR         *int32   `json:"rir"`
	Aquecimento bool     `json:"aquecimento,omitempty"`
}

type ExercicioFeitoPedido struct {
	ExercicioID int64              `json:"exercicio_id"`
	Series      []SerieFeitaPedido `json:"series"`
}

// TreinoFeitoPedido é o corpo de POST /treinos-feitos. Data vazia é hoje.
type TreinoFeitoPedido struct {
	TreinoID   *int64                 `json:"treino_id"`
	Data       string                 `json:"data"`
	Notas      *string                `json:"notas"`
	Exercicios []ExercicioFeitoPedido `json:"exercicios"`
}

// TreinoFeito é a resposta: o treino gravado e o que ele rendeu.
type TreinoFeito struct {
	SessaoID  int64     `json:"sessao_id"`
	Data      string    `json:"data"`
	Series    int       `json:"series"`
	Concluido Conclusao `json:"concluido"`
}

// horaDoTreino traduz a data do pedido para o instante gravado. Hoje vale "agora"; outro dia
// vale meio-dia daquele dia no fuso do usuário (a hora exata não importa para o histórico, e
// meio-dia nunca cai no dia vizinho por causa de fuso).
func horaDoTreino(data string, agora time.Time, fuso *time.Location) (time.Time, string, error) {
	hoje := agora.In(fuso).Format(formatoData)
	if data == "" || data == hoje {
		return agora, hoje, nil
	}
	dia, err := time.ParseInLocation(formatoData, data, fuso)
	if err != nil {
		return time.Time{}, "", invalido("data inválida; use AAAA-MM-DD")
	}
	if dia.Format(formatoData) > hoje {
		return time.Time{}, "", invalido("a data é no futuro")
	}
	if dia.Year() < 2000 {
		return time.Time{}, "", invalido("data antiga demais")
	}
	return dia.Add(12 * time.Hour), data, nil
}

// RegistrarTreinoFeito grava um treino já feito, com todas as séries, numa transação só: ou
// entra inteiro, com recordes e XP, ou nada muda. Pode coexistir com um treino aberto.
func (s *Servico) RegistrarTreinoFeito(ctx context.Context, uid pgtype.UUID, p TreinoFeitoPedido, agora time.Time) (TreinoFeito, error) {
	var r TreinoFeito
	quando, data, err := horaDoTreino(p.Data, agora, s.emissor.Fuso())
	if err != nil {
		return r, err
	}
	conteudo, err := s.validarConteudo(ctx, uid, p)
	if err != nil {
		return r, err
	}
	notas, validas, treino := conteudo.notas, conteudo.series, conteudo.treino
	var variacao pgtype.Text
	if p.TreinoID != nil && *p.TreinoID == idAdaptado {
		t, _, err := s.treinoAdaptadoDeAgora(ctx, uid, agora)
		if err != nil {
			return r, err
		}
		variacao = pgtype.Text{String: t.nome, Valid: true}
	}

	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := exerciciosExistem(ctx, q, uid, p.Exercicios); err != nil {
			return err
		}
		sessao, err := q.CriarSessaoConcluida(ctx, db.CriarSessaoConcluidaParams{
			UserID: uid, PlanWorkoutID: treino, Variation: variacao, Quando: pgtype.Timestamptz{Time: quando, Valid: true}, Notes: notas,
		})
		if err != nil {
			return err
		}
		for i, ex := range p.Exercicios {
			item, err := q.AdicionarExercicioNaSessao(ctx, db.AdicionarExercicioNaSessaoParams{
				UserID: uid, SessionID: sessao, ExerciseID: ex.ExercicioID,
			})
			if err != nil {
				return err
			}
			for _, v := range validas[i] {
				if _, err := q.RegistrarSerie(ctx, db.RegistrarSerieParams{
					UserID: uid, SessionExerciseID: item, LoadKg: v.carga, Reps: v.reps, Rir: v.rir, Warmup: v.aquecimento,
				}); err != nil {
					return err
				}
				r.Series++
			}
		}
		r.SessaoID = sessao
		if err := s.gravarMemoriaSessaoTx(ctx, q, uid, sessao, notas, quando); err != nil {
			return err
		}
		r.Concluido, err = s.contabilizar(ctx, q, uid, sessao, quando)
		return err
	})
	if err != nil {
		return TreinoFeito{}, err
	}
	r.Data = data
	return r, nil
}

// serieValida é uma série do pedido já conferida, nos tipos do banco.
type serieValida struct {
	carga       pgtype.Float8
	reps, rir   pgtype.Int4
	aquecimento bool
}

// conteudoValido é o pedido de treino feito conferido: o mesmo vale para registrar e editar.
type conteudoValido struct {
	notas  pgtype.Text
	series [][]serieValida // uma lista por exercício, na ordem do pedido
	treino pgtype.Int8     // treino do plano; inválido quando é treino livre
}

// validarConteudo confere tudo o que não depende de data: notas, exercícios, séries e o
// treino do plano. Os exercícios em si se conferem dentro da transação (exerciciosExistem).
func (s *Servico) validarConteudo(ctx context.Context, uid pgtype.UUID, p TreinoFeitoPedido) (conteudoValido, error) {
	var c conteudoValido
	notas, msg := textoOpcional(p.Notas, notasMaximas, "notas")
	if msg != "" {
		return c, invalido(msg)
	}
	c.notas = notas
	if len(p.Exercicios) == 0 {
		return c, invalido("conte pelo menos um exercício com uma série")
	}
	if len(p.Exercicios) > exerciciosPorTreinoMax {
		return c, invalido("exercícios demais num treino só")
	}
	c.series = make([][]serieValida, len(p.Exercicios))
	for i, ex := range p.Exercicios {
		if len(ex.Series) == 0 {
			return c, invalido(fmt.Sprintf("o %dº exercício está sem séries", i+1))
		}
		if len(ex.Series) > seriesPorExercicioMax {
			return c, invalido(fmt.Sprintf("séries demais no %dº exercício", i+1))
		}
		for _, se := range ex.Series {
			carga, reps, rir, msg := valoresDaSerie(pedidoSerie{CargaKg: se.CargaKg, Reps: se.Reps, RIR: se.RIR})
			if msg != "" {
				return c, invalido(fmt.Sprintf("%dº exercício: %s", i+1, msg))
			}
			c.series[i] = append(c.series[i], serieValida{carga, reps, rir, se.Aquecimento})
		}
	}
	if p.TreinoID != nil && *p.TreinoID != idAdaptado {
		existe, err := s.q.TreinoDoPlanoExiste(ctx, db.TreinoDoPlanoExisteParams{ID: *p.TreinoID, UserID: uid})
		if err != nil {
			return c, err
		}
		if !existe {
			return c, naoEncontrado("treino do plano não encontrado")
		}
		c.treino = pgtype.Int8{Int64: *p.TreinoID, Valid: true}
	}
	return c, nil
}

func exerciciosExistem(ctx context.Context, q *db.Queries, uid pgtype.UUID, lista []ExercicioFeitoPedido) error {
	for _, ex := range lista {
		existe, err := q.ExercicioExiste(ctx, db.ExercicioExisteParams{ID: ex.ExercicioID, UserID: uid})
		if err != nil {
			return err
		}
		if !existe {
			return naoEncontrado("exercício não encontrado")
		}
	}
	return nil
}

// ModeloDoTreino são os exercícios de um treino do plano com a meta e a última vez: o que
// a tela usa para já vir preenchida.
func (s *Servico) ModeloDoTreino(ctx context.Context, uid pgtype.UUID, treinoID int64) ([]ItemDoDia, error) {
	if treinoID == idAdaptado {
		t, _, err := s.treinoAdaptadoDeAgora(ctx, uid, time.Now())
		return t.itens, err
	}
	existe, err := s.q.TreinoDoPlanoExiste(ctx, db.TreinoDoPlanoExisteParams{ID: treinoID, UserID: uid})
	if err != nil {
		return nil, err
	}
	if !existe {
		return nil, naoEncontrado("treino do plano não encontrado")
	}
	return s.exerciciosDoTreino(ctx, uid, treinoID)
}

func (s *Servico) registrarTreinoFeito(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var p TreinoFeitoPedido
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	feito, err := s.RegistrarTreinoFeito(r.Context(), uid, p, time.Now())
	if err != nil {
		responderErro(w, err, "registrar treino feito")
		return
	}
	jsonhttp.Escrever(w, http.StatusCreated, feito)
}

func (s *Servico) modeloDoTreino(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.URL.Query().Get("treino"), 10, 64)
	if err != nil || id < 0 {
		jsonhttp.Erro(w, http.StatusNotFound, "treino do plano não encontrado")
		return
	}
	itens, err := s.ModeloDoTreino(r.Context(), uid, id)
	if err != nil {
		responderErro(w, err, "modelo do treino")
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, map[string]any{"exercicios": itens})
}
