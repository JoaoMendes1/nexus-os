package academia

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
)

// Regras do plano, do catálogo e do treino aberto que o servidor MCP também usa. A tela do
// app edita o plano item por item; a conversa manda o treino inteiro de uma vez, como o
// corrigir_treino faz com um treino concluído.

// Planos devolve todos os planos do usuário, com os treinos e os exercícios de cada um.
func (s *Servico) Planos(ctx context.Context, uid pgtype.UUID) ([]Plano, error) {
	return s.montarPlanos(ctx, uid)
}

// ItemPlanoPedido é um exercício do treino do plano como deve ficar.
type ItemPlanoPedido struct {
	ExercicioID       int64
	Series            int32
	RepsMin           int32
	RepsMax           int32
	CargaKg           *float64
	DescansoS         *int32
	SugerirProgressao bool
	Notas             *string
}

// DefinirExerciciosDoTreino troca a lista inteira de exercícios de um treino do plano, na
// ordem dada. Tudo numa transação: ou o treino fica como pedido, ou nada muda. Treinos já
// feitos não mudam, porque a sessão copia os exercícios do plano quando começa.
func (s *Servico) DefinirExerciciosDoTreino(ctx context.Context, uid pgtype.UUID, treinoID int64, itens []ItemPlanoPedido) error {
	if len(itens) == 0 {
		return invalido("o treino precisa de pelo menos um exercício")
	}
	if len(itens) > 40 {
		return invalido("no máximo 40 exercícios por treino")
	}
	validados := make([]itemValidado, 0, len(itens))
	vistos := map[int64]bool{}
	for i, it := range itens {
		v, msg := validarItemDoPlano(pedidoItemDoPlano{
			Series: it.Series, RepsMin: it.RepsMin, RepsMax: it.RepsMax, CargaKg: it.CargaKg,
			DescansoS: it.DescansoS, SugerirProgressao: it.SugerirProgressao, Notas: it.Notas,
		})
		if msg != "" {
			return invalido(fmt.Sprintf("exercício %d: %s", i+1, msg))
		}
		if vistos[it.ExercicioID] {
			return invalido(fmt.Sprintf("exercício %d aparece duas vezes no treino", i+1))
		}
		vistos[it.ExercicioID] = true
		validados = append(validados, v)
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.TreinoDoPlanoDoUsuario(ctx, db.TreinoDoPlanoDoUsuarioParams{ID: treinoID, UserID: uid}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return naoEncontrado("treino do plano não encontrado")
			}
			return err
		}
		for _, it := range itens {
			existe, err := q.ExercicioExiste(ctx, db.ExercicioExisteParams{ID: it.ExercicioID, UserID: uid})
			if err != nil {
				return err
			}
			if !existe {
				return naoEncontrado("exercício não encontrado no catálogo")
			}
		}
		if err := q.ApagarExerciciosDoTreinoDoPlano(ctx, db.ApagarExerciciosDoTreinoDoPlanoParams{PlanWorkoutID: treinoID, UserID: uid}); err != nil {
			return err
		}
		for i, it := range itens {
			v := validados[i]
			if err := q.CriarExercicioDoPlano(ctx, db.CriarExercicioDoPlanoParams{
				UserID: uid, PlanWorkoutID: treinoID, ExerciseID: it.ExercicioID, Position: int32(i + 1),
				Sets: v.series, RepsMin: v.repsMin, RepsMax: v.repsMax, TargetLoadKg: v.carga,
				RestSeconds: v.descanso, SuggestProgression: v.sugerir, Notes: v.notas,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	return err
}

// ExercicioPedido é um exercício novo do catálogo.
type ExercicioPedido = pedidoExercicio

// CriarExercicio cadastra um exercício no catálogo. Nome repetido (sem olhar maiúsculas) é
// conflito, para a conversa não criar duas versões do mesmo aparelho.
func (s *Servico) CriarExercicio(ctx context.Context, uid pgtype.UUID, p ExercicioPedido) (Exercicio, error) {
	v, msg := validarExercicio(p)
	if msg != "" {
		return Exercicio{}, invalido(msg)
	}
	existentes, err := s.q.ListarExercicios(ctx, uid)
	if err != nil {
		return Exercicio{}, err
	}
	for _, e := range existentes {
		if normalizarNome(e.Name) == normalizarNome(v.nome) {
			return Exercicio{}, conflito(fmt.Sprintf("já existe um exercício com esse nome: %q", e.Name))
		}
	}
	id, err := s.q.CriarExercicio(ctx, db.CriarExercicioParams{
		UserID: uid, Name: v.nome, MuscleGroup: v.grupo, SecondaryMuscles: v.secundarios, Equipment: v.equipamento,
		LoadUnit: v.unidadeCarga, RepsUnit: v.unidadeReps, LoadStepKg: v.incremento, PerSide: v.porLado,
		VideoUrl: v.videoURL, SetupNotes: v.notasSetup, Instructions: v.instrucoes,
	})
	if violouUnico(err) {
		return Exercicio{}, conflito("já existe um exercício com esse nome")
	}
	if err != nil {
		return Exercicio{}, err
	}
	s.sincronizarMemoriaSetup(ctx, uid, id, v.nome, v.notasSetup)
	return Exercicio{
		ID: id, Nome: v.nome, Grupo: texto(v.grupo), MusculosSecundarios: v.secundarios,
		Equipamento: texto(v.equipamento), UnidadeCarga: v.unidadeCarga, UnidadeReps: v.unidadeReps,
		IncrementoKg: decimal(v.incremento), PorLado: v.porLado, VideoURL: texto(v.videoURL),
		NotasSetup: texto(v.notasSetup), Instrucoes: texto(v.instrucoes), TemFoto: false,
	}, nil
}

// SessaoAbertaID devolve o id do treino em andamento; sem treino aberto, é erro de regra.
func (s *Servico) SessaoAbertaID(ctx context.Context, uid pgtype.UUID) (int64, error) {
	e, err := s.montarEstado(ctx, uid)
	if err != nil {
		return 0, err
	}
	if e.Sessao == nil {
		return 0, naoEncontrado("nenhum treino em andamento")
	}
	return e.Sessao.ID, nil
}

// Concluir fecha o treino aberto, com recordes e XP, numa transação só.
func (s *Servico) Concluir(ctx context.Context, uid pgtype.UUID, sessao int64, notas *string) (Conclusao, error) {
	n, msg := textoOpcional(notas, notasMaximas, "notas")
	if msg != "" {
		return Conclusao{}, invalido(msg)
	}
	var c Conclusao
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		c, err = s.fecharTreino(ctx, s.q.WithTx(tx), uid, sessao, n)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return c, naoEncontrado("treino em andamento não encontrado")
	}
	return c, err
}

// Descartar apaga um treino aberto por engano. Com série registrada recusa: o que foi feito
// não some, o caminho é concluir.
func (s *Servico) Descartar(ctx context.Context, uid pgtype.UUID, sessao int64) error {
	n, err := s.q.DescartarSessaoDeTreino(ctx, db.DescartarSessaoDeTreinoParams{ID: sessao, UserID: uid})
	if err != nil {
		return err
	}
	if n == 0 {
		return conflito("o treino já tem séries; conclua em vez de descartar")
	}
	return nil
}

func (s *Servico) serieDoTreinoAberto(ctx context.Context, uid pgtype.UUID, serie int64) (db.BuscarSerieAbertaRow, error) {
	l, err := s.q.BuscarSerieAberta(ctx, db.BuscarSerieAbertaParams{ID: serie, UserID: uid})
	if errors.Is(err, pgx.ErrNoRows) {
		return l, naoEncontrado("série não encontrada num treino em andamento")
	}
	return l, err
}

// CorrigirSerie conserta carga, reps ou RIR de uma série do treino em andamento, mantendo o estado de aquecimento.
func (s *Servico) CorrigirSerie(ctx context.Context, uid pgtype.UUID, serie int64, carga *float64, reps, rir *int32) error {
	return s.CorrigirSerieComAquecimento(ctx, uid, serie, carga, reps, rir, nil)
}

// CorrigirSerieComAquecimento conserta carga, reps, RIR e opcionalmente a marca de aquecimento.
func (s *Servico) CorrigirSerieComAquecimento(ctx context.Context, uid pgtype.UUID, serie int64, carga *float64, reps, rir *int32, aquecimento *bool) error {
	l, err := s.serieDoTreinoAberto(ctx, uid, serie)
	if err != nil {
		return err
	}
	c, r, ri, msg := valoresDaSerie(pedidoSerie{CargaKg: carga, Reps: reps, RIR: rir})
	if msg != "" {
		return invalido(msg)
	}
	aq := l.Warmup
	if aquecimento != nil {
		aq = *aquecimento
	}
	return s.q.CorrigirSerie(ctx, db.CorrigirSerieParams{LoadKg: c, Reps: r, Rir: ri, Warmup: aq, ID: l.ID, UserID: uid})
}

// ApagarSerie desfaz a última série de um exercício do treino em andamento. Só a última:
// apagar uma do meio deixaria um buraco na numeração.
func (s *Servico) ApagarSerie(ctx context.Context, uid pgtype.UUID, serie int64) error {
	l, err := s.serieDoTreinoAberto(ctx, uid, serie)
	if err != nil {
		return err
	}
	if !l.IsLast {
		return conflito("só a última série do exercício pode ser apagada; corrija as outras")
	}
	return s.q.ApagarSerie(ctx, db.ApagarSerieParams{ID: l.ID, UserID: uid})
}

// TrocarNoTreinoAberto põe um substituto no lugar de um exercício do treino em andamento,
// só antes da primeira série dele: depois, as séries feitas são do original.
func (s *Servico) TrocarNoTreinoAberto(ctx context.Context, uid pgtype.UUID, sessao, item, exercicioID int64) error {
	atual, err := s.q.BuscarExercicioDaSessao(ctx, db.BuscarExercicioDaSessaoParams{ID: item, UserID: uid})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && atual.SessionID != sessao) {
		return naoEncontrado("exercício não encontrado neste treino")
	}
	if err != nil {
		return err
	}
	existe, err := s.q.ExercicioExiste(ctx, db.ExercicioExisteParams{ID: exercicioID, UserID: uid})
	if err != nil {
		return err
	}
	if !existe {
		return naoEncontrado("exercício não encontrado")
	}
	if atual.TotalSeries > 0 {
		return conflito("esse exercício já tem séries; registre o substituto como exercício novo")
	}
	return s.q.TrocarExercicioDaSessao(ctx, db.TrocarExercicioDaSessaoParams{ExerciseID: exercicioID, ID: item, UserID: uid})
}

// CriarPlano cria um plano do zero (com treinos iniciais opcionais) e o ativa caso o usuário
// ainda não tenha nenhum plano ativo.
func (s *Servico) CriarPlano(ctx context.Context, uid pgtype.UUID, nome string, treinos []string) (int64, error) {
	limpo, msg := textoOpcional(&nome, nomeMaximo, "nome do plano")
	if msg != "" || !limpo.Valid {
		if msg == "" {
			msg = "dê um nome ao plano"
		}
		return 0, invalido(msg)
	}
	if len(treinos) > 14 {
		return 0, invalido("no máximo 14 treinos por plano")
	}
	nomesTreinos := make([]string, 0, len(treinos))
	for _, t := range treinos {
		nt, m := textoOpcional(&t, nomeMaximo, "nome do treino")
		if m != "" {
			return 0, invalido(m)
		}
		if nt.Valid {
			nomesTreinos = append(nomesTreinos, nt.String)
		}
	}
	if len(nomesTreinos) == 0 {
		nomesTreinos = []string{"Treino A"}
	}

	var id int64
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		atuais, err := q.ListarPlanos(ctx, uid)
		if err != nil {
			return err
		}
		temAtivo := false
		for _, p := range atuais {
			if p.Active {
				temAtivo = true
			}
		}
		id, err = q.CriarPlano(ctx, db.CriarPlanoParams{UserID: uid, Name: limpo.String})
		if err != nil {
			return err
		}
		for i, nt := range nomesTreinos {
			if _, err := q.AdicionarTreinoAoPlano(ctx, db.AdicionarTreinoAoPlanoParams{
				UserID: uid, PlanID: id, Name: nt, Sequence: int32(i + 1),
			}); err != nil {
				return err
			}
		}
		if !temAtivo {
			return q.AtivarPlano(ctx, db.AtivarPlanoParams{ID: id, UserID: uid})
		}
		return nil
	})
	return id, err
}

func (s *Servico) RenomearPlano(ctx context.Context, uid pgtype.UUID, planoID int64, nome string) error {
	limpo, msg := textoOpcional(&nome, nomeMaximo, "nome do plano")
	if msg != "" || !limpo.Valid {
		if msg == "" {
			msg = "dê um nome ao plano"
		}
		return invalido(msg)
	}
	n, err := s.q.RenomearPlano(ctx, db.RenomearPlanoParams{ID: planoID, UserID: uid, Name: limpo.String})
	if err != nil {
		return err
	}
	if n == 0 {
		return naoEncontrado("plano não encontrado")
	}
	return nil
}

func (s *Servico) ApagarPlano(ctx context.Context, uid pgtype.UUID, planoID int64) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		n, err := q.ApagarPlano(ctx, db.ApagarPlanoParams{ID: planoID, UserID: uid})
		if err != nil {
			return err
		}
		if n == 0 {
			return naoEncontrado("plano não encontrado")
		}
		restantes, err := q.ListarPlanos(ctx, uid)
		if err != nil || len(restantes) == 0 {
			return err
		}
		for _, r := range restantes {
			if r.Active {
				return nil
			}
		}
		return q.AtivarPlano(ctx, db.AtivarPlanoParams{ID: restantes[0].ID, UserID: uid})
	})
}

func (s *Servico) AdicionarTreinoAoPlano(ctx context.Context, uid pgtype.UUID, planoID int64, nome string) (int64, error) {
	limpo, msg := textoOpcional(&nome, nomeMaximo, "nome do treino")
	if msg != "" || !limpo.Valid {
		if msg == "" {
			msg = "dê um nome ao treino"
		}
		return 0, invalido(msg)
	}
	var id int64
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.PlanoDoUsuario(ctx, db.PlanoDoUsuarioParams{ID: planoID, UserID: uid}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return naoEncontrado("plano não encontrado")
			}
			return err
		}
		seq, err := q.ProximaSequenciaDeTreino(ctx, db.ProximaSequenciaDeTreinoParams{PlanID: planoID, UserID: uid})
		if err != nil {
			return err
		}
		if seq > 14 {
			return invalido("no máximo 14 treinos por plano")
		}
		id, err = q.AdicionarTreinoAoPlano(ctx, db.AdicionarTreinoAoPlanoParams{
			UserID: uid, PlanID: planoID, Name: limpo.String, Sequence: seq,
		})
		return err
	})
	return id, err
}

func (s *Servico) RenomearTreinoDoPlano(ctx context.Context, uid pgtype.UUID, treinoID int64, nome string) error {
	limpo, msg := textoOpcional(&nome, nomeMaximo, "nome do treino")
	if msg != "" || !limpo.Valid {
		if msg == "" {
			msg = "dê um nome ao treino"
		}
		return invalido(msg)
	}
	n, err := s.q.RenomearTreinoDoPlano(ctx, db.RenomearTreinoDoPlanoParams{ID: treinoID, UserID: uid, Name: limpo.String})
	if err != nil {
		return err
	}
	if n == 0 {
		return naoEncontrado("treino do plano não encontrado")
	}
	return nil
}

func (s *Servico) ApagarTreinoDoPlano(ctx context.Context, uid pgtype.UUID, treinoID int64) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		apagado, err := q.ApagarTreinoDoPlano(ctx, db.ApagarTreinoDoPlanoParams{ID: treinoID, UserID: uid})
		if errors.Is(err, pgx.ErrNoRows) {
			return naoEncontrado("treino do plano não encontrado")
		}
		if err != nil {
			return err
		}
		if err := q.AfastarSequenciaDeTreinosDepoisDe(ctx, db.AfastarSequenciaDeTreinosDepoisDeParams{
			PlanID: apagado.PlanID, UserID: uid, Sequence: apagado.Sequence,
		}); err != nil {
			return err
		}
		return q.TrazerSequenciaDeTreinosAfastados(ctx, db.TrazerSequenciaDeTreinosAfastadosParams{
			PlanID: apagado.PlanID, UserID: uid,
		})
	})
}

// ReordenarExerciciosDoTreino aplica a nova ordem inteira de uma vez (arrastar e soltar no desktop).
func (s *Servico) ReordenarExerciciosDoTreino(ctx context.Context, uid pgtype.UUID, treinoID int64, ordem []int64) error {
	if len(ordem) == 0 {
		return invalido("informe os exercícios do treino")
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.TreinoDoPlanoDoUsuario(ctx, db.TreinoDoPlanoDoUsuarioParams{ID: treinoID, UserID: uid}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return naoEncontrado("treino do plano não encontrado")
			}
			return err
		}
		atuais, err := q.ExerciciosDoTreinoDoPlano(ctx, db.ExerciciosDoTreinoDoPlanoParams{PlanWorkoutID: treinoID, UserID: uid})
		if err != nil {
			return err
		}
		if len(atuais) != len(ordem) {
			return invalido("a lista precisa conter exatamente os exercícios atuais do treino")
		}
		pertence := map[int64]bool{}
		for _, a := range atuais {
			pertence[a.ID] = true
		}
		vistos := map[int64]bool{}
		for _, id := range ordem {
			if !pertence[id] || vistos[id] {
				return invalido("lista de exercícios inválida para este treino")
			}
			vistos[id] = true
		}
		if err := q.AfastarTodosExerciciosDoTreino(ctx, db.AfastarTodosExerciciosDoTreinoParams{PlanWorkoutID: treinoID, UserID: uid}); err != nil {
			return err
		}
		for i, id := range ordem {
			if err := q.MudarPosicao(ctx, db.MudarPosicaoParams{ID: id, UserID: uid, Position: int32(i + 1)}); err != nil {
				return err
			}
		}
		return nil
	})
}
