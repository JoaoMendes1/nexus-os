package academia

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPularExercicioComMotivo(t *testing.T) {
	a := novoAmbiente(t)
	uid, intruso := a.usuario("Teste"), a.usuario("Intruso")
	rosca := a.exercicio(uid, pedidoExercicio{Nome: "Rosca de teste"})
	voador := a.exercicio(uid, pedidoExercicio{Nome: "Voador de teste"})
	remada := a.exercicio(uid, pedidoExercicio{Nome: "Remada de teste"})
	ids := a.plano(uid, map[string][]int64{"A": {voador, remada, rosca}}, []string{"A"})

	var e Estado
	a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": ids["A"]}, &e)
	sessao := e.Sessao.ID
	url := func(i int) string {
		return "/sessoes/" + itoa(sessao) + "/exercicios/" + itoa(e.Sessao.Exercicios[i].ID) + "/pulo"
	}
	motivo := map[string]any{"motivo": "  A academia vai fechar "}
	if st := a.pedir(uid, "PUT", url(0), map[string]any{"motivo": "  "}, nil); st != 400 {
		t.Fatalf("sem motivo: %d", st)
	}
	if st := a.pedir(intruso, "PUT", url(0), motivo, nil); st != http.StatusNotFound {
		t.Fatalf("intruso: %d", st)
	}
	if st := a.pedir(uid, "PUT", url(0), motivo, &e); st != 200 || e.Sessao.Exercicios[0].Pulado == nil || *e.Sessao.Exercicios[0].Pulado != "A academia vai fechar" {
		t.Fatalf("pular: %d %+v", st, e.Sessao.Exercicios[0])
	}
	// Desfazer, e depois registrar uma série num pulado: os dois tiram a marca.
	if st := a.pedir(uid, "DELETE", url(0), nil, &e); st != 200 || e.Sessao.Exercicios[0].Pulado != nil {
		t.Fatalf("desfazer: %d", st)
	}
	a.pedir(uid, "PUT", url(2), motivo, &e)
	serie := func(i int) {
		t.Helper()
		if st := a.pedir(uid, "POST", "/sessoes/"+itoa(sessao)+"/series", pedidoSerie{SessaoExercicioID: e.Sessao.Exercicios[i].ID, CargaKg: f(20), Reps: n(10)}, &e); st != 201 {
			t.Fatalf("série: %d", st)
		}
	}
	serie(2)
	if e.Sessao.Exercicios[2].Pulado != nil {
		t.Fatal("série registrada deveria desfazer o pulo")
	}
	// Um pulado inteiro, outro parado no meio.
	a.pedir(uid, "PUT", url(0), motivo, &e)
	serie(1)
	a.pedir(uid, "PUT", url(1), map[string]any{"motivo": "Dor"}, &e)
	if len(e.Sessao.Exercicios[1].Series) != 1 {
		t.Fatal("pular não apaga série feita")
	}
	a.pedir(uid, "POST", "/sessoes/"+itoa(sessao)+"/concluir", map[string]any{}, nil)
	if st := a.pedir(uid, "PUT", url(0), motivo, nil); st != http.StatusNotFound {
		t.Fatalf("pular em treino concluído: %d", st)
	}

	confere := func(quando string) {
		t.Helper()
		h, err := a.servico.HistoricoDoPeriodo(context.Background(), uid, "", "", time.Now())
		if err != nil {
			t.Fatal(err)
		}
		motivos := map[string]string{}
		for _, ex := range h.Treinos[0].Exercicios {
			if ex.Pulado != nil {
				motivos[ex.Nome] = *ex.Pulado
			}
		}
		if len(motivos) != 2 || motivos["Voador de teste"] != "A academia vai fechar" || motivos["Remada de teste"] != "Dor" {
			t.Fatalf("%s: motivos no histórico: %v", quando, motivos)
		}
	}
	confere("ao concluir")
	ag, err := a.servico.AgendaDoMes(context.Background(), uid, "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range ag.Dias {
		if d.Hoje && (len(d.Treinos) != 1 || len(d.Treinos[0].Pulados) != 2 || len(d.Treinos[0].Exercicios) != 2) {
			t.Fatalf("agenda de hoje: %+v", d.Treinos)
		}
	}

	// A edição não mostra o pulado sem séries, mas também não o perde.
	var lido TreinoParaEditar
	a.pedir(uid, "GET", "/treinos-feitos/"+itoa(sessao), nil, &lido)
	if len(lido.Exercicios) != 2 || len(lido.Exercicios[0].Series) != 1 || lido.Exercicios[0].Exercicio.ID != remada {
		t.Fatalf("edição: %+v", lido.Exercicios)
	}
	serieFeita := []SerieFeitaPedido{{CargaKg: f(22), Reps: n(10)}}
	editar := func(exs ...int64) {
		t.Helper()
		p := TreinoFeitoPedido{}
		for _, id := range exs {
			p.Exercicios = append(p.Exercicios, ExercicioFeitoPedido{ExercicioID: id, Series: serieFeita})
		}
		if st := a.pedir(uid, "PUT", "/treinos-feitos/"+itoa(sessao), p, nil); st != 200 {
			t.Fatalf("editar: %d", st)
		}
	}
	editar(rosca, remada)
	confere("depois de editar")
	// Se a edição diz que o pulado foi feito, ele deixa de ser pulado.
	editar(rosca, remada, voador)
	var restam int
	a.pool.QueryRow(context.Background(), "SELECT count(*) FROM session_exercises WHERE exercise_id = $1 AND skip_reason IS NOT NULL", voador).Scan(&restam)
	if restam != 0 {
		t.Fatal("voador feito na edição continua pulado")
	}
}

func TestJuntarExercicios(t *testing.T) {
	a := novoAmbiente(t)
	ctx := context.Background()
	a.servico.DefinirMediaDir(t.TempDir())
	uid, intruso := a.usuario("Teste"), a.usuario("Intruso")
	setupA, setupB := "banco no furo 4", "pegada neutra"
	grupo := "Ombro"
	sai := a.exercicio(uid, pedidoExercicio{Nome: "Voador na máquina de teste", Grupo: &grupo, IncrementoKg: f(5), NotasSetup: &setupA})
	fica := a.exercicio(uid, pedidoExercicio{Nome: "Voador de teste", NotasSetup: &setupB})
	outro := a.exercicio(uid, pedidoExercicio{Nome: "Remada de teste"})
	corpo := a.exercicio(uid, pedidoExercicio{Nome: "Barra de teste", UnidadeCarga: "peso_corporal"})
	alheio := a.exercicio(intruso, pedidoExercicio{Nome: "Voador do intruso"})
	ids := a.plano(uid, map[string][]int64{"A": {fica, outro}, "B": {sai}}, []string{"A", "B"})

	// Treino antigo com o nome que sai, com nota do exercício.
	var feito TreinoFeito
	a.pedir(uid, "POST", "/treinos-feitos", TreinoFeitoPedido{Data: time.Now().In(a.motor.Fuso()).AddDate(0, 0, -9).Format(formatoData),
		Exercicios: []ExercicioFeitoPedido{{ExercicioID: sai, Series: []SerieFeitaPedido{{CargaKg: f(66), Reps: n(12)}, {CargaKg: f(66), Reps: n(11), RIR: n(1)}}}}}, &feito)
	if _, err := a.pool.Exec(ctx, "UPDATE session_exercises SET notes = 'nota de teste' WHERE exercise_id = $1", sai); err != nil {
		t.Fatal(err)
	}
	if _, err := a.pool.Exec(ctx, `INSERT INTO training_memories (user_id, source_key, kind, title, content, exercise_id, session_id, embedding)
		VALUES ($1, 'item_sessao:1', 'exercicio', 'Voador na máquina de teste em 01/01/2026', 'nota de teste', $2, $3, '{1,2}')`, uid, sai, feito.SessaoID); err != nil {
		t.Fatal(err)
	}
	if err := a.servico.SalvarFotoExercicio(ctx, uid, sai, []byte("\x89PNG\r\n\x1a\nfoto de teste")); err != nil {
		t.Fatal(err)
	}
	// Treino aberto em que o que fica foi trocado pelo que sai.
	var e Estado
	a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": ids["A"]}, &e)
	a.pedir(uid, "POST", "/sessoes/"+itoa(e.Sessao.ID)+"/exercicios/"+itoa(e.Sessao.Exercicios[0].ID)+"/trocar", map[string]any{"exercicio_id": sai}, &e)

	juntar := func(de, para int64) int {
		return a.pedir(uid, "POST", "/exercicios/"+itoa(de)+"/juntar", map[string]any{"fica_id": para}, &e)
	}
	for nome, c := range map[string]struct {
		de, para int64
		status   int
	}{
		"consigo mesmo": {sai, sai, 400}, "unidade diferente": {sai, corpo, 409}, "de outro usuário": {sai, alheio, 404},
		"no mesmo treino do plano": {outro, fica, 409},
	} {
		if st := juntar(c.de, c.para); st != c.status {
			t.Fatalf("%s: %d", nome, st)
		}
	}
	if st := juntar(sai, fica); st != 200 {
		t.Fatalf("juntar: %d", st)
	}

	item := e.Sessao.Exercicios[0]
	if item.Exercicio.ID != fica || item.Substituiu != nil || item.Alvo == nil || item.Alvo.CargaKg == nil {
		t.Fatalf("treino aberto: %+v", item)
	}
	if item.UltimaVez == nil || len(item.UltimaVez.Series) != 2 || *item.UltimaVez.Series[0].CargaKg != 66 || *item.UltimaVez.Series[1].RIR != 1 ||
		item.UltimaVez.Notas == nil || *item.UltimaVez.Notas != "nota de teste" {
		t.Fatalf("última vez: %+v", item.UltimaVez)
	}
	if ex := item.Exercicio; ex.Grupo == nil || *ex.Grupo != "Ombro" || *ex.IncrementoKg != 5 || *ex.NotasSetup != "pegada neutra\nbanco no furo 4" || !ex.TemFoto {
		t.Fatalf("cadastro completado: %+v", ex)
	}
	if _, err := os.Stat(a.servico.caminhoDaFoto(uid, fica)); err != nil {
		t.Fatal(err)
	}
	if sobras, _ := filepath.Glob(filepath.Join(filepath.Dir(a.servico.caminhoDaFoto(uid, sai)), "*")); len(sobras) != 1 {
		t.Fatalf("fotos em disco: %v", sobras)
	}
	var titulo string
	var semVetor bool
	a.pool.QueryRow(ctx, "SELECT title, embedding IS NULL FROM training_memories WHERE source_key = 'item_sessao:1' AND exercise_id = $1", fica).Scan(&titulo, &semVetor)
	if titulo != "Voador de teste em 01/01/2026" || !semVetor {
		t.Fatalf("memória: %q %v", titulo, semVetor)
	}
	var noPlano, regulagens int
	a.pool.QueryRow(ctx, "SELECT count(*) FROM plan_exercises WHERE exercise_id = $1", fica).Scan(&noPlano)
	a.pool.QueryRow(ctx, "SELECT count(*) FROM training_memories WHERE kind = 'regulagem' AND user_id = $1", uid).Scan(&regulagens)
	if noPlano != 2 || regulagens != 1 {
		t.Fatalf("plano %d, regulagens %d", noPlano, regulagens)
	}

	// O nome antigo ainda acha o exercício, e importar de novo não recria o cadastro.
	if ex, err := a.servico.ExercicioPorNome(ctx, uid, "voador na maquina de teste"); err != nil || ex.ID != fica {
		t.Fatalf("nome antigo: %+v %v", ex, err)
	}
	if st := a.pedir(uid, "POST", "/importacao", arquivoImportacao{Exercicios: []pedidoExercicio{{Nome: "Voador na máquina de teste"}},
		Historico: []sessaoImportada{{Data: "2026-01-05", Exercicios: []exercicioImportado{{Exercicio: "Voador na máquina de teste", Series: []serieImportada{{Reps: n(8)}}}}}}}, nil); st != 200 {
		t.Fatalf("importar: %d", st)
	}
	var repetidos, series int
	a.pool.QueryRow(ctx, "SELECT count(*) FROM exercises WHERE name = 'Voador na máquina de teste'").Scan(&repetidos)
	a.pool.QueryRow(ctx, "SELECT count(*) FROM set_logs sl JOIN session_exercises se ON se.id = sl.session_exercise_id WHERE se.exercise_id = $1", fica).Scan(&series)
	if repetidos != 0 || series != 3 {
		t.Fatalf("depois de importar: %d repetidos, %d séries", repetidos, series)
	}
}
