// Package academia é o módulo de treino: catálogo de exercícios e sessão ao vivo, série por
// série. As regras do registro estão em docs/ARQUITETURA.md ("Treino ao vivo").
package academia

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Usuario diz quem está logado. Vem do login (auth.UsuarioDoContexto); nos testes, de um
// valor fixo. O id nunca vem do corpo, da URL ou da query.
type Usuario func(context.Context) (pgtype.UUID, bool)

type Servico struct {
	pool    *pgxpool.Pool
	q       *db.Queries
	usuario Usuario
}

func NovoServico(pool *pgxpool.Pool, usuario Usuario) *Servico {
	return &Servico{pool: pool, q: db.New(pool), usuario: usuario}
}

// Rotas da academia, montadas em /api/academia atrás do login.
func (s *Servico) Rotas() http.Handler {
	r := chi.NewRouter()
	r.Get("/exercicios", s.listarExercicios)
	r.Post("/exercicios", s.criarExercicio)

	r.Get("/treino-atual", s.treinoAtual)
	r.Post("/sessoes", s.comecar)
	r.Post("/sessoes/{sessao}/exercicios", s.adicionarExercicio)
	r.Post("/sessoes/{sessao}/exercicios/{exercicio}/trocar", s.trocarExercicio)
	r.Post("/sessoes/{sessao}/series", s.registrarSerie)
	r.Post("/sessoes/{sessao}/concluir", s.concluir)
	r.Delete("/sessoes/{sessao}", s.descartar)
	r.Put("/series/{serie}", s.corrigirSerie)
	r.Delete("/series/{serie}", s.apagarSerie)
	return r
}

// Catálogo

func (s *Servico) listarExercicios(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	linhas, err := s.q.ListarExercicios(r.Context(), uid)
	if err != nil {
		jsonhttp.ErroInterno(w, "listar exercícios", err)
		return
	}
	lista := make([]Exercicio, 0, len(linhas))
	for _, l := range linhas {
		lista = append(lista, Exercicio{
			ID: l.ID, Nome: l.Name, Grupo: texto(l.MuscleGroup), Equipamento: texto(l.Equipment),
			UnidadeCarga: l.LoadUnit, UnidadeReps: l.RepsUnit, IncrementoKg: decimal(l.LoadStepKg),
			PorLado: l.PerSide,
		})
	}
	jsonhttp.Escrever(w, http.StatusOK, map[string]any{"exercicios": lista})
}

type pedidoExercicio struct {
	Nome         string   `json:"nome"`
	Grupo        *string  `json:"grupo"`
	Equipamento  *string  `json:"equipamento"`
	UnidadeCarga string   `json:"unidade_carga"`
	UnidadeReps  string   `json:"unidade_reps"`
	IncrementoKg *float64 `json:"incremento_kg"`
	PorLado      bool     `json:"por_lado"`
}

func (s *Servico) criarExercicio(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var p pedidoExercicio
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	p.Nome = strings.TrimSpace(p.Nome)
	nome, msg := textoOpcional(&p.Nome, nomeMaximo, "nome")
	if msg == "" && !nome.Valid {
		msg = "dê um nome ao exercício"
	}
	if p.UnidadeCarga == "" {
		p.UnidadeCarga = "kg"
	}
	if p.UnidadeReps == "" {
		p.UnidadeReps = "reps"
	}
	if msg == "" && p.UnidadeCarga != "kg" && p.UnidadeCarga != "peso_corporal" {
		msg = "unidade de carga inválida"
	}
	if msg == "" && p.UnidadeReps != "reps" && p.UnidadeReps != "segundos" {
		msg = "unidade de repetição inválida"
	}
	var grupo, equip pgtype.Text
	var incremento pgtype.Float8
	if msg == "" {
		grupo, msg = textoOpcional(p.Grupo, textoCurtoMax, "grupo muscular")
	}
	if msg == "" {
		equip, msg = textoOpcional(p.Equipamento, textoCurtoMax, "equipamento")
	}
	if msg == "" {
		incremento, msg = kg(p.IncrementoKg, incrementoMaxKg, "incremento")
		if msg == "" && incremento.Valid && incremento.Float64 == 0 {
			msg = "o incremento precisa ser maior que zero"
		}
	}
	if msg != "" {
		jsonhttp.Erro(w, http.StatusBadRequest, msg)
		return
	}

	id, err := s.q.CriarExercicio(r.Context(), db.CriarExercicioParams{
		UserID: uid, Name: nome.String, MuscleGroup: grupo, Equipment: equip,
		LoadUnit: p.UnidadeCarga, RepsUnit: p.UnidadeReps, LoadStepKg: incremento, PerSide: p.PorLado,
	})
	if violouUnico(err) {
		jsonhttp.Erro(w, http.StatusConflict, "já existe um exercício com esse nome")
		return
	}
	if err != nil {
		jsonhttp.ErroInterno(w, "criar exercício", err)
		return
	}
	jsonhttp.Escrever(w, http.StatusCreated, map[string]any{"exercicio": Exercicio{
		ID: id, Nome: nome.String, Grupo: texto(grupo), Equipamento: texto(equip),
		UnidadeCarga: p.UnidadeCarga, UnidadeReps: p.UnidadeReps, IncrementoKg: decimal(incremento),
		PorLado: p.PorLado,
	}})
}

// Sessão

func (s *Servico) treinoAtual(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	s.responderEstado(w, r, uid, http.StatusOK)
}

type pedidoComecar struct {
	// TreinoID é o treino do plano; nil começa um treino livre.
	TreinoID *int64 `json:"treino_id"`
}

// comecar abre a sessão e copia para ela os exercícios do treino do plano, na ordem. Daqui
// em diante a sessão é independente: mudar o plano não mexe nela.
func (s *Servico) comecar(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var p pedidoComecar
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	ctx := r.Context()

	var treino pgtype.Int8
	if p.TreinoID != nil {
		existe, err := s.q.TreinoDoPlanoExiste(ctx, db.TreinoDoPlanoExisteParams{ID: *p.TreinoID, UserID: uid})
		if err != nil {
			jsonhttp.ErroInterno(w, "conferir treino do plano", err)
			return
		}
		if !existe {
			jsonhttp.Erro(w, http.StatusNotFound, "treino do plano não encontrado")
			return
		}
		treino = pgtype.Int8{Int64: *p.TreinoID, Valid: true}
	}

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		sessao, err := q.CriarSessaoDeTreino(ctx, db.CriarSessaoDeTreinoParams{UserID: uid, PlanWorkoutID: treino})
		if err != nil {
			return err
		}
		if !treino.Valid {
			return nil
		}
		itens, err := q.ListarExerciciosDoTreinoDoPlano(ctx, db.ListarExerciciosDoTreinoDoPlanoParams{
			PlanWorkoutID: treino.Int64, UserID: uid,
		})
		if err != nil {
			return err
		}
		for _, item := range itens {
			if _, err := q.AdicionarExercicioNaSessao(ctx, db.AdicionarExercicioNaSessaoParams{
				UserID: uid, SessionID: sessao, ExerciseID: item.ExerciseID,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if violouUnico(err) {
		jsonhttp.Erro(w, http.StatusConflict, "já existe um treino em andamento")
		return
	}
	if err != nil {
		jsonhttp.ErroInterno(w, "começar treino", err)
		return
	}
	s.responderEstado(w, r, uid, http.StatusCreated)
}

type pedidoExercicioNaSessao struct {
	ExercicioID int64 `json:"exercicio_id"`
}

func (s *Servico) adicionarExercicio(w http.ResponseWriter, r *http.Request) {
	uid, sessao, ok := s.sessaoAberta(w, r)
	if !ok {
		return
	}
	var p pedidoExercicioNaSessao
	if !jsonhttp.Ler(w, r, &p) || !s.exercicioExiste(w, r, uid, p.ExercicioID) {
		return
	}
	_, err := s.q.AdicionarExercicioNaSessao(r.Context(), db.AdicionarExercicioNaSessaoParams{
		UserID: uid, SessionID: sessao, ExerciseID: p.ExercicioID,
	})
	if violouUnico(err) {
		jsonhttp.Erro(w, http.StatusConflict, "o treino mudou ao mesmo tempo; tente de novo")
		return
	}
	if err != nil {
		jsonhttp.ErroInterno(w, "adicionar exercício", err)
		return
	}
	s.responderEstado(w, r, uid, http.StatusOK)
}

// trocarExercicio põe um substituto no lugar (aparelho ocupado, dor). Só antes da primeira
// série: depois disso as séries já feitas são do exercício original, e trocar mentiria
// sobre elas. Nesse caso o caminho é adicionar o substituto como exercício novo.
func (s *Servico) trocarExercicio(w http.ResponseWriter, r *http.Request) {
	uid, sessao, ok := s.sessaoAberta(w, r)
	if !ok {
		return
	}
	item, ok := idDaURL(w, r, "exercicio")
	if !ok {
		return
	}
	var p pedidoExercicioNaSessao
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	atual, ok := s.exercicioDaSessao(w, r, uid, sessao, item)
	if !ok || !s.exercicioExiste(w, r, uid, p.ExercicioID) {
		return
	}
	if atual.TotalSeries > 0 {
		jsonhttp.Erro(w, http.StatusConflict, "esse exercício já tem séries; adicione o substituto como exercício novo")
		return
	}
	if err := s.q.TrocarExercicioDaSessao(r.Context(), db.TrocarExercicioDaSessaoParams{
		ExerciseID: p.ExercicioID, ID: item, UserID: uid,
	}); err != nil {
		jsonhttp.ErroInterno(w, "trocar exercício", err)
		return
	}
	s.responderEstado(w, r, uid, http.StatusOK)
}

type pedidoSerie struct {
	SessaoExercicioID int64    `json:"sessao_exercicio_id"`
	CargaKg           *float64 `json:"carga_kg"`
	Reps              *int32   `json:"reps"`
	RIR               *int32   `json:"rir"`
}

// registrarSerie grava uma série com a carga e as reps reais. A carga pode mudar de uma
// série para outra: cada uma guarda a sua.
func (s *Servico) registrarSerie(w http.ResponseWriter, r *http.Request) {
	uid, sessao, ok := s.sessaoAberta(w, r)
	if !ok {
		return
	}
	var p pedidoSerie
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	carga, reps, rir, msg := valoresDaSerie(p)
	if msg != "" {
		jsonhttp.Erro(w, http.StatusBadRequest, msg)
		return
	}
	if _, ok := s.exercicioDaSessao(w, r, uid, sessao, p.SessaoExercicioID); !ok {
		return
	}
	_, err := s.q.RegistrarSerie(r.Context(), db.RegistrarSerieParams{
		UserID: uid, SessionExerciseID: p.SessaoExercicioID, LoadKg: carga, Reps: reps, Rir: rir,
	})
	if violouUnico(err) {
		// Dois toques quase juntos: o segundo perdeu a corrida pelo número da série.
		jsonhttp.Erro(w, http.StatusConflict, "a série foi registrada duas vezes ao mesmo tempo; confira a lista")
		return
	}
	if err != nil {
		jsonhttp.ErroInterno(w, "registrar série", err)
		return
	}
	s.responderEstado(w, r, uid, http.StatusCreated)
}

// corrigirSerie conserta um erro de digitação numa série do treino em andamento.
func (s *Servico) corrigirSerie(w http.ResponseWriter, r *http.Request) {
	uid, serie, ok := s.serieAberta(w, r)
	if !ok {
		return
	}
	var p pedidoSerie
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if p.SessaoExercicioID != 0 && p.SessaoExercicioID != serie.SessionExerciseID {
		jsonhttp.Erro(w, http.StatusBadRequest, "a série não muda de exercício")
		return
	}
	carga, reps, rir, msg := valoresDaSerie(p)
	if msg != "" {
		jsonhttp.Erro(w, http.StatusBadRequest, msg)
		return
	}
	if err := s.q.CorrigirSerie(r.Context(), db.CorrigirSerieParams{
		LoadKg: carga, Reps: reps, Rir: rir, ID: serie.ID, UserID: uid,
	}); err != nil {
		jsonhttp.ErroInterno(w, "corrigir série", err)
		return
	}
	s.responderEstado(w, r, uid, http.StatusOK)
}

// apagarSerie desfaz a última série de um exercício (tocou duas vezes, série que não
// aconteceu). Só a última: apagar uma do meio deixaria um buraco na numeração.
func (s *Servico) apagarSerie(w http.ResponseWriter, r *http.Request) {
	uid, serie, ok := s.serieAberta(w, r)
	if !ok {
		return
	}
	if !serie.IsLast {
		jsonhttp.Erro(w, http.StatusConflict, "só a última série do exercício pode ser apagada; corrija as outras")
		return
	}
	if err := s.q.ApagarSerie(r.Context(), db.ApagarSerieParams{ID: serie.ID, UserID: uid}); err != nil {
		jsonhttp.ErroInterno(w, "apagar série", err)
		return
	}
	s.responderEstado(w, r, uid, http.StatusOK)
}

type pedidoConcluir struct {
	Notas *string `json:"notas"`
}

func (s *Servico) concluir(w http.ResponseWriter, r *http.Request) {
	uid, sessao, ok := s.sessaoAberta(w, r)
	if !ok {
		return
	}
	var p pedidoConcluir
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	notas, msg := textoOpcional(p.Notas, notasMaximas, "notas")
	if msg != "" {
		jsonhttp.Erro(w, http.StatusBadRequest, msg)
		return
	}
	n, err := s.q.ConcluirSessaoDeTreino(r.Context(), db.ConcluirSessaoDeTreinoParams{Notes: notas, ID: sessao, UserID: uid})
	if err != nil {
		jsonhttp.ErroInterno(w, "concluir treino", err)
		return
	}
	if n == 0 {
		jsonhttp.Erro(w, http.StatusNotFound, "treino em andamento não encontrado")
		return
	}
	s.responderEstado(w, r, uid, http.StatusOK)
}

// descartar apaga um treino aberto por engano. Com alguma série registrada, recusa: aí o
// caminho é concluir, porque o que foi feito não some.
func (s *Servico) descartar(w http.ResponseWriter, r *http.Request) {
	uid, sessao, ok := s.sessaoAberta(w, r)
	if !ok {
		return
	}
	n, err := s.q.DescartarSessaoDeTreino(r.Context(), db.DescartarSessaoDeTreinoParams{ID: sessao, UserID: uid})
	if err != nil {
		jsonhttp.ErroInterno(w, "descartar treino", err)
		return
	}
	if n == 0 {
		jsonhttp.Erro(w, http.StatusConflict, "o treino já tem séries; conclua em vez de descartar")
		return
	}
	s.responderEstado(w, r, uid, http.StatusOK)
}

// Peças comuns

func (s *Servico) quem(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	uid, ok := s.usuario(r.Context())
	if !ok {
		jsonhttp.Erro(w, http.StatusUnauthorized, "você não está logado")
	}
	return uid, ok
}

// sessaoAberta lê o id da URL e confere que é um treino em andamento do usuário. De outro
// usuário, ou já concluído, é 404: não se confirma nem que o id existe.
func (s *Servico) sessaoAberta(w http.ResponseWriter, r *http.Request) (pgtype.UUID, int64, bool) {
	uid, ok := s.quem(w, r)
	if !ok {
		return uid, 0, false
	}
	id, ok := idDaURL(w, r, "sessao")
	if !ok {
		return uid, 0, false
	}
	aberta, err := s.q.SessaoEstaAberta(r.Context(), db.SessaoEstaAbertaParams{ID: id, UserID: uid})
	if err != nil {
		jsonhttp.ErroInterno(w, "conferir treino", err)
		return uid, 0, false
	}
	if !aberta {
		jsonhttp.Erro(w, http.StatusNotFound, "treino em andamento não encontrado")
		return uid, 0, false
	}
	return uid, id, true
}

func (s *Servico) exercicioDaSessao(w http.ResponseWriter, r *http.Request, uid pgtype.UUID, sessao, item int64) (db.BuscarExercicioDaSessaoRow, bool) {
	linha, err := s.q.BuscarExercicioDaSessao(r.Context(), db.BuscarExercicioDaSessaoParams{ID: item, UserID: uid})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && linha.SessionID != sessao) {
		jsonhttp.Erro(w, http.StatusNotFound, "exercício não encontrado neste treino")
		return linha, false
	}
	if err != nil {
		jsonhttp.ErroInterno(w, "buscar exercício do treino", err)
		return linha, false
	}
	return linha, true
}

func (s *Servico) exercicioExiste(w http.ResponseWriter, r *http.Request, uid pgtype.UUID, id int64) bool {
	existe, err := s.q.ExercicioExiste(r.Context(), db.ExercicioExisteParams{ID: id, UserID: uid})
	if err != nil {
		jsonhttp.ErroInterno(w, "conferir exercício", err)
		return false
	}
	if !existe {
		jsonhttp.Erro(w, http.StatusNotFound, "exercício não encontrado")
	}
	return existe
}

func (s *Servico) serieAberta(w http.ResponseWriter, r *http.Request) (pgtype.UUID, db.BuscarSerieAbertaRow, bool) {
	var serie db.BuscarSerieAbertaRow
	uid, ok := s.quem(w, r)
	if !ok {
		return uid, serie, false
	}
	id, ok := idDaURL(w, r, "serie")
	if !ok {
		return uid, serie, false
	}
	serie, err := s.q.BuscarSerieAberta(r.Context(), db.BuscarSerieAbertaParams{ID: id, UserID: uid})
	if errors.Is(err, pgx.ErrNoRows) {
		jsonhttp.Erro(w, http.StatusNotFound, "série não encontrada num treino em andamento")
		return uid, serie, false
	}
	if err != nil {
		jsonhttp.ErroInterno(w, "buscar série", err)
		return uid, serie, false
	}
	return uid, serie, true
}

func (s *Servico) responderEstado(w http.ResponseWriter, r *http.Request, uid pgtype.UUID, status int) {
	estado, err := s.montarEstado(r.Context(), uid)
	if err != nil {
		jsonhttp.ErroInterno(w, "montar estado do treino", err)
		return
	}
	jsonhttp.Escrever(w, status, estado)
}

func idDaURL(w http.ResponseWriter, r *http.Request, nome string) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, nome), 10, 64)
	if err != nil || id <= 0 {
		jsonhttp.Erro(w, http.StatusNotFound, "não encontrado")
		return 0, false
	}
	return id, true
}

func violouUnico(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
