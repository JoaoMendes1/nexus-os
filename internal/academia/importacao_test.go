package academia

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// O arquivo de exemplo do repositório (dados inventados) precisa continuar importável.
func arquivoExemplo(t *testing.T) map[string]any {
	t.Helper()
	_, este, _, _ := runtime.Caller(0)
	b, err := os.ReadFile(filepath.Join(filepath.Dir(este), "..", "..", "docs", "exemplos", "importacao.exemplo.json"))
	if err != nil {
		t.Fatal(err)
	}
	var arq map[string]any
	if err := json.Unmarshal(b, &arq); err != nil {
		t.Fatal(err)
	}
	return arq
}

type respostaImportacao struct {
	Resumo ResumoImportacao `json:"resumo"`
	Erro   string           `json:"erro"`
	Erros  []string         `json:"erros"`
}

func TestImportacaoDoExemplo(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	arq := arquivoExemplo(t)

	var r respostaImportacao
	if st := a.pedir(uid, "POST", "/importacao", arq, &r); st != 200 {
		t.Fatalf("importar: %d %+v", st, r)
	}
	// XP: 01/12 rende 100 (a polia ficou sem carga, então sem o registro exato); 02/12 rende
	// 100 + 20 (barra fixa é de peso do corpo, só pede as reps).
	esperado := ResumoImportacao{Exercicios: 4, Treinos: 2, Sessoes: 2, Series: 6, XP: 220}
	if r.Resumo != esperado {
		t.Fatalf("resumo %+v, esperado %+v", r.Resumo, esperado)
	}

	// O plano veio ativo, com a prioridade (Abdômen).
	var planos respostaPlanos
	a.pedir(uid, "GET", "/planos", nil, &planos)
	if p := planos.Planos[0].Prioridades; len(p) != 1 || p[0] != "Abdômen" {
		t.Fatalf("prioridades importadas: %v", p)
	}
	// A e B estão descansados e trabalham músculos diferentes: decide a prioridade (Abdômen),
	// que está no B. O ciclo só desempata entre treinos parecidos.
	var e Estado
	a.pedir(uid, "GET", "/treino-atual", nil, &e)
	if e.Proximo == nil || e.Proximo.Nome != "Treino B" || e.Proximo.Plano != "Plano de exemplo" {
		t.Fatalf("recomendado: %+v", e.Proximo)
	}

	// Começar o A traz o alvo do plano e a "última vez" do histórico.
	a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": e.Treinos[0].ID}, &e)
	supino := e.Sessao.Exercicios[0]
	if supino.Alvo == nil || supino.Alvo.Series != 4 || *supino.Alvo.CargaKg != 60 || *supino.Alvo.Notas != "Foco em execução" {
		t.Fatalf("alvo: %+v", supino.Alvo)
	}
	if supino.UltimaVez == nil || len(supino.UltimaVez.Series) != 2 || *supino.UltimaVez.Series[1].RIR != 1 {
		t.Fatalf("última vez: %+v", supino.UltimaVez)
	}
	polia := e.Sessao.Exercicios[1]
	if polia.UltimaVez == nil || polia.UltimaVez.Series[0].CargaKg != nil {
		t.Fatalf("carga não informada tem de continuar null: %+v", polia.UltimaVez)
	}

	// Importar de novo não duplica nada.
	if st := a.pedir(uid, "POST", "/importacao", arq, &r); st != 200 {
		t.Fatalf("reimportar: %d", st)
	}
	if r.Resumo.Sessoes != 0 || r.Resumo.SessoesPuladas != 2 {
		t.Fatalf("reimportação: %+v", r.Resumo)
	}
	var total int
	if err := a.pool.QueryRow(context.Background(),
		"SELECT (SELECT count(*) FROM exercises) + (SELECT count(*) FROM plan_exercises) + (SELECT count(*) FROM set_logs)").Scan(&total); err != nil {
		t.Fatal(err)
	}
	if total != 4+4+6 {
		t.Fatalf("contagem depois de reimportar: %d", total)
	}

	// Sessão importada fica marcada.
	var importadas int
	a.pool.QueryRow(context.Background(), "SELECT count(*) FROM workout_sessions WHERE imported AND finished_at IS NOT NULL").Scan(&importadas)
	if importadas != 2 {
		t.Fatalf("sessões importadas: %d", importadas)
	}
}

func TestImportacaoComErrosNaoGravaNada(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	arq := map[string]any{
		"exercicios": []any{map[string]any{"nome": "Remada de exemplo"}},
		"plano": map[string]any{"nome": "P", "treinos": []any{map[string]any{
			"nome": "A",
			"exercicios": []any{
				map[string]any{"exercicio": "Remada de exemplo", "series": 3, "reps_min": 12, "reps_max": 8},
			},
		}}},
		"historico": []any{
			map[string]any{"data": "14/12/2026", "exercicios": []any{}},
			map[string]any{"data": "2026-12-14", "treino": "Z", "exercicios": []any{
				map[string]any{"exercicio": "Remada de exemplo", "series": []any{map[string]any{}}},
			}},
		},
	}
	var r respostaImportacao
	if st := a.pedir(uid, "POST", "/importacao", arq, &r); st != http.StatusBadRequest {
		t.Fatalf("status %d", st)
	}
	todos := strings.Join(r.Erros, "\n")
	for _, trecho := range []string{
		"plano.treinos[0].exercicios[0]: faixa de repetições",
		"historico[0]: data inválida",
		`historico[1]: treino "Z" não está no plano`,
		"historico[1].exercicios[0].series[0]: informe a carga ou as repetições",
	} {
		if !strings.Contains(todos, trecho) {
			t.Errorf("faltou o erro %q em:\n%s", trecho, todos)
		}
	}

	// Exercício que não existe em lugar nenhum: o banco volta como estava.
	arq = map[string]any{
		"exercicios": []any{map[string]any{"nome": "Remada de exemplo"}},
		"historico": []any{map[string]any{"data": "2026-12-14", "exercicios": []any{
			map[string]any{"exercicio": "Inexistente", "series": []any{map[string]any{"reps": 5}}},
		}}},
	}
	if st := a.pedir(uid, "POST", "/importacao", arq, &r); st != http.StatusBadRequest || !strings.Contains(strings.Join(r.Erros, ""), `"Inexistente"`) {
		t.Fatalf("exercício desconhecido: %d %+v", st, r)
	}
	var n int
	a.pool.QueryRow(context.Background(), "SELECT (SELECT count(*) FROM exercises) + (SELECT count(*) FROM workout_sessions)").Scan(&n)
	if n != 0 {
		t.Fatalf("importação com erro deixou %d linhas", n)
	}
}

func TestImportacaoSoDoProprioUsuario(t *testing.T) {
	a := novoAmbiente(t)
	dono := a.usuario("Dono")
	outro := a.usuario("Outro")
	a.exercicio(dono, pedidoExercicio{Nome: "Exclusivo do dono"})

	// Citar o exercício do dono não funciona para outro usuário.
	arq := map[string]any{"historico": []any{map[string]any{"data": "2026-12-14", "exercicios": []any{
		map[string]any{"exercicio": "Exclusivo do dono", "series": []any{map[string]any{"reps": 5}}},
	}}}}
	if st := a.pedir(outro, "POST", "/importacao", arq, nil); st != http.StatusBadRequest {
		t.Fatalf("outro usuário usou exercício do dono: %d", st)
	}
	// E o dono, que tem o exercício, importa.
	if st := a.pedir(dono, "POST", "/importacao", arq, nil); st != 200 {
		t.Fatalf("dono: %d", st)
	}
}
