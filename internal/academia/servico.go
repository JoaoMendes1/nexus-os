// Package academia é o módulo de treino: catálogo de exercícios e sessão ao vivo, série por
// série. As regras do registro estão em docs/ARQUITETURA.md ("Treino ao vivo").
package academia

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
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
	CreditosDoDia(ctx context.Context, q *db.Queries, uid pgtype.UUID, quando time.Time) ([]xp.Credito, error)
	Fuso() *time.Location
	MetaDaSemana(metas []xp.Meta, inicio time.Time) int
}

// IndexadorMemoria calcula, fora da requisição, o vetor denso das memórias do usuário que
// ainda não têm um. Sem chave de embeddings, fica nil e a busca usa só o índice lexical.
type IndexadorMemoria func(ctx context.Context, uid pgtype.UUID)

type Servico struct {
	pool      *pgxpool.Pool
	q         *db.Queries
	usuario   Usuario
	emissor   Emissor
	mediaDir  string
	indexador IndexadorMemoria
}

func NovoServico(pool *pgxpool.Pool, usuario Usuario, emissor Emissor) *Servico {
	return &Servico{pool: pool, q: db.New(pool), usuario: usuario, emissor: emissor, mediaDir: "dados-midia"}
}

// DefinirMediaDir configura a pasta onde fotos próprias dos exercícios são salvas.
func (s *Servico) DefinirMediaDir(dir string) {
	if strings.TrimSpace(dir) != "" {
		s.mediaDir = strings.TrimSpace(dir)
	}
}

// DefinirIndexadorMemoria liga o gerador opcional de embeddings para notas de treino e regulagem.
func (s *Servico) DefinirIndexadorMemoria(fn IndexadorMemoria) {
	s.indexador = fn
}

// Rotas da academia, montadas em /api/academia atrás do login.
func (s *Servico) Rotas() http.Handler {
	r := chi.NewRouter()
	r.Get("/exercicios", s.listarExercicios)
	r.Post("/exercicios", s.criarExercicio)
	r.Put("/exercicios/{exercicio}", s.editarExercicio)
	r.Get("/exercicios/{exercicio}/foto", s.lerFotoExercicio)
	r.Put("/exercicios/{exercicio}/foto", s.salvarFotoExercicio)
	r.Delete("/exercicios/{exercicio}/foto", s.apagarFotoExercicio)
	r.Post("/exercicios/{exercicio}/juntar", s.juntarExercicio)
	r.Post("/importacao", s.importar)
	r.Get("/progresso", s.listarProgresso)
	r.Get("/progresso/{exercicio}", s.progressoDoExercicio)
	r.Get("/analise", s.analise)

	r.Get("/planos", s.listarPlanos)
	r.Post("/planos", s.criarPlano)
	r.Put("/planos/{plano}", s.renomearPlano)
	r.Delete("/planos/{plano}", s.apagarPlano)
	r.Post("/planos/{plano}/ativar", s.ativarPlano)
	r.Put("/planos/{plano}/prioridades", s.mudarPrioridades)
	r.Post("/planos/{plano}/treinos", s.adicionarTreinoAoPlano)
	r.Put("/plano-treinos/{treino}", s.renomearTreinoDoPlano)
	r.Delete("/plano-treinos/{treino}", s.apagarTreinoDoPlano)
	r.Post("/plano-treinos/{treino}/reordenar", s.reordenarExerciciosDoTreino)
	r.Post("/plano-treinos/{treino}/exercicios", s.adicionarAoPlano)
	r.Put("/plano-exercicios/{item}", s.editarItemDoPlano)
	r.Delete("/plano-exercicios/{item}", s.removerDoPlano)
	r.Post("/plano-exercicios/{item}/mover", s.moverNoPlano)

	r.Get("/treinador", s.treinador)
	r.Post("/treinador/resposta", s.responderTreinador)
	r.Put("/treinador/pausas", s.pausarGrupo)
	r.Post("/treinador/retomar", s.retomarGrupo)

	r.Put("/semana", s.adaptarSemana)
	r.Put("/checkin", s.salvarCheckin)
	r.Post("/atividades-marcadas", s.planejarAtividade)
	r.Delete("/atividades-marcadas/{atividade}", s.apagarAtividadePlanejada)
	r.Post("/atividades-marcadas/{atividade}/resposta", s.confirmarAtividade)

	r.Get("/agenda", s.agenda)
	r.Put("/descansos/{dia}", s.marcarDescanso)
	r.Delete("/descansos/{dia}", s.desmarcarDescanso)
	r.Post("/cardio", s.registrarCardio)
	r.Delete("/cardio/{cardio}", s.apagarCardio)

	r.Get("/treino-atual", s.treinoAtual)
	r.Get("/treinos-feitos/modelo", s.modeloDoTreino)
	r.Post("/treinos-feitos", s.registrarTreinoFeito)
	r.Get("/treinos-feitos/{sessao}", s.treinoParaEditar)
	r.Put("/treinos-feitos/{sessao}", s.editarTreino)
	r.Get("/treinos-feitos/{sessao}/sobras/{exercicio}", s.lerSobras)
	r.Put("/treinos-feitos/{sessao}/sobras/{exercicio}", s.anotarSobras)
	r.Post("/sessoes", s.comecar)
	r.Post("/sessoes/{sessao}/exercicios", s.adicionarExercicio)
	r.Post("/sessoes/{sessao}/exercicios/{exercicio}/trocar", s.trocarExercicio)
	r.Put("/sessoes/{sessao}/exercicios/{exercicio}/pulo", s.pularExercicio)
	r.Delete("/sessoes/{sessao}/exercicios/{exercicio}/pulo", s.desfazerPulo)
	r.Put("/sessoes/{sessao}/exercicios/{exercicio}/excesso", s.decidirExcesso)
	r.Put("/sessoes/{sessao}/exercicios/{exercicio}/observacao", s.anotarExercicio)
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
	lista, err := s.Exercicios(r.Context(), uid)
	if err != nil {
		jsonhttp.ErroInterno(w, "listar exercícios", err)
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, map[string]any{"exercicios": lista})
}

// Exercicios é o catálogo do usuário, em ordem de nome.
func (s *Servico) Exercicios(ctx context.Context, uid pgtype.UUID) ([]Exercicio, error) {
	linhas, err := s.q.ListarExercicios(ctx, uid)
	if err != nil {
		return nil, err
	}
	lista := make([]Exercicio, 0, len(linhas))
	for _, l := range linhas {
		lista = append(lista, Exercicio{
			ID: l.ID, Nome: l.Name, Grupo: texto(l.MuscleGroup), MusculosSecundarios: l.SecondaryMuscles,
			Equipamento: texto(l.Equipment), UnidadeCarga: l.LoadUnit, UnidadeReps: l.RepsUnit,
			IncrementoKg: decimal(l.LoadStepKg), PorLado: l.PerSide, VideoURL: texto(l.VideoUrl),
			NotasSetup: texto(l.SetupNotes), Instrucoes: texto(l.Instructions), TemFoto: l.HasPhoto,
		})
	}
	return lista, nil
}

type pedidoExercicio struct {
	Nome                string   `json:"nome"`
	Grupo               *string  `json:"grupo"`
	MusculosSecundarios []string `json:"musculos_secundarios"`
	Equipamento         *string  `json:"equipamento"`
	UnidadeCarga        string   `json:"unidade_carga"`
	UnidadeReps         string   `json:"unidade_reps"`
	IncrementoKg        *float64 `json:"incremento_kg"`
	PorLado             bool     `json:"por_lado"`
	VideoURL            *string  `json:"video_url"`
	NotasSetup          *string  `json:"notas_setup"`
	Instrucoes          *string  `json:"instrucoes"`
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
	ex, err := s.CriarExercicio(r.Context(), uid, p)
	if err != nil {
		responderErro(w, err, "criar exercício")
		return
	}
	jsonhttp.Escrever(w, http.StatusCreated, map[string]any{"exercicio": ex})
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
	// Curto começa só com os exercícios da versão curta.
	Curto bool `json:"curto"`
	// SemReposicao deixa de fora o exercício que ficou faltando em outro treino da semana.
	SemReposicao bool `json:"sem_reposicao"`
	// Leve começa com menos séries, sem subir a carga.
	Leve bool `json:"leve"`
	// SemEnxugar faz também o que o app tirou por excesso.
	SemEnxugar bool `json:"sem_enxugar"`
}

func (s *Servico) comecar(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var p pedidoComecar
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if err := s.Comecar(r.Context(), uid, p.TreinoID, ComoComecar{Curto: p.Curto, SemReposicao: p.SemReposicao, Leve: p.Leve, SemEnxugar: p.SemEnxugar}); err != nil {
		responderErro(w, err, "começar treino")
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

type pedidoTroca struct {
	ExercicioID int64 `json:"exercicio_id"`
	// Aprovado é o nome de um substituto da lista que ainda não está no catálogo.
	Aprovado string `json:"aprovado"`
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
	var p pedidoTroca
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if p.ExercicioID == 0 && p.Aprovado != "" {
		novo, ok, err := s.ExercicioAprovado(r.Context(), uid, p.Aprovado)
		if err == nil && !ok {
			err = naoEncontrado("esse substituto não está na lista de trocas aprovadas")
		}
		if err != nil {
			responderErro(w, err, "cadastrar substituto")
			return
		}
		p.ExercicioID = novo.ID
	}
	if err := s.TrocarNoTreinoAberto(r.Context(), uid, sessao, item, p.ExercicioID); err != nil {
		responderErro(w, err, "trocar exercício")
		return
	}
	s.responderEstado(w, r, uid, http.StatusOK)
}

type pedidoSerie struct {
	SessaoExercicioID int64    `json:"sessao_exercicio_id"`
	CargaKg           *float64 `json:"carga_kg"`
	Reps              *int32   `json:"reps"`
	RIR               *int32   `json:"rir"`
	Aquecimento       *bool    `json:"aquecimento,omitempty"`
}

func (s *Servico) registrarSerie(w http.ResponseWriter, r *http.Request) {
	uid, sessao, ok := s.sessaoAberta(w, r)
	if !ok {
		return
	}
	var p pedidoSerie
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if err := s.RegistrarSerie(r.Context(), uid, sessao, p); err != nil {
		responderErro(w, err, "registrar série")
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
	if err := s.CorrigirSerieComAquecimento(r.Context(), uid, serie.ID, p.CargaKg, p.Reps, p.RIR, p.Aquecimento); err != nil {
		responderErro(w, err, "corrigir série")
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
	if err := s.ApagarSerie(r.Context(), uid, serie.ID); err != nil {
		responderErro(w, err, "apagar série")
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
	conclusao, err := s.Concluir(r.Context(), uid, sessao, p.Notas)
	if err != nil {
		responderErro(w, err, "concluir treino")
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
	// Sem linha (já concluído ou de outra pessoa), volta pgx.ErrNoRows.
	inicio, err := q.ConcluirSessaoDeTreino(ctx, db.ConcluirSessaoDeTreinoParams{Notes: notas, ID: sessao, UserID: uid})
	if err != nil {
		return c, err
	}
	agora := time.Now()
	if err := s.gravarMemoriaSessaoTx(ctx, q, uid, sessao, notas, agora); err != nil {
		return c, err
	}
	// O XP conta no dia em que o treino começou, como na agenda: quem começa às 22h e termina
	// depois da meia-noite treinou naquele dia, não no seguinte.
	return s.contabilizar(ctx, q, uid, sessao, inicio.Time)
}

// acharRecordes compara as séries válidas de um treino com as anteriores e põe o nome de cada
// exercício.
func acharRecordes(itens []db.ListarExerciciosDaSessaoRow, atuais []serieComparavel, anteriores []db.SeriesAnterioresDosExerciciosDaSessaoRow) []Recorde {
	base := make([]serieComparavel, 0, len(anteriores))
	for _, l := range anteriores {
		if l.Warmup {
			continue
		}
		base = append(base, serieComparavel{exercicio: l.ExerciseID, carga: decimal(l.LoadKg), reps: inteiro(l.Reps)})
	}
	nomes := map[int64]string{}
	for _, it := range itens {
		nomes[it.ExerciseID] = it.Name
	}
	lista := recordes(atuais, base)
	for i := range lista {
		lista[i].Exercicio = nomes[lista[i].ExercicioID]
	}
	return lista
}

// contabilizar procura os recordes de um treino já concluído e conta o fato ao motor de XP,
// com a hora do treino (quando): um treino registrado depois rende no dia em que foi feito.
func (s *Servico) contabilizar(ctx context.Context, q *db.Queries, uid pgtype.UUID, sessao int64, quando time.Time) (Conclusao, error) {
	c := Conclusao{Creditos: []xp.Credito{}, Recordes: []Recorde{}}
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
	// Recordes e séries-alvo do plano olham só as séries válidas (sem aquecimento).
	exato := len(series) > 0
	atuais := make([]serieComparavel, 0, len(series))
	grupos := map[string]bool{}
	feitasPorExercicio := map[int64]int32{} // exercício do plano -> séries válidas feitas
	for _, l := range series {
		it := exercicioDoItem[l.SessionExerciseID]
		if !l.Reps.Valid || (it.LoadUnit == "kg" && !l.LoadKg.Valid) {
			exato = false
		}
		grupos[grupoMuscular(it.MuscleGroup)] = true
		if l.Warmup {
			continue
		}
		atuais = append(atuais, serieComparavel{exercicio: it.ExerciseID, carga: decimal(l.LoadKg), reps: inteiro(l.Reps)})
		doPlano := it.ExerciseID
		if it.SubstitutedFromExerciseID.Valid {
			doPlano = it.SubstitutedFromExerciseID.Int64
		}
		feitasPorExercicio[doPlano]++
	}
	c.Recordes = acharRecordes(itens, atuais, anteriores)
	for _, it := range itens {
		if it.TrimChoice.String == enxugoTirado { // o app tirou: não deixa o treino incompleto
			feitasPorExercicio[it.ExerciseID] = math.MaxInt32
		}
	}
	fatos, err := fatosParaMissoes(ctx, q, uid, sessao, atuais, anteriores, grupos, feitasPorExercicio)
	if err != nil {
		return c, err
	}
	fatos.SessaoID, fatos.Series, fatos.RegistroExato, fatos.Recordes = sessao, len(series), exato, len(c.Recordes)
	creditos, err := s.emissor.Emitir(ctx, q, uid, xp.TreinoConcluido, fmt.Sprintf("sessao:%d", sessao), quando, fatos)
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
	if err := s.Descartar(r.Context(), uid, sessao); err != nil {
		responderErro(w, err, "descartar treino")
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

// grupoMuscular segue a regra da recomendação: exercício sem grupo conta como "Outros".
func grupoMuscular(g pgtype.Text) string {
	if v := strings.TrimSpace(g.String); g.Valid && v != "" {
		return v
	}
	return "Outros"
}

// fatosParaMissoes conta o que as missões da semana olham (docs/GAMIFICACAO.md): grupos
// treinados, grupos do plano ativo, exercícios que melhoraram desde a última vez e se o
// treino do plano foi feito inteiro. Só conta fatos; quanto valem é assunto do motor de XP.
func fatosParaMissoes(ctx context.Context, q *db.Queries, uid pgtype.UUID, sessao int64,
	atuais []serieComparavel, anteriores []db.SeriesAnterioresDosExerciciosDaSessaoRow,
	grupos map[string]bool, feitasPorExercicio map[int64]int32) (xp.TreinoConcluidoPayload, error) {
	var p xp.TreinoConcluidoPayload
	for g := range grupos {
		p.Grupos = append(p.Grupos, g)
	}
	slices.Sort(p.Grupos)

	doPlano, err := q.GruposDosTreinosDoPlanoAtivo(ctx, uid)
	if err != nil {
		return p, err
	}
	for _, l := range doPlano {
		if !slices.Contains(p.GruposDoPlano, l.Grupo) {
			p.GruposDoPlano = append(p.GruposDoPlano, l.Grupo)
		}
	}
	slices.Sort(p.GruposDoPlano)

	// Melhorou: bateu a melhor marca da última vez em que o exercício foi feito (a mesma
	// comparação do recorde, só que contra um treino só).
	ultima := map[int64]pgtype.Timestamptz{}
	for _, l := range anteriores {
		if l.Warmup {
			continue
		}
		if u, ok := ultima[l.ExerciseID]; !ok || l.StartedAt.Time.After(u.Time) {
			ultima[l.ExerciseID] = l.StartedAt
		}
	}
	daUltimaVez := []serieComparavel{}
	for _, l := range anteriores {
		if l.Warmup {
			continue
		}
		if l.StartedAt.Time.Equal(ultima[l.ExerciseID].Time) {
			daUltimaVez = append(daUltimaVez, serieComparavel{exercicio: l.ExerciseID, carga: decimal(l.LoadKg), reps: inteiro(l.Reps)})
		}
	}
	p.Melhorados = len(recordes(atuais, daUltimaVez))

	treino, err := q.TreinoDoPlanoDaSessao(ctx, db.TreinoDoPlanoDaSessaoParams{ID: sessao, UserID: uid})
	if err != nil {
		return p, err
	}
	if !treino.Valid {
		pedidas, err := q.SeriesPedidasNoTreinoAdaptado(ctx, db.SeriesPedidasNoTreinoAdaptadoParams{ID: sessao, UserID: uid})
		p.Completo = len(pedidas) > 0
		for _, pr := range pedidas {
			p.Completo = p.Completo && feitasPorExercicio[pr.ExerciseID] >= pr.Sets
		}
		return p, err
	}
	previstas, err := q.SeriesPrevistasDoTreinoDoPlano(ctx, db.SeriesPrevistasDoTreinoDoPlanoParams{PlanWorkoutID: treino.Int64, UserID: uid})
	if err != nil {
		return p, err
	}
	p.Completo = len(previstas) > 0
	for _, pr := range previstas {
		if feitasPorExercicio[pr.ExerciseID] < pr.Sets {
			p.Completo = false
		}
	}
	return p, nil
}

// ContabilizarPendentes passa pelo motor de XP os treinos concluídos que ainda não passaram
// (o histórico importado antes de render XP), do mais antigo ao mais novo, como se cada um
// tivesse sido registrado na hora. Rodar de novo não faz nada: o evento de cada treino é
// único. Devolve o XP creditado.
func (s *Servico) ContabilizarPendentes(ctx context.Context, q *db.Queries, uid pgtype.UUID) (int32, error) {
	pendentes, err := q.SessoesSemXP(ctx, uid)
	if err != nil {
		return 0, err
	}
	var total int32
	for _, p := range pendentes {
		c, err := s.contabilizar(ctx, q, uid, p.ID, p.FinishedAt.Time)
		if err != nil {
			return total, err
		}
		for _, cr := range c.Creditos {
			total += cr.XP
		}
	}
	return total, nil
}

// ContabilizarTodosPendentes roda ContabilizarPendentes para cada usuário, no boot: o XP do
// histórico importado antes desta regra entra sem precisar importar de novo.
func (s *Servico) ContabilizarTodosPendentes(ctx context.Context) error {
	usuarios, err := s.q.UsuariosComSessaoSemXP(ctx)
	if err != nil {
		return err
	}
	for _, uid := range usuarios {
		err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			_, err := s.ContabilizarPendentes(ctx, s.q.WithTx(tx), uid)
			return err
		})
		if err != nil {
			return err
		}
	}
	return nil
}
