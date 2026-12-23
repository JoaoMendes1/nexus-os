package servidormcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/JoaoMendes1/nexus-os/internal/db"
)

type entradaBuscaMemoria struct {
	Consulta string `json:"consulta" jsonschema:"termo ou pergunta sobre notas de treino, dor, regulagem ou execução (ex.: ombro no supino, furo do banco)"`
	Limite   int    `json:"limite,omitempty" jsonschema:"quantidade máxima de resultados (1 a 12; padrão 6)"`
}

// registrarRecursosEPrompts adiciona ferramentas de análise/RAG, recursos de leitura direta
// (MCP Resources) e prompts reutilizáveis (MCP Prompts).
func (s *Servidor) registrarRecursosEPrompts() {
	ferramenta(s, "analise_semanal", EscopoLer,
		"Mostra a análise da semana atual: treinos feitos vs meta, séries válidas e tonelagem por grupo muscular "+
			"comparadas ao plano ativo (as do treino aberto já contam), e exercícios em platô (3+ sessões sem evoluir) "+
			"com a melhor série antes e agora, RIR médio e sugestão.",
		func(ctx context.Context, c chamador, _ semEntrada) (string, error) {
			a, err := s.academia.Analise(ctx, c.uid, time.Now())
			if err != nil {
				return "", err
			}
			b, _ := json.Marshal(a)
			return string(b), nil
		})

	ferramenta(s, "buscar_memoria_treino", EscopoLer,
		"Busca nas notas de treinos concluídos, regulagens de aparelho e base técnica de execução (RAG híbrido). "+
			"Útil para lembrar de dores, ajustes de banco/pegada ou recomendações técnicas.",
		func(ctx context.Context, c chamador, in entradaBuscaMemoria) (string, error) {
			if s.memoria != nil {
				res, err := s.memoria.BuscarMemoria(ctx, c.uid, in.Consulta, in.Limite)
				if err != nil {
					return "", err
				}
				b, _ := json.Marshal(map[string]any{"resultados": res})
				return string(b), nil
			}
			// Sem serviço de IA injetado (ex.: teste unitário), cai na busca lexical do banco.
			lim := in.Limite
			if lim <= 0 || lim > 12 {
				lim = 6
			}
			rows, err := s.q.BuscarMemoriasLexico(ctx, db.BuscarMemoriasLexicoParams{
				UserID: c.uid, Busca: strings.TrimSpace(in.Consulta), Limite: int32(lim),
			})
			if err != nil {
				return "", err
			}
			b, _ := json.Marshal(map[string]any{"resultados": rows})
			return string(b), nil
		})

	// MCP Resources (somente leitura, sempre autenticados e filtrados pelo user_id do token).
	s.mcp.AddResource(&mcp.Resource{
		URI:         "nexus://plano/ativo",
		Name:        "plano-ativo",
		Title:       "Plano de treino ativo",
		Description: "Plano ativo do usuário com todos os treinos, exercícios, faixas de reps, cargas alvo e prioridades.",
		MIMEType:    "application/json",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		c, err := chamadorDoRecurso(req)
		if err != nil {
			return nil, err
		}
		planos, err := s.academia.Planos(ctx, c.uid)
		if err != nil {
			return nil, err
		}
		var ativo any
		for _, p := range planos {
			if p.Ativo {
				ativo = p
				break
			}
		}
		b, _ := json.Marshal(ativo)
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{{URI: req.Params.URI, MIMEType: "application/json", Text: string(b)}},
		}, nil
	})

	s.mcp.AddResource(&mcp.Resource{
		URI:         "nexus://analise/semana",
		Name:        "analise-semana",
		Title:       "Análise da semana",
		Description: "Volume semanal por grupo muscular vs plano, platôs com RIR e resumo da constância anual.",
		MIMEType:    "application/json",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		c, err := chamadorDoRecurso(req)
		if err != nil {
			return nil, err
		}
		a, err := s.academia.Analise(ctx, c.uid, time.Now())
		if err != nil {
			return nil, err
		}
		b, _ := json.Marshal(a)
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{{URI: req.Params.URI, MIMEType: "application/json", Text: string(b)}},
		}, nil
	})

	s.mcp.AddResource(&mcp.Resource{
		URI:         "nexus://memoria/notas",
		Name:        "memoria-notas",
		Title:       "Memórias recentes de treino",
		Description: "Últimas notas de treino, desconfortos e regulagens de aparelho do usuário.",
		MIMEType:    "application/json",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		c, err := chamadorDoRecurso(req)
		if err != nil {
			return nil, err
		}
		mems, err := s.q.ListarMemoriasDoUsuario(ctx, db.ListarMemoriasDoUsuarioParams{UserID: c.uid, Limite: 20})
		if err != nil {
			return nil, err
		}
		type resumoMem struct {
			Tipo   string `json:"tipo"`
			Titulo string `json:"titulo"`
			Texto  string `json:"texto"`
			Data   string `json:"data"`
		}
		out := make([]resumoMem, 0, len(mems))
		for _, m := range mems {
			out = append(out, resumoMem{Tipo: m.Kind, Titulo: m.Title, Texto: m.Content, Data: m.OccurredAt.Time.Format("2006-01-02")})
		}
		b, _ := json.Marshal(out)
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{{URI: req.Params.URI, MIMEType: "application/json", Text: string(b)}},
		}, nil
	})

	// MCP Prompts reutilizáveis para o usuário acionar direto no Claude.
	s.mcp.AddPrompt(&mcp.Prompt{
		Name:        "revisar-semana",
		Title:       "Revisar semana de treino",
		Description: "Analisa volume semanal vs plano, constância, platôs e notas recentes para propor ajustes práticos.",
	}, func(_ context.Context, _ *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		return &mcp.GetPromptResult{
			Description: "Revisão semanal estruturada do treino no NexusOS",
			Messages: []*mcp.PromptMessage{{
				Role: "user",
				Content: &mcp.TextContent{
					Text: "Faça minha revisão semanal no NexusOS: consulte analise_semanal, agenda do mês atual e " +
						"buscar_memoria_treino para notas recentes. Destaque o que foi bem, onde o volume ficou abaixo " +
						"do plano, eventuais platôs cruzados com RIR e 1 a 3 ações objetivas para a próxima semana.",
				},
			}},
		}, nil
	})

	s.mcp.AddPrompt(&mcp.Prompt{
		Name:        "analisar-plato",
		Title:       "Analisar platô de exercício",
		Description: "Investiga estagnação em um exercício específico cruzando histórico, 1RM estimado, RIR e notas.",
		Arguments: []*mcp.PromptArgument{{
			Name:        "exercicio",
			Description: "Nome do exercício estagnado (ex.: Supino inclinado)",
			Required:    true,
		}},
	}, func(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		ex := strings.TrimSpace(req.Params.Arguments["exercicio"])
		return &mcp.GetPromptResult{
			Description: "Diagnóstico de platô em " + ex,
			Messages: []*mcp.PromptMessage{{
				Role: "user",
				Content: &mcp.TextContent{
					Text: fmt.Sprintf("Analise meu platô no exercício %q no NexusOS. Consulte ultima_vez (ou histórico), "+
						"analise_semanal e buscar_memoria_treino para esse exercício. Avalie tendência de 1RM estimado, RIR médio "+
						"e possíveis dores/regulagens, e sugira uma estratégia concreta (progressão, deload ou variação).", ex),
				},
			}},
		}, nil
	})
}

func chamadorDoRecurso(req *mcp.ReadResourceRequest) (chamador, error) {
	if req.Extra == nil || req.Extra.TokenInfo == nil {
		return chamador{}, errors.New("sem token")
	}
	ti := req.Extra.TokenInfo
	uid, ok1 := ti.Extra[extraUID].(pgtype.UUID)
	token, ok2 := ti.Extra[extraToken].(int64)
	if !ok1 || !ok2 {
		return chamador{}, errors.New("token inválido")
	}
	if !slices.Contains(ti.Scopes, EscopoLer) {
		return chamador{}, fmt.Errorf("este token não tem o escopo %q", EscopoLer)
	}
	return chamador{uid: uid, token: token, escopos: ti.Scopes}, nil
}
