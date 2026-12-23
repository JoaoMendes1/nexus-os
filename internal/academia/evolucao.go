package academia

import (
	"math"
	"time"

	"github.com/JoaoMendes1/nexus-os/internal/db"
)

// Evolução: um número só que junta peso e repetições, em porcentagem sobre o primeiro treino
// medido do exercício. Porcentagem, e não kg, porque é o que permite somar exercícios
// diferentes: 4 kg a mais no desenvolvimento e no leg press não são a mesma coisa.

// PontoDeEvolucao é um treino do exercício na linha de evolução.
type PontoDeEvolucao struct {
	Pct float64 `json:"pct"`
	// Serie é a melhor série do treino por esta medida; pode não ser a de maior carga.
	Serie SerieFeita `json:"serie"`
}

// PontoGeral é a evolução média de todos os exercícios ao fim de um dia.
type PontoGeral struct {
	Data string  `json:"data"`
	Pct  float64 `json:"pct"`
}

type EvolucaoGeral struct {
	// Exercicios é quantos entram na média: os que têm ao menos dois treinos medidos.
	Exercicios int          `json:"exercicios"`
	Pontos     []PontoGeral `json:"pontos"`
}

// medidaDaSerie junta carga e reps: carga × (1 + reps/30), a conta de Epley. O limite é de 30
// reps, e não 15 como no 1RM estimado: aqui o número só é comparado com o do próprio
// exercício, e com 15 quem passa de 15 para 20 reps apareceria parado. Sem carga, são as reps.
func medidaDaSerie(s SerieFeita, comCarga bool) float64 {
	if s.Aquecimento || s.Reps <= 0 {
		return 0
	}
	if !comCarga {
		return float64(s.Reps)
	}
	if s.CargaKg == nil {
		return 0
	}
	return *s.CargaKg * (1 + float64(min(s.Reps, 30))/30)
}

// evolucaoDoExercicio recebe as séries de cada treino, em ordem, e devolve um ponto por
// treino. Treino que não dá para medir (carga não anotada num exercício com carga, só
// aquecimento) fica nil: a linha pula, nunca supõe.
func evolucaoDoExercicio(treinos [][]SerieFeita) []*PontoDeEvolucao {
	comCarga := false
	for _, series := range treinos {
		for _, s := range series {
			if !s.Aquecimento && s.Reps > 0 && s.CargaKg != nil && *s.CargaKg > 0 {
				comCarga = true
			}
		}
	}
	pontos := make([]*PontoDeEvolucao, len(treinos))
	base := 0.0
	for i, series := range treinos {
		melhor, medida := SerieFeita{}, 0.0
		for _, s := range series {
			if m := medidaDaSerie(s, comCarga); m > medida {
				melhor, medida = s, m
			}
		}
		if medida <= 0 {
			continue
		}
		if base == 0 {
			base = medida
		}
		pontos[i] = &PontoDeEvolucao{Pct: umaCasa((medida/base - 1) * 100), Serie: melhor}
	}
	return pontos
}

func umaCasa(v float64) float64 { return math.Round(v*10) / 10 }

// evolucaoGeral calcula a média entre os exercícios com ao menos dois treinos medidos e a
// evolução atual de cada um. Todos contam desde o início, com 0% até o segundo treino: se
// cada um entrasse só na sua vez, um exercício novo derrubaria a média sem ninguém ter
// piorado.
func evolucaoGeral(linhas []db.SeriesValidasNoPeriodoRow, fuso *time.Location) (EvolucaoGeral, map[int64]float64) {
	type historico struct {
		sessoes []int64
		treinos [][]SerieFeita
		pontos  []*PontoDeEvolucao
	}
	porExercicio := map[int64]*historico{}
	for _, l := range linhas {
		h := porExercicio[l.ExerciseID]
		if h == nil {
			h = &historico{}
			porExercicio[l.ExerciseID] = h
		}
		if n := len(h.sessoes); n == 0 || h.sessoes[n-1] != l.SessaoID {
			h.sessoes = append(h.sessoes, l.SessaoID)
			h.treinos = append(h.treinos, nil)
		}
		ultimo := len(h.treinos) - 1
		h.treinos[ultimo] = append(h.treinos[ultimo], SerieFeita{CargaKg: decimal(l.LoadKg), Reps: l.Reps.Int32})
	}

	atual := map[int64]float64{}
	naSessao := map[int64]map[int64]float64{} // sessão → exercício → %
	for id, h := range porExercicio {
		h.pontos = evolucaoDoExercicio(h.treinos)
		medidos := 0
		for _, p := range h.pontos {
			if p != nil {
				medidos++
			}
		}
		if medidos < 2 {
			continue
		}
		for i, p := range h.pontos {
			if p == nil {
				continue
			}
			atual[id] = p.Pct
			if naSessao[h.sessoes[i]] == nil {
				naSessao[h.sessoes[i]] = map[int64]float64{}
			}
			naSessao[h.sessoes[i]][id] = p.Pct
		}
	}

	geral := EvolucaoGeral{Exercicios: len(atual), Pontos: []PontoGeral{}}
	nivel := map[int64]float64{}
	vista := map[int64]bool{}
	for _, l := range linhas {
		mudou := naSessao[l.SessaoID]
		if vista[l.SessaoID] || mudou == nil {
			continue
		}
		vista[l.SessaoID] = true
		for id, pct := range mudou {
			nivel[id] = pct
		}
		soma := 0.0
		for _, pct := range nivel {
			soma += pct
		}
		p := PontoGeral{Data: l.StartedAt.Time.In(fuso).Format(formatoData), Pct: umaCasa(soma / float64(len(atual)))}
		// Dois treinos no mesmo dia são um ponto só, com o valor do fim do dia.
		if n := len(geral.Pontos); n > 0 && geral.Pontos[n-1].Data == p.Data {
			geral.Pontos[n-1] = p
		} else {
			geral.Pontos = append(geral.Pontos, p)
		}
	}
	return geral, atual
}
