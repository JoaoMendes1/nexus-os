package servidormcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/JoaoMendes1/nexus-os/internal/academia"
)

// As ferramentas do MVP: consultar o treino do dia e a última vez de um exercício, começar
// treino e registrar série. Concluir o treino fica no app, onde o resumo de XP aparece.

type semEntrada struct{}

type entradaExercicio struct {
	Exercicio string `json:"exercicio" jsonschema:"nome do exercício como o usuário disse; maiúsculas e acentos não importam"`
}

type entradaComecar struct {
	Treino string `json:"treino,omitempty" jsonschema:"nome do treino do plano (ex.: Push A); vazio começa o próximo da sequência"`
}

type entradaSerie struct {
	Exercicio      string   `json:"exercicio" jsonschema:"nome do exercício como o usuário disse"`
	CargaKg        *float64 `json:"carga_kg,omitempty" jsonschema:"carga total em kg"`
	CargaPorLadoKg *float64 `json:"carga_por_lado_kg,omitempty" jsonschema:"carga de um lado em kg (halteres, aparelho por lado); o total é o dobro"`
	Reps           *int32   `json:"reps,omitempty" jsonschema:"repetições feitas (ou segundos, em exercício por tempo)"`
	RIR            *int32   `json:"rir,omitempty" jsonschema:"repetições em reserva, só se o usuário disser"`
}

func (s *Servidor) registrarFerramentas() {
	ferramenta(s, "treino_do_dia", EscopoLer,
		"Mostra o treino em andamento (exercícios, alvo do plano, séries feitas, última vez e sugestão de progressão) "+
			"ou, sem treino aberto, a recomendação de hoje: o treino, o motivo (mostre ao usuário) e cada exercício com "+
			"a meta do plano, a última vez e a sugestão de carga. A recomendação olha há quanto tempo cada grupo muscular "+
			"está parado, o treino de ontem e as prioridades do plano; o usuário pode escolher outro. "+
			"Cargas em kg, no total; por_lado indica halter ou aparelho com carga por lado.",
		func(ctx context.Context, c chamador, _ semEntrada) (string, error) {
			e, err := s.academia.EstadoDoTreino(ctx, c.uid)
			if err != nil {
				return "", err
			}
			return emJSON(e)
		})

	ferramenta(s, "ultima_vez", EscopoLer,
		"Histórico de um exercício: as séries do último treino em que foi feito e os recordes (maior carga por número de reps).",
		func(ctx context.Context, c chamador, in entradaExercicio) (string, error) {
			ex, err := s.academia.ExercicioPorNome(ctx, c.uid, in.Exercicio)
			if err != nil {
				return "", err
			}
			h, err := s.academia.HistoricoDoExercicio(ctx, c.uid, ex.ID)
			if err != nil {
				return "", err
			}
			resposta := map[string]any{"exercicio": h.Exercicio, "recordes": h.Recordes, "ultima_vez": nil, "treinos_feitos": len(h.Treinos)}
			if n := len(h.Treinos); n > 0 {
				resposta["ultima_vez"] = h.Treinos[n-1]
			}
			return emJSON(resposta)
		})

	ferramenta(s, "comecar_treino", EscopoRegistrar,
		"Começa um treino do plano: o indicado, ou o recomendado para hoje se nenhum for dito. Falha se já houver um treino em andamento.",
		func(ctx context.Context, c chamador, in entradaComecar) (string, error) {
			e, err := s.academia.EstadoDoTreino(ctx, c.uid)
			if err != nil {
				return "", err
			}
			var id *int64
			if in.Treino == "" {
				if e.Proximo == nil {
					return "", &academia.Erro{Status: http.StatusNotFound, Mensagem: "não há plano ativo; diga qual treino começar ou importe um plano no app"}
				}
				id = &e.Proximo.ID
			} else {
				nomes := make([]string, 0, len(e.Treinos))
				for _, t := range e.Treinos {
					nomes = append(nomes, t.Nome)
				}
				nome, ok := academia.EscolherPorNome(nomes, in.Treino)
				if !ok {
					return "", &academia.Erro{Status: http.StatusNotFound, Mensagem: fmt.Sprintf("nenhum treino do plano chamado %q; os treinos são: %v", in.Treino, nomes)}
				}
				for _, t := range e.Treinos {
					if t.Nome == nome {
						id = &t.ID
					}
				}
			}
			if err := s.academia.Comecar(ctx, c.uid, id); err != nil {
				return "", err
			}
			e, err = s.academia.EstadoDoTreino(ctx, c.uid)
			if err != nil {
				return "", err
			}
			return emJSON(e)
		})

	ferramenta(s, "registrar_serie", EscopoRegistrar,
		"Registra uma série no treino em andamento, com a carga e as reps que o usuário disse. Se o exercício não estiver no "+
			"treino, ele entra no fim. Informe carga_kg (total) ou carga_por_lado_kg, nunca os dois.",
		func(ctx context.Context, c chamador, in entradaSerie) (string, error) {
			if in.CargaKg != nil && in.CargaPorLadoKg != nil {
				return "", &academia.Erro{Status: http.StatusBadRequest, Mensagem: "informe carga_kg ou carga_por_lado_kg, não os dois"}
			}
			carga := in.CargaKg
			if in.CargaPorLadoKg != nil {
				total := *in.CargaPorLadoKg * 2
				carga = &total
			}
			nome, err := s.academia.RegistrarPorNome(ctx, c.uid, in.Exercicio, academia.ValoresPorNome{CargaKg: carga, Reps: in.Reps, RIR: in.RIR})
			if err != nil {
				return "", err
			}
			e, err := s.academia.EstadoDoTreino(ctx, c.uid)
			if err != nil {
				return "", err
			}
			// Devolve as séries de hoje do exercício, para o Claude confirmar com o usuário.
			var series any
			if e.Sessao != nil {
				for _, it := range e.Sessao.Exercicios {
					if it.Exercicio.Nome == nome {
						series = it.Series
					}
				}
			}
			return emJSON(map[string]any{"registrado_em": nome, "series_de_hoje": series})
		})
}

func emJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	return string(b), err
}
