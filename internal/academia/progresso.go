package academia

import (
	"math"
	"net/http"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Progresso: o que já foi feito em cada exercício. Só entra treino concluído e série com
// reps. Os recordes seguem a mesma regra do XP (recordes.go), para a tela e o XP nunca
// discordarem. Séries de aquecimento continuam visíveis no histórico, mas não entram em
// recordes, melhor marca, 1RM estimado nem volume válido.

// SerieFeita é uma série do histórico, sem o id (o histórico não se edita por aqui).
type SerieFeita struct {
	CargaKg     *float64 `json:"carga_kg"`
	Reps        int32    `json:"reps"`
	RIR         *int32   `json:"rir,omitempty"`
	Aquecimento bool     `json:"aquecimento,omitempty"`
}

type ItemDoProgresso struct {
	Exercicio Exercicio  `json:"exercicio"`
	Treinos   int32      `json:"treinos"`
	UltimaVez time.Time  `json:"ultima_vez"`
	Melhor    SerieFeita `json:"melhor"`
	// PrimeiraCargaKg é a maior carga válida do primeiro treino do exercício (null se sem carga).
	PrimeiraCargaKg *float64 `json:"primeira_carga_kg"`
	// EvolucaoPct é a evolução do primeiro ao último treino medido (null com menos de dois).
	EvolucaoPct *float64 `json:"evolucao_pct"`
}

type TreinoDoExercicio struct {
	SessaoID  int64        `json:"sessao_id"`
	Data      time.Time    `json:"data"`
	Treino    *string      `json:"treino"`
	Importado bool         `json:"importado"`
	Series    []SerieFeita `json:"series"`
	// Melhor é a série válida de maior carga do treino (no empate, mais reps).
	Melhor SerieFeita `json:"melhor"`
	// UmRMEstimadoKg é a maior força máxima estimada (fórmula de Epley) nas séries válidas.
	UmRMEstimadoKg *float64 `json:"um_rm_estimado_kg,omitempty"`
	// VolumeKg é a tonelagem total (carga × reps) das séries válidas na sessão.
	VolumeKg float64 `json:"volume_kg"`
	// Evolucao junta peso e reps; null quando não dá para medir o treino.
	Evolucao *PontoDeEvolucao `json:"evolucao"`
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

// estimarUmRM calcula o 1RM pela fórmula de Epley: carga × (1 + reps/30). Para 1 repetição,
// devolve a própria carga. Acima de 15 reps a estimativa perde precisão, então limita o fator
// em 15 para uma série de 30 reps leves não parecer mais forte que uma série pesada.
func estimarUmRM(carga float64, reps int32) float64 {
	if carga <= 0 || reps <= 0 {
		return 0
	}
	if reps == 1 {
		return math.Round(carga*100) / 100
	}
	r := min(reps, 15)
	return math.Round(carga*(1+float64(r)/30.0)*100) / 100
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
	ts := func(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
	series, err := s.q.SeriesValidasNoPeriodo(r.Context(), db.SeriesValidasNoPeriodoParams{UserID: uid, De: ts(time.Unix(0, 0)), Ate: ts(time.Now())})
	if err != nil {
		jsonhttp.ErroInterno(w, "séries do progresso", err)
		return
	}
	geral, atual := evolucaoGeral(series, s.emissor.Fuso())
	lista := make([]ItemDoProgresso, 0, len(linhas))
	for _, l := range linhas {
		reps := int32(0)
		if l.MelhorReps.Valid {
			reps = l.MelhorReps.Int32
		}
		var evolucao *float64
		if pct, ok := atual[l.ID]; ok {
			evolucao = &pct
		}
		lista = append(lista, ItemDoProgresso{
			Exercicio: Exercicio{
				ID: l.ID, Nome: l.Name, Grupo: texto(l.MuscleGroup), MusculosSecundarios: l.SecondaryMuscles,
				Equipamento: texto(l.Equipment), UnidadeCarga: l.LoadUnit, UnidadeReps: l.RepsUnit,
				IncrementoKg: decimal(l.LoadStepKg), PorLado: l.PerSide, VideoURL: texto(l.VideoUrl),
				NotasSetup: texto(l.SetupNotes), Instrucoes: texto(l.Instructions), TemFoto: l.HasPhoto,
			},
			Treinos:         l.Treinos,
			UltimaVez:       l.UltimaVez.Time,
			Melhor:          SerieFeita{CargaKg: decimal(l.MelhorCarga), Reps: reps},
			PrimeiraCargaKg: decimal(l.PrimeiraCarga),
			EvolucaoPct:     evolucao,
		})
	}
	jsonhttp.Escrever(w, http.StatusOK, map[string]any{"exercicios": lista, "geral": geral})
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
	p, err := s.HistoricoDoExercicio(r.Context(), uid, id)
	if err != nil {
		responderErro(w, err, "histórico do exercício")
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, p)
}

type serieDoHistorico struct {
	SerieFeita
	sessao    int64
	data      time.Time
	importado bool
	treino    *string
}

// montarHistorico agrupa as séries (em ordem cronológica) por treino, marca o recorde de
// cada treino, calcula 1RM estimado e volume válido, e monta o quadro de recordes.
func montarHistorico(series []serieDoHistorico) ([]TreinoDoExercicio, []MarcaAtual) {
	treinos := []TreinoDoExercicio{}
	var anteriores []serieComparavel
	for i := 0; i < len(series); {
		primeira := series[i]
		t := TreinoDoExercicio{SessaoID: primeira.sessao, Data: primeira.data, Treino: primeira.treino, Importado: primeira.importado}
		var atuais []serieComparavel
		temValida := false
		melhor1RM := 0.0
		volume := 0.0
		for ; i < len(series) && series[i].sessao == primeira.sessao; i++ {
			s := series[i]
			t.Series = append(t.Series, s.SerieFeita)
			if s.Aquecimento {
				if !temValida && (len(t.Series) == 1 || serieMelhor(s.SerieFeita, t.Melhor)) {
					t.Melhor = s.SerieFeita
				}
				continue
			}
			if !temValida || serieMelhor(s.SerieFeita, t.Melhor) {
				t.Melhor = s.SerieFeita
			}
			temValida = true
			if s.CargaKg != nil && s.Reps > 0 {
				volume += *s.CargaKg * float64(s.Reps)
				if rm := estimarUmRM(*s.CargaKg, s.Reps); rm > melhor1RM {
					melhor1RM = rm
				}
			}
			reps := s.Reps
			atuais = append(atuais, serieComparavel{carga: s.CargaKg, reps: &reps})
		}
		t.VolumeKg = math.Round(volume*100) / 100
		if melhor1RM > 0 {
			rm := melhor1RM
			t.UmRMEstimadoKg = &rm
		}
		if rs := recordes(atuais, anteriores); len(rs) > 0 {
			t.Recorde = &rs[0]
		}
		anteriores = append(anteriores, atuais...)
		treinos = append(treinos, t)
	}
	porTreino := make([][]SerieFeita, len(treinos))
	for i, t := range treinos {
		porTreino[i] = t.Series
	}
	for i, p := range evolucaoDoExercicio(porTreino) {
		treinos[i].Evolucao = p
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
		if s.Aquecimento {
			continue
		}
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
