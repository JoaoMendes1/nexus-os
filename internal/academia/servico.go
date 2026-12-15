// Package academia é o módulo de treino: catálogo de exercícios e sessão ao vivo, série por
// série. As regras do registro estão em docs/ARQUITETURA.md ("Treino ao vivo").
package academia

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
	"github.com/JoaoMendes1/nexus-os/internal/xp"
)

// Usuario diz quem está logado. Vem do login (auth.UsuarioDoContexto); nos testes, de um
// valor fixo. O id nunca vem do corpo, da URL ou da query.
type Usuario func(context.Context) (pgtype.UUID, bool)

// Emissor recebe os eventos da academia (o motor de XP). A academia só conta o que
// aconteceu; quanto XP isso vale não é assunto dela.
type Emissor interface {
	Emitir(ctx context.Context, q *db.Queries, uid pgtype.UUID, tipo, chave string, quando time.Time, payload any) ([]xp.Credito, error)
}

type Servico struct {
	pool    *pgxpool.Pool
	q       *db.Queries
	usuario Usuario
	emissor Emissor
}

func NovoServico(pool *pgxpool.Pool, usuario Usuario, emissor Emissor) *Servico {
	return &Servico{pool: pool, q: db.New(pool), usuario: usuario, emissor: emissor}
}

// Rotas da academia, montadas em /api/academia atrás do login.
func (s *Servico) Rotas() http.Handler {
	r := chi.NewRouter()
	r.Get("/exercicios", s.listarExercicios)
	r.Post("/exercicios", s.criarExercicio)
	r.Post("/importacao", s.importar)
	r.Get("/progresso", s.listarProgresso)
	r.Get("/progresso/{exercicio}", s.progressoDoExercicio)

	r.Get("/planos", s.listarPlanos)
	r.Post("/planos/{plano}/ativar", s.ativarPlano)
	r.Post("/plano-treinos/{treino}/exercicios", s.adicionarAoPlano)
	r.Put("/plano-exercicios/{item}", s.editarItemDoPlano)
	r.Delete("/plano-exercicios/{item}", s.removerDoPlano)
	r.Post("/plano-exercicios/{item}/mover", s.moverNoPlano)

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
	v, msg := validarExercicio(p)
	if msg != "" {
		jsonhttp.Erro(w, http.StatusBadRequest, msg)
		return
	}

	id, err := s.q.CriarExercicio(r.Context(), db.CriarExercicioParams{
		UserID: uid, Name: v.nome, MuscleGroup: v.grupo, Equipment: v.equipamento,
		LoadUnit: v.unidadeCarga, RepsUnit: v.unidadeReps, LoadStepKg: v.incremento, PerSide: v.porLado,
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
		ID: id, Nome: v.nome, Grupo: texto(v.grupo), Equipamento: texto(v.equipamento),
		UnidadeCarga: v.unidadeCarga, UnidadeReps: v.unidadeReps, IncrementoKg: decimal(v.incremento),
		PorLado: v.porLado,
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
	var conclusao Conclusao
	err := pgx.BeginFunc(r.Context(), s.pool, func(tx pgx.Tx) error {
		var err error
		conclusao, err = s.fecharTreino(r.Context(), s.q.WithTx(tx), uid, sessao, notas)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		jsonhttp.Erro(w, http.StatusNotFound, "treino em andamento não encontrado")
		return
	}
	if err != nil {
		jsonhttp.ErroInterno(w, "concluir treino", err)
		return
	}
	estado, err := s.montarEstado(r.Context(), uid)
	if err != nil {
		jsonhttp.ErroInterno(w, "montar estado do treino", err)
		return
	}
	estado.Concluido = &conclusao
	jsonhttp.Escrever(w, http.StatusOK, estado)
}

// fecharTreino conclui o treino, procura recordes e conta o fato ao motor de XP, tudo na
// mesma transação: ou o treino fecha com o XP dele, ou nada muda.
func (s *Servico) fecharTreino(ctx context.Context, q *db.Queries, uid pgtype.UUID, sessao int64, notas pgtype.Text) (Conclusao, error) {
	c := Conclusao{Creditos: []xp.Credito{}, Recordes: []Recorde{}}
	n, err := q.ConcluirSessaoDeTreino(ctx, db.ConcluirSessaoDeTreinoParams{Notes: notas, ID: sessao, UserID: uid})
	if err != nil {
		return c, err
	}
	if n == 0 {
		return c, pgx.ErrNoRows
	}
	itens, err := q.ListarExerciciosDaSessao(ctx, db.ListarExerciciosDaSessaoParams{SessionID: sessao, UserID: uid})
	if err != nil {
		return c, err
	}
	series, err := q.ListarSeriesDaSessao(ctx, db.ListarSeriesDaSessaoParams{SessionID: sessao, UserID: uid})
	if err != nil {
		return c, err
	}
	anteriores, err := q.SeriesAnterioresDosExerciciosDaSessao(ctx, db.SeriesAnterioresDosExerciciosDaSessaoParams{UserID: uid, SessionID: sessao})
	if err != nil {
		return c, err
	}

	exercicioDoItem := map[int64]db.ListarExerciciosDaSessaoRow{}
	for _, it := range itens {
		exercicioDoItem[it.ID] = it
	}
	// Registro exato: toda série com as reps, e com a carga quando o exercício é em kg.
	exato := len(series) > 0
	atuais := make([]serieComparavel, 0, len(series))
	for _, l := range series {
		it := exercicioDoItem[l.SessionExerciseID]
		if !l.Reps.Valid || (it.LoadUnit == "kg" && !l.LoadKg.Valid) {
			exato = false
		}
		atuais = append(atuais, serieComparavel{exercicio: it.ExerciseID, carga: decimal(l.LoadKg), reps: inteiro(l.Reps)})
	}
	base := make([]serieComparavel, 0, len(anteriores))
	for _, l := range anteriores {
		base = append(base, serieComparavel{exercicio: l.ExerciseID, carga: decimal(l.LoadKg), reps: inteiro(l.Reps)})
	}
	c.Recordes = recordes(atuais, base)
	nomes := map[int64]string{}
	for _, it := range itens {
		nomes[it.ExerciseID] = it.Name
	}
	for i := range c.Recordes {
		c.Recordes[i].Exercicio = nomes[c.Recordes[i].ExercicioID]
	}

	creditos, err := s.emissor.Emitir(ctx, q, uid, xp.TreinoConcluido, fmt.Sprintf("sessao:%d", sessao), time.Now(), xp.TreinoConcluidoPayload{
		SessaoID: sessao, Series: len(series), RegistroExato: exato, Recordes: len(c.Recordes),
	})
	if err != nil {
		return c, err
	}
	if creditos != nil {
		c.Creditos = creditos
	}
	return c, nil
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
