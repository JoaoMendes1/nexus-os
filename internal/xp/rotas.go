package xp

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Atributos em ordem fixa: a tela mostra todos, mesmo os que ainda estão em zero.
var Atributos = []string{"forca", "disciplina", "riqueza", "mente", "aventura"}

type Servico struct {
	motor   *Motor
	q       *db.Queries
	usuario func(context.Context) (pgtype.UUID, bool)
}

func NovoServico(pool *pgxpool.Pool, motor *Motor, usuario func(context.Context) (pgtype.UUID, bool)) *Servico {
	return &Servico{motor: motor, q: db.New(pool), usuario: usuario}
}

type AtributoResumo struct {
	Atributo string `json:"atributo"`
	Nivel
}

type Lancamento struct {
	Atributo string `json:"atributo"`
	XP       int32  `json:"xp"`
	Motivo   string `json:"motivo"`
	Quando   string `json:"quando"`
}

type Resumo struct {
	Geral     Nivel            `json:"geral"`
	Atributos []AtributoResumo `json:"atributos"`
	Extrato   []Lancamento     `json:"extrato"`
}

func (s *Servico) Rotas() http.Handler {
	r := chi.NewRouter()
	r.Get("/", s.resumo)
	return r
}

func (s *Servico) resumo(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.usuario(r.Context())
	if !ok {
		jsonhttp.Erro(w, http.StatusUnauthorized, "você não está logado")
		return
	}
	somas, err := s.q.SomarXPPorAtributo(r.Context(), uid)
	if err != nil {
		jsonhttp.ErroInterno(w, "somar XP", err)
		return
	}
	porAtributo := map[string]int64{}
	var total int64
	for _, l := range somas {
		porAtributo[l.Attribute] = l.Total
		total += l.Total
	}
	resumo := Resumo{Geral: s.motor.Nivel(total), Extrato: []Lancamento{}}
	for _, a := range Atributos {
		resumo.Atributos = append(resumo.Atributos, AtributoResumo{Atributo: a, Nivel: s.motor.Nivel(porAtributo[a])})
	}
	ultimos, err := s.q.UltimosCreditos(r.Context(), db.UltimosCreditosParams{UserID: uid, Limit: 20})
	if err != nil {
		jsonhttp.ErroInterno(w, "extrato de XP", err)
		return
	}
	for _, l := range ultimos {
		resumo.Extrato = append(resumo.Extrato, Lancamento{
			Atributo: l.Attribute, XP: l.Amount, Motivo: l.Reason, Quando: l.OccurredAt.Time.Format("2006-01-02T15:04:05Z07:00"),
		})
	}
	jsonhttp.Escrever(w, http.StatusOK, resumo)
}
