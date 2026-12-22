package ia

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/academia"
)

// Ações suportadas pelo assistente de voz/texto. Toda ação que grava no banco exige
// confirmação explícita do usuário antes de rodar em /api/ia/executar.
const (
	AcaoRegistrarSerie     = "registrar_serie"
	AcaoComecarTreino      = "comecar_treino"
	AcaoConcluirTreino     = "concluir_treino"
	AcaoRegistrarCardio    = "registrar_cardio"
	AcaoMarcarDescanso     = "marcar_descanso"
	AcaoMudarMeta          = "mudar_meta"
	AcaoConsultarHistorico = "consultar_historico"
	AcaoBuscarMemoria      = "buscar_memoria"
	AcaoPedirDadoFaltante  = "pedir_dado_faltante"
	AcaoNaoEntendido       = "nao_entendido"
)

type DadosComando struct {
	Exercicio        string   `json:"exercicio,omitempty"`
	Treino           string   `json:"treino,omitempty"`
	CargaKg          *float64 `json:"carga_kg,omitempty"`
	CargaPorLadoKg   *float64 `json:"carga_por_lado_kg,omitempty"`
	Reps             *int32   `json:"reps,omitempty"`
	RIR              *int32   `json:"rir,omitempty"`
	Aquecimento      bool     `json:"aquecimento,omitempty"`
	TipoCardio       string   `json:"tipo_cardio,omitempty"`
	Minutos          int      `json:"minutos,omitempty"`
	Dia              string   `json:"dia,omitempty"`
	Motivo           string   `json:"motivo,omitempty"`
	DiasMeta         int      `json:"dias_meta,omitempty"`
	Notas            string   `json:"notas,omitempty"`
	Busca            string   `json:"busca,omitempty"`
	PerguntaFaltante string   `json:"pergunta_faltante,omitempty"`
}

// ComandoEstruturado é a prévia devolvida ao usuário para conferência antes da execução.
type ComandoEstruturado struct {
	Acao              string       `json:"acao"`
	Resumo            string       `json:"resumo"`
	RequerConfirmacao bool         `json:"requer_confirmacao"`
	Provedor          string       `json:"provedor"`
	Transcricao       string       `json:"transcricao"`
	Dados             DadosComando `json:"dados"`
}

// ResultadoExecucao volta após a confirmação de um comando.
type ResultadoExecucao struct {
	Ok        bool               `json:"ok"`
	Mensagem  string             `json:"mensagem"`
	Acao      string             `json:"acao"`
	Memorias  []ResultadoMemoria `json:"memorias,omitempty"`
	Progresso any                `json:"progresso,omitempty"`
}

// InterpretarComando transforma um texto (digitado ou transcrito de voz) em ComandoEstruturado.
// Nunca grava no banco e nunca inventa carga ou repetições ausentes.
func (s *Servico) InterpretarComando(ctx context.Context, uid pgtype.UUID, texto string) (ComandoEstruturado, error) {
	texto = strings.TrimSpace(texto)
	if texto == "" {
		return ComandoEstruturado{
			Acao:        AcaoNaoEntendido,
			Resumo:      "Diga ou digite um comando, como \"supino 26 cada lado 10 reps\" ou \"começar Push A\".",
			Provedor:    "local",
			Transcricao: texto,
		}, nil
	}

	catalogo, err := s.academia.Exercicios(ctx, uid)
	if err != nil {
		return ComandoEstruturado{}, err
	}
	estado, err := s.academia.EstadoDoTreino(ctx, uid)
	if err != nil {
		return ComandoEstruturado{}, err
	}

	nomesExercicios := make([]string, 0, len(catalogo))
	porLadoPorNome := map[string]bool{}
	unidadePorNome := map[string]string{}
	for _, e := range catalogo {
		nomesExercicios = append(nomesExercicios, e.Nome)
		porLadoPorNome[e.Nome] = e.PorLado
		unidadePorNome[e.Nome] = e.UnidadeCarga
	}
	nomesTreinos := make([]string, 0, len(estado.Treinos))
	for _, t := range estado.Treinos {
		nomesTreinos = append(nomesTreinos, t.Nome)
	}
	emAndamento := make([]string, 0)
	if estado.Sessao != nil {
		for _, it := range estado.Sessao.Exercicios {
			emAndamento = append(emAndamento, it.Exercicio.Nome)
		}
	}

	// Tenta LLM gratuito quando configurado; se falhar ou não houver chave, usa o parser local.
	est := s.provedores.estado()
	if est.Groq || est.OpenRouter || est.Gemini {
		if cmd, ok := s.interpretarComLLM(ctx, texto, nomesExercicios, nomesTreinos, emAndamento, porLadoPorNome, unidadePorNome); ok {
			return cmd, nil
		}
	}
	return interpretarLocal(texto, nomesExercicios, nomesTreinos, porLadoPorNome, unidadePorNome), nil
}

func (s *Servico) interpretarComLLM(
	ctx context.Context,
	texto string,
	exercicios, treinos, emAndamento []string,
	porLado map[string]bool,
	unidade map[string]string,
) (ComandoEstruturado, bool) {
	sistema := `Você converte comandos curtos de academia em português do Brasil para JSON estrito.
REGRAS INVIOLÁVEIS:
1. NUNCA invente carga, repetições, RIR ou minutos que o usuário não falou.
2. Se for registro de série e faltar repetições ou faltar carga (em exercício com carga em kg), use acao="pedir_dado_faltante" e escreva a pergunta em dados.pergunta_faltante.
3. Se o usuário disser "cada lado" ou "por lado" ou "em cada halter", preencha dados.carga_por_lado_kg (NÃO carga_kg).
4. Se o usuário mencionar "aquecimento" ou "aquecer", marque dados.aquecimento=true.
5. Ações válidas: registrar_serie, comecar_treino, concluir_treino, registrar_cardio, marcar_descanso, mudar_meta, consultar_historico, buscar_memoria, pedir_dado_faltante, nao_entendido.
6. Responda APENAS um objeto JSON com as chaves: {"acao": "...", "dados": {"exercicio":"", "treino":"", "carga_kg":null, "carga_por_lado_kg":null, "reps":null, "rir":null, "aquecimento":false, "tipo_cardio":"", "minutos":0, "dia":"", "motivo":"", "dias_meta":0, "notas":"", "busca":"", "pergunta_faltante":""}}.`

	usuario := fmt.Sprintf("Comando do usuário: %q\nTreinos do plano: %s\nExercícios do treino aberto: %s\nCatálogo (amostra): %s",
		texto,
		strings.Join(limitarLista(treinos, 12), ", "),
		strings.Join(limitarLista(emAndamento, 15), ", "),
		strings.Join(limitarLista(exercicios, 50), ", "),
	)

	bruto, prov, err := s.provedores.gerarJSON(ctx, sistema, usuario)
	if err != nil {
		return ComandoEstruturado{}, false
	}
	var parsed struct {
		Acao  string       `json:"acao"`
		Dados DadosComando `json:"dados"`
	}
	if err := json.Unmarshal([]byte(bruto), &parsed); err != nil {
		return ComandoEstruturado{}, false
	}
	cmd := ComandoEstruturado{
		Acao:        strings.TrimSpace(parsed.Acao),
		Provedor:    prov,
		Transcricao: texto,
		Dados:       parsed.Dados,
	}
	return normalizarEValidarComando(cmd, exercicios, treinos, porLado, unidade), true
}

// Expressões regulares do parser determinístico local (funciona offline e sem chaves de API).
var (
	reNumero    = regexp.MustCompile(`\d+(?:[.,]\d+)?`)
	reRIR       = regexp.MustCompile(`(?i)\brir\s*[:=]?\s*(\d+)\b`)
	reCargaLado = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s*(?:kg|kilos?|quilos?)?\s*(?:de\s+)?(?:cada\s+lado|por\s+lado|cada\s+halter|em\s+cada\s+halter|cada\s+mao)`)
	reCargaKg   = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s*(?:kg|kilos?|quilos?)\b`)
	reReps      = regexp.MustCompile(`(?i)(?:\b(?:x|com|para|fez|fiz)?\s*(\d+)\s*(?:reps?|repeticoes|repeticao|vezes|seg|segundos)\b|\bx\s*(\d+)\b)`)
	reMinutos   = regexp.MustCompile(`(?i)(\d+)\s*(?:min|mins|minutos?)\b`)
	reHoras     = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s*(?:h|hora|horas)\b`)
	reMetaDias  = regexp.MustCompile(`(?i)\b([1-7])\s*(?:dias?|x|vezes)\b`)
)

// interpretarLocal reconhece comandos naturais de academia em português sem depender de LLM.
func interpretarLocal(
	texto string,
	exercicios, treinos []string,
	porLado map[string]bool,
	unidade map[string]string,
) ComandoEstruturado {
	norm := normalizarTexto(texto)
	cmd := ComandoEstruturado{
		Provedor:    "local",
		Transcricao: texto,
	}

	// 1. Mudar meta semanal
	if strings.Contains(norm, "meta") && (strings.Contains(norm, "dia") || strings.Contains(norm, "semana") || reMetaDias.MatchString(norm)) {
		if m := reMetaDias.FindStringSubmatch(norm); len(m) == 2 {
			dias, _ := strconv.Atoi(m[1])
			cmd.Acao = AcaoMudarMeta
			cmd.Dados.DiasMeta = dias
			return normalizarEValidarComando(cmd, exercicios, treinos, porLado, unidade)
		}
		cmd.Acao = AcaoPedirDadoFaltante
		cmd.Dados.PerguntaFaltante = "Para quantos dias por semana (de 1 a 7) você quer mudar a meta?"
		return normalizarEValidarComando(cmd, exercicios, treinos, porLado, unidade)
	}

	// 2. Concluir / finalizar treino
	if temPrefixoOuPalavra(norm, "concluir treino", "finalizar treino", "terminar treino", "encerrar treino", "fechar treino") {
		cmd.Acao = AcaoConcluirTreino
		for _, sep := range []string{"nota:", "notas:", "com nota ", "observacao:", "obs:"} {
			if idx := strings.Index(norm, sep); idx >= 0 {
				cmd.Dados.Notas = strings.TrimSpace(texto[idx+len(sep):])
				break
			}
		}
		return normalizarEValidarComando(cmd, exercicios, treinos, porLado, unidade)
	}

	// 3. Começar / iniciar treino
	if temPrefixoOuPalavra(norm, "comecar", "iniciar", "abrir treino", "treino livre") {
		cmd.Acao = AcaoComecarTreino
		if !strings.Contains(norm, "livre") {
			cmd.Dados.Treino = acharMelhorNomeNoTexto(norm, treinos)
		}
		return normalizarEValidarComando(cmd, exercicios, treinos, porLado, unidade)
	}

	// 4. Marcar descanso
	if temPrefixoOuPalavra(norm, "descanso", "folga", "day off") {
		cmd.Acao = AcaoMarcarDescanso
		cmd.Dados.Dia = extrairDiaFalado(norm)
		cmd.Dados.Motivo = extrairMotivoDescanso(texto, norm)
		return normalizarEValidarComando(cmd, exercicios, treinos, porLado, unidade)
	}

	// 5. Buscar memória (RAG)
	if temPrefixoOuPalavra(norm, "lembra", "memoria", "anotei", "dor", "incomod", "regulagem", "banco") && !reReps.MatchString(norm) && !reCargaKg.MatchString(norm) {
		cmd.Acao = AcaoBuscarMemoria
		cmd.Dados.Busca = texto
		return normalizarEValidarComando(cmd, exercicios, treinos, porLado, unidade)
	}

	// 6. Consultar última vez / histórico de exercício
	if temPrefixoOuPalavra(norm, "ultima vez", "historico", "progresso", "quanto eu peguei", "qual carga") {
		cmd.Acao = AcaoConsultarHistorico
		cmd.Dados.Exercicio = acharMelhorNomeNoTexto(norm, exercicios)
		if cmd.Dados.Exercicio == "" {
			cmd.Acao = AcaoPedirDadoFaltante
			cmd.Dados.PerguntaFaltante = "De qual exercício você quer ver o histórico?"
		}
		return normalizarEValidarComando(cmd, exercicios, treinos, porLado, unidade)
	}

	// 7. Cardio
	if tipoCardio := detectarCardioNoTexto(norm); tipoCardio != "" {
		cmd.Acao = AcaoRegistrarCardio
		cmd.Dados.TipoCardio = tipoCardio
		cmd.Dados.Dia = extrairDiaFalado(norm)
		if m := reMinutos.FindStringSubmatch(norm); len(m) == 2 {
			cmd.Dados.Minutos, _ = strconv.Atoi(m[1])
		} else if m := reHoras.FindStringSubmatch(norm); len(m) == 2 {
			h, _ := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", "."), 64)
			cmd.Dados.Minutos = int(math.Round(h * 60))
		}
		if cmd.Dados.Minutos <= 0 {
			cmd.Acao = AcaoPedirDadoFaltante
			cmd.Dados.PerguntaFaltante = fmt.Sprintf("Quantos minutos de %s você fez?", tipoCardio)
		}
		return normalizarEValidarComando(cmd, exercicios, treinos, porLado, unidade)
	}

	// 8. Registrar série
	exNome := acharMelhorNomeNoTexto(norm, exercicios)
	if exNome != "" || reCargaLado.MatchString(norm) || reCargaKg.MatchString(norm) || reReps.MatchString(norm) {
		cmd.Acao = AcaoRegistrarSerie
		cmd.Dados.Exercicio = exNome
		cmd.Dados.Aquecimento = strings.Contains(norm, "aquec") || strings.Contains(norm, "warmup")

		limpo := norm
		if m := reRIR.FindStringSubmatch(limpo); len(m) == 2 {
			v, _ := strconv.Atoi(m[1])
			v32 := int32(v)
			cmd.Dados.RIR = &v32
			limpo = strings.Replace(limpo, m[0], " ", 1)
		}
		if m := reCargaLado.FindStringSubmatch(limpo); len(m) == 2 {
			v := parseFloatPT(m[1])
			cmd.Dados.CargaPorLadoKg = &v
			limpo = strings.Replace(limpo, m[0], " ", 1)
		} else if m := reCargaKg.FindStringSubmatch(limpo); len(m) == 2 {
			v := parseFloatPT(m[1])
			cmd.Dados.CargaKg = &v
			limpo = strings.Replace(limpo, m[0], " ", 1)
		}
		if m := reReps.FindStringSubmatch(limpo); len(m) >= 3 {
			numStr := m[1]
			if numStr == "" {
				numStr = m[2]
			}
			v, _ := strconv.Atoi(numStr)
			v32 := int32(v)
			cmd.Dados.Reps = &v32
			limpo = strings.Replace(limpo, m[0], " ", 1)
		}

		// Se veio só "supino 60 10" (dois números sem unidade explícita), interpreta carga + reps.
		if cmd.Dados.CargaKg == nil && cmd.Dados.CargaPorLadoKg == nil && cmd.Dados.Reps == nil {
			nums := reNumero.FindAllString(limpo, -1)
			if len(nums) == 2 {
				v1 := parseFloatPT(nums[0])
				v2 := int32(math.Round(parseFloatPT(nums[1])))
				if porLado[exNome] && strings.Contains(norm, "lado") {
					cmd.Dados.CargaPorLadoKg = &v1
				} else {
					cmd.Dados.CargaKg = &v1
				}
				cmd.Dados.Reps = &v2
			}
		} else if (cmd.Dados.CargaKg != nil || cmd.Dados.CargaPorLadoKg != nil) && cmd.Dados.Reps == nil {
			// Ex.: "supino 26 cada lado 10" (número restante são as reps).
			nums := reNumero.FindAllString(limpo, -1)
			if len(nums) == 1 {
				v := int32(math.Round(parseFloatPT(nums[0])))
				if v > 0 && v <= 100 {
					cmd.Dados.Reps = &v
				}
			}
		}
		return normalizarEValidarComando(cmd, exercicios, treinos, porLado, unidade)
	}

	cmd.Acao = AcaoNaoEntendido
	cmd.Resumo = "Não consegui identificar o comando. Tente por exemplo: \"supino 26 cada lado 10 reps\", \"bicicleta 30 min\" ou \"descanso hoje viagem\"."
	return cmd
}

// normalizarEValidarComando aplica as regras de segurança do domínio sobre o JSON vindo do LLM
// ou do parser local: resolve nomes reais, barra dados faltantes e monta o resumo claro.
func normalizarEValidarComando(
	cmd ComandoEstruturado,
	exercicios, treinos []string,
	porLado map[string]bool,
	unidade map[string]string,
) ComandoEstruturado {
	switch cmd.Acao {
	case AcaoRegistrarSerie:
		if cmd.Dados.Exercicio != "" {
			if ex, ok := academia.EscolherPorNome(exercicios, cmd.Dados.Exercicio); ok {
				cmd.Dados.Exercicio = ex
			}
		}
		if cmd.Dados.Exercicio == "" {
			cmd.Acao = AcaoPedirDadoFaltante
			cmd.Dados.PerguntaFaltante = "Qual exercício você fez nessa série?"
			cmd.Resumo = cmd.Dados.PerguntaFaltante
			cmd.RequerConfirmacao = false
			return cmd
		}
		ehPesoCorporal := unidade[cmd.Dados.Exercicio] == "peso_corporal"
		temCarga := cmd.Dados.CargaKg != nil || cmd.Dados.CargaPorLadoKg != nil
		if !ehPesoCorporal && !temCarga {
			cmd.Acao = AcaoPedirDadoFaltante
			cmd.Dados.PerguntaFaltante = fmt.Sprintf("Qual foi a carga em %s?", cmd.Dados.Exercicio)
			cmd.Resumo = cmd.Dados.PerguntaFaltante
			cmd.RequerConfirmacao = false
			return cmd
		}
		if cmd.Dados.Reps == nil || *cmd.Dados.Reps <= 0 {
			cmd.Acao = AcaoPedirDadoFaltante
			cmd.Dados.PerguntaFaltante = fmt.Sprintf("Quantas repetições você fez em %s?", cmd.Dados.Exercicio)
			cmd.Resumo = cmd.Dados.PerguntaFaltante
			cmd.RequerConfirmacao = false
			return cmd
		}
		tipoSerie := "série válida"
		if cmd.Dados.Aquecimento {
			tipoSerie = "série de aquecimento"
		}
		cargaTxt := "peso do corpo"
		if cmd.Dados.CargaPorLadoKg != nil {
			total := *cmd.Dados.CargaPorLadoKg * 2
			cargaTxt = fmt.Sprintf("%g kg de cada lado (%g kg no total)", *cmd.Dados.CargaPorLadoKg, total)
		} else if cmd.Dados.CargaKg != nil {
			cargaTxt = fmt.Sprintf("%g kg", *cmd.Dados.CargaKg)
		}
		rirTxt := ""
		if cmd.Dados.RIR != nil {
			rirTxt = fmt.Sprintf(" · RIR %d", *cmd.Dados.RIR)
		}
		cmd.Resumo = fmt.Sprintf("Registrar %s em %s: %s × %d reps%s", tipoSerie, cmd.Dados.Exercicio, cargaTxt, *cmd.Dados.Reps, rirTxt)
		cmd.RequerConfirmacao = true

	case AcaoComecarTreino:
		if cmd.Dados.Treino != "" {
			if tr, ok := academia.EscolherPorNome(treinos, cmd.Dados.Treino); ok {
				cmd.Dados.Treino = tr
			}
		}
		if cmd.Dados.Treino != "" {
			cmd.Resumo = fmt.Sprintf("Começar o treino %s", cmd.Dados.Treino)
		} else {
			cmd.Resumo = "Começar um treino livre"
		}
		cmd.RequerConfirmacao = true

	case AcaoConcluirTreino:
		if strings.TrimSpace(cmd.Dados.Notas) != "" {
			cmd.Resumo = fmt.Sprintf("Concluir o treino em andamento com a nota: %q", strings.TrimSpace(cmd.Dados.Notas))
		} else {
			cmd.Resumo = "Concluir o treino em andamento"
		}
		cmd.RequerConfirmacao = true

	case AcaoRegistrarCardio:
		if cmd.Dados.TipoCardio == "" || cmd.Dados.Minutos <= 0 {
			cmd.Acao = AcaoPedirDadoFaltante
			cmd.Dados.PerguntaFaltante = "Informe a atividade e a duração em minutos (ex.: bicicleta 30 min)."
			cmd.Resumo = cmd.Dados.PerguntaFaltante
			cmd.RequerConfirmacao = false
			return cmd
		}
		dia := cmd.Dados.Dia
		if dia == "" {
			dia = "hoje"
		}
		cmd.Resumo = fmt.Sprintf("Registrar %d min de %s (%s)", cmd.Dados.Minutos, cmd.Dados.TipoCardio, dia)
		cmd.RequerConfirmacao = true

	case AcaoMarcarDescanso:
		dia := cmd.Dados.Dia
		if dia == "" {
			dia = "hoje"
		}
		if cmd.Dados.Motivo != "" {
			cmd.Resumo = fmt.Sprintf("Marcar descanso em %s (%s)", dia, cmd.Dados.Motivo)
		} else {
			cmd.Resumo = fmt.Sprintf("Marcar descanso em %s", dia)
		}
		cmd.RequerConfirmacao = true

	case AcaoMudarMeta:
		if cmd.Dados.DiasMeta < 1 || cmd.Dados.DiasMeta > 7 {
			cmd.Acao = AcaoPedirDadoFaltante
			cmd.Dados.PerguntaFaltante = "A meta semanal precisa ficar entre 1 e 7 dias."
			cmd.Resumo = cmd.Dados.PerguntaFaltante
			cmd.RequerConfirmacao = false
			return cmd
		}
		cmd.Resumo = fmt.Sprintf("Mudar a meta semanal para %d dias por semana", cmd.Dados.DiasMeta)
		cmd.RequerConfirmacao = true

	case AcaoConsultarHistorico:
		if cmd.Dados.Exercicio != "" {
			if ex, ok := academia.EscolherPorNome(exercicios, cmd.Dados.Exercicio); ok {
				cmd.Dados.Exercicio = ex
			}
		}
		cmd.Resumo = fmt.Sprintf("Consultar histórico recente de %s", cmd.Dados.Exercicio)
		cmd.RequerConfirmacao = false

	case AcaoBuscarMemoria:
		if cmd.Dados.Busca == "" {
			cmd.Dados.Busca = cmd.Transcricao
		}
		cmd.Resumo = fmt.Sprintf("Buscar nas suas memórias de treino por %q", cmd.Dados.Busca)
		cmd.RequerConfirmacao = false

	case AcaoPedirDadoFaltante:
		if cmd.Dados.PerguntaFaltante == "" {
			cmd.Dados.PerguntaFaltante = "Faltou algum detalhe para completar o comando. Pode informar carga e repetições?"
		}
		cmd.Resumo = cmd.Dados.PerguntaFaltante
		cmd.RequerConfirmacao = false

	default:
		cmd.Acao = AcaoNaoEntendido
		if cmd.Resumo == "" {
			cmd.Resumo = "Não entendi o comando. Tente algo como \"supino 26 cada lado 10 reps\" ou \"meta 6 dias\"."
		}
		cmd.RequerConfirmacao = false
	}
	return cmd
}

// ExecutarComando roda uma ação já confirmada pelo usuário usando as regras de domínio.
func (s *Servico) ExecutarComando(ctx context.Context, uid pgtype.UUID, cmd ComandoEstruturado) (ResultadoExecucao, error) {
	agora := time.Now()
	switch cmd.Acao {
	case AcaoRegistrarSerie:
		var carga *float64
		if cmd.Dados.CargaPorLadoKg != nil {
			t := *cmd.Dados.CargaPorLadoKg * 2
			carga = &t
		} else {
			carga = cmd.Dados.CargaKg
		}
		usado, err := s.academia.RegistrarPorNome(ctx, uid, cmd.Dados.Exercicio, academia.ValoresPorNome{
			CargaKg: carga, Reps: cmd.Dados.Reps, RIR: cmd.Dados.RIR, Aquecimento: cmd.Dados.Aquecimento,
		})
		if err != nil {
			return ResultadoExecucao{}, err
		}
		return ResultadoExecucao{Ok: true, Acao: cmd.Acao, Mensagem: "Série registrada em " + usado + "."}, nil

	case AcaoComecarTreino:
		var treinoID *int64
		if cmd.Dados.Treino != "" {
			estado, err := s.academia.EstadoDoTreino(ctx, uid)
			if err != nil {
				return ResultadoExecucao{}, err
			}
			nomes := make([]string, 0, len(estado.Treinos))
			for _, t := range estado.Treinos {
				nomes = append(nomes, t.Nome)
			}
			if escolhido, ok := academia.EscolherPorNome(nomes, cmd.Dados.Treino); ok {
				for _, t := range estado.Treinos {
					if t.Nome == escolhido {
						id := t.ID
						treinoID = &id
						break
					}
				}
			}
		}
		if err := s.academia.Comecar(ctx, uid, treinoID, academia.ComoComecar{}); err != nil {
			return ResultadoExecucao{}, err
		}
		return ResultadoExecucao{Ok: true, Acao: cmd.Acao, Mensagem: "Treino iniciado."}, nil

	case AcaoConcluirTreino:
		sessaoID, err := s.academia.SessaoAbertaID(ctx, uid)
		if err != nil {
			return ResultadoExecucao{}, err
		}
		var notas *string
		if strings.TrimSpace(cmd.Dados.Notas) != "" {
			n := strings.TrimSpace(cmd.Dados.Notas)
			notas = &n
		}
		conc, err := s.academia.Concluir(ctx, uid, sessaoID, notas)
		if err != nil {
			return ResultadoExecucao{}, err
		}
		var xpTotal int32
		for _, c := range conc.Creditos {
			xpTotal += c.XP
		}
		return ResultadoExecucao{Ok: true, Acao: cmd.Acao, Mensagem: fmt.Sprintf("Treino concluído (+%d XP).", xpTotal)}, nil

	case AcaoRegistrarCardio:
		dia := resolverDiaISO(cmd.Dados.Dia, agora, s.academia.Fuso())
		var notas *string
		if strings.TrimSpace(cmd.Dados.Notas) != "" {
			n := strings.TrimSpace(cmd.Dados.Notas)
			notas = &n
		}
		c, err := s.academia.RegistrarCardio(ctx, uid, academia.CardioPedido{
			Data: dia, Tipo: cmd.Dados.TipoCardio, Minutos: cmd.Dados.Minutos, Notas: notas,
		}, agora)
		if err != nil {
			return ResultadoExecucao{}, err
		}
		return ResultadoExecucao{Ok: true, Acao: cmd.Acao, Mensagem: fmt.Sprintf("Cardio registrado: %s (%d min em %s).", c.Tipo, c.Minutos, c.Data)}, nil

	case AcaoMarcarDescanso:
		dia := resolverDiaISO(cmd.Dados.Dia, agora, s.academia.Fuso())
		var motivo *string
		if strings.TrimSpace(cmd.Dados.Motivo) != "" {
			m := strings.TrimSpace(cmd.Dados.Motivo)
			motivo = &m
		}
		if err := s.academia.MarcarDescanso(ctx, uid, dia, motivo); err != nil {
			return ResultadoExecucao{}, err
		}
		return ResultadoExecucao{Ok: true, Acao: cmd.Acao, Mensagem: "Descanso marcado em " + dia + "."}, nil

	case AcaoMudarMeta:
		if err := s.xp.MudarMeta(ctx, uid, cmd.Dados.DiasMeta, agora); err != nil {
			return ResultadoExecucao{}, err
		}
		return ResultadoExecucao{Ok: true, Acao: cmd.Acao, Mensagem: fmt.Sprintf("Meta semanal atualizada para %d dias.", cmd.Dados.DiasMeta)}, nil

	case AcaoConsultarHistorico:
		ex, err := s.academia.ExercicioPorNome(ctx, uid, cmd.Dados.Exercicio)
		if err != nil {
			return ResultadoExecucao{}, err
		}
		prog, err := s.academia.HistoricoDoExercicio(ctx, uid, ex.ID)
		if err != nil {
			return ResultadoExecucao{}, err
		}
		return ResultadoExecucao{Ok: true, Acao: cmd.Acao, Mensagem: "Histórico de " + ex.Nome + ".", Progresso: prog}, nil

	case AcaoBuscarMemoria:
		mems, err := s.BuscarMemoria(ctx, uid, cmd.Dados.Busca, 6)
		if err != nil {
			return ResultadoExecucao{}, err
		}
		return ResultadoExecucao{Ok: true, Acao: cmd.Acao, Mensagem: fmt.Sprintf("%d resultado(s) encontrado(s).", len(mems)), Memorias: mems}, nil

	default:
		return ResultadoExecucao{}, &academia.Erro{Status: 400, Mensagem: "ação não executável"}
	}
}

func acharMelhorNomeNoTexto(normTexto string, candidatos []string) string {
	melhor := ""
	melhorScore := 0
	for _, nome := range candidatos {
		normNome := normalizarTexto(nome)
		if normNome == "" {
			continue
		}
		if strings.Contains(normTexto, normNome) {
			score := len(normNome) + 100
			if score > melhorScore {
				melhor, melhorScore = nome, score
			}
			continue
		}
		palavras := tokenizar(normNome)
		if len(palavras) == 0 {
			continue
		}
		batidas := 0
		for _, p := range palavras {
			if strings.Contains(normTexto, p) {
				batidas++
			}
		}
		if batidas > 0 && batidas*2 >= len(palavras) {
			score := batidas * 20
			if score > melhorScore {
				melhor, melhorScore = nome, score
			}
		}
	}
	return melhor
}

func detectarCardioNoTexto(norm string) string {
	tipos := []struct {
		palavra string
		tipo    string
	}{
		{"bicicleta", "bicicleta"}, {"bike", "bicicleta"}, {"spinning", "bicicleta"},
		{"corrida", "corrida"}, {"corri", "corrida"}, {"esteira", "corrida"},
		{"caminhada", "caminhada"}, {"caminhei", "caminhada"},
		{"natacao", "natacao"}, {"nadei", "natacao"},
		{"eliptico", "eliptico"}, {"remo", "remo"},
	}
	for _, t := range tipos {
		if strings.Contains(norm, t.palavra) {
			return t.tipo
		}
	}
	return ""
}

func extrairDiaFalado(norm string) string {
	switch {
	case strings.Contains(norm, "anteontem"):
		return "anteontem"
	case strings.Contains(norm, "ontem"):
		return "ontem"
	case strings.Contains(norm, "amanha"):
		return "amanhã"
	default:
		return ""
	}
}

func extrairMotivoDescanso(orig, norm string) string {
	palavras := strings.Fields(orig)
	var resto []string
	ignorar := map[string]bool{
		"marcar": true, "colocar": true, "registrar": true, "descanso": true, "folga": true,
		"hoje": true, "ontem": true, "amanha": true, "anteontem": true, "dia": true, "de": true, "por": true,
	}
	for _, p := range palavras {
		if !ignorar[normalizarTexto(p)] {
			resto = append(resto, p)
		}
	}
	return strings.TrimSpace(strings.Join(resto, " "))
}

func resolverDiaISO(falado string, agora time.Time, fuso *time.Location) string {
	hoje := agora.In(fuso)
	switch normalizarTexto(falado) {
	case "", "hoje":
		return hoje.Format("2006-01-02")
	case "ontem":
		return hoje.AddDate(0, 0, -1).Format("2006-01-02")
	case "anteontem":
		return hoje.AddDate(0, 0, -2).Format("2006-01-02")
	case "amanha":
		return hoje.AddDate(0, 0, 1).Format("2006-01-02")
	default:
		return strings.TrimSpace(falado)
	}
}

func temPrefixoOuPalavra(norm string, termos ...string) bool {
	for _, t := range termos {
		if strings.Contains(norm, t) {
			return true
		}
	}
	return false
}

func parseFloatPT(s string) float64 {
	v, _ := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	return v
}

func limitarLista(lista []string, max int) []string {
	if len(lista) <= max {
		return lista
	}
	return lista[:max]
}
