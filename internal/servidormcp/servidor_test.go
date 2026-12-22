package servidormcp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/JoaoMendes1/nexus-os/internal/academia"
	"github.com/JoaoMendes1/nexus-os/internal/corpo"
	"github.com/JoaoMendes1/nexus-os/internal/testebanco"
	"github.com/JoaoMendes1/nexus-os/internal/xp"
)

// Dados inventados. O teste usa o cliente oficial do SDK contra o servidor HTTP de verdade.

type chaveTeste struct{}

func usuarioDoTeste(ctx context.Context) (pgtype.UUID, bool) {
	id, ok := ctx.Value(chaveTeste{}).(pgtype.UUID)
	return id, ok
}

type ambiente struct {
	t      *testing.T
	pool   *pgxpool.Pool
	tokens http.Handler
	oauth  *OAuth
	// base é o servidor de teste; url, o /mcp dele.
	base string
	url  string
}

func novoAmbiente(t *testing.T) *ambiente {
	pool := testebanco.Novo(t)
	motor, err := xp.NovoMotor()
	if err != nil {
		t.Fatal(err)
	}
	ac := academia.NovoServico(pool, usuarioDoTeste, motor)
	oauth := NovoOAuth(pool, usuarioDoTeste, "https://nexus.teste")
	r := chi.NewRouter()
	r.Handle("/mcp", Novo(pool, ac, xp.NovoServico(pool, motor, usuarioDoTeste), corpo.NovoServico(pool, usuarioDoTeste, motor.Fuso()), oauth))
	r.Mount("/.well-known", oauth.Descoberta())
	r.Mount("/oauth", oauth.Fluxo())
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return &ambiente{t: t, pool: pool, tokens: NovosTokens(pool, usuarioDoTeste).Rotas(), oauth: oauth, base: srv.URL, url: srv.URL + "/mcp"}
}

func (a *ambiente) exec(sql string, args ...any) {
	a.t.Helper()
	if _, err := a.pool.Exec(context.Background(), sql, args...); err != nil {
		a.t.Fatal(err)
	}
}

func (a *ambiente) usuario() pgtype.UUID {
	var id pgtype.UUID
	if err := a.pool.QueryRow(context.Background(), "INSERT INTO users (display_name) VALUES ('Teste') RETURNING id").Scan(&id); err != nil {
		a.t.Fatal(err)
	}
	return id
}

// pedirTokens chama as rotas de Ajustes como o usuário uid.
func (a *ambiente) pedirTokens(uid pgtype.UUID, metodo, caminho string, corpo any, destino any) int {
	a.t.Helper()
	b, _ := json.Marshal(corpo)
	req := httptest.NewRequest(metodo, caminho, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(context.WithValue(req.Context(), chaveTeste{}, uid))
	rec := httptest.NewRecorder()
	a.tokens.ServeHTTP(rec, req)
	if destino != nil {
		_ = json.Unmarshal(rec.Body.Bytes(), destino)
	}
	return rec.Code
}

func (a *ambiente) criarToken(uid pgtype.UUID, escopos ...string) (string, int64) {
	a.t.Helper()
	var r struct {
		Token string
		Info  TokenInfo
	}
	if st := a.pedirTokens(uid, "POST", "/tokens", pedidoToken{Nome: "Teste", Escopos: escopos}, &r); st != 201 || !strings.HasPrefix(r.Token, "nxs_") {
		a.t.Fatalf("criar token: %d %+v", st, r)
	}
	return r.Token, r.Info.ID
}

type comToken struct{ token string }

func (c comToken) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+c.token)
	return http.DefaultTransport.RoundTrip(r)
}

func (a *ambiente) conectar(token string) *mcp.ClientSession {
	a.t.Helper()
	cliente := mcp.NewClient(&mcp.Implementation{Name: "teste", Version: "0"}, nil)
	sessao, err := cliente.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint: a.url, HTTPClient: &http.Client{Transport: comToken{token}}, MaxRetries: -1,
	}, nil)
	if err != nil {
		a.t.Fatal(err)
	}
	a.t.Cleanup(func() { sessao.Close() })
	return sessao
}

func chamar(t *testing.T, s *mcp.ClientSession, nome string, args map[string]any) (string, bool) {
	t.Helper()
	r, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: nome, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", nome, err)
	}
	return r.Content[0].(*mcp.TextContent).Text, r.IsError
}

func TestRegistrarTreinoPelaConversa(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario()
	a.exec("INSERT INTO exercises (user_id, name, per_side) VALUES ($1, 'Supino de teste com halteres', true), ($1, 'Remada de teste', false)", uid)
	a.exec("INSERT INTO workout_plans (user_id, name, active) VALUES ($1, 'Plano de teste', true)", uid)
	a.exec("INSERT INTO plan_workouts (user_id, plan_id, name, sequence) SELECT $1, id, 'Treino A', 1 FROM workout_plans", uid)
	a.exec(`INSERT INTO plan_exercises (user_id, plan_workout_id, exercise_id, position, sets, reps_min, reps_max)
	        SELECT $1, pw.id, e.id, 1, 3, 8, 12 FROM plan_workouts pw, exercises e WHERE e.name LIKE 'Supino%'`, uid)

	token, _ := a.criarToken(uid, EscopoRegistrar)
	s := a.conectar(token)

	lista, err := s.ListTools(context.Background(), nil)
	if err != nil || len(lista.Tools) != 34 {
		t.Fatalf("ferramentas: %v %+v", err, lista)
	}
	recursos, err := s.ListResources(context.Background(), nil)
	if err != nil || len(recursos.Resources) != 3 {
		t.Fatalf("recursos: %v %+v", err, recursos)
	}
	prompts, err := s.ListPrompts(context.Background(), nil)
	if err != nil || len(prompts.Prompts) != 2 {
		t.Fatalf("prompts: %v %+v", err, prompts)
	}

	if txt, erro := chamar(t, s, "registrar_serie", map[string]any{"exercicio": "supino", "reps": 10}); !erro || !strings.Contains(txt, "nenhum treino") {
		t.Fatalf("registrar sem treino aberto: %s", txt)
	}
	// Sem treino aberto, o treino do dia já traz os exercícios e a meta do plano.
	if txt, erro := chamar(t, s, "treino_do_dia", nil); erro || !strings.Contains(txt, `"motivo"`) ||
		!strings.Contains(txt, "Supino de teste com halteres") || !strings.Contains(txt, `"reps_max":12`) {
		t.Fatalf("treino do dia sem treino aberto: %s", txt)
	}
	if txt, erro := chamar(t, s, "comecar_treino", map[string]any{}); erro || !strings.Contains(txt, "Treino A") {
		t.Fatalf("começar: %s", txt)
	}
	// Nome sem acento e parcial; carga por lado vira o total.
	if txt, erro := chamar(t, s, "registrar_serie", map[string]any{"exercicio": "SUPINO", "carga_por_lado_kg": 20, "reps": 10}); erro || !strings.Contains(txt, "Supino de teste com halteres") {
		t.Fatalf("registrar: %s", txt)
	}
	var carga float64
	a.pool.QueryRow(context.Background(), "SELECT load_kg FROM set_logs").Scan(&carga)
	if carga != 40 {
		t.Fatalf("carga gravada: %v", carga)
	}
	// Exercício fora do treino entra no fim.
	if txt, erro := chamar(t, s, "registrar_serie", map[string]any{"exercicio": "remada", "carga_kg": 50, "reps": 12}); erro {
		t.Fatalf("exercício fora do treino: %s", txt)
	}
	if txt, erro := chamar(t, s, "registrar_serie", map[string]any{"exercicio": "agachamento", "reps": 10}); !erro || !strings.Contains(txt, "nenhum exercício") {
		t.Fatalf("exercício inexistente: %s", txt)
	}
	if txt, erro := chamar(t, s, "registrar_serie", map[string]any{"exercicio": "remada", "carga_kg": 50, "carga_por_lado_kg": 25, "reps": 12}); !erro {
		t.Fatalf("duas cargas aceitas: %s", txt)
	}
	if txt, erro := chamar(t, s, "ultima_vez", map[string]any{"exercicio": "remada"}); erro || !strings.Contains(txt, `"treinos_feitos":0`) {
		t.Fatalf("última vez (treino aberto não conta): %s", txt)
	}

	// Treino inteiro contado depois: entra concluído, mesmo com o treino ao vivo aberto.
	if txt, erro := chamar(t, s, "listar_exercicios", nil); erro || !strings.Contains(txt, "Remada de teste") {
		t.Fatalf("listar exercícios: %s", txt)
	}
	feito := map[string]any{"treino": "treino a", "exercicios": []map[string]any{
		{"exercicio": "supino", "series": []map[string]any{{"carga_por_lado_kg": 20, "reps": 10}, {"carga_por_lado_kg": 20, "reps": 9}}},
		{"exercicio": "remada", "series": []map[string]any{{"reps": 8}}},
	}}
	if txt, erro := chamar(t, s, "registrar_treino_feito", feito); erro || !strings.Contains(txt, `"series":3`) {
		t.Fatalf("registrar treino feito: %s", txt)
	}
	var concluidos int
	a.pool.QueryRow(context.Background(), "SELECT count(*) FROM workout_sessions WHERE finished_at IS NOT NULL AND plan_workout_id IS NOT NULL").Scan(&concluidos)
	if concluidos != 1 {
		t.Fatalf("treinos concluídos: %d", concluidos)
	}

	// Correção de um treino concluído: o treino inteiro como deve ficar.
	var sessao int64
	a.pool.QueryRow(context.Background(), "SELECT id FROM workout_sessions WHERE finished_at IS NOT NULL").Scan(&sessao)
	corrigido := map[string]any{"sessao_id": sessao, "treino": "treino a", "exercicios": []map[string]any{
		{"exercicio": "remada", "series": []map[string]any{{"carga_kg": 50, "reps": 8}, {"carga_kg": 50, "reps": 8}}},
	}}
	if txt, erro := chamar(t, s, "corrigir_treino", corrigido); erro || !strings.Contains(txt, `"series":2`) {
		t.Fatalf("corrigir treino: %s", txt)
	}

	// Toda chamada fica registrada, com sucesso ou erro.
	var total, comErro int
	a.pool.QueryRow(context.Background(), "SELECT count(*), count(*) FILTER (WHERE NOT ok) FROM mcp_actions").Scan(&total, &comErro)
	if total != 11 || comErro != 3 {
		t.Fatalf("registro de ações: %d, %d com erro", total, comErro)
	}
}

func TestTokenEscopoERevogacao(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario()
	outro := a.usuario()
	leitura, id := a.criarToken(uid, EscopoLer)

	// Sem token, ou com token inventado: 401.
	for _, auth := range []string{"", "Bearer nxs_inventado"} {
		req, _ := http.NewRequest("POST", a.url, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 401 {
			t.Fatalf("token %q: %d", auth, resp.StatusCode)
		}
	}

	s := a.conectar(leitura)
	if _, erro := chamar(t, s, "treino_do_dia", nil); erro {
		t.Fatal("leitura com token de leitura falhou")
	}
	if txt, erro := chamar(t, s, "comecar_treino", map[string]any{}); !erro || !strings.Contains(txt, "escopo") {
		t.Fatalf("token só de leitura começou treino: %s", txt)
	}

	// Token criado em Ajustes não é o app do Claude: o menu continua mandando para Ajustes.
	var antes struct{ Tokens []TokenInfo }
	a.pedirTokens(uid, "GET", "/", nil, &antes)
	for _, tk := range antes.Tokens {
		if tk.AppClaude {
			t.Fatalf("token de Ajustes marcado como app do Claude: %+v", tk)
		}
	}

	// Outra pessoa não revoga; o dono revoga e o token para de valer.
	if st := a.pedirTokens(outro, "DELETE", "/tokens/"+itoa(id), nil, nil); st != 404 {
		t.Fatalf("outra pessoa revogou: %d", st)
	}
	if st := a.pedirTokens(uid, "DELETE", "/tokens/"+itoa(id), nil, nil); st != 204 {
		t.Fatalf("revogar: %d", st)
	}
	cliente := mcp.NewClient(&mcp.Implementation{Name: "teste", Version: "0"}, nil)
	if _, err := cliente.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint: a.url, HTTPClient: &http.Client{Transport: comToken{leitura}}, MaxRetries: -1,
	}, nil); err == nil {
		t.Fatal("token revogado ainda conecta")
	}

	var lista struct{ Tokens []TokenInfo }
	a.pedirTokens(uid, "GET", "/", nil, &lista)
	if len(lista.Tokens) != 0 {
		t.Fatalf("revogado ainda listado: %+v", lista)
	}
	if st := a.pedirTokens(uid, "POST", "/tokens", pedidoToken{Nome: "x", Escopos: []string{"admin"}}, nil); st != 400 {
		t.Fatalf("escopo inventado: %d", st)
	}
}

func itoa(v int64) string { return strconv.FormatInt(v, 10) }

func TestRegistrarCardioPelaConversa(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario()
	token, _ := a.criarToken(uid, EscopoRegistrar)
	s := a.conectar(token)

	txt, erro := chamar(t, s, "registrar_cardio", map[string]any{"tipo": "bike", "minutos": 60, "dia": "ontem"})
	if erro || !strings.Contains(txt, `"tipo":"bicicleta"`) || !strings.Contains(txt, `"minutos":60`) || !strings.Contains(txt, "dia_da_semana") {
		t.Fatalf("registrar cardio: %s", txt)
	}
	// Atividade que não é cardio conhecido entra como "outro", com o nome dito (#39).
	if txt, erro := chamar(t, s, "registrar_cardio", map[string]any{"tipo": "abdominal", "minutos": 15, "dia": "ontem"}); erro || !strings.Contains(txt, `"tipo":"outro"`) || !strings.Contains(txt, `"notas":"abdominal"`) {
		t.Fatalf("atividade livre: %s", txt)
	}
	if txt, erro := chamar(t, s, "registrar_cardio", map[string]any{"tipo": "outro", "minutos": 15}); !erro || !strings.Contains(txt, "escreva o que você fez") {
		t.Fatalf("outro sem descrição: %s", txt)
	}
	var n int
	a.pool.QueryRow(context.Background(), "SELECT count(*) FROM cardio_sessions WHERE kind = 'bicicleta' AND minutes = 60").Scan(&n)
	if n != 1 {
		t.Fatalf("cardio gravado: %d", n)
	}
}

// O Claude precisa enxergar o histórico além da semana atual: treinos antigos com notas,
// exercício sem série e cardio. Dados inventados, com datas relativas a hoje.
func TestHistoricoPelaConversa(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario()
	a.exec("INSERT INTO exercises (user_id, name, per_side) VALUES ($1, 'Elevação de teste', true), ($1, 'Voador de teste', false)", uid)
	a.exec(`INSERT INTO workout_sessions (user_id, started_at, finished_at, imported)
	        VALUES ($1, now() - interval '12 days', now() - interval '12 days', true)`, uid)
	a.exec(`INSERT INTO session_exercises (user_id, session_id, exercise_id, position, notes)
	        SELECT $1, ws.id, e.id, CASE WHEN e.name LIKE 'Elevação%' THEN 1 ELSE 2 END,
	               CASE WHEN e.name LIKE 'Elevação%' THEN 'carga de teste ambígua' ELSE 'pulado no teste' END
	        FROM workout_sessions ws, exercises e`, uid)
	a.exec(`INSERT INTO set_logs (user_id, session_exercise_id, set_number, reps)
	        SELECT $1, se.id, n, 8 FROM session_exercises se JOIN exercises e ON e.id = se.exercise_id,
	        generate_series(1, 3) n WHERE e.name LIKE 'Elevação%'`, uid)
	a.exec("INSERT INTO cardio_sessions (user_id, day, kind, minutes) VALUES ($1, (now() - interval '11 days')::date, 'bicicleta', 60)", uid)

	token, _ := a.criarToken(uid, EscopoLer)
	s := a.conectar(token)

	// O treino do dia conta tudo o que existe, mesmo fora da semana.
	if txt, erro := chamar(t, s, "treino_do_dia", nil); erro || !strings.Contains(txt, `"tudo_registrado":{"treinos":1`) || !strings.Contains(txt, `"cardios":1`) {
		t.Fatalf("treino do dia sem o resumo: %s", txt)
	}
	// Sem datas: últimos 30 dias, com notas, exercício sem série e o cardio.
	txt, erro := chamar(t, s, "historico", nil)
	if erro || !strings.Contains(txt, "carga de teste ambígua") || !strings.Contains(txt, `"nome":"Voador de teste","por_lado":false,"notas":"pulado no teste","series":[]`) ||
		!strings.Contains(txt, `"reps":8`) || !strings.Contains(txt, `"importado":true`) || !strings.Contains(txt, `"tipo":"bicicleta"`) {
		t.Fatalf("histórico: %s", txt)
	}
	// Período sem nada: vazio, mas o resumo geral continua dizendo que há treino.
	if txt, erro := chamar(t, s, "historico", map[string]any{"de": "ontem", "ate": "hoje"}); erro ||
		!strings.Contains(txt, `"treinos":[]`) || !strings.Contains(txt, `"tudo_registrado":{"treinos":1`) {
		t.Fatalf("histórico de ontem: %s", txt)
	}
	if txt, erro := chamar(t, s, "historico", map[string]any{"de": "hoje", "ate": "ontem"}); !erro || !strings.Contains(txt, "depois do fim") {
		t.Fatalf("período invertido: %s", txt)
	}
	if txt, erro := chamar(t, s, "agenda", map[string]any{}); erro || !strings.Contains(txt, `"dias"`) {
		t.Fatalf("agenda: %s", txt)
	}
	if txt, erro := chamar(t, s, "agenda", map[string]any{"mes": "dezembro"}); !erro || !strings.Contains(txt, "AAAA-MM") {
		t.Fatalf("mês inválido: %s", txt)
	}
}

func TestMedidasDoCorpoPelaConversa(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario()
	token, _ := a.criarToken(uid, EscopoLer, EscopoRegistrar)
	s := a.conectar(token)
	if txt, erro := chamar(t, s, "registrar_medidas", map[string]any{"dia": "ontem", "valores": map[string]any{"braco_d": 37, "cintura": 82.5}}); erro {
		t.Fatalf("registrar: %s", txt)
	}
	if txt, erro := chamar(t, s, "registrar_medidas", map[string]any{"valores": map[string]any{"braco": 37}}); !erro || !strings.Contains(txt, "braco_d") {
		t.Fatalf("sem lado deveria explicar as chaves: %s", txt)
	}
	if txt, erro := chamar(t, s, "medidas_corpo", nil); erro || !strings.Contains(txt, `"braco_d":37`) || !strings.Contains(txt, `"cintura":82.5`) {
		t.Fatalf("ler: %s", txt)
	}
}
