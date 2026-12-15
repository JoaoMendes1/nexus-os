package academia

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/xp"
)

func TestImportarSeVazio(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	s := servicoDoAmbiente(t, a.pool)
	_, este, _, _ := runtime.Caller(0)
	exemplo := filepath.Join(filepath.Dir(este), "..", "..", "docs", "exemplos", "importacao.exemplo.json")
	ctx := context.Background()

	// Sem arquivo: nada a fazer, sem erro.
	if r, err := s.ImportarSeVazio(ctx, uid, filepath.Join(t.TempDir(), "nao-existe.json")); r != nil || err != nil {
		t.Fatalf("arquivo ausente: %v %v", r, err)
	}
	// Conta vazia: importa.
	r, err := s.ImportarSeVazio(ctx, uid, exemplo)
	if err != nil || r == nil || r.Exercicios == 0 {
		t.Fatalf("primeira vez: %+v %v", r, err)
	}
	// Conta com dados: não importa de novo, para não desfazer o que foi editado no app.
	if r, err := s.ImportarSeVazio(ctx, uid, exemplo); r != nil || err != nil {
		t.Fatalf("segunda vez: %+v %v", r, err)
	}
	// Arquivo quebrado numa conta vazia: erro com o nome do arquivo, nada gravado.
	outro := a.usuario("Outra")
	ruim := filepath.Join(t.TempDir(), "ruim.json")
	os.WriteFile(ruim, []byte(`{"exercicios": "x"}`), 0o600)
	if _, err := s.ImportarSeVazio(ctx, outro, ruim); err == nil {
		t.Fatal("arquivo quebrado aceito")
	}
	if l, _ := db.New(a.pool).ListarExercicios(ctx, outro); len(l) != 0 {
		t.Fatalf("arquivo quebrado gravou %d exercícios", len(l))
	}
}

func servicoDoAmbiente(t *testing.T, pool *pgxpool.Pool) *Servico {
	motor, err := xp.NovoMotor()
	if err != nil {
		t.Fatal(err)
	}
	return NovoServico(pool, nil, motor)
}

func TestComecarDescartaTreinoVazio(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	ex := a.exercicio(uid, pedidoExercicio{Nome: "Remada de teste"})

	var e Estado
	a.pedir(uid, "POST", "/sessoes", map[string]any{}, &e)
	vazio := e.Sessao.ID
	// O vazio sai do caminho: começar de novo funciona e é outro treino.
	if st := a.pedir(uid, "POST", "/sessoes", map[string]any{}, &e); st != 201 || e.Sessao.ID == vazio {
		t.Fatalf("começar com treino vazio aberto: %d %+v", st, e.Sessao)
	}
	// Com série, o treino fica e o novo é recusado.
	a.pedir(uid, "POST", "/sessoes/"+itoa(e.Sessao.ID)+"/exercicios", map[string]any{"exercicio_id": ex}, &e)
	a.pedir(uid, "POST", "/sessoes/"+itoa(e.Sessao.ID)+"/series", pedidoSerie{SessaoExercicioID: e.Sessao.Exercicios[0].ID, Reps: n(10)}, nil)
	if st := a.pedir(uid, "POST", "/sessoes", map[string]any{}, nil); st != 409 {
		t.Fatalf("começar com treino com série aberto: %d", st)
	}
	var total int
	a.pool.QueryRow(context.Background(), "SELECT count(*) FROM workout_sessions").Scan(&total)
	if total != 1 {
		t.Fatalf("sessões no banco: %d", total)
	}
}
