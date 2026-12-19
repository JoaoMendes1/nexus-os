package ia

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoaoMendes1/nexus-os/internal/academia"
	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
	"github.com/JoaoMendes1/nexus-os/internal/xp"
)

const (
	// Corpo máximo do comando por voz (áudio curto em base64 dentro de JSON).
	limiteCorpoComandoAudio = 4 << 20
	limiteAudioBytes        = 3 << 20
)

// Usuario devolve o dono da sessão autenticada (auth.UsuarioDoContexto).
type Usuario func(context.Context) (pgtype.UUID, bool)

// Servico expõe as rotas /api/ia e atende também o servidor MCP (RAG).
type Servico struct {
	q          *db.Queries
	academia   *academia.Servico
	xp         *xp.Servico
	usuario    Usuario
	provedores *clienteProvedores
}

func NovoServico(pool *pgxpool.Pool, ac *academia.Servico, xps *xp.Servico, usuario Usuario, cfg Config) *Servico {
	return &Servico{
		q:          db.New(pool),
		academia:   ac,
		xp:         xps,
		usuario:    usuario,
		provedores: novoClienteProvedores(cfg),
	}
}

// Rotas são montadas em /api/ia atrás do login.
func (s *Servico) Rotas() http.Handler {
	r := chi.NewRouter()
	r.Get("/estado", s.estado)
	r.Post("/comando", s.comando)
	r.Post("/executar", s.executar)
	r.Post("/memoria/buscar", s.buscarMemoria)
	r.Post("/analise-semanal", s.analiseSemanal)
	r.Post("/referencia-exercicio", s.referenciaExercicio)
	return r
}

func (s *Servico) quem(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	uid, ok := s.usuario(r.Context())
	if !ok {
		jsonhttp.Erro(w, http.StatusUnauthorized, "você não está logado")
	}
	return uid, ok
}

func (s *Servico) estado(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.quem(w, r); !ok {
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, s.provedores.estado())
}

type pedidoComando struct {
	Texto       string `json:"texto"`
	AudioBase64 string `json:"audio_base64"`
	MimeType    string `json:"mime_type"`
}

func (s *Servico) comando(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var p pedidoComando
	if !jsonhttp.LerAte(w, r, &p, limiteCorpoComandoAudio) {
		return
	}
	texto := strings.TrimSpace(p.Texto)
	if texto == "" && strings.TrimSpace(p.AudioBase64) != "" {
		audio, err := base64.StdEncoding.DecodeString(strings.TrimSpace(p.AudioBase64))
		if err != nil || len(audio) == 0 {
			jsonhttp.Erro(w, http.StatusBadRequest, "áudio em base64 inválido")
			return
		}
		if len(audio) > limiteAudioBytes {
			jsonhttp.Erro(w, http.StatusBadRequest, "áudio muito longo; grave comandos curtos de até 30 segundos")
			return
		}
		transcrito, _, err := s.provedores.transcreverAudio(r.Context(), audio, p.MimeType)
		if err != nil {
			if errors.Is(err, ErrIndisponivel) {
				jsonhttp.Escrever(w, http.StatusServiceUnavailable, map[string]string{
					"erro":   "transcrição de voz indisponível no momento",
					"motivo": err.Error(),
				})
				return
			}
			jsonhttp.ErroInterno(w, "transcrever áudio", err)
			return
		}
		texto = transcrito
	}
	cmd, err := s.InterpretarComando(r.Context(), uid, texto)
	if err != nil {
		responderErroIA(w, err, "interpretar comando")
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, cmd)
}

func (s *Servico) executar(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var cmd ComandoEstruturado
	if !jsonhttp.Ler(w, r, &cmd) {
		return
	}
	res, err := s.ExecutarComando(r.Context(), uid, cmd)
	if err != nil {
		responderErroIA(w, err, "executar comando")
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, res)
}

type pedidoBuscaMemoria struct {
	Consulta string `json:"consulta"`
	Limite   int    `json:"limite"`
}

func (s *Servico) buscarMemoria(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var p pedidoBuscaMemoria
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	itens, err := s.BuscarMemoria(r.Context(), uid, p.Consulta, p.Limite)
	if err != nil {
		jsonhttp.ErroInterno(w, "buscar memória", err)
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, map[string]any{"resultados": itens})
}

type pedidoReferencia struct {
	Nome  string `json:"nome"`
	Grupo string `json:"grupo"`
}

func (s *Servico) referenciaExercicio(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.quem(w, r); !ok {
		return
	}
	var p pedidoReferencia
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if strings.TrimSpace(p.Nome) == "" {
		jsonhttp.Erro(w, http.StatusBadRequest, "informe o nome do exercício")
		return
	}
	sug := s.SugerirReferenciaExercicio(r.Context(), p.Nome, p.Grupo)
	jsonhttp.Escrever(w, http.StatusOK, sug)
}

// RevisaoSemanal é o resumo estruturado da semana (salvo em cache por segunda-feira).
type RevisaoSemanal struct {
	SemanaInicio string   `json:"semana_inicio"`
	Provedor     string   `json:"provedor"`
	EmCache      bool     `json:"em_cache"`
	Destaque     string   `json:"destaque"`
	PontosFortes []string `json:"pontos_fortes"`
	Ajustes      []string `json:"ajustes"`
	ProximoPasso string   `json:"proximo_passo"`
}

type pedidoAnaliseSemanal struct {
	Forcar bool `json:"forcar"`
}

func (s *Servico) analiseSemanal(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var p pedidoAnaliseSemanal
	if r.ContentLength > 0 && !jsonhttp.Ler(w, r, &p) {
		return
	}
	rev, err := s.RevisaoSemanal(r.Context(), uid, time.Now(), p.Forcar)
	if err != nil {
		responderErroIA(w, err, "revisão semanal")
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, rev)
}

// RevisaoSemanal cruza volume, platôs, constância e memórias recentes. Usa cache da semana
// em ai_weekly_reviews para não gastar cota gratuita a cada visita.
func (s *Servico) RevisaoSemanal(ctx context.Context, uid pgtype.UUID, agora time.Time, forcar bool) (RevisaoSemanal, error) {
	analise, err := s.academia.Analise(ctx, uid, agora)
	if err != nil {
		return RevisaoSemanal{}, err
	}
	segundaTime, err := time.Parse("2006-01-02", analise.Semana.Inicio)
	if err != nil {
		return RevisaoSemanal{}, err
	}
	segundaPG := pgtype.Date{Time: segundaTime, Valid: true}

	if !forcar {
		cache, err := s.q.BuscarAnaliseSemanalIA(ctx, db.BuscarAnaliseSemanalIAParams{UserID: uid, WeekStart: segundaPG})
		if err == nil {
			var rev RevisaoSemanal
			if json.Unmarshal(cache.SummaryJson, &rev) == nil && rev.Destaque != "" {
				rev.SemanaInicio = analise.Semana.Inicio
				rev.Provedor = cache.Provider
				rev.EmCache = true
				return rev, nil
			}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return RevisaoSemanal{}, err
		}
	}

	memorias, _ := s.q.ListarMemoriasDoUsuario(ctx, db.ListarMemoriasDoUsuarioParams{UserID: uid, Limite: 8})
	notasRecentes := make([]string, 0, len(memorias))
	for _, m := range memorias {
		notasRecentes = append(notasRecentes, fmt.Sprintf("- %s: %s", m.Title, m.Content))
	}

	rev := revisaoLocal(analise)
	est := s.provedores.estado()
	if est.Groq || est.OpenRouter || est.Gemini {
		sistema := `Você é um treinador de musculação objetivo e direto em português do Brasil.
Com base nos dados reais abaixo (NUNCA invente números), responda APENAS um JSON válido com:
{"destaque":"frase curta resumindo a semana","pontos_fortes":["até 3 itens curtos"],"ajustes":["até 3 ajustes práticos"],"proximo_passo":"1 ação clara para o próximo treino"}`
		payload, _ := json.Marshal(map[string]any{
			"semana": analise.Semana,
			"volume": analise.Volume,
			"platos": analise.Platos,
			"notas":  notasRecentes,
		})
		if bruto, prov, err := s.provedores.gerarJSON(ctx, sistema, string(payload)); err == nil {
			var parsed RevisaoSemanal
			if json.Unmarshal([]byte(bruto), &parsed) == nil && strings.TrimSpace(parsed.Destaque) != "" {
				parsed.SemanaInicio = analise.Semana.Inicio
				parsed.Provedor = prov
				parsed.EmCache = false
				if parsed.PontosFortes == nil {
					parsed.PontosFortes = []string{}
				}
				if parsed.Ajustes == nil {
					parsed.Ajustes = []string{}
				}
				rev = parsed
			}
		}
	}

	raw, _ := json.Marshal(rev)
	_ = s.q.SalvarAnaliseSemanalIA(ctx, db.SalvarAnaliseSemanalIAParams{
		UserID: uid, WeekStart: segundaPG, Provider: rev.Provedor, SummaryJson: raw,
	})
	return rev, nil
}

func revisaoLocal(a academia.Analise) RevisaoSemanal {
	rev := RevisaoSemanal{
		SemanaInicio: a.Semana.Inicio,
		Provedor:     "local",
		PontosFortes: []string{},
		Ajustes:      []string{},
	}
	if a.Semana.Treinos == 0 {
		rev.Destaque = "Nenhum treino concluído nesta semana ainda."
		rev.Ajustes = append(rev.Ajustes, fmt.Sprintf("Sua meta é %d dias nesta semana — começar o primeiro treino hoje já destrava o ritmo.", a.Semana.Meta))
		rev.ProximoPasso = "Abra o treino sugerido para hoje e registre a primeira série."
		return rev
	}
	rev.Destaque = fmt.Sprintf("%d de %d dias concluídos na semana (%d séries válidas, %.0f kg movimentados).",
		a.Semana.Treinos, a.Semana.Meta, a.Semana.SeriesValidas, a.Semana.VolumeKg)
	if a.Semana.Treinos >= a.Semana.Meta {
		rev.PontosFortes = append(rev.PontosFortes, "Meta semanal cumprida com consistência.")
	} else {
		rev.PontosFortes = append(rev.PontosFortes, fmt.Sprintf("Ritmo ativo: faltam %d dia(s) para fechar a meta da semana.", a.Semana.Meta-a.Semana.Treinos))
	}
	for _, v := range a.Volume {
		if v.PrevistoNoPlano > 0 && v.Series >= v.PrevistoNoPlano {
			rev.PontosFortes = append(rev.PontosFortes, fmt.Sprintf("%s bateu o volume previsto (%d/%d séries).", v.Grupo, v.Series, v.PrevistoNoPlano))
			if len(rev.PontosFortes) >= 3 {
				break
			}
		}
	}
	for _, p := range a.Platos {
		rev.Ajustes = append(rev.Ajustes, fmt.Sprintf("Platô em %s (%d sessões): %s", p.Exercicio, p.Sessoes, p.Sugestao))
		if len(rev.Ajustes) >= 3 {
			break
		}
	}
	if len(rev.Ajustes) == 0 {
		rev.Ajustes = append(rev.Ajustes, "Nenhum platô detectado nos últimos 60 dias — mantenha a progressão dupla nas séries válidas.")
	}
	if len(a.Platos) > 0 {
		rev.ProximoPasso = fmt.Sprintf("No próximo treino, dê atenção especial a %s e anote o RIR de cada série válida.", a.Platos[0].Exercicio)
	} else {
		rev.ProximoPasso = "Siga a sugestão do próximo treino e registre notas curtas se sentir qualquer desconforto."
	}
	return rev
}

func responderErroIA(w http.ResponseWriter, err error, operacao string) {
	var regra *academia.Erro
	if errors.As(err, &regra) {
		jsonhttp.Erro(w, regra.Status, regra.Mensagem)
		return
	}
	if errors.Is(err, ErrIndisponivel) {
		jsonhttp.Escrever(w, http.StatusServiceUnavailable, map[string]string{
			"erro":   "serviço de IA indisponível",
			"motivo": err.Error(),
		})
		return
	}
	jsonhttp.ErroInterno(w, operacao, err)
}
