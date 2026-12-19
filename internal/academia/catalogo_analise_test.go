package academia

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
)

// Dados inventados para os testes de catálogo, foto própria, memória e análise.

// pngMinimo tem só a assinatura de PNG: basta para a conferência pelos bytes.
var pngMinimo = append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 32)...)

func TestCatalogoEditarEFotoDoAparelho(t *testing.T) {
	a := novoAmbiente(t)
	a.servico.DefinirMediaDir(t.TempDir())
	dono := a.usuario("Dono de teste")
	outro := a.usuario("Outro de teste")
	supino := a.exercicio(dono, pedidoExercicio{Nome: "Supino de teste"})
	a.exercicio(dono, pedidoExercicio{Nome: "Remada de teste"})
	url := "/exercicios/" + itoa(supino)

	grupo, video, setup := "Peito", "https://www.youtube.com/watch?v=exemplo", "Banco no furo 4"
	edicao := pedidoExercicio{
		Nome: "Supino reto de teste", Grupo: &grupo, MusculosSecundarios: []string{"Tríceps", "Ombro"},
		VideoURL: &video, NotasSetup: &setup,
	}
	var r struct{ Exercicio Exercicio }
	if st := a.pedir(dono, "PUT", url, edicao, &r); st != http.StatusOK {
		t.Fatalf("editar: %d", st)
	}
	if r.Exercicio.Nome != "Supino reto de teste" || *r.Exercicio.VideoURL != video || len(r.Exercicio.MusculosSecundarios) != 2 {
		t.Fatalf("edição não voltou: %+v", r.Exercicio)
	}
	if st := a.pedir(dono, "PUT", url, pedidoExercicio{Nome: "remada DE teste"}, nil); st != http.StatusConflict {
		t.Fatalf("nome repetido deveria dar 409, veio %d", st)
	}
	inseguro := "http://exemplo.com/video"
	if st := a.pedir(dono, "PUT", url, pedidoExercicio{Nome: "Supino", VideoURL: &inseguro}, nil); st != http.StatusBadRequest {
		t.Fatalf("vídeo sem https deveria dar 400, veio %d", st)
	}
	if st := a.pedir(outro, "PUT", url, edicao, nil); st != http.StatusNotFound {
		t.Fatalf("exercício de outro usuário deveria dar 404, veio %d", st)
	}

	// A regulagem vira memória de treino, para o RAG e para o alerta na execução.
	mems, err := a.servico.q.MemoriasRecentesDoExercicio(context.Background(), db.MemoriasRecentesDoExercicioParams{
		UserID: dono, ExerciseID: pgtype.Int8{Int64: supino, Valid: true},
	})
	if err != nil || len(mems) != 1 || mems[0].Kind != "regulagem" || mems[0].Content != setup {
		t.Fatalf("memória de regulagem: %+v %v", mems, err)
	}

	foto := map[string]string{"dados_base64": base64.StdEncoding.EncodeToString(pngMinimo), "mime_type": "image/png"}
	if st := a.pedir(dono, "PUT", url+"/foto", foto, nil); st != http.StatusOK {
		t.Fatalf("salvar foto: %d", st)
	}
	if st := a.pedir(outro, "PUT", url+"/foto", foto, nil); st != http.StatusNotFound {
		t.Fatalf("foto em exercício alheio deveria dar 404, veio %d", st)
	}
	texto := map[string]string{"dados_base64": base64.StdEncoding.EncodeToString([]byte("não é imagem")), "mime_type": "image/png"}
	if st := a.pedir(dono, "PUT", url+"/foto", texto, nil); st != http.StatusBadRequest {
		t.Fatalf("arquivo que não é imagem deveria dar 400, veio %d", st)
	}

	ler := func(uid pgtype.UUID) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", url+"/foto", nil)
		req = req.WithContext(context.WithValue(req.Context(), chaveTeste{}, uid))
		rec := httptest.NewRecorder()
		a.rotas.ServeHTTP(rec, req)
		return rec
	}
	if rec := ler(dono); rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" || !bytes.Equal(rec.Body.Bytes(), pngMinimo) {
		t.Fatalf("ler foto: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	if rec := ler(outro); rec.Code != http.StatusNotFound {
		t.Fatalf("foto de outro usuário deveria dar 404, veio %d", rec.Code)
	}
	var lista struct{ Exercicios []Exercicio }
	a.pedir(dono, "GET", "/exercicios", nil, &lista)
	for _, e := range lista.Exercicios {
		if e.ID == supino && !e.TemFoto {
			t.Fatal("catálogo deveria marcar que o exercício tem foto")
		}
	}
	if st := a.pedir(dono, "DELETE", url+"/foto", nil, nil); st != http.StatusNoContent {
		t.Fatalf("apagar foto: %d", st)
	}
	if rec := ler(dono); rec.Code != http.StatusNotFound {
		t.Fatalf("foto apagada deveria dar 404, veio %d", rec.Code)
	}
}

func TestAnaliseIgnoraAquecimentoEApontaPlato(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	grupo := "Pernas"
	agach := a.exercicio(uid, pedidoExercicio{Nome: "Agachamento de teste", Grupo: &grupo})
	ids := a.plano(uid, map[string][]int64{"Pernas": {agach}}, []string{"Pernas"})
	treino := ids["Pernas"]
	hoje := time.Now().In(a.motor.Fuso())

	// Três treinos com a mesma marca: platô. O aquecimento fica registrado, mas fora da conta.
	notas := "Joelho incomodou na descida"
	for _, dias := range []int{3, 2, 1} {
		p := TreinoFeitoPedido{
			TreinoID: &treino, Data: hoje.AddDate(0, 0, -dias).Format(formatoData), Notas: &notas,
			Exercicios: []ExercicioFeitoPedido{{ExercicioID: agach, Series: []SerieFeitaPedido{
				{CargaKg: f(20), Reps: n(15), Aquecimento: true},
				{CargaKg: f(60), Reps: n(10), RIR: n(3)},
				{CargaKg: f(60), Reps: n(10), RIR: n(3)},
			}}},
		}
		if st := a.pedir(uid, "POST", "/treinos-feitos", p, nil); st != 201 {
			t.Fatalf("registrar: %d", st)
		}
	}

	var an Analise
	if st := a.pedir(uid, "GET", "/analise", nil, &an); st != 200 {
		t.Fatalf("análise: %d", st)
	}
	if len(an.Volume) != 1 || an.Volume[0].Grupo != "Pernas" {
		t.Fatalf("volume: %+v", an.Volume)
	}
	if v := an.Volume[0]; v.Series+v.SeriesAnterior != 6 || v.PrevistoNoPlano == 0 {
		t.Fatalf("aquecimento não pode contar como série válida: %+v", v)
	}
	if len(an.Platos) != 1 || an.Platos[0].Metrica != "1rm_estimado" || an.Platos[0].RIRMedio == nil || *an.Platos[0].RIRMedio != 3 {
		t.Fatalf("platô: %+v", an.Platos)
	}
	if len(an.Mapa.Dias) != 3 || an.Mapa.Dias[0].Series != 3 {
		t.Fatalf("mapa anual conta o registro inteiro do dia: %+v", an.Mapa.Dias)
	}

	// As notas dos treinos viraram memória buscável em português.
	achadas, err := a.servico.q.BuscarMemoriasLexico(context.Background(), db.BuscarMemoriasLexicoParams{
		UserID: uid, Busca: "joelho", Limite: 10,
	})
	if err != nil || len(achadas) != 3 {
		t.Fatalf("memória lexical: %d %v", len(achadas), err)
	}
}

func TestDetectarPlatos(t *testing.T) {
	linha := func(sessao int64, carga float64, reps, rir int32) db.SeriesValidasNoPeriodoRow {
		return db.SeriesValidasNoPeriodoRow{
			SessaoID: sessao, ExerciseID: 1, Exercicio: "Supino de teste", LoadUnit: "kg",
			LoadKg: pgtype.Float8{Float64: carga, Valid: true}, Reps: pgtype.Int4{Int32: reps, Valid: true},
			Rir: pgtype.Int4{Int32: rir, Valid: true},
		}
	}
	melhorando := []db.SeriesValidasNoPeriodoRow{linha(1, 60, 8, 1), linha(2, 60, 9, 1), linha(3, 60, 10, 1)}
	if p := detectarPlatos(melhorando); len(p) != 0 {
		t.Fatalf("quem sobe reps não está em platô: %+v", p)
	}
	parado := []db.SeriesValidasNoPeriodoRow{linha(1, 60, 10, 0), linha(2, 60, 9, 1), linha(3, 57.5, 10, 0)}
	p := detectarPlatos(parado)
	if len(p) != 1 || *p[0].RIRMedio > 1 || p[0].Sugestao != sugestaoDePlato(p[0].RIRMedio) {
		t.Fatalf("platô perto da falha: %+v", p)
	}
	if len(detectarPlatos(parado[:2])) != 0 {
		t.Fatal("duas sessões não bastam para platô")
	}
}
