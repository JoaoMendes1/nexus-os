package academia

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Importação: catálogo, plano e histórico num arquivo JSON (formato em
// docs/exemplos/importacao.exemplo.json). Serve para trazer o plano e o histórico que
// existiam antes do app. O arquivo real fica fora do Git: tem dado pessoal.
//
// Regras:
//   - Tudo ou nada: um erro em qualquer parte recusa o arquivo inteiro, com a lista dos erros.
//   - Importar de novo não duplica: exercício e plano são atualizados pelo nome, e sessão
//     importada com a mesma data é pulada.
//   - O plano importado vira o plano ativo; os exercícios de cada treino são substituídos.
//   - Sessão do histórico entra concluída e marcada como importada, e rende XP como um
//     treino registrado depois, no dia em que foi feito (contado em ordem de data).
//   - Carga é sempre o total em kg, como no resto do app.

const limiteImportacao = 1 << 20 // 1 MB: um ano de treinos cabe com folga

type arquivoImportacao struct {
	Exercicios []pedidoExercicio `json:"exercicios"`
	Plano      *planoImportado   `json:"plano"`
	Historico  []sessaoImportada `json:"historico"`
}

type planoImportado struct {
	Nome string `json:"nome"`
	// Prioridades são grupos musculares (opcional); os que não existirem são ignorados.
	Prioridades []string          `json:"prioridades"`
	Treinos     []treinoImportado `json:"treinos"`
}

type treinoImportado struct {
	Nome       string               `json:"nome"`
	Exercicios []itemPlanoImportado `json:"exercicios"`
}

type itemPlanoImportado struct {
	Exercicio         string   `json:"exercicio"`
	Series            int32    `json:"series"`
	RepsMin           int32    `json:"reps_min"`
	RepsMax           int32    `json:"reps_max"`
	CargaKg           *float64 `json:"carga_kg"`
	DescansoS         *int32   `json:"descanso_s"`
	SugerirProgressao *bool    `json:"sugerir_progressao"`
	Notas             *string  `json:"notas"`
}

type sessaoImportada struct {
	// Data no formato 2026-12-14 (vira meio-dia UTC, para não mudar de dia no fuso do
	// Brasil) ou data e hora completas (RFC 3339).
	Data       string               `json:"data"`
	Treino     *string              `json:"treino"`
	Notas      *string              `json:"notas"`
	Exercicios []exercicioImportado `json:"exercicios"`
}

type exercicioImportado struct {
	Exercicio string           `json:"exercicio"`
	Notas     *string          `json:"notas"`
	Series    []serieImportada `json:"series"`
}

type serieImportada struct {
	CargaKg *float64 `json:"carga_kg"`
	Reps    *int32   `json:"reps"`
	RIR     *int32   `json:"rir"`
}

// ResumoImportacao diz o que entrou.
type ResumoImportacao struct {
	Exercicios     int `json:"exercicios"`
	Treinos        int `json:"treinos"`
	Sessoes        int `json:"sessoes"`
	SessoesPuladas int `json:"sessoes_puladas"`
	Series         int `json:"series"`
	// XP creditado pelos treinos novos (inclui recordes, metas e missões das semanas deles).
	XP int32 `json:"xp"`
}

func (s *Servico) importar(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var arq arquivoImportacao
	if !jsonhttp.LerAte(w, r, &arq, limiteImportacao) {
		return
	}
	if erros := validarImportacao(arq); len(erros) > 0 {
		jsonhttp.Escrever(w, http.StatusBadRequest, map[string]any{
			"erro":  "o arquivo tem erros; nada foi importado",
			"erros": erros,
		})
		return
	}

	var resumo ResumoImportacao
	err := pgx.BeginFunc(r.Context(), s.pool, func(tx pgx.Tx) error {
		var err error
		q := s.q.WithTx(tx)
		if resumo, err = aplicarImportacao(r.Context(), q, uid, arq); err != nil {
			return err
		}
		resumo.XP, err = s.ContabilizarPendentes(r.Context(), q, uid)
		return err
	})
	var faltando errExercicioDesconhecido
	if errors.As(err, &faltando) {
		jsonhttp.Escrever(w, http.StatusBadRequest, map[string]any{
			"erro":  "o arquivo tem erros; nada foi importado",
			"erros": []string{faltando.Error()},
		})
		return
	}
	if err != nil {
		jsonhttp.ErroInterno(w, "importar", err)
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, map[string]any{"resumo": resumo})
}

type errExercicioDesconhecido struct{ onde, nome string }

func (e errExercicioDesconhecido) Error() string {
	return fmt.Sprintf("%s: exercício %q não está no arquivo nem no catálogo", e.onde, e.nome)
}

// validarImportacao confere o arquivo inteiro antes de tocar no banco e devolve todos os
// erros de uma vez, cada um com o lugar onde está.
func validarImportacao(arq arquivoImportacao) []string {
	var erros []string
	erro := func(onde, msg string) { erros = append(erros, onde+": "+msg) }

	if len(arq.Exercicios) == 0 && arq.Plano == nil && len(arq.Historico) == 0 {
		return []string{"arquivo sem exercícios, plano ou histórico"}
	}
	nomes := map[string]bool{}
	for i, e := range arq.Exercicios {
		onde := fmt.Sprintf("exercicios[%d]", i)
		if _, msg := validarExercicio(e); msg != "" {
			erro(onde, msg)
		}
		n := strings.TrimSpace(e.Nome)
		if nomes[n] {
			erro(onde, fmt.Sprintf("%q aparece duas vezes", n))
		}
		nomes[n] = true
	}

	treinos := map[string]bool{}
	if p := arq.Plano; p != nil {
		if strings.TrimSpace(p.Nome) == "" {
			erro("plano", "dê um nome ao plano")
		}
		if len(p.Treinos) == 0 {
			erro("plano", "plano sem treinos")
		}
		for i, t := range p.Treinos {
			onde := fmt.Sprintf("plano.treinos[%d]", i)
			nome := strings.TrimSpace(t.Nome)
			if nome == "" {
				erro(onde, "treino sem nome")
			}
			if treinos[nome] {
				erro(onde, fmt.Sprintf("treino %q aparece duas vezes", nome))
			}
			treinos[nome] = true
			for j, it := range t.Exercicios {
				ondeItem := fmt.Sprintf("%s.exercicios[%d]", onde, j)
				if strings.TrimSpace(it.Exercicio) == "" {
					erro(ondeItem, "falta o exercício")
				}
				if it.Series < 1 || it.Series > 20 {
					erro(ondeItem, "séries entre 1 e 20")
				}
				if it.RepsMin < 1 || it.RepsMax < it.RepsMin || it.RepsMax > repsMaximas {
					erro(ondeItem, "faixa de repetições inválida (reps_min ≥ 1 e reps_max ≥ reps_min)")
				}
				if _, msg := kg(it.CargaKg, cargaMaximaKg, "carga"); msg != "" {
					erro(ondeItem, msg)
				}
				if it.DescansoS != nil && (*it.DescansoS < 10 || *it.DescansoS > 900) {
					erro(ondeItem, "descanso entre 10 e 900 segundos")
				}
				if _, msg := textoOpcional(it.Notas, notasMaximas, "notas"); msg != "" {
					erro(ondeItem, msg)
				}
			}
		}
	}

	for i, sessao := range arq.Historico {
		onde := fmt.Sprintf("historico[%d]", i)
		if _, err := lerData(sessao.Data); err != nil {
			erro(onde, "data inválida (use 2026-12-14)")
		}
		if sessao.Treino != nil && !treinos[strings.TrimSpace(*sessao.Treino)] {
			erro(onde, fmt.Sprintf("treino %q não está no plano do arquivo", *sessao.Treino))
		}
		if _, msg := textoOpcional(sessao.Notas, notasMaximas, "notas"); msg != "" {
			erro(onde, msg)
		}
		for j, e := range sessao.Exercicios {
			ondeEx := fmt.Sprintf("%s.exercicios[%d]", onde, j)
			if strings.TrimSpace(e.Exercicio) == "" {
				erro(ondeEx, "falta o exercício")
			}
			if _, msg := textoOpcional(e.Notas, notasMaximas, "notas"); msg != "" {
				erro(ondeEx, msg)
			}
			for k, serie := range e.Series {
				ondeSerie := fmt.Sprintf("%s.series[%d]", ondeEx, k)
				// Série importada pode vir sem carga e sem reps? Não: série sem nada não é
				// registro. O que não se sabe vai nas notas do exercício.
				if _, _, _, msg := valoresDaSerie(pedidoSerie{CargaKg: serie.CargaKg, Reps: serie.Reps, RIR: serie.RIR}); msg != "" {
					erro(ondeSerie, msg)
				}
			}
		}
	}
	return erros
}

func lerData(texto string) (time.Time, error) {
	if d, err := time.Parse(time.DateOnly, texto); err == nil {
		return d.Add(12 * time.Hour), nil
	}
	return time.Parse(time.RFC3339, texto)
}

func aplicarImportacao(ctx context.Context, q *db.Queries, uid pgtype.UUID, arq arquivoImportacao) (ResumoImportacao, error) {
	var resumo ResumoImportacao

	ids := map[string]int64{}
	for _, e := range arq.Exercicios {
		v, _ := validarExercicio(e)
		// Cadastro repetido que já foi juntado a outro: usa o que ficou, sem recriar nem mexer nele.
		absorveu, err := q.ExercicioQueAbsorveuNome(ctx, db.ExercicioQueAbsorveuNomeParams{UserID: uid, Nome: v.nome})
		if err == nil {
			ids[v.nome] = absorveu
			continue
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return resumo, err
		}
		id, err := q.SalvarExercicioImportado(ctx, db.SalvarExercicioImportadoParams{
			UserID: uid, Name: v.nome, MuscleGroup: v.grupo, Equipment: v.equipamento,
			LoadUnit: v.unidadeCarga, RepsUnit: v.unidadeReps, LoadStepKg: v.incremento, PerSide: v.porLado,
		})
		if err != nil {
			return resumo, err
		}
		ids[v.nome] = id
		resumo.Exercicios++
	}
	// Exercício citado no plano ou no histórico: do arquivo, ou já do catálogo.
	exercicio := func(onde, nome string) (int64, error) {
		nome = strings.TrimSpace(nome)
		if id, ok := ids[nome]; ok {
			return id, nil
		}
		id, err := q.BuscarExercicioPorNome(ctx, db.BuscarExercicioPorNomeParams{UserID: uid, Name: nome})
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, errExercicioDesconhecido{onde: onde, nome: nome}
		}
		if err == nil {
			ids[nome] = id
		}
		return id, err
	}

	treinos := map[string]int64{}
	if p := arq.Plano; p != nil {
		nome := strings.TrimSpace(p.Nome)
		plano, err := q.BuscarPlanoPorNome(ctx, db.BuscarPlanoPorNomeParams{UserID: uid, Name: nome})
		if errors.Is(err, pgx.ErrNoRows) {
			plano, err = q.CriarPlano(ctx, db.CriarPlanoParams{UserID: uid, Name: nome})
		}
		if err != nil {
			return resumo, err
		}
		if err := q.DesativarPlanos(ctx, uid); err != nil {
			return resumo, err
		}
		if err := q.AtivarPlano(ctx, db.AtivarPlanoParams{ID: plano, UserID: uid}); err != nil {
			return resumo, err
		}
		if len(p.Prioridades) > 0 {
			if _, err := q.MudarPrioridadesDoPlano(ctx, db.MudarPrioridadesDoPlanoParams{
				ID: plano, UserID: uid, PriorityGroups: limparPrioridades(p.Prioridades),
			}); err != nil {
				return resumo, err
			}
		}
		for i, t := range p.Treinos {
			treino, err := q.SalvarTreinoDoPlano(ctx, db.SalvarTreinoDoPlanoParams{
				UserID: uid, PlanID: plano, Name: strings.TrimSpace(t.Nome), Sequence: int32(i + 1),
			})
			if err != nil {
				return resumo, err
			}
			treinos[strings.TrimSpace(t.Nome)] = treino
			resumo.Treinos++
			if err := q.ApagarExerciciosDoTreinoDoPlano(ctx, db.ApagarExerciciosDoTreinoDoPlanoParams{PlanWorkoutID: treino, UserID: uid}); err != nil {
				return resumo, err
			}
			for j, it := range t.Exercicios {
				ex, err := exercicio(fmt.Sprintf("plano.treinos[%d].exercicios[%d]", i, j), it.Exercicio)
				if err != nil {
					return resumo, err
				}
				carga, _ := kg(it.CargaKg, cargaMaximaKg, "carga")
				notas, _ := textoOpcional(it.Notas, notasMaximas, "notas")
				var descanso pgtype.Int4
				if it.DescansoS != nil {
					descanso = pgtype.Int4{Int32: *it.DescansoS, Valid: true}
				}
				if err := q.CriarExercicioDoPlano(ctx, db.CriarExercicioDoPlanoParams{
					UserID: uid, PlanWorkoutID: treino, ExerciseID: ex, Position: int32(j + 1),
					Sets: it.Series, RepsMin: it.RepsMin, RepsMax: it.RepsMax, TargetLoadKg: carga,
					RestSeconds: descanso, SuggestProgression: it.SugerirProgressao == nil || *it.SugerirProgressao,
					Notes: notas,
				}); err != nil {
					return resumo, err
				}
			}
		}
		if err := q.ApagarTreinosDoPlanoDepoisDe(ctx, db.ApagarTreinosDoPlanoDepoisDeParams{
			PlanID: plano, UserID: uid, Sequence: int32(len(p.Treinos)),
		}); err != nil {
			return resumo, err
		}
	}

	for i, sessao := range arq.Historico {
		quando, _ := lerData(sessao.Data)
		inicio := pgtype.Timestamptz{Time: quando, Valid: true}
		existe, err := q.SessaoImportadaExiste(ctx, db.SessaoImportadaExisteParams{UserID: uid, StartedAt: inicio})
		if err != nil {
			return resumo, err
		}
		if existe {
			resumo.SessoesPuladas++
			continue
		}
		var treino pgtype.Int8
		if sessao.Treino != nil {
			treino = pgtype.Int8{Int64: treinos[strings.TrimSpace(*sessao.Treino)], Valid: true}
		}
		notas, _ := textoOpcional(sessao.Notas, notasMaximas, "notas")
		id, err := q.CriarSessaoImportada(ctx, db.CriarSessaoImportadaParams{
			UserID: uid, PlanWorkoutID: treino, StartedAt: inicio, Notes: notas,
		})
		if err != nil {
			return resumo, err
		}
		resumo.Sessoes++
		for j, e := range sessao.Exercicios {
			ex, err := exercicio(fmt.Sprintf("historico[%d].exercicios[%d]", i, j), e.Exercicio)
			if err != nil {
				return resumo, err
			}
			notasEx, _ := textoOpcional(e.Notas, notasMaximas, "notas")
			item, err := q.CriarExercicioDaSessaoImportado(ctx, db.CriarExercicioDaSessaoImportadoParams{
				UserID: uid, SessionID: id, ExerciseID: ex, Position: int32(j + 1), Notes: notasEx,
			})
			if err != nil {
				return resumo, err
			}
			for k, serie := range e.Series {
				carga, reps, rir, _ := valoresDaSerie(pedidoSerie{CargaKg: serie.CargaKg, Reps: serie.Reps, RIR: serie.RIR})
				if err := q.CriarSerieImportada(ctx, db.CriarSerieImportadaParams{
					UserID: uid, SessionExerciseID: item, SetNumber: int32(k + 1), LoadKg: carga, Reps: reps, Rir: rir,
				}); err != nil {
					return resumo, err
				}
				resumo.Series++
			}
		}
	}
	return resumo, nil
}

// limparPrioridades tira espaços, vazios e repetidos. A importação roda antes de os grupos
// existirem todos, então aqui não se confere contra os exercícios: grupo sem exercício só
// não pesa na recomendação.
func limparPrioridades(grupos []string) []string {
	limpos := []string{}
	vistos := map[string]bool{}
	for _, g := range grupos {
		g = strings.TrimSpace(g)
		if g == "" || vistos[normalizarNome(g)] {
			continue
		}
		vistos[normalizarNome(g)] = true
		limpos = append(limpos, g)
	}
	return limpos
}
