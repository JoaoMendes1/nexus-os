package ia

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/academia"
	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/testebanco"
	"github.com/JoaoMendes1/nexus-os/internal/xp"
)

// Evals automatizados do interpretador de comandos e do RAG híbrido.
// Todos os dados abaixo são inventados.

func TestEvalsInterpretadorLocal(t *testing.T) {
	exercicios := []string{
		"Supino inclinado com halter",
		"Agachamento livre",
		"Leg press 45",
		"Barra fixa",
		"Remada curvada",
	}
	treinos := []string{"Push A", "Pull A", "Legs A"}
	porLado := map[string]bool{"Supino inclinado com halter": true, "Leg press 45": true}
	unidade := map[string]string{
		"Supino inclinado com halter": "kg",
		"Agachamento livre":           "kg",
		"Leg press 45":                "kg",
		"Barra fixa":                  "peso_corporal",
		"Remada curvada":              "kg",
	}

	casos := []struct {
		nome         string
		fala         string
		acaoEsperada string
		confirmacao  bool
		aquecimento  bool
		cargaLado    *float64
		cargaTotal   *float64
		reps         *int32
		rir          *int32
		minutos      int
		diasMeta     int
	}{
		{
			nome: "supino por lado com reps", fala: "supino inclinado 26 cada lado 10 reps",
			acaoEsperada: AcaoRegistrarSerie, confirmacao: true, cargaLado: ptrF(26), reps: ptrI(10),
		},
		{
			nome: "supino por lado com rir", fala: "supino inclinado 24kg por lado 12 reps rir 2",
			acaoEsperada: AcaoRegistrarSerie, confirmacao: true, cargaLado: ptrF(24), reps: ptrI(12), rir: ptrI(2),
		},
		{
			nome: "aquecimento com carga total", fala: "aquecimento agachamento 40kg 12 reps",
			acaoEsperada: AcaoRegistrarSerie, confirmacao: true, aquecimento: true, cargaTotal: ptrF(40), reps: ptrI(12),
		},
		{
			nome: "leg press carga total", fala: "leg press 180 kg 10 reps rir 1",
			acaoEsperada: AcaoRegistrarSerie, confirmacao: true, cargaTotal: ptrF(180), reps: ptrI(10), rir: ptrI(1),
		},
		{
			nome: "peso corporal sem carga", fala: "barra fixa 12 reps",
			acaoEsperada: AcaoRegistrarSerie, confirmacao: true, reps: ptrI(12),
		},
		{
			nome: "nunca inventar carga faltante", fala: "supino inclinado 10 reps",
			acaoEsperada: AcaoPedirDadoFaltante, confirmacao: false,
		},
		{
			nome: "nunca inventar reps faltantes", fala: "agachamento 80 kg",
			acaoEsperada: AcaoPedirDadoFaltante, confirmacao: false,
		},
		{
			nome: "comecar treino do plano", fala: "começar Push A",
			acaoEsperada: AcaoComecarTreino, confirmacao: true,
		},
		{
			nome: "comecar treino livre", fala: "iniciar treino livre",
			acaoEsperada: AcaoComecarTreino, confirmacao: true,
		},
		{
			nome: "concluir treino com nota", fala: "concluir treino com nota ombro direito leve",
			acaoEsperada: AcaoConcluirTreino, confirmacao: true,
		},
		{
			nome: "cardio minutos", fala: "bicicleta 35 min ontem",
			acaoEsperada: AcaoRegistrarCardio, confirmacao: true, minutos: 35,
		},
		{
			nome: "cardio em horas", fala: "corrida 1,5 horas",
			acaoEsperada: AcaoRegistrarCardio, confirmacao: true, minutos: 90,
		},
		{
			nome: "cardio sem duracao pede dado", fala: "bicicleta ontem",
			acaoEsperada: AcaoPedirDadoFaltante, confirmacao: false,
		},
		{
			nome: "descanso com motivo", fala: "descanso hoje viagem",
			acaoEsperada: AcaoMarcarDescanso, confirmacao: true,
		},
		{
			nome: "mudar meta semanal", fala: "mudar meta para 6 dias",
			acaoEsperada: AcaoMudarMeta, confirmacao: true, diasMeta: 6,
		},
		{
			nome: "consultar ultima vez", fala: "última vez leg press",
			acaoEsperada: AcaoConsultarHistorico, confirmacao: false,
		},
		{
			nome: "buscar memoria de dor", fala: "lembra quando senti dor no ombro?",
			acaoEsperada: AcaoBuscarMemoria, confirmacao: false,
		},
	}

	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			got := interpretarLocal(tc.fala, exercicios, treinos, porLado, unidade)
			if got.Acao != tc.acaoEsperada {
				t.Fatalf("fala %q: acao=%q, esperado=%q (resumo=%q)", tc.fala, got.Acao, tc.acaoEsperada, got.Resumo)
			}
			if got.RequerConfirmacao != tc.confirmacao {
				t.Fatalf("confirmacao=%v, esperado=%v", got.RequerConfirmacao, tc.confirmacao)
			}
			if got.Dados.Aquecimento != tc.aquecimento {
				t.Fatalf("aquecimento=%v, esperado=%v", got.Dados.Aquecimento, tc.aquecimento)
			}
			if tc.cargaLado != nil && (got.Dados.CargaPorLadoKg == nil || *got.Dados.CargaPorLadoKg != *tc.cargaLado) {
				t.Fatalf("carga_por_lado=%v, esperado=%v", got.Dados.CargaPorLadoKg, *tc.cargaLado)
			}
			if tc.cargaTotal != nil && (got.Dados.CargaKg == nil || *got.Dados.CargaKg != *tc.cargaTotal) {
				t.Fatalf("carga_kg=%v, esperado=%v", got.Dados.CargaKg, *tc.cargaTotal)
			}
			if tc.reps != nil && (got.Dados.Reps == nil || *got.Dados.Reps != *tc.reps) {
				t.Fatalf("reps=%v, esperado=%v", got.Dados.Reps, *tc.reps)
			}
			if tc.rir != nil && (got.Dados.RIR == nil || *got.Dados.RIR != *tc.rir) {
				t.Fatalf("rir=%v, esperado=%v", got.Dados.RIR, *tc.rir)
			}
			if tc.minutos > 0 && got.Dados.Minutos != tc.minutos {
				t.Fatalf("minutos=%d, esperado=%d", got.Dados.Minutos, tc.minutos)
			}
			if tc.diasMeta > 0 && got.Dados.DiasMeta != tc.diasMeta {
				t.Fatalf("dias_meta=%d, esperado=%d", got.Dados.DiasMeta, tc.diasMeta)
			}
		})
	}
}

func TestEvalsCascataDeProvedores(t *testing.T) {
	groqFalha := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer groqFalha.Close()

	openRouterOK := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{
				"message": map[string]string{
					"content": `{"acao":"mudar_meta","dados":{"dias_meta":5}}`,
				},
			}},
		})
	}))
	defer openRouterOK.Close()

	cli := novoClienteProvedores(Config{
		GroqAPIKey:        "chave-teste-1",
		OpenRouterAPIKey:  "chave-teste-2",
		GroqBaseURL:       groqFalha.URL,
		OpenRouterBaseURL: openRouterOK.URL,
	})
	raw, prov, err := cli.gerarJSON(context.Background(), "sys", "user")
	if err != nil {
		t.Fatalf("esperava fallback do Groq para OpenRouter: %v", err)
	}
	if prov != "openrouter" || raw == "" {
		t.Fatalf("provedor=%q raw=%q", prov, raw)
	}
}

func TestEvalsRRFHibrido(t *testing.T) {
	lex := []db.BuscarMemoriasLexicoRow{
		{ID: 1, Kind: "sessao", Title: "Treino Push", Content: "Ombro estalou no supino"},
		{ID: 2, Kind: "regulagem", Title: "Regulagem Supino", Content: "Banco furo 4"},
	}
	todas := []db.ListarMemoriasDoUsuarioRow{
		{ID: 1, Kind: "sessao", Title: "Treino Push", Content: "Ombro estalou no supino", Embedding: []float32{0.9, 0.1, 0}},
		{ID: 3, Kind: "sessao", Title: "Treino Legs", Content: "Desconforto articular ao descer", Embedding: []float32{0.85, 0.2, 0}},
	}
	res := fundirRRF("ombro", lex, todas, []float32{0.92, 0.1, 0}, 5)
	if len(res) != 3 {
		t.Fatalf("esperava 3 resultados fundidos, veio %d", len(res))
	}
	// ID 1 apareceu no topo do léxico E do vetorial -> precisa ser o primeiro no RRF.
	if res[0].Titulo != "Treino Push" {
		t.Fatalf("topo do RRF deveria ser Treino Push, veio %+v", res[0])
	}
}

func TestRotasIAIntegracao(t *testing.T) {
	pool := testebanco.Novo(t)
	motor, err := xp.NovoMotor()
	if err != nil {
		t.Fatal(err)
	}
	var uid pgtype.UUID
	if err := pool.QueryRow(context.Background(), "INSERT INTO users (display_name) VALUES ('Teste IA') RETURNING id").Scan(&uid); err != nil {
		t.Fatal(err)
	}
	quem := func(context.Context) (pgtype.UUID, bool) { return uid, true }
	ac := academia.NovoServico(pool, quem, motor)
	xps := xp.NovoServico(pool, motor, quem)
	iaSvc := NovoServico(pool, ac, xps, quem, Config{})
	rotas := iaSvc.Rotas()

	pedir := func(metodo, caminho string, corpo any, dst any) int {
		var b []byte
		if corpo != nil {
			b, _ = json.Marshal(corpo)
		}
		req := httptest.NewRequest(metodo, caminho, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		rotas.ServeHTTP(rec, req)
		if dst != nil && rec.Body.Len() > 0 {
			if err := json.Unmarshal(rec.Body.Bytes(), dst); err != nil {
				t.Fatalf("%s %s: %v (%s)", metodo, caminho, err, rec.Body.String())
			}
		}
		return rec.Code
	}

	// Áudio sem chave de IA externa precisa responder 503 (erro de dependência externa).
	if st := pedir("POST", "/comando", map[string]string{
		"audio_base64": base64.StdEncoding.EncodeToString([]byte("audio-falso")),
		"mime_type":    "audio/webm",
	}, nil); st != http.StatusServiceUnavailable {
		t.Fatalf("áudio sem provedor deveria dar 503, veio %d", st)
	}

	// Comando por texto funciona 100% local e exige confirmação antes de executar.
	var cmd ComandoEstruturado
	if st := pedir("POST", "/comando", map[string]string{"texto": "mudar meta para 6 dias"}, &cmd); st != 200 {
		t.Fatalf("comando texto: %d", st)
	}
	if cmd.Acao != AcaoMudarMeta || !cmd.RequerConfirmacao || cmd.Dados.DiasMeta != 6 {
		t.Fatalf("prévia inesperada: %+v", cmd)
	}
	var execRes ResultadoExecucao
	if st := pedir("POST", "/executar", cmd, &execRes); st != 200 || !execRes.Ok {
		t.Fatalf("executar: %d %+v", st, execRes)
	}

	// Revisão semanal funciona localmente e entra em cache na segunda chamada.
	var rev1, rev2 RevisaoSemanal
	if st := pedir("POST", "/analise-semanal", map[string]bool{}, &rev1); st != 200 || rev1.EmCache {
		t.Fatalf("revisão 1: %d %+v", st, rev1)
	}
	if st := pedir("POST", "/analise-semanal", map[string]bool{}, &rev2); st != 200 || !rev2.EmCache {
		t.Fatalf("revisão 2 deveria vir do cache: %d %+v", st, rev2)
	}
}

func ptrF(v float64) *float64 { return &v }
func ptrI(v int32) *int32     { return &v }
