package academia

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoaoMendes1/nexus-os/internal/testebanco"
	"github.com/JoaoMendes1/nexus-os/internal/xp"
)

// Os testes rodam contra um PostgreSQL de verdade (TEST_DATABASE_URL, ver internal/testebanco):
// boa parte da regra está no SQL (dono de cada linha, um treino aberto, numeração das séries).
// Todos os dados são inventados.

type chaveTeste struct{}

type ambiente struct {
	t     *testing.T
	pool  *pgxpool.Pool
	rotas http.Handler
}

func novoAmbiente(t *testing.T) *ambiente {
	t.Helper()
	pool := testebanco.Novo(t)
	motor, err := xp.NovoMotor()
	if err != nil {
		t.Fatal(err)
	}
	s := NovoServico(pool, func(ctx context.Context) (pgtype.UUID, bool) {
		id, ok := ctx.Value(chaveTeste{}).(pgtype.UUID)
		return id, ok
	}, motor)
	return &ambiente{t: t, pool: pool, rotas: s.Rotas()}
}

func (a *ambiente) usuario(nome string) pgtype.UUID {
	a.t.Helper()
	var id pgtype.UUID
	if err := a.pool.QueryRow(context.Background(),
		"INSERT INTO users (display_name) VALUES ($1) RETURNING id", nome).Scan(&id); err != nil {
		a.t.Fatal(err)
	}
	return id
}

// pedir faz o pedido como o usuário uid e devolve o status e o corpo decodificado em destino.
func (a *ambiente) pedir(uid pgtype.UUID, metodo, caminho string, corpo any, destino any) int {
	a.t.Helper()
	var leitor *bytes.Reader
	if corpo != nil {
		b, _ := json.Marshal(corpo)
		leitor = bytes.NewReader(b)
	} else {
		leitor = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(metodo, caminho, leitor)
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(context.WithValue(req.Context(), chaveTeste{}, uid))
	rec := httptest.NewRecorder()
	a.rotas.ServeHTTP(rec, req)
	if destino != nil && rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), destino); err != nil {
			a.t.Fatalf("%s %s: resposta não é JSON: %s", metodo, caminho, rec.Body.String())
		}
	}
	return rec.Code
}

func (a *ambiente) exercicio(uid pgtype.UUID, p pedidoExercicio) int64 {
	a.t.Helper()
	var r struct{ Exercicio Exercicio }
	if st := a.pedir(uid, "POST", "/exercicios", p, &r); st != http.StatusCreated {
		a.t.Fatalf("criar exercício: %d", st)
	}
	return r.Exercicio.ID
}

// plano cria um plano ativo com os treinos dados; cada treino lista ids de exercício.
func (a *ambiente) plano(uid pgtype.UUID, treinos map[string][]int64, ordem []string) map[string]int64 {
	a.t.Helper()
	ctx := context.Background()
	var plano int64
	if err := a.pool.QueryRow(ctx, "INSERT INTO workout_plans (user_id, name, active) VALUES ($1, 'Plano de teste', true) RETURNING id", uid).Scan(&plano); err != nil {
		a.t.Fatal(err)
	}
	ids := map[string]int64{}
	for i, nome := range ordem {
		var id int64
		if err := a.pool.QueryRow(ctx, "INSERT INTO plan_workouts (user_id, plan_id, name, sequence) VALUES ($1, $2, $3, $4) RETURNING id",
			uid, plano, nome, i+1).Scan(&id); err != nil {
			a.t.Fatal(err)
		}
		ids[nome] = id
		for pos, ex := range treinos[nome] {
			if _, err := a.pool.Exec(ctx, `INSERT INTO plan_exercises
				(user_id, plan_workout_id, exercise_id, position, sets, reps_min, reps_max, target_load_kg, rest_seconds)
				VALUES ($1, $2, $3, $4, 3, 8, 12, 40, 120)`, uid, id, ex, pos+1); err != nil {
				a.t.Fatal(err)
			}
		}
	}
	return ids
}

func f(v float64) *float64 { return &v }
func n(v int32) *int32     { return &v }

func TestTreinoCompletoComPlano(t *testing.T) {
	a := novoAmbiente(t)
	joao := a.usuario("Teste")
	supino := a.exercicio(joao, pedidoExercicio{Nome: "Supino de teste", PorLado: true, IncrementoKg: f(2.5)})
	crucifixo := a.exercicio(joao, pedidoExercicio{Nome: "Crucifixo de teste"})
	remada := a.exercicio(joao, pedidoExercicio{Nome: "Remada de teste"})
	treinos := a.plano(joao, map[string][]int64{"A": {supino, crucifixo}, "B": {remada}}, []string{"A", "B"})

	var e Estado
	if st := a.pedir(joao, "GET", "/treino-atual", nil, &e); st != 200 || e.Sessao != nil {
		t.Fatalf("sem treino aberto: %d %+v", st, e.Sessao)
	}
	if e.Proximo == nil || e.Proximo.Nome != "A" || len(e.Treinos) != 2 {
		t.Fatalf("sem histórico, o próximo é o primeiro: %+v", e.Proximo)
	}

	if st := a.pedir(joao, "POST", "/sessoes", map[string]any{"treino_id": treinos["A"]}, &e); st != 201 {
		t.Fatalf("começar: %d", st)
	}
	s := e.Sessao
	if s == nil || *s.Treino != "A" || len(s.Exercicios) != 2 || s.Exercicios[0].Exercicio.ID != supino {
		t.Fatalf("sessão deveria copiar os exercícios do plano: %+v", s)
	}
	alvo := s.Exercicios[0].Alvo
	if alvo == nil || alvo.Series != 3 || alvo.RepsMax != 12 || *alvo.CargaKg != 40 || *alvo.DescansoS != 120 {
		t.Fatalf("alvo do plano: %+v", alvo)
	}

	// Segundo "começar" é recusado: um treino aberto por vez.
	if st := a.pedir(joao, "POST", "/sessoes", map[string]any{}, nil); st != http.StatusConflict {
		t.Fatalf("segundo treino aberto deveria dar 409, veio %d", st)
	}

	sessao := s.ID
	item := s.Exercicios[0].ID
	urlSeries := "/sessoes/" + itoa(sessao) + "/series"
	// A carga muda no meio do exercício: cada série guarda a sua.
	for _, serie := range []pedidoSerie{
		{SessaoExercicioID: item, CargaKg: f(40), Reps: n(10)},
		{SessaoExercicioID: item, CargaKg: f(40), Reps: n(9), RIR: n(1)},
		{SessaoExercicioID: item, CargaKg: f(37.5), Reps: n(8)},
	} {
		if st := a.pedir(joao, "POST", urlSeries, serie, &e); st != 201 {
			t.Fatalf("registrar série: %d", st)
		}
	}
	series := e.Sessao.Exercicios[0].Series
	if len(series) != 3 || series[2].Numero != 3 || *series[2].CargaKg != 37.5 || *series[1].RIR != 1 || series[0].RIR != nil {
		t.Fatalf("séries gravadas: %+v", series)
	}

	// Corrige a do meio; apagar a do meio é recusado, a última pode.
	if st := a.pedir(joao, "PUT", "/series/"+itoa(series[1].ID), pedidoSerie{CargaKg: f(40), Reps: n(10)}, &e); st != 200 {
		t.Fatalf("corrigir: %d", st)
	}
	if got := e.Sessao.Exercicios[0].Series[1]; *got.Reps != 10 || got.RIR != nil {
		t.Fatalf("correção não gravou: %+v", got)
	}
	if st := a.pedir(joao, "DELETE", "/series/"+itoa(series[1].ID), nil, nil); st != http.StatusConflict {
		t.Fatalf("apagar série do meio deveria dar 409, veio %d", st)
	}
	if st := a.pedir(joao, "DELETE", "/series/"+itoa(series[2].ID), nil, &e); st != 200 || len(e.Sessao.Exercicios[0].Series) != 2 {
		t.Fatalf("apagar a última: %d", st)
	}

	// Troca o crucifixo (sem séries) por um substituto; o alvo perde a carga, mantém as reps.
	urlTroca := "/sessoes/" + itoa(sessao) + "/exercicios/" + itoa(s.Exercicios[1].ID) + "/trocar"
	if st := a.pedir(joao, "POST", urlTroca, map[string]any{"exercicio_id": remada}, &e); st != 200 {
		t.Fatalf("trocar: %d", st)
	}
	troca := e.Sessao.Exercicios[1]
	if troca.Exercicio.ID != remada || troca.Substituiu == nil || troca.Substituiu.ID != crucifixo ||
		troca.Alvo == nil || troca.Alvo.CargaKg != nil || troca.Alvo.Series != 3 {
		t.Fatalf("troca: %+v", troca)
	}
	// Trocar de volta apaga a marca de substituição.
	if st := a.pedir(joao, "POST", urlTroca, map[string]any{"exercicio_id": crucifixo}, &e); st != 200 || e.Sessao.Exercicios[1].Substituiu != nil {
		t.Fatalf("destrocar: %d %+v", st, e.Sessao.Exercicios[1].Substituiu)
	}
	// Exercício com série não se troca.
	urlTrocaSupino := "/sessoes/" + itoa(sessao) + "/exercicios/" + itoa(item) + "/trocar"
	if st := a.pedir(joao, "POST", urlTrocaSupino, map[string]any{"exercicio_id": remada}, nil); st != http.StatusConflict {
		t.Fatalf("trocar exercício com série deveria dar 409, veio %d", st)
	}

	// Exercício adicionado na hora entra no fim, sem alvo.
	if st := a.pedir(joao, "POST", "/sessoes/"+itoa(sessao)+"/exercicios", map[string]any{"exercicio_id": remada}, &e); st != 200 {
		t.Fatalf("adicionar: %d", st)
	}
	extra := e.Sessao.Exercicios[2]
	if extra.Posicao != 3 || extra.Alvo != nil {
		t.Fatalf("extra: %+v", extra)
	}

	if st := a.pedir(joao, "POST", "/sessoes/"+itoa(sessao)+"/concluir", map[string]any{"notas": "  "}, &e); st != 200 || e.Sessao != nil {
		t.Fatalf("concluir: %d", st)
	}
	if e.Proximo == nil || e.Proximo.Nome != "B" {
		t.Fatalf("depois do A vem o B: %+v", e.Proximo)
	}
	// Concluído não aceita série nova.
	if st := a.pedir(joao, "POST", urlSeries, pedidoSerie{SessaoExercicioID: item, Reps: n(5)}, nil); st != http.StatusNotFound {
		t.Fatalf("série em treino concluído deveria dar 404, veio %d", st)
	}

	// Novo treino com o supino: "última vez" mostra as séries do treino anterior.
	if st := a.pedir(joao, "POST", "/sessoes", map[string]any{"treino_id": treinos["A"]}, &e); st != 201 {
		t.Fatalf("começar de novo: %d", st)
	}
	u := e.Sessao.Exercicios[0].UltimaVez
	if u == nil || len(u.Series) != 2 || *u.Series[0].CargaKg != 40 || *u.Series[1].Reps != 10 {
		t.Fatalf("última vez: %+v", u)
	}
	if e.Sessao.Exercicios[1].UltimaVez != nil {
		t.Fatal("o crucifixo não teve série; não há última vez")
	}
	// Sem série, o treino pode ser descartado.
	if st := a.pedir(joao, "DELETE", "/sessoes/"+itoa(e.Sessao.ID), nil, &e); st != 200 || e.Sessao != nil {
		t.Fatalf("descartar: %d", st)
	}
}

func TestOutroUsuarioNaoEnxergaNada(t *testing.T) {
	a := novoAmbiente(t)
	dono := a.usuario("Dono")
	intruso := a.usuario("Intruso")
	ex := a.exercicio(dono, pedidoExercicio{Nome: "Agachamento de teste"})

	var e Estado
	a.pedir(dono, "POST", "/sessoes", map[string]any{}, &e)
	sessao := e.Sessao.ID
	a.pedir(dono, "POST", "/sessoes/"+itoa(sessao)+"/exercicios", map[string]any{"exercicio_id": ex}, &e)
	item := e.Sessao.Exercicios[0].ID
	a.pedir(dono, "POST", "/sessoes/"+itoa(sessao)+"/series", pedidoSerie{SessaoExercicioID: item, CargaKg: f(60), Reps: n(5)}, &e)
	serie := e.Sessao.Exercicios[0].Series[0].ID

	// Tudo o que é do dono responde 404 para o intruso, nunca 403.
	casos := []struct {
		metodo, caminho string
		corpo           any
	}{
		{"POST", "/sessoes/" + itoa(sessao) + "/series", pedidoSerie{SessaoExercicioID: item, Reps: n(1)}},
		{"POST", "/sessoes/" + itoa(sessao) + "/concluir", map[string]any{}},
		{"DELETE", "/sessoes/" + itoa(sessao), nil},
		{"PUT", "/series/" + itoa(serie), pedidoSerie{Reps: n(1)}},
		{"DELETE", "/series/" + itoa(serie), nil},
	}
	for _, c := range casos {
		if st := a.pedir(intruso, c.metodo, c.caminho, c.corpo, nil); st != http.StatusNotFound {
			t.Errorf("%s %s pelo intruso: %d, esperado 404", c.metodo, c.caminho, st)
		}
	}

	// O intruso não usa exercício do dono nem no próprio treino.
	a.pedir(intruso, "POST", "/sessoes", map[string]any{}, &e)
	if st := a.pedir(intruso, "POST", "/sessoes/"+itoa(e.Sessao.ID)+"/exercicios", map[string]any{"exercicio_id": ex}, nil); st != http.StatusNotFound {
		t.Errorf("exercício de outro usuário: %d, esperado 404", st)
	}
	// Nem aponta a série para o item do dono dentro do próprio treino.
	if st := a.pedir(intruso, "POST", "/sessoes/"+itoa(e.Sessao.ID)+"/series", pedidoSerie{SessaoExercicioID: item, Reps: n(1)}, nil); st != http.StatusNotFound {
		t.Errorf("série no item do dono: %d, esperado 404", st)
	}
	var lista struct{ Exercicios []Exercicio }
	a.pedir(intruso, "GET", "/exercicios", nil, &lista)
	if len(lista.Exercicios) != 0 {
		t.Errorf("intruso vê exercícios do dono: %+v", lista.Exercicios)
	}

	// E o dono segue com a série intacta.
	a.pedir(dono, "GET", "/treino-atual", nil, &e)
	if len(e.Sessao.Exercicios[0].Series) != 1 {
		t.Fatalf("série do dono mudou: %+v", e.Sessao.Exercicios[0].Series)
	}
}

func TestValidacoes(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")

	exercicios := []struct {
		nome   string
		pedido any
		status int
	}{
		{"sem nome", map[string]any{"nome": "  "}, 400},
		{"unidade errada", map[string]any{"nome": "X", "unidade_carga": "libras"}, 400},
		{"incremento zero", map[string]any{"nome": "X", "incremento_kg": 0}, 400},
		{"três casas", map[string]any{"nome": "X", "incremento_kg": 2.345}, 400},
		{"campo desconhecido", map[string]any{"nome": "X", "carga": 10}, 400},
		{"certo", map[string]any{"nome": "Polia de teste", "incremento_kg": 2.3, "grupo": "Costas"}, 201},
		{"nome repetido", map[string]any{"nome": "Polia de teste"}, 409},
	}
	for _, c := range exercicios {
		if st := a.pedir(uid, "POST", "/exercicios", c.pedido, nil); st != c.status {
			t.Errorf("exercício %s: %d, esperado %d", c.nome, st, c.status)
		}
	}

	var e Estado
	a.pedir(uid, "POST", "/sessoes", map[string]any{}, &e)
	var lista struct{ Exercicios []Exercicio }
	a.pedir(uid, "GET", "/exercicios", nil, &lista)
	if len(lista.Exercicios) != 1 || *lista.Exercicios[0].IncrementoKg != 2.3 || *lista.Exercicios[0].Grupo != "Costas" {
		t.Fatalf("exercício lido: %+v", lista.Exercicios)
	}
	a.pedir(uid, "POST", "/sessoes/"+itoa(e.Sessao.ID)+"/exercicios", map[string]any{"exercicio_id": lista.Exercicios[0].ID}, &e)
	item := e.Sessao.Exercicios[0].ID
	url := "/sessoes/" + itoa(e.Sessao.ID) + "/series"

	series := []struct {
		nome   string
		pedido pedidoSerie
		status int
	}{
		{"vazia", pedidoSerie{SessaoExercicioID: item}, 400},
		{"carga negativa", pedidoSerie{SessaoExercicioID: item, CargaKg: f(-1), Reps: n(5)}, 400},
		{"carga absurda", pedidoSerie{SessaoExercicioID: item, CargaKg: f(10000), Reps: n(5)}, 400},
		{"reps negativas", pedidoSerie{SessaoExercicioID: item, Reps: n(-1)}, 400},
		{"rir alto", pedidoSerie{SessaoExercicioID: item, Reps: n(5), RIR: n(21)}, 400},
		{"item inexistente", pedidoSerie{SessaoExercicioID: 999999, Reps: n(5)}, 404},
		{"só reps (peso do corpo)", pedidoSerie{SessaoExercicioID: item, Reps: n(12)}, 201},
		{"pino da polia", pedidoSerie{SessaoExercicioID: item, CargaKg: f(34.5), Reps: n(10)}, 201},
	}
	for _, c := range series {
		if st := a.pedir(uid, "POST", url, c.pedido, &e); st != c.status {
			t.Errorf("série %s: %d, esperado %d", c.nome, st, c.status)
		}
	}
	got := e.Sessao.Exercicios[0].Series
	if len(got) != 2 || got[0].CargaKg != nil || *got[1].CargaKg != 34.5 {
		t.Fatalf("carga não informada tem de ficar null, e 34,5 exato: %+v", got)
	}
	// Com série registrada, descartar é recusado: o feito não some.
	if st := a.pedir(uid, "DELETE", "/sessoes/"+itoa(e.Sessao.ID), nil, nil); st != http.StatusConflict {
		t.Fatalf("descartar com série: %d, esperado 409", st)
	}
}

func TestProximoDaSequencia(t *testing.T) {
	treinos := []TreinoDoPlano{{ID: 10}, {ID: 20}, {ID: 30}}
	casos := map[int64]int{0: 0, 10: 1, 20: 2, 30: 0, 99: 0}
	for ultimo, esperado := range casos {
		if got := proximoDaSequencia(treinos, ultimo); got != esperado {
			t.Errorf("depois de %d: %d, esperado %d", ultimo, got, esperado)
		}
	}
}

func itoa(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
