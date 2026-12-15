package academia

import (
	"errors"
	"net/http"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Progresso: o que já foi feito em cada exercício. Só entra treino concluído e série com
// reps. Os recordes seguem a mesma regra do XP (recordes.go), para a tela e o XP nunca
// discordarem.

// SerieFeita é uma série do histórico, sem o id (o histórico não se edita por aqui).
type SerieFeita struct {
	CargaKg *float64 `json:"carga_kg"`
	Reps    int32    `json:"reps"`
	RIR     *int32   `json:"rir,omitempty"`
}

type ItemDoProgresso struct {
	Exercicio Exercicio  `json:"exercicio"`
	Treinos   int32      `json:"treinos"`
	UltimaVez time.Time  `json:"ultima_vez"`
	Melhor    SerieFeita `json:"melhor"`
}

type TreinoDoExercicio struct {
	SessaoID  int64        `json:"sessao_id"`
	Data      time.Time    `json:"data"`
	Treino    *string      `json:"treino"`
	Importado bool         `json:"importado"`
	Series    []SerieFeita `json:"series"`
	// Melhor é a série de maior carga do treino (no empate, mais reps); é o ponto do gráfico.
	Melhor SerieFeita `json:"melhor"`
	// Recorde batido neste treino, comparado com os treinos anteriores.
	Recorde *Recorde `json:"recorde"`
}

// MarcaAtual é uma linha do quadro de recordes: a maior carga já feita com aquelas reps.
type MarcaAtual struct {
	Reps    int32     `json:"reps"`
	CargaKg *float64  `json:"carga_kg"`
	Data    time.Time `json:"data"`
}

type ProgressoDoExercicio struct {
	Exercicio Exercicio           `json:"exercicio"`
	Treinos   []TreinoDoExercicio `json:"treinos"`
	Recordes  []MarcaAtual        `json:"recordes"`
}

func (s *Servico) listarProgresso(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	linhas, err := s.q.ResumoDoProgresso(r.Context(), uid)
	if err != nil {
		jsonhttp.ErroInterno(w, "resumo do progresso", err)
		return
	}
	lista := make([]ItemDoProgresso, 0, len(linhas))
	for _, l := range linhas {
		reps := int32(0)
		if l.MelhorReps.Valid {
			reps = l.MelhorReps.Int32
		}
		lista = append(lista, ItemDoProgresso{
			Exercicio: Exercicio{ID: l.ID, Nome: l.Name, UnidadeCarga: l.LoadUnit, UnidadeReps: l.RepsUnit, PorLado: l.PerSide},
			Treinos:   l.Treinos,
			UltimaVez: l.UltimaVez.Time,
			Melhor:    SerieFeita{CargaKg: decimal(l.MelhorCarga), Reps: reps},
		})
	}
	jsonhttp.Escrever(w, http.StatusOK, map[string]any{"exercicios": lista})
}

func (s *Servico) progressoDoExercicio(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	id, ok := idDaURL(w, r, "exercicio")
	if !ok {
		return
	}
	ex, err := s.q.BuscarExercicio(r.Context(), db.BuscarExercicioParams{ID: id, UserID: uid})
	if errors.Is(err, pgx.ErrNoRows) {
		// Exercício de outra pessoa responde igual a exercício que não existe.
		jsonhttp.Erro(w, http.StatusNotFound, "exercício não encontrado")
		return
	}
	if err != nil {
		jsonhttp.ErroInterno(w, "buscar exercício", err)
		return
	}
	linhas, err := s.q.HistoricoDoExercicio(r.Context(), db.HistoricoDoExercicioParams{UserID: uid, ExerciseID: id})
	if err != nil {
		jsonhttp.ErroInterno(w, "histórico do exercício", err)
		return
	}
	series := make([]serieDoHistorico, 0, len(linhas))
	for _, l := range linhas {
		series = append(series, serieDoHistorico{
			sessao: l.SessaoID, data: l.StartedAt.Time, importado: l.Imported, treino: texto(l.Treino),
			SerieFeita: SerieFeita{CargaKg: decimal(l.LoadKg), Reps: l.Reps.Int32, RIR: inteiro(l.Rir)},
		})
	}
	treinos, quadro := montarHistorico(series)
	for i := range treinos {
		if treinos[i].Recorde != nil {
			treinos[i].Recorde.ExercicioID = ex.ID
			treinos[i].Recorde.Exercicio = ex.Name
		}
	}
	jsonhttp.Escrever(w, http.StatusOK, ProgressoDoExercicio{
		Exercicio: Exercicio{
			ID: ex.ID, Nome: ex.Name, Grupo: texto(ex.MuscleGroup), Equipamento: texto(ex.Equipment),
			UnidadeCarga: ex.LoadUnit, UnidadeReps: ex.RepsUnit, IncrementoKg: decimal(ex.LoadStepKg), PorLado: ex.PerSide,
		},
		Treinos:  treinos,
		Recordes: quadro,
	})
}

type serieDoHistorico struct {
	SerieFeita
	sessao    int64
	data      time.Time
	importado bool
	treino    *string
}

// montarHistorico agrupa as séries (em ordem cronológica) por treino, marca o recorde de
// cada treino e monta o quadro de recordes.
func montarHistorico(series []serieDoHistorico) ([]TreinoDoExercicio, []MarcaAtual) {
	treinos := []TreinoDoExercicio{}
	var anteriores []serieComparavel
	for i := 0; i < len(series); {
		primeira := series[i]
		t := TreinoDoExercicio{SessaoID: primeira.sessao, Data: primeira.data, Treino: primeira.treino, Importado: primeira.importado}
		var atuais []serieComparavel
		for ; i < len(series) && series[i].sessao == primeira.sessao; i++ {
			s := series[i]
			t.Series = append(t.Series, s.SerieFeita)
			if len(t.Series) == 1 || serieMelhor(s.SerieFeita, t.Melhor) {
				t.Melhor = s.SerieFeita
			}
			reps := s.Reps
			atuais = append(atuais, serieComparavel{carga: s.CargaKg, reps: &reps})
		}
		if rs := recordes(atuais, anteriores); len(rs) > 0 {
			t.Recorde = &rs[0]
		}
		anteriores = append(anteriores, atuais...)
		treinos = append(treinos, t)
	}
	return treinos, quadroDeRecordes(series)
}

func serieMelhor(a, b SerieFeita) bool {
	ca, cb := int64(-1), int64(-1)
	if a.CargaKg != nil {
		ca = centavos(*a.CargaKg)
	}
	if b.CargaKg != nil {
		cb = centavos(*b.CargaKg)
	}
	if ca != cb {
		return ca > cb
	}
	return a.Reps > b.Reps
}

// quadroDeRecordes devolve, para cada número de reps, a maior carga já feita, mas só as
// marcas que nenhuma outra supera: 40 kg × 10 sai do quadro se já houve 45 kg × 12, porque
// 45 × 12 é melhor nas duas coisas. Sobra uma escada: mais reps, menos carga. A data é a
// da primeira vez que a marca foi feita. Sem nenhuma série com carga (peso do corpo), o
// quadro tem uma linha só: o máximo de reps.
func quadroDeRecordes(series []serieDoHistorico) []MarcaAtual {
	porReps := map[int32]MarcaAtual{}
	var semCarga *MarcaAtual
	for _, s := range series {
		if s.CargaKg == nil {
			if semCarga == nil || s.Reps > semCarga.Reps {
				semCarga = &MarcaAtual{Reps: s.Reps, Data: s.data}
			}
			continue
		}
		atual, existe := porReps[s.Reps]
		if !existe || centavos(*s.CargaKg) > centavos(*atual.CargaKg) {
			porReps[s.Reps] = MarcaAtual{Reps: s.Reps, CargaKg: s.CargaKg, Data: s.data}
		}
	}
	if len(porReps) == 0 {
		if semCarga == nil {
			return []MarcaAtual{}
		}
		return []MarcaAtual{*semCarga}
	}

	reps := make([]int32, 0, len(porReps))
	for r := range porReps {
		reps = append(reps, r)
	}
	sort.Slice(reps, func(i, j int) bool { return reps[i] > reps[j] })
	quadro := []MarcaAtual{}
	maiorAteAqui := int64(-1) // maior carga entre as marcas de mais reps
	for _, r := range reps {
		m := porReps[r]
		if c := centavos(*m.CargaKg); c > maiorAteAqui {
			quadro = append(quadro, m)
			maiorAteAqui = c
		}
	}
	sort.Slice(quadro, func(i, j int) bool { return quadro[i].Reps < quadro[j].Reps })
	return quadro
}
