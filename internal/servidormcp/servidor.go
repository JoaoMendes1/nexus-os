package servidormcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/JoaoMendes1/nexus-os/internal/academia"
	"github.com/JoaoMendes1/nexus-os/internal/corpo"
	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/ia"
	"github.com/JoaoMendes1/nexus-os/internal/xp"
)

// Versao aparece para o cliente MCP na conexão.
const Versao = "0.1.0"

// BuscadorMemoria executa busca híbrida (RAG) nas notas de treino do usuário.
type BuscadorMemoria interface {
	BuscarMemoria(ctx context.Context, uid pgtype.UUID, consulta string, limite int) ([]ia.ResultadoMemoria, error)
}

// Servidor liga as ferramentas às regras da academia.
type Servidor struct {
	q        *db.Queries
	academia *academia.Servico
	xp       *xp.Servico
	corpo    *corpo.Servico
	memoria  BuscadorMemoria
	mcp      *mcp.Server
}

// Novo monta o servidor MCP. O handler devolvido vai em /mcp e exige no cabeçalho
// Authorization (Bearer) um token de Ajustes ou um token de acesso do OAuth. Fica fora de
// /api: o cliente é o Claude, não o navegador. Sem token, o 401 aponta os metadados do
// OAuth, que é por onde o app do Claude começa a conexão.
func Novo(pool *pgxpool.Pool, ac *academia.Servico, xps *xp.Servico, co *corpo.Servico, oauth *OAuth, memoria ...BuscadorMemoria) http.Handler {
	s := &Servidor{q: db.New(pool), academia: ac, xp: xps, corpo: co}
	if len(memoria) > 0 {
		s.memoria = memoria[0]
	}
	s.mcp = mcp.NewServer(&mcp.Implementation{Name: "nexus-os", Version: Versao}, &mcp.ServerOptions{
		Instructions: "NexusOS é o app de treino do usuário. Cargas em kg. Em aparelho com carga por " +
			"lado, use carga_por_lado_kg. Nunca invente carga ou repetições: registre só o que o usuário disse. " +
			"Cada ferramenta mostra só uma parte dos dados: treino_do_dia traz a semana atual, historico traz um " +
			"período (30 dias por padrão), agenda traz um mês, analise_semanal traz volume por grupo e platôs, e " +
			"buscar_memoria_treino consulta notas antigas de dor, regulagem e execução. Antes de dizer que um treino, " +
			"um cardio ou uma carga não existe, consulte historico ou agenda do período certo; se ainda assim não achar, " +
			"diga o que consultou em vez de afirmar que não foi registrado. Não ofereça registrar de novo um treino passado " +
			"sem antes conferir no historico que ele não está lá. A conversa faz tudo o que o app faz: editar o plano " +
			"(ver_plano, editar_treino_do_plano), cadastrar exercício, concluir ou descartar o treino, corrigir série, " +
			"marcar descanso, ver XP, mudar a meta da semana e registrar medidas do corpo (medidas_corpo, registrar_medidas). Não mande o usuário fazer no app o que uma ferramenta faz. " +
			"Toda ferramenta que grava: antes de chamar, mostre o que vai ficar e peça confirmação.",
	})
	s.registrarFerramentas()
	s.registrarFerramentasDoCorpo()
	s.registrarRecursosEPrompts()

	// Stateless: cada pedido vale por si, sem sessão do MCP para guardar ou sequestrar.
	h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s.mcp }, &mcp.StreamableHTTPOptions{Stateless: true})
	// O token de Ajustes não expira sozinho: vale até ser revogado. O do OAuth traz a validade.
	return auth.RequireBearerToken(s.verificar, &auth.RequireBearerTokenOptions{
		AllowMissingExpiration: true,
		ResourceMetadataURL:    oauth.EnderecoDosMetadados(),
	})(h)
}

// Chaves do TokenInfo.Extra.
const (
	extraUID   = "uid"
	extraToken = "token_id"
)

// verificar confere o token no banco. Revogado ou desconhecido é 401, sem dizer qual.
func (s *Servidor) verificar(ctx context.Context, token string, _ *http.Request) (*auth.TokenInfo, error) {
	if strings.HasPrefix(token, prefixoAcesso) {
		return verificarAcesso(ctx, s.q, token)
	}
	if !strings.HasPrefix(token, prefixoToken) {
		return nil, auth.ErrInvalidToken
	}
	linha, err := s.q.UsarTokenMCP(ctx, hashDoToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, auth.ErrInvalidToken
	}
	if err != nil {
		return nil, fmt.Errorf("conferir token: %w", err)
	}
	return &auth.TokenInfo{
		Scopes: linha.Scopes,
		UserID: linha.UserID.String(),
		Extra:  map[string]any{extraUID: linha.UserID, extraToken: linha.ID},
	}, nil
}

// chamador sai do token validado: o user_id nunca vem dos argumentos da ferramenta.
type chamador struct {
	uid     pgtype.UUID
	token   int64
	escopos []string
}

func chamadorDo(req *mcp.CallToolRequest) (chamador, bool) {
	if req.Extra == nil || req.Extra.TokenInfo == nil {
		return chamador{}, false
	}
	ti := req.Extra.TokenInfo
	uid, ok1 := ti.Extra[extraUID].(pgtype.UUID)
	token, ok2 := ti.Extra[extraToken].(int64)
	return chamador{uid: uid, token: token, escopos: ti.Scopes}, ok1 && ok2
}

// ferramenta embrulha o handler: confere o escopo, chama, e grava a ação no registro, com
// sucesso ou erro. Erro de regra (exercício não achado, sem treino aberto) volta para o
// Claude como resultado com erro, para ele explicar ao usuário; o resto vira erro interno.
func ferramenta[In any](s *Servidor, nome, escopo, descricao string, fazer func(context.Context, chamador, In) (string, error)) {
	mcp.AddTool(s.mcp, &mcp.Tool{Name: nome, Description: descricao}, func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		c, ok := chamadorDo(req)
		if !ok {
			return nil, nil, errors.New("sem token")
		}
		var texto string
		var err error
		if !slices.Contains(c.escopos, escopo) {
			err = &academia.Erro{Status: http.StatusForbidden, Mensagem: fmt.Sprintf("este token não tem o escopo %q", escopo)}
		} else {
			texto, err = fazer(ctx, c, in)
		}
		s.anotar(ctx, c, nome, in, err)

		var regra *academia.Erro
		if errors.As(err, &regra) {
			return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: regra.Mensagem}}}, nil, nil
		}
		if err != nil {
			slog.Error("mcp: ferramenta falhou", "ferramenta", nome, "erro", err)
			return nil, nil, errors.New("erro interno do NexusOS")
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: texto}}}, nil, nil
	})
}

// anotar grava a ação. Falhar aqui não desfaz a ação, mas fica no log do servidor.
func (s *Servidor) anotar(ctx context.Context, c chamador, nome string, in any, err error) {
	args, _ := json.Marshal(in)
	var msg pgtype.Text
	if err != nil {
		msg = pgtype.Text{String: err.Error(), Valid: true}
		var regra *academia.Erro
		if !errors.As(err, &regra) {
			msg.String = "erro interno" // o detalhe fica no log, não na tela de Ajustes
		}
	}
	if e := s.q.RegistrarAcaoMCP(context.WithoutCancel(ctx), db.RegistrarAcaoMCPParams{
		UserID: c.uid, TokenID: c.token, Tool: nome, Arguments: args, Ok: err == nil, Error: msg,
	}); e != nil {
		slog.Error("mcp: registrar ação", "ferramenta", nome, "erro", e)
	}
}

func parseID(s string) (int64, error) {
	id, err := strconv.ParseInt(s, 10, 64)
	if err == nil && id <= 0 {
		err = errors.New("id inválido")
	}
	return id, err
}
