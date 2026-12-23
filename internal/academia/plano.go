package academia

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Tela de plano: ver e editar os exercícios de cada treino. Toda rota devolve os planos
// inteiros, como o treino ao vivo devolve o estado inteiro.

type ItemDoPlano struct {
	ID                int64     `json:"id"`
	Posicao           int32     `json:"posicao"`
	Exercicio         Exercicio `json:"exercicio"`
	Series            int32     `json:"series"`
	RepsMin           int32     `json:"reps_min"`
	RepsMax           int32     `json:"reps_max"`
	CargaKg           *float64  `json:"carga_kg"`
	DescansoS         *int32    `json:"descanso_s"`
	SugerirProgressao bool      `json:"sugerir_progressao"`
	Notas             *string   `json:"notas"`
}

type TreinoComExercicios struct {
	ID         int64         `json:"id"`
	Nome       string        `json:"nome"`
	Sequencia  int32         `json:"sequencia"`
	Exercicios []ItemDoPlano `json:"exercicios"`
	// Excessos são os músculos com séries demais neste treino.
	Excessos []Excesso `json:"excessos"`
}

type Plano struct {
	ID    int64  `json:"id"`
	Nome  string `json:"nome"`
	Ativo bool   `json:"ativo"`
	// Prioridades são grupos musculares que a recomendação do treino do dia favorece.
	Prioridades []string              `json:"prioridades"`
	Treinos     []TreinoComExercicios `json:"treinos"`
}

type pedidoPrioridades struct {
	Grupos []string `json:"grupos"`
}

// mudarPrioridades troca os grupos prioritários do plano. Só aceita grupos que existem nos
// exercícios do usuário, para a recomendação nunca procurar um grupo que não acha.
func (s *Servico) mudarPrioridades(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	id, ok := idDaURL(w, r, "plano")
	if !ok {
		return
	}
	var p pedidoPrioridades
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	existentes, err := s.q.GruposMuscularesDoUsuario(r.Context(), uid)
	if err != nil {
		jsonhttp.ErroInterno(w, "listar grupos", err)
		return
	}
	validos := map[string]string{}
	for _, g := range existentes {
		validos[normalizarNome(g)] = g
	}
	escolhidos := []string{}
	vistos := map[string]bool{}
	for _, g := range p.Grupos {
		nome, ok := validos[normalizarNome(g)]
		if !ok {
			jsonhttp.Erro(w, http.StatusBadRequest, "grupo muscular desconhecido: "+g)
			return
		}
		if !vistos[nome] {
			vistos[nome] = true
			escolhidos = append(escolhidos, nome)
		}
	}
	n, err := s.q.MudarPrioridadesDoPlano(r.Context(), db.MudarPrioridadesDoPlanoParams{ID: id, UserID: uid, PriorityGroups: escolhidos})
	if err != nil {
		jsonhttp.ErroInterno(w, "mudar prioridades", err)
		return
	}
	if n == 0 {
		jsonhttp.Erro(w, http.StatusNotFound, "plano não encontrado")
		return
	}
	s.responderPlanos(w, r, uid, http.StatusOK)
}

type pedidoItemDoPlano struct {
	ExercicioID       int64    `json:"exercicio_id"` // só ao adicionar
	Series            int32    `json:"series"`
	RepsMin           int32    `json:"reps_min"`
	RepsMax           int32    `json:"reps_max"`
	CargaKg           *float64 `json:"carga_kg"`
	DescansoS         *int32   `json:"descanso_s"`
	SugerirProgressao bool     `json:"sugerir_progressao"`
	Notas             *string  `json:"notas"`
}

type itemValidado struct {
	series, repsMin, repsMax int32
	carga                    pgtype.Float8
	descanso                 pgtype.Int4
	notas                    pgtype.Text
	sugerir                  bool
}

// Mesmos limites da importação, para um plano importado sempre poder ser editado.
func validarItemDoPlano(p pedidoItemDoPlano) (itemValidado, string) {
	v := itemValidado{series: p.Series, repsMin: p.RepsMin, repsMax: p.RepsMax, sugerir: p.SugerirProgressao}
	if p.Series < 1 || p.Series > 20 {
		return v, "séries entre 1 e 20"
	}
	if p.RepsMin < 1 || p.RepsMax < p.RepsMin || p.RepsMax > 1000 {
		return v, "faixa de repetições inválida (mínimo ≥ 1 e máximo ≥ mínimo)"
	}
	var msg string
	if v.carga, msg = kg(p.CargaKg, cargaMaximaKg, "carga"); msg != "" {
		return v, msg
	}
	if p.DescansoS != nil && (*p.DescansoS < 10 || *p.DescansoS > 900) {
		return v, "descanso entre 10 e 900 segundos"
	}
	if p.DescansoS != nil {
		v.descanso = pgtype.Int4{Int32: *p.DescansoS, Valid: true}
	}
	if v.notas, msg = textoOpcional(p.Notas, notasMaximas, "notas"); msg != "" {
		return v, msg
	}
	return v, ""
}

func (s *Servico) listarPlanos(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	s.responderPlanos(w, r, uid, http.StatusOK)
}

func (s *Servico) ativarPlano(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	id, ok := idDaURL(w, r, "plano")
	if !ok {
		return
	}
	err := pgx.BeginFunc(r.Context(), s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.PlanoDoUsuario(r.Context(), db.PlanoDoUsuarioParams{ID: id, UserID: uid}); err != nil {
			return err
		}
		// Dois passos: o índice de "um ativo por usuário" não aceita dois ativos nem por um instante.
		if err := q.DesativarPlanos(r.Context(), uid); err != nil {
			return err
		}
		return q.AtivarPlano(r.Context(), db.AtivarPlanoParams{ID: id, UserID: uid})
	})
	if s.falhou(w, err, "plano não encontrado", "ativar plano") {
		return
	}
	s.responderPlanos(w, r, uid, http.StatusOK)
}

func (s *Servico) adicionarAoPlano(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	treino, ok := idDaURL(w, r, "treino")
	if !ok {
		return
	}
	var p pedidoItemDoPlano
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	v, msg := validarItemDoPlano(p)
	if msg != "" {
		jsonhttp.Erro(w, http.StatusBadRequest, msg)
		return
	}
	if _, err := s.q.TreinoDoPlanoDoUsuario(r.Context(), db.TreinoDoPlanoDoUsuarioParams{ID: treino, UserID: uid}); s.falhou(w, err, "treino do plano não encontrado", "buscar treino do plano") {
		return
	}
	if !s.exercicioExiste(w, r, uid, p.ExercicioID) {
		return
	}
	err := pgx.BeginFunc(r.Context(), s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		pos, err := q.ProximaPosicaoNoTreino(r.Context(), db.ProximaPosicaoNoTreinoParams{PlanWorkoutID: treino, UserID: uid})
		if err != nil {
			return err
		}
		return q.CriarExercicioDoPlano(r.Context(), db.CriarExercicioDoPlanoParams{
			UserID: uid, PlanWorkoutID: treino, ExerciseID: p.ExercicioID, Position: pos,
			Sets: v.series, RepsMin: v.repsMin, RepsMax: v.repsMax, TargetLoadKg: v.carga,
			RestSeconds: v.descanso, SuggestProgression: v.sugerir, Notes: v.notas,
		})
	})
	if s.falhou(w, err, "treino do plano não encontrado", "adicionar exercício ao plano") {
		return
	}
	s.responderPlanos(w, r, uid, http.StatusCreated)
}

func (s *Servico) editarItemDoPlano(w http.ResponseWriter, r *http.Request) {
	uid, item, ok := s.itemDoPlano(w, r)
	if !ok {
		return
	}
	var p pedidoItemDoPlano
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	v, msg := validarItemDoPlano(p)
	if msg != "" {
		jsonhttp.Erro(w, http.StatusBadRequest, msg)
		return
	}
	err := s.q.AtualizarExercicioDoPlano(r.Context(), db.AtualizarExercicioDoPlanoParams{
		ID: item, UserID: uid, Sets: v.series, RepsMin: v.repsMin, RepsMax: v.repsMax,
		TargetLoadKg: v.carga, RestSeconds: v.descanso, SuggestProgression: v.sugerir, Notes: v.notas,
	})
	if s.falhou(w, err, "exercício do plano não encontrado", "editar exercício do plano") {
		return
	}
	s.responderPlanos(w, r, uid, http.StatusOK)
}

func (s *Servico) removerDoPlano(w http.ResponseWriter, r *http.Request) {
	uid, item, ok := s.itemDoPlano(w, r)
	if !ok {
		return
	}
	err := pgx.BeginFunc(r.Context(), s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		atual, err := q.BuscarExercicioDoPlano(r.Context(), db.BuscarExercicioDoPlanoParams{ID: item, UserID: uid})
		if err != nil {
			return err
		}
		if err := q.ApagarExercicioDoPlano(r.Context(), db.ApagarExercicioDoPlanoParams{ID: item, UserID: uid}); err != nil {
			return err
		}
		// Fecha o buraco: os de depois descem uma posição.
		if err := q.AfastarPosicoesDepoisDe(r.Context(), db.AfastarPosicoesDepoisDeParams{
			PlanWorkoutID: atual.PlanWorkoutID, UserID: uid, Position: atual.Position,
		}); err != nil {
			return err
		}
		return q.TrazerPosicoesAfastadas(r.Context(), db.TrazerPosicoesAfastadasParams{PlanWorkoutID: atual.PlanWorkoutID, UserID: uid})
	})
	if s.falhou(w, err, "exercício do plano não encontrado", "remover exercício do plano") {
		return
	}
	s.responderPlanos(w, r, uid, http.StatusOK)
}

type pedidoMover struct {
	Direcao string `json:"direcao"` // "cima" ou "baixo"
}

func (s *Servico) moverNoPlano(w http.ResponseWriter, r *http.Request) {
	uid, item, ok := s.itemDoPlano(w, r)
	if !ok {
		return
	}
	var p pedidoMover
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	delta := map[string]int32{"cima": -1, "baixo": 1}[p.Direcao]
	if delta == 0 {
		jsonhttp.Erro(w, http.StatusBadRequest, `direção precisa ser "cima" ou "baixo"`)
		return
	}
	err := pgx.BeginFunc(r.Context(), s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		atual, err := q.BuscarExercicioDoPlano(r.Context(), db.BuscarExercicioDoPlanoParams{ID: item, UserID: uid})
		if err != nil {
			return err
		}
		vizinho, err := q.ExercicioNaPosicao(r.Context(), db.ExercicioNaPosicaoParams{
			PlanWorkoutID: atual.PlanWorkoutID, UserID: uid, Position: atual.Position + delta,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // já é o primeiro (ou o último): nada a fazer
		}
		if err != nil {
			return err
		}
		// Troca em três passos, pela posição única: item vai para uma posição livre, o
		// vizinho ocupa a dele, e o item ocupa a do vizinho.
		if err := q.MudarPosicao(r.Context(), db.MudarPosicaoParams{ID: item, UserID: uid, Position: 1000000}); err != nil {
			return err
		}
		if err := q.MudarPosicao(r.Context(), db.MudarPosicaoParams{ID: vizinho, UserID: uid, Position: atual.Position}); err != nil {
			return err
		}
		return q.MudarPosicao(r.Context(), db.MudarPosicaoParams{ID: item, UserID: uid, Position: atual.Position + delta})
	})
	if s.falhou(w, err, "exercício do plano não encontrado", "mover exercício do plano") {
		return
	}
	s.responderPlanos(w, r, uid, http.StatusOK)
}

// itemDoPlano lê o id da URL e confere que o exercício do plano é de quem está logado.
func (s *Servico) itemDoPlano(w http.ResponseWriter, r *http.Request) (pgtype.UUID, int64, bool) {
	uid, ok := s.quem(w, r)
	if !ok {
		return uid, 0, false
	}
	item, ok := idDaURL(w, r, "item")
	if !ok {
		return uid, 0, false
	}
	_, err := s.q.BuscarExercicioDoPlano(r.Context(), db.BuscarExercicioDoPlanoParams{ID: item, UserID: uid})
	if s.falhou(w, err, "exercício do plano não encontrado", "buscar exercício do plano") {
		return uid, 0, false
	}
	return uid, item, true
}

// falhou responde o erro, se houver: "não encontrado" vira 404 com a mensagem dada.
func (s *Servico) falhou(w http.ResponseWriter, err error, naoEncontrado, operacao string) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, pgx.ErrNoRows) {
		jsonhttp.Erro(w, http.StatusNotFound, naoEncontrado)
		return true
	}
	jsonhttp.ErroInterno(w, operacao, err)
	return true
}

func (s *Servico) responderPlanos(w http.ResponseWriter, r *http.Request, uid pgtype.UUID, status int) {
	planos, err := s.montarPlanos(r.Context(), uid)
	if err != nil {
		jsonhttp.ErroInterno(w, "montar planos", err)
		return
	}
	grupos, err := s.q.GruposMuscularesDoUsuario(r.Context(), uid)
	if err != nil {
		jsonhttp.ErroInterno(w, "listar grupos", err)
		return
	}
	jsonhttp.Escrever(w, status, map[string]any{"planos": planos, "grupos": grupos})
}

func (s *Servico) montarPlanos(ctx context.Context, uid pgtype.UUID) ([]Plano, error) {
	linhas, err := s.q.ListarPlanos(ctx, uid)
	if err != nil {
		return nil, err
	}
	planos := make([]Plano, 0, len(linhas))
	for _, l := range linhas {
		p := Plano{ID: l.ID, Nome: l.Name, Ativo: l.Active, Prioridades: l.PriorityGroups, Treinos: []TreinoComExercicios{}}
		treinos, err := s.q.ListarTreinosDoPlano(ctx, db.ListarTreinosDoPlanoParams{PlanID: l.ID, UserID: uid})
		if err != nil {
			return nil, err
		}
		indice := map[int64]int{}
		for _, t := range treinos {
			indice[t.ID] = len(p.Treinos)
			p.Treinos = append(p.Treinos, TreinoComExercicios{ID: t.ID, Nome: t.Name, Sequencia: t.Sequence, Exercicios: []ItemDoPlano{}})
		}
		itens, err := s.q.ListarExerciciosDoPlano(ctx, db.ListarExerciciosDoPlanoParams{PlanID: l.ID, UserID: uid})
		if err != nil {
			return nil, err
		}
		for _, it := range itens {
			t := &p.Treinos[indice[it.PlanWorkoutID]]
			t.Exercicios = append(t.Exercicios, ItemDoPlano{
				ID: it.ID, Posicao: it.Position,
				Exercicio: Exercicio{
					ID: it.ExerciseID, Nome: it.Name, Grupo: texto(it.MuscleGroup), MusculosSecundarios: it.SecondaryMuscles,
					Equipamento: texto(it.Equipment), UnidadeCarga: it.LoadUnit, UnidadeReps: it.RepsUnit,
					IncrementoKg: decimal(it.LoadStepKg), PorLado: it.PerSide, VideoURL: texto(it.VideoUrl),
					NotasSetup: texto(it.SetupNotes), Instrucoes: texto(it.Instructions), TemFoto: it.HasPhoto,
				},
				Series: it.Sets, RepsMin: it.RepsMin, RepsMax: it.RepsMax, CargaKg: decimal(it.TargetLoadKg),
				DescansoS: inteiro(it.RestSeconds), SugerirProgressao: it.SuggestProgression, Notas: texto(it.Notes),
			})
		}
		for i := range p.Treinos {
			p.Treinos[i].Excessos = excessosDoPlano(p.Treinos[i].Exercicios, p.Prioridades)
		}
		planos = append(planos, p)
	}
	return planos, nil
}

type pedidoCriarPlano struct {
	Nome    string   `json:"nome"`
	Treinos []string `json:"treinos"`
}

type pedidoNome struct {
	Nome string `json:"nome"`
}

type pedidoReordenar struct {
	Itens []int64 `json:"itens"`
}

func (s *Servico) criarPlano(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var p pedidoCriarPlano
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if _, err := s.CriarPlano(r.Context(), uid, p.Nome, p.Treinos); err != nil {
		responderErro(w, err, "criar plano")
		return
	}
	s.responderPlanos(w, r, uid, http.StatusCreated)
}

func (s *Servico) renomearPlano(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	id, ok := idDaURL(w, r, "plano")
	if !ok {
		return
	}
	var p pedidoNome
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if err := s.RenomearPlano(r.Context(), uid, id, p.Nome); err != nil {
		responderErro(w, err, "renomear plano")
		return
	}
	s.responderPlanos(w, r, uid, http.StatusOK)
}

func (s *Servico) apagarPlano(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	id, ok := idDaURL(w, r, "plano")
	if !ok {
		return
	}
	if err := s.ApagarPlano(r.Context(), uid, id); err != nil {
		responderErro(w, err, "apagar plano")
		return
	}
	s.responderPlanos(w, r, uid, http.StatusOK)
}

func (s *Servico) adicionarTreinoAoPlano(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	planoID, ok := idDaURL(w, r, "plano")
	if !ok {
		return
	}
	var p pedidoNome
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if _, err := s.AdicionarTreinoAoPlano(r.Context(), uid, planoID, p.Nome); err != nil {
		responderErro(w, err, "adicionar treino ao plano")
		return
	}
	s.responderPlanos(w, r, uid, http.StatusCreated)
}

func (s *Servico) renomearTreinoDoPlano(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	id, ok := idDaURL(w, r, "treino")
	if !ok {
		return
	}
	var p pedidoNome
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if err := s.RenomearTreinoDoPlano(r.Context(), uid, id, p.Nome); err != nil {
		responderErro(w, err, "renomear treino do plano")
		return
	}
	s.responderPlanos(w, r, uid, http.StatusOK)
}

func (s *Servico) apagarTreinoDoPlano(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	id, ok := idDaURL(w, r, "treino")
	if !ok {
		return
	}
	if err := s.ApagarTreinoDoPlano(r.Context(), uid, id); err != nil {
		responderErro(w, err, "apagar treino do plano")
		return
	}
	s.responderPlanos(w, r, uid, http.StatusOK)
}

func (s *Servico) reordenarExerciciosDoTreino(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	treinoID, ok := idDaURL(w, r, "treino")
	if !ok {
		return
	}
	var p pedidoReordenar
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if err := s.ReordenarExerciciosDoTreino(r.Context(), uid, treinoID, p.Itens); err != nil {
		responderErro(w, err, "reordenar exercícios do treino")
		return
	}
	s.responderPlanos(w, r, uid, http.StatusOK)
}
