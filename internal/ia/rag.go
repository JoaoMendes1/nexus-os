package ia

import (
	"context"
	"encoding/json"
	"log/slog"
	"math"
	"net/url"
	"sort"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"

	"github.com/JoaoMendes1/nexus-os/internal/db"
)

const (
	constanteRRF          = 60.0
	similaridadeMinima    = 0.45
	limiteCandidatosRAG   = 200
	loteIndexacaoPendente = 25
)

// ResultadoMemoria é um trecho devolvido pelo RAG híbrido (memória pessoal ou base técnica).
type ResultadoMemoria struct {
	Origem      string  `json:"origem"` // "memoria_pessoal" ou "base_tecnica"
	Tipo        string  `json:"tipo"`
	Titulo      string  `json:"titulo"`
	Texto       string  `json:"texto"`
	Data        string  `json:"data,omitempty"`
	ExercicioID *int64  `json:"exercicio_id,omitempty"`
	Score       float64 `json:"score"`
}

type itemBaseTecnica struct {
	Chaves      []string
	Titulo      string
	Grupo       string
	Secundarios []string
	Texto       string
}

// Base técnica curada em português: cobre execução, proteção articular, RIR, progressão e
// deload sem depender de rede externa.
var baseTecnica = []itemBaseTecnica{
	{
		Chaves:      []string{"supino", "peito", "ombro", "inclinado", "reto", "halter"},
		Titulo:      "Execução segura de supino",
		Grupo:       "Peito",
		Secundarios: []string{"Tríceps", "Ombro"},
		Texto:       "Retraia e deprima as escápulas antes de tirar a carga, mantenha os cotovelos entre 45° e 60° em relação ao tronco (evite abrir a 90° se houver desconforto no ombro) e controle a descida até alongar o peitoral sem quicar no peito.",
	},
	{
		Chaves:      []string{"agachamento", "leg press", "quadriceps", "perna", "joelho", "hack"},
		Titulo:      "Alinhamento de joelhos e tronco em empurradas de perna",
		Grupo:       "Pernas",
		Secundarios: []string{"Glúteos", "Core"},
		Texto:       "Mantenha os joelhos acompanhando a linha das pontas dos pés, pressione o pé inteiro no apoio (calcanhar firme) e pare a descida antes da lombar arredondar (butt wink). No leg press, pés mais altos dão mais ênfase em glúteos/posteriores; pés mais baixos em quadríceps.",
	},
	{
		Chaves:      []string{"remada", "puxada", "costas", "dorsal", "pulldown", "barra fixa"},
		Titulo:      "Ativação dorsal em puxadas e remadas",
		Grupo:       "Costas",
		Secundarios: []string{"Bíceps", "Antebraço", "Ombro"},
		Texto:       "Inicie o movimento puxando os cotovelos para baixo ou para trás antes de flexionar o bíceps, controle a fase excêntrica e evite roubar com balanço excessivo da lombar.",
	},
	{
		Chaves:      []string{"stiff", "terra", "levantamento", "posterior", "lombar", "rdl"},
		Titulo:      "Dobradiça de quadril (RDL / Stiff)",
		Grupo:       "Posterior",
		Secundarios: []string{"Glúteos", "Lombar"},
		Texto:       "Empurre o quadril para trás com a barra ou halteres rentes às coxas e canelas, coluna neutra e joelhos levemente destravados. Pare a descida assim que o quadril deixar de recuar para proteger a lombar.",
	},
	{
		Chaves:      []string{"desenvolvimento", "elevacao lateral", "ombro", "deltoide"},
		Titulo:      "Controle escapular em ombros",
		Grupo:       "Ombro",
		Secundarios: []string{"Tríceps", "Trapézio"},
		Texto:       "Na elevação lateral, eleve no plano da escápula (cerca de 30° à frente do tronco) com leve inclinação e controle a descida. No desenvolvimento, mantenha o abdômen travado para não hiperestender a lombar.",
	},
	{
		Chaves:      []string{"rosca", "biceps", "triceps", "frances", "corda", "pulley"},
		Titulo:      "Isoladores de braço (bíceps e tríceps)",
		Grupo:       "Braços",
		Secundarios: []string{"Antebraço"},
		Texto:       "Mantenha os cotovelos estáveis ao lado do tronco (ou fixos acima da cabeça no tríceps francês) e priorize amplitude completa com controle excêntrico em vez de balanço.",
	},
	{
		Chaves: []string{"rir", "falha", "esforco", "plato", "estagnado", "progressao", "carga"},
		Titulo: "Progressão dupla e uso do RIR",
		Texto:  "Mire RIR 1–2 na maioria das séries válidas. Quando todas as séries atingirem o topo da faixa de repetições com boa técnica, suba o menor incremento do aparelho. Se estagnar por 3+ sessões com RIR <= 1, reduza o volume em 30–40% por uma semana (deload) ou troque a variação.",
	},
	{
		Chaves: []string{"aquecimento", "warmup", "dor", "desconforto", "articulacao"},
		Titulo: "Protocolo rápido de aquecimento",
		Texto:  "Faça 1–2 séries progressivas (ex.: 50% por 8–10 reps e 75% por 3–5 reps) marcadas como aquecimento para lubrificar a articulação sem gerar fadiga nem distorcer o volume válido.",
	},
}

// BuscarMemoria executa RAG híbrido: combina ranking lexical (GIN em português no PostgreSQL)
// e similaridade de cosseno nos vetores densos via Reciprocal Rank Fusion (RRF), complementando
// com dicas curtas da base técnica quando pertinentes.
func (s *Servico) BuscarMemoria(ctx context.Context, uid pgtype.UUID, consulta string, limite int) ([]ResultadoMemoria, error) {
	consulta = strings.TrimSpace(consulta)
	if consulta == "" {
		return []ResultadoMemoria{}, nil
	}
	if limite <= 0 || limite > 12 {
		limite = 6
	}

	lexicos, err := s.q.BuscarMemoriasLexico(ctx, db.BuscarMemoriasLexicoParams{
		UserID: uid, Busca: consulta, Limite: int32(limite * 2),
	})
	if err != nil {
		return nil, err
	}

	todas, err := s.q.ListarMemoriasDoUsuario(ctx, db.ListarMemoriasDoUsuarioParams{
		UserID: uid, Limite: limiteCandidatosRAG,
	})
	if err != nil {
		return nil, err
	}

	var vetorConsulta []float32
	if s.provedores.estado().Embeddings && temAlgumVetor(todas) {
		if v, err := s.provedores.gerarEmbedding(ctx, consulta); err == nil {
			vetorConsulta = v
		}
	}

	resultados := fundirRRF(consulta, lexicos, todas, vetorConsulta, limite)
	tecnicos := buscarBaseTecnica(consulta, 2)
	resultados = append(resultados, tecnicos...)
	return resultados, nil
}

func temAlgumVetor(lista []db.ListarMemoriasDoUsuarioRow) bool {
	for _, it := range lista {
		if len(it.Embedding) > 0 {
			return true
		}
	}
	return false
}

// fundirRRF combina os dois rankings (lexical + vetorial) sem precisar calibrar escalas.
func fundirRRF(consulta string, lexicos []db.BuscarMemoriasLexicoRow, todas []db.ListarMemoriasDoUsuarioRow, vetorConsulta []float32, limite int) []ResultadoMemoria {
	type candidato struct {
		item  ResultadoMemoria
		score float64
	}
	porID := map[int64]*candidato{}

	for pos, l := range lexicos {
		var exID *int64
		if l.ExerciseID.Valid {
			v := l.ExerciseID.Int64
			exID = &v
		}
		porID[l.ID] = &candidato{
			item: ResultadoMemoria{
				Origem:      "memoria_pessoal",
				Tipo:        l.Kind,
				Titulo:      l.Title,
				Texto:       l.Content,
				Data:        l.OccurredAt.Time.Format("2006-01-02"),
				ExercicioID: exID,
			},
			score: 1.0 / (constanteRRF + float64(pos+1)),
		}
	}

	if len(vetorConsulta) > 0 {
		type par struct {
			row db.ListarMemoriasDoUsuarioRow
			sim float64
		}
		var ranqueados []par
		for _, m := range todas {
			if len(m.Embedding) == 0 {
				continue
			}
			sim := similaridadeCosseno(vetorConsulta, m.Embedding)
			if sim >= similaridadeMinima {
				ranqueados = append(ranqueados, par{row: m, sim: sim})
			}
		}
		sort.Slice(ranqueados, func(i, j int) bool { return ranqueados[i].sim > ranqueados[j].sim })
		for pos, p := range ranqueados {
			if pos >= limite*2 {
				break
			}
			c, ok := porID[p.row.ID]
			if !ok {
				var exID *int64
				if p.row.ExerciseID.Valid {
					v := p.row.ExerciseID.Int64
					exID = &v
				}
				c = &candidato{
					item: ResultadoMemoria{
						Origem:      "memoria_pessoal",
						Tipo:        p.row.Kind,
						Titulo:      p.row.Title,
						Texto:       p.row.Content,
						Data:        p.row.OccurredAt.Time.Format("2006-01-02"),
						ExercicioID: exID,
					},
				}
				porID[p.row.ID] = c
			}
			c.score += 1.0 / (constanteRRF + float64(pos+1))
		}
	}

	// Se a busca lexical exata não retornou nada (ex.: consulta curta com prefixo), faz um
	// fallback leve por substring normalizada nas memórias recentes do próprio usuário.
	if len(porID) == 0 && len(todas) > 0 {
		tokens := tokenizar(consulta)
		for _, m := range todas {
			texto := normalizarTexto(m.Title + " " + m.Content)
			bateu := 0
			for _, tk := range tokens {
				if strings.Contains(texto, tk) {
					bateu++
				}
			}
			if bateu == 0 {
				continue
			}
			var exID *int64
			if m.ExerciseID.Valid {
				v := m.ExerciseID.Int64
				exID = &v
			}
			porID[m.ID] = &candidato{
				item: ResultadoMemoria{
					Origem:      "memoria_pessoal",
					Tipo:        m.Kind,
					Titulo:      m.Title,
					Texto:       m.Content,
					Data:        m.OccurredAt.Time.Format("2006-01-02"),
					ExercicioID: exID,
				},
				score: float64(bateu) / float64(len(tokens)+1) / constanteRRF,
			}
		}
	}

	lista := make([]ResultadoMemoria, 0, len(porID))
	for _, c := range porID {
		c.item.Score = math.Round(c.score*10000) / 10000
		lista = append(lista, c.item)
	}
	sort.Slice(lista, func(i, j int) bool {
		if lista[i].Score != lista[j].Score {
			return lista[i].Score > lista[j].Score
		}
		return lista[i].Data > lista[j].Data
	})
	if len(lista) > limite {
		lista = lista[:limite]
	}
	return lista
}

func buscarBaseTecnica(consulta string, limite int) []ResultadoMemoria {
	tokens := tokenizar(consulta)
	if len(tokens) == 0 {
		return nil
	}
	type achado struct {
		item  itemBaseTecnica
		score int
	}
	var lista []achado
	for _, it := range baseTecnica {
		pontos := 0
		for _, tk := range tokens {
			for _, ch := range it.Chaves {
				if strings.Contains(ch, tk) || strings.Contains(tk, ch) {
					pontos += 2
				}
			}
			if strings.Contains(normalizarTexto(it.Titulo+" "+it.Texto), tk) {
				pontos++
			}
		}
		if pontos >= 2 {
			lista = append(lista, achado{item: it, score: pontos})
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].score > lista[j].score })
	if len(lista) > limite {
		lista = lista[:limite]
	}
	out := make([]ResultadoMemoria, 0, len(lista))
	for _, a := range lista {
		out = append(out, ResultadoMemoria{
			Origem: "base_tecnica",
			Tipo:   "guia",
			Titulo: a.item.Titulo,
			Texto:  a.item.Texto,
			Score:  float64(a.score) / 100.0,
		})
	}
	return out
}

func similaridadeCosseno(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		fa, fb := float64(a[i]), float64(b[i])
		dot += fa * fb
		na += fa * fa
		nb += fb * fb
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

// IndexarPendentes gera embeddings para memórias do usuário que ainda não têm vetor.
func (s *Servico) IndexarPendentes(ctx context.Context, uid pgtype.UUID) {
	if !s.provedores.estado().Embeddings {
		return
	}
	pendentes, err := s.q.MemoriasSemVetor(ctx, db.MemoriasSemVetorParams{UserID: uid, Limite: loteIndexacaoPendente})
	if err != nil {
		slog.Warn("ia: listar memórias sem vetor", "erro", err)
		return
	}
	for _, m := range pendentes {
		v, err := s.provedores.gerarEmbedding(ctx, m.Title+"\n"+m.Content)
		if err != nil {
			slog.Warn("ia: gerar embedding", "erro", err)
			return
		}
		if err := s.q.DefinirVetorDaMemoria(ctx, db.DefinirVetorDaMemoriaParams{
			Embedding: v, ID: m.ID, UserID: uid, Title: m.Title, Content: m.Content,
		}); err != nil {
			slog.Warn("ia: salvar vetor", "erro", err)
		}
	}
}

// IndexarTodosPendentes roda no boot (em goroutine) para preencher vetores antigos sem travar.
func (s *Servico) IndexarTodosPendentes(ctx context.Context) {
	if !s.provedores.estado().Embeddings {
		return
	}
	uids, err := s.q.UsuariosComMemoriaSemVetor(ctx)
	if err != nil {
		return
	}
	for _, uid := range uids {
		s.IndexarPendentes(ctx, uid)
	}
}

// ReferenciaSugerida ajuda a preencher a ficha de um exercício (instruções, músculos e vídeo).
type ReferenciaSugerida struct {
	Instrucoes          string   `json:"instrucoes"`
	MusculosSecundarios []string `json:"musculos_secundarios"`
	VideoURL            string   `json:"video_url,omitempty"`
	BuscaYouTubeURL     string   `json:"busca_youtube_url"`
	Provedor            string   `json:"provedor"`
}

// SugerirReferenciaExercicio devolve dicas técnicas + link seguro de busca no YouTube, usando
// Gemini com Google Search Grounding (ou outro provedor gratuito) quando configurado.
func (s *Servico) SugerirReferenciaExercicio(ctx context.Context, nome, grupo string) ReferenciaSugerida {
	nome = strings.TrimSpace(nome)
	grupo = strings.TrimSpace(grupo)
	buscaYT := "https://www.youtube.com/results?search_query=" + url.QueryEscape(nome+" execução correta academia")

	res := ReferenciaSugerida{
		MusculosSecundarios: []string{},
		BuscaYouTubeURL:     buscaYT,
		Provedor:            "local",
	}

	// Primeiro tenta a IA gratuita (Gemini com busca web tem prioridade para achar URL real).
	sistema := `Você é um treinador de musculação conciso. Responda APENAS um JSON válido com:
{"instrucoes":"3 pontos curtos de postura e execução em português (máx 450 caracteres)","musculos_secundarios":["até 3 grupos curtos"],"video_url":"opcional: URL https://www.youtube.com/watch?v=... real se tiver certeza absoluta, senão vazio"}`
	prompt := "Exercício: " + nome
	if grupo != "" {
		prompt += " | Grupo principal: " + grupo
	}

	var bruto, prov string
	var err error
	if strings.TrimSpace(s.provedores.cfg.GeminiAPIKey) != "" {
		bruto, err = s.provedores.gerarJSONGemini(ctx, sistema, prompt, true)
		if err == nil {
			prov = "gemini-grounding"
		}
	}
	if bruto == "" {
		bruto, prov, err = s.provedores.gerarJSON(ctx, sistema, prompt)
	}
	if err == nil && bruto != "" {
		var parsed struct {
			Instrucoes          string   `json:"instrucoes"`
			MusculosSecundarios []string `json:"musculos_secundarios"`
			VideoURL            string   `json:"video_url"`
		}
		if json.Unmarshal([]byte(bruto), &parsed) == nil && strings.TrimSpace(parsed.Instrucoes) != "" {
			res.Instrucoes = strings.TrimSpace(parsed.Instrucoes)
			if len(parsed.MusculosSecundarios) > 0 {
				res.MusculosSecundarios = parsed.MusculosSecundarios
			}
			if strings.HasPrefix(strings.TrimSpace(parsed.VideoURL), "https://") {
				res.VideoURL = strings.TrimSpace(parsed.VideoURL)
			}
			res.Provedor = prov
			return res
		}
	}

	// Fallback determinístico na base técnica curada.
	achados := buscarBaseTecnica(nome+" "+grupo, 1)
	if len(achados) > 0 {
		res.Instrucoes = achados[0].Texto
		for _, it := range baseTecnica {
			if it.Titulo == achados[0].Titulo && len(it.Secundarios) > 0 {
				res.MusculosSecundarios = it.Secundarios
				break
			}
		}
		return res
	}
	res.Instrucoes = "Mantenha postura estável, controle a fase excêntrica (2–3s) e use amplitude completa sem dor articular."
	return res
}

func normalizarTexto(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	semAcento, _, _ := transform.String(t, strings.ToLower(strings.TrimSpace(s)))
	return semAcento
}

func tokenizar(s string) []string {
	norm := normalizarTexto(s)
	partes := strings.FieldsFunc(norm, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	var out []string
	for _, p := range partes {
		if len(p) >= 3 {
			out = append(out, p)
		}
	}
	return out
}
