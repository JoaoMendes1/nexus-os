package xp

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

// Conquistas são marcos permanentes da academia, calculados dos eventos já gravados. Não
// rendem XP: só mostram a trajetória. Todas medem constância e registro (treinos, metas,
// registro exato, recordes), nunca volume de um dia.

// ItemConquista é uma conquista configurada em regras.json.
type ItemConquista struct {
	ID        string `json:"id"`
	Tipo      string `json:"tipo"`
	Meta      int    `json:"meta"`
	Titulo    string `json:"titulo"`
	Descricao string `json:"descricao"`
	Icone     string `json:"icone"`
}

// ConquistaResumo aparece na tela mesmo bloqueada, com o progresso até a meta.
type ConquistaResumo struct {
	ID           string `json:"id"`
	Titulo       string `json:"titulo"`
	Descricao    string `json:"descricao"`
	Icone        string `json:"icone"`
	Feito        int    `json:"feito"`
	Meta         int    `json:"meta"`
	Desbloqueada bool   `json:"desbloqueada"`
}

// Tipos de conquista aceitos em regras.json.
var tiposDeConquista = map[string]bool{
	"treinos": true, "treinos_exatos": true, "treinos_completos": true, "recordes": true,
	"metas_semanais": true, "missoes_cumpridas": true, "dias_atividade": true, "nivel": true,
}

// contadoresDeConquista reúne os números que as conquistas comparam com a meta.
type contadoresDeConquista map[string]int

// avaliarConquistas compara cada conquista com os contadores, na ordem de regras.json.
func avaliarConquistas(itens []ItemConquista, c contadoresDeConquista) []ConquistaResumo {
	lista := make([]ConquistaResumo, 0, len(itens))
	for _, it := range itens {
		feito := min(c[it.Tipo], it.Meta)
		lista = append(lista, ConquistaResumo{
			ID: it.ID, Titulo: it.Titulo, Descricao: it.Descricao, Icone: it.Icone,
			Feito: feito, Meta: it.Meta, Desbloqueada: feito >= it.Meta,
		})
	}
	return lista
}

func (s *Servico) conquistas(ctx context.Context, uid pgtype.UUID, nivel int) ([]ConquistaResumo, error) {
	r, err := s.q.ResumoDeEventosDoUsuario(ctx, uid)
	if err != nil {
		return nil, err
	}
	c := contadoresDeConquista{
		"treinos": int(r.Treinos), "treinos_exatos": int(r.TreinosExatos), "treinos_completos": int(r.TreinosCompletos),
		"recordes": int(r.Recordes), "metas_semanais": int(r.MetasSemanais), "missoes_cumpridas": int(r.MissoesCumpridas),
		"dias_atividade": int(r.DiasAtividade), "nivel": nivel,
	}
	return avaliarConquistas(s.motor.regras.Conquistas, c), nil
}
