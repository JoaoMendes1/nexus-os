package academia

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Regras do treino usadas por mais de uma entrada: a API do app e o servidor MCP. As duas
// chamam estas funções, para nunca haver uma regra no app e outra na conversa.

// Erro é uma recusa de regra (não achou, conflito, valor inválido), com o status HTTP que
// a API devolve. O MCP mostra só a mensagem.
type Erro struct {
	Status   int
	Mensagem string
}

func (e *Erro) Error() string { return e.Mensagem }

func naoEncontrado(msg string) error { return &Erro{http.StatusNotFound, msg} }
func conflito(msg string) error      { return &Erro{http.StatusConflict, msg} }
func invalido(msg string) error      { return &Erro{http.StatusBadRequest, msg} }

// responderErro traduz o erro do domínio para a resposta HTTP.
func responderErro(w http.ResponseWriter, err error, operacao string) {
	var e *Erro
	if errors.As(err, &e) {
		jsonhttp.Erro(w, e.Status, e.Mensagem)
		return
	}
	jsonhttp.ErroInterno(w, operacao, err)
}

// EstadoDoTreino é o treino aberto (ou nenhum), o próximo da sequência e os treinos do plano.
func (s *Servico) EstadoDoTreino(ctx context.Context, uid pgtype.UUID) (Estado, error) {
	return s.montarEstado(ctx, uid)
}

// ComoComecar são as escolhas de quem começa um treino do plano. O valor zero é o treino inteiro,
// com o que houver para repor hoje.
type ComoComecar struct {
	// Curto deixa só os exercícios da versão curta, sem reposição.
	Curto bool
	// SemReposicao deixa de fora o exercício que ficou faltando em outro treino da semana.
	SemReposicao bool
	// Leve faz menos séries de cada exercício e segura a carga, sem reposição.
	Leve bool
	// SemEnxugar faz também o que o app tirou por excesso de séries do músculo.
	SemEnxugar bool
}

// Comecar abre a sessão e copia para ela os exercícios do treino do plano, na ordem. Daqui
// em diante a sessão é independente: mudar o plano não mexe nela. treinoID nil é treino livre, e
// zero é o treino montado para a semana adaptada.
func (s *Servico) Comecar(ctx context.Context, uid pgtype.UUID, treinoID *int64, como ComoComecar) error {
	var treino pgtype.Int8
	var variacao pgtype.Text
	var itens []ItemDoDia
	if treinoID != nil && *treinoID == idAdaptado {
		t, f, err := s.treinoAdaptadoDeAgora(ctx, uid, time.Now())
		if err != nil {
			return err
		}
		variacao = pgtype.Text{String: t.nome, Valid: true}
		itens, _ = cortarPausados(f, t.itens)
		if _, err := s.enxugarItens(ctx, uid, f, itens); err != nil {
			return err
		}
		itens = versaoEscolhida(itens, como)
	} else if treinoID != nil {
		existe, err := s.q.TreinoDoPlanoExiste(ctx, db.TreinoDoPlanoExisteParams{ID: *treinoID, UserID: uid})
		if err != nil {
			return err
		}
		if !existe {
			return naoEncontrado("treino do plano não encontrado")
		}
		treino = pgtype.Int8{Int64: *treinoID, Valid: true}
		if itens, err = s.itensParaComecar(ctx, uid, *treinoID, como); err != nil {
			return err
		}
	}

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		// Um treino aberto sem nenhuma série não guarda nada: começar outro o descarta, em vez
		// de travar o usuário com "já existe um treino em andamento". Com série, ele fica, e o
		// índice de um treino aberto por usuário recusa o novo logo abaixo.
		aberta, err := q.BuscarSessaoAberta(ctx, uid)
		if err == nil {
			if _, err := q.DescartarSessaoDeTreino(ctx, db.DescartarSessaoDeTreinoParams{ID: aberta.ID, UserID: uid}); err != nil {
				return err
			}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		sessao, err := q.CriarSessaoDeTreino(ctx, db.CriarSessaoDeTreinoParams{UserID: uid, PlanWorkoutID: treino, Variation: variacao})
		if err != nil {
			return err
		}
		for _, item := range itens {
			var repor pgtype.Int2
			if item.Repor != nil {
				repor = pgtype.Int2{Int16: int16(item.Alvo.Series), Valid: true}
			}
			var alvo pgtype.Int2
			if item.SegurarCarga || variacao.Valid {
				alvo = pgtype.Int2{Int16: int16(item.Alvo.Series), Valid: true}
			}
			var motivo, decisao pgtype.Text
			if item.Tirar != nil {
				motivo, decisao = pgtype.Text{String: item.Tirar.resumo, Valid: true}, pgtype.Text{String: enxugoTirado, Valid: true}
			} else if item.mantido {
				decisao = pgtype.Text{String: enxugoMantido, Valid: true}
			}
			if _, err := q.AdicionarExercicioNaSessao(ctx, db.AdicionarExercicioNaSessaoParams{
				UserID: uid, SessionID: sessao, ExerciseID: item.Exercicio.ID, MakeupSets: repor, TargetSets: alvo, HoldLoad: item.SegurarCarga,
				SkipReason: motivo, TrimChoice: decisao,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if violouUnico(err) {
		return conflito("já existe um treino em andamento")
	}
	return err
}

// RegistrarSerie grava uma série com a carga e as reps reais num exercício do treino aberto.
// A carga pode mudar de uma série para outra: cada uma guarda a sua.
func (s *Servico) RegistrarSerie(ctx context.Context, uid pgtype.UUID, sessao int64, p pedidoSerie) error {
	carga, reps, rir, msg := valoresDaSerie(p)
	if msg != "" {
		return invalido(msg)
	}
	linha, err := s.q.BuscarExercicioDaSessao(ctx, db.BuscarExercicioDaSessaoParams{ID: p.SessaoExercicioID, UserID: uid})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && linha.SessionID != sessao) {
		return naoEncontrado("exercício não encontrado neste treino")
	}
	if err != nil {
		return err
	}
	aquecimento := p.Aquecimento != nil && *p.Aquecimento
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.RegistrarSerie(ctx, db.RegistrarSerieParams{
			UserID: uid, SessionExerciseID: p.SessaoExercicioID, LoadKg: carga, Reps: reps, Rir: rir, Warmup: aquecimento,
		}); err != nil {
			return err
		}
		// Fez uma série: o exercício não está mais pulado.
		return q.LimparMotivoDePular(ctx, db.LimparMotivoDePularParams{ID: p.SessaoExercicioID, UserID: uid})
	})
	if violouUnico(err) {
		// Dois envios quase juntos: o segundo perdeu a corrida pelo número da série.
		return conflito("a série foi registrada duas vezes ao mesmo tempo; confira a lista")
	}
	return err
}

// ValoresPorNome são carga, reps, RIR e aquecimento de uma série, para quem não conhece os ids (o MCP).
type ValoresPorNome struct {
	CargaKg     *float64
	Reps        *int32
	RIR         *int32
	Aquecimento bool
}

// RegistrarPorNome registra a série no exercício do treino aberto com esse nome. Se o
// exercício não está no treino mas existe no catálogo, entra no fim do treino, como no app.
// Devolve o nome exato do exercício usado.
func (s *Servico) RegistrarPorNome(ctx context.Context, uid pgtype.UUID, nome string, v ValoresPorNome) (string, error) {
	estado, err := s.montarEstado(ctx, uid)
	if err != nil {
		return "", err
	}
	if estado.Sessao == nil {
		return "", conflito("nenhum treino em andamento: comece um treino antes de registrar")
	}
	sessao := estado.Sessao.ID

	var nomes []string
	for _, it := range estado.Sessao.Exercicios {
		nomes = append(nomes, it.Exercicio.Nome)
	}
	escolhido, ok := EscolherPorNome(nomes, nome)
	var item int64
	if ok {
		for _, it := range estado.Sessao.Exercicios {
			if it.Exercicio.Nome == escolhido {
				item = it.ID // com o exercício repetido no treino, vale a última ocorrência
			}
		}
	} else {
		ex, err := s.ExercicioPorNome(ctx, uid, nome)
		if err != nil {
			return "", err
		}
		escolhido = ex.Nome
		item, err = s.q.AdicionarExercicioNaSessao(ctx, db.AdicionarExercicioNaSessaoParams{
			UserID: uid, SessionID: sessao, ExerciseID: ex.ID,
		})
		if err != nil {
			return "", err
		}
	}
	aq := v.Aquecimento
	err = s.RegistrarSerie(ctx, uid, sessao, pedidoSerie{SessaoExercicioID: item, CargaKg: v.CargaKg, Reps: v.Reps, RIR: v.RIR, Aquecimento: &aq})
	return escolhido, err
}

// ExercicioPorNome acha um exercício do catálogo pelo nome, sem ligar para maiúsculas e
// acentos. Nome parcial vale quando só um exercício combina.
func (s *Servico) ExercicioPorNome(ctx context.Context, uid pgtype.UUID, nome string) (Exercicio, error) {
	linhas, err := s.q.ListarExercicios(ctx, uid)
	if err != nil {
		return Exercicio{}, err
	}
	nomes := make([]string, 0, len(linhas))
	for _, l := range linhas {
		nomes = append(nomes, l.Name)
	}
	escolhido, ok := EscolherPorNome(nomes, nome)
	if !ok {
		// Nome de um cadastro que foi juntado a outro: vale o que ficou.
		for _, l := range linhas {
			if slices.ContainsFunc(l.MergedNames, func(n string) bool { return normalizarNome(n) == normalizarNome(nome) }) {
				escolhido, ok = l.Name, true
				break
			}
		}
	}
	if !ok {
		return Exercicio{}, naoEncontrado(mensagemSemNome(nomes, nome))
	}
	for _, l := range linhas {
		if l.Name == escolhido {
			return Exercicio{
				ID: l.ID, Nome: l.Name, Grupo: texto(l.MuscleGroup), MusculosSecundarios: l.SecondaryMuscles,
				Equipamento: texto(l.Equipment), UnidadeCarga: l.LoadUnit, UnidadeReps: l.RepsUnit,
				IncrementoKg: decimal(l.LoadStepKg), PorLado: l.PerSide, VideoURL: texto(l.VideoUrl),
				NotasSetup: texto(l.SetupNotes), Instrucoes: texto(l.Instructions), TemFoto: l.HasPhoto,
			}, nil
		}
	}
	return Exercicio{}, naoEncontrado("exercício não encontrado")
}

// EscolherPorNome: igual (sem acento e maiúscula) ganha; senão, o único que contém o termo.
func EscolherPorNome(nomes []string, termo string) (string, bool) {
	t := normalizarNome(termo)
	if t == "" {
		return "", false
	}
	var contem []string
	for _, n := range nomes {
		nn := normalizarNome(n)
		if nn == t {
			return n, true
		}
		if strings.Contains(nn, t) {
			contem = append(contem, n)
		}
	}
	if len(contem) == 1 {
		return contem[0], true
	}
	return "", false
}

func mensagemSemNome(nomes []string, termo string) string {
	t := normalizarNome(termo)
	var parecidos []string
	for _, n := range nomes {
		if t != "" && strings.Contains(normalizarNome(n), t) {
			parecidos = append(parecidos, n)
		}
	}
	if len(parecidos) > 1 {
		if len(parecidos) > 8 {
			parecidos = parecidos[:8]
		}
		return fmt.Sprintf("%q combina com mais de um exercício: %s", termo, strings.Join(parecidos, "; "))
	}
	return fmt.Sprintf("nenhum exercício chamado %q no catálogo", termo)
}

var semAcento = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "ê", "e", "è", "e", "ë", "e",
	"í", "i", "î", "i", "ì", "i", "ï", "i",
	"ó", "o", "ô", "o", "õ", "o", "ò", "o", "ö", "o",
	"ú", "u", "û", "u", "ù", "u", "ü", "u",
	"ç", "c",
)

func normalizarNome(s string) string {
	return strings.Join(strings.Fields(semAcento.Replace(strings.ToLower(s))), " ")
}

// MesmoNome compara dois nomes sem ligar para maiúsculas, acentos e espaços.
func MesmoNome(a, b string) bool { return normalizarNome(a) == normalizarNome(b) }

// HistoricoDoExercicio é o progresso de um exercício: treinos, recordes e quadro.
func (s *Servico) HistoricoDoExercicio(ctx context.Context, uid pgtype.UUID, id int64) (ProgressoDoExercicio, error) {
	ex, err := s.q.BuscarExercicio(ctx, db.BuscarExercicioParams{ID: id, UserID: uid})
	if errors.Is(err, pgx.ErrNoRows) {
		// Exercício de outra pessoa responde igual a exercício que não existe.
		return ProgressoDoExercicio{}, naoEncontrado("exercício não encontrado")
	}
	if err != nil {
		return ProgressoDoExercicio{}, err
	}
	linhas, err := s.q.HistoricoDoExercicio(ctx, db.HistoricoDoExercicioParams{UserID: uid, ExerciseID: id})
	if err != nil {
		return ProgressoDoExercicio{}, err
	}
	series := make([]serieDoHistorico, 0, len(linhas))
	for _, l := range linhas {
		series = append(series, serieDoHistorico{
			sessao: l.SessaoID, data: l.StartedAt.Time, importado: l.Imported, treino: texto(nomeDaSessao(l.Treino, l.Variation)),
			SerieFeita: SerieFeita{CargaKg: decimal(l.LoadKg), Reps: l.Reps.Int32, RIR: inteiro(l.Rir), Aquecimento: l.Warmup},
		})
	}
	treinos, quadro := montarHistorico(series)
	for i := range treinos {
		if treinos[i].Recorde != nil {
			treinos[i].Recorde.ExercicioID = ex.ID
			treinos[i].Recorde.Exercicio = ex.Name
		}
	}
	return ProgressoDoExercicio{
		Exercicio: Exercicio{
			ID: ex.ID, Nome: ex.Name, Grupo: texto(ex.MuscleGroup), MusculosSecundarios: ex.SecondaryMuscles,
			Equipamento: texto(ex.Equipment), UnidadeCarga: ex.LoadUnit, UnidadeReps: ex.RepsUnit,
			IncrementoKg: decimal(ex.LoadStepKg), PorLado: ex.PerSide, VideoURL: texto(ex.VideoUrl),
			NotasSetup: texto(ex.SetupNotes), Instrucoes: texto(ex.Instructions), TemFoto: ex.HasPhoto,
		},
		Treinos:  treinos,
		Recordes: quadro,
	}, nil
}
