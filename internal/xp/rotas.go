package xp

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Atributos em ordem fixa: a tela mostra todos, mesmo os que ainda estão em zero.
var Atributos = []string{"forca", "disciplina", "riqueza", "mente", "aventura"}

type Servico struct {
	motor   *Motor
	pool    *pgxpool.Pool
	q       *db.Queries
	usuario func(context.Context) (pgtype.UUID, bool)
}

func NovoServico(pool *pgxpool.Pool, motor *Motor, usuario func(context.Context) (pgtype.UUID, bool)) *Servico {
	return &Servico{motor: motor, pool: pool, q: db.New(pool), usuario: usuario}
}

type AtributoResumo struct {
	Atributo string `json:"atributo"`
	Nivel
}

type Lancamento struct {
	Atributo string `json:"atributo"`
	XP       int32  `json:"xp"`
	Motivo   string `json:"motivo"`
	// Nome da missão ou da meta, quando o crédito é de uma delas.
	Detalhe string `json:"detalhe"`
	Quando  string `json:"quando"`
}

type MissaoResumo struct {
	ID        string `json:"id"`
	Titulo    string `json:"titulo"`
	Descricao string `json:"descricao"`
	XP        int32  `json:"xp"`
	Feito     int    `json:"feito"`
	Meta      int    `json:"meta"`
	Cumprida  bool   `json:"cumprida"`
}

type SemanaResumo struct {
	Inicio       string         `json:"inicio"`
	Dias         int            `json:"dias"`
	Meta         int            `json:"meta"`
	XPMeta       int32          `json:"xp_meta"`
	MetaCumprida bool           `json:"meta_cumprida"`
	Missoes      []MissaoResumo `json:"missoes"`
}

type LigaResumo struct {
	Divisao  string   `json:"divisao"`
	Indice   int      `json:"indice"`
	Divisoes []string `json:"divisoes"`
	// Falta mínima, em dias abaixo da meta, para descer.
	DesceComFaltaDe int `json:"desce_com_falta_de"`
	// Semanas fechadas, da mais nova para a mais antiga (no máximo 8).
	Historico []SemanaDaLiga `json:"historico"`
}

type Resumo struct {
	Geral     Nivel            `json:"geral"`
	Patente   Patente          `json:"patente"`
	Atributos []AtributoResumo `json:"atributos"`
	Semana    SemanaResumo     `json:"semana"`
	Liga      LigaResumo       `json:"liga"`
	Extrato   []Lancamento     `json:"extrato"`
	// Conquistas aparecem todas, bloqueadas ou não, na ordem de regras.json.
	Conquistas []ConquistaResumo `json:"conquistas"`
}

func (s *Servico) Rotas() http.Handler {
	r := chi.NewRouter()
	r.Get("/", s.resumo)
	r.Put("/meta", s.mudarMeta)
	return r
}

func (s *Servico) resumo(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.usuario(r.Context())
	if !ok {
		jsonhttp.Erro(w, http.StatusUnauthorized, "você não está logado")
		return
	}
	resumo, err := s.Resumo(r.Context(), uid, time.Now())
	if err != nil {
		jsonhttp.ErroInterno(w, "resumo de XP", err)
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, resumo)
}

// Resumo é o que a tela de XP mostra: nível, patente, atributos, semana, liga e extrato.
func (s *Servico) Resumo(ctx context.Context, uid pgtype.UUID, agora time.Time) (Resumo, error) {
	somas, err := s.q.SomarXPPorAtributo(ctx, uid)
	if err != nil {
		return Resumo{}, err
	}
	porAtributo := map[string]int64{}
	var total int64
	for _, l := range somas {
		porAtributo[l.Attribute] = l.Total
		total += l.Total
	}
	resumo := Resumo{Geral: s.motor.Nivel(total), Extrato: []Lancamento{}}
	resumo.Patente = s.motor.Patente(resumo.Geral.Nivel)
	for _, a := range Atributos {
		resumo.Atributos = append(resumo.Atributos, AtributoResumo{Atributo: a, Nivel: s.motor.Nivel(porAtributo[a])})
	}
	ultimos, err := s.q.UltimosCreditos(ctx, db.UltimosCreditosParams{UserID: uid, Limit: 20})
	if err != nil {
		return Resumo{}, err
	}
	for _, l := range ultimos {
		resumo.Extrato = append(resumo.Extrato, Lancamento{
			Atributo: l.Attribute, XP: l.Amount, Motivo: l.Reason, Detalhe: l.Detalhe,
			Quando: l.OccurredAt.Time.Format("2006-01-02T15:04:05Z07:00"),
		})
	}
	if resumo.Semana, err = s.semana(ctx, uid, agora); err != nil {
		return Resumo{}, err
	}
	if resumo.Liga, err = s.liga(ctx, uid, agora); err != nil {
		return Resumo{}, err
	}
	if resumo.Conquistas, err = s.conquistas(ctx, uid, int(resumo.Geral.Nivel)); err != nil {
		return Resumo{}, err
	}
	return resumo, nil
}

func (s *Servico) semana(ctx context.Context, uid pgtype.UUID, agora time.Time) (SemanaResumo, error) {
	m := s.motor
	inicio := m.InicioDaSemana(agora)
	met, err := m.metricasDaSemana(ctx, s.q, uid, inicio)
	if err != nil {
		return SemanaResumo{}, err
	}
	metas, err := m.metas(ctx, s.q, uid)
	if err != nil {
		return SemanaResumo{}, err
	}
	data := inicio.Format(time.DateOnly)
	// Missão creditada continua cumprida mesmo se um treino for apagado depois.
	creditadas, err := s.q.ChavesDeEventos(ctx, db.ChavesDeEventosParams{UserID: uid, Type: MissaoCumprida, Prefixo: "missao:" + data + ":"})
	if err != nil {
		return SemanaResumo{}, err
	}
	metaCreditada, err := s.q.ChavesDeEventos(ctx, db.ChavesDeEventosParams{UserID: uid, Type: MetaCumprida, Prefixo: "semana:" + data})
	if err != nil {
		return SemanaResumo{}, err
	}
	sr := SemanaResumo{Inicio: data, Dias: met.Dias, Meta: m.MetaDaSemana(metas, inicio), XPMeta: m.regras.Semana.MetaCumprida, Missoes: []MissaoResumo{}}
	sr.MetaCumprida = len(metaCreditada) > 0 || sr.Dias >= sr.Meta
	for _, it := range m.MissoesDaSemana(inicio) {
		feito, meta := it.Progresso(met)
		cumprida := it.Cumprida(met)
		for _, c := range creditadas {
			if c == "missao:"+data+":"+it.ID {
				cumprida = true
			}
		}
		if cumprida && meta > 0 {
			feito = meta
		}
		sr.Missoes = append(sr.Missoes, MissaoResumo{
			ID: it.ID, Titulo: it.Titulo, Descricao: it.Descricao, XP: it.XP, Feito: feito, Meta: meta, Cumprida: cumprida,
		})
	}
	return sr, nil
}

func (s *Servico) liga(ctx context.Context, uid pgtype.UUID, agora time.Time) (LigaResumo, error) {
	m := s.motor
	linhas, err := s.q.MomentosDeTreino(ctx, uid)
	if err != nil {
		return LigaResumo{}, err
	}
	momentos := make([]time.Time, 0, len(linhas))
	for _, l := range linhas {
		momentos = append(momentos, l.Time)
	}
	metas, err := m.metas(ctx, s.q, uid)
	if err != nil {
		return LigaResumo{}, err
	}
	indice, semanas := m.Liga(m.SemanasFechadas(momentos, metas, agora))
	lr := LigaResumo{
		Divisao: m.regras.Liga.Divisoes[indice], Indice: indice, Divisoes: m.regras.Liga.Divisoes,
		DesceComFaltaDe: m.regras.Liga.DesceComFaltaDe, Historico: []SemanaDaLiga{},
	}
	for i := len(semanas) - 1; i >= 0 && len(lr.Historico) < 8; i-- {
		lr.Historico = append(lr.Historico, semanas[i])
	}
	return lr, nil
}

// mudarMeta troca a meta de dias a partir desta semana; as semanas passadas mantêm a meta
// delas. Se a semana já bateu a nova meta, o XP da meta entra na hora.
func (s *Servico) mudarMeta(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.usuario(r.Context())
	if !ok {
		jsonhttp.Erro(w, http.StatusUnauthorized, "você não está logado")
		return
	}
	var pedido struct {
		Dias int `json:"dias"`
	}
	if !jsonhttp.Ler(w, r, &pedido) {
		return
	}
	if pedido.Dias < 1 || pedido.Dias > 7 {
		jsonhttp.Erro(w, http.StatusBadRequest, "a meta precisa ficar entre 1 e 7 dias por semana")
		return
	}
	if err := s.MudarMeta(r.Context(), uid, pedido.Dias, time.Now()); err != nil {
		jsonhttp.ErroInterno(w, "mudar meta", err)
		return
	}
	s.resumo(w, r)
}

// MudarMeta troca a meta de dias de treino por semana a partir desta semana e reavalia a
// semana atual. Quem chama confere que dias está entre 1 e 7.
func (s *Servico) MudarMeta(ctx context.Context, uid pgtype.UUID, dias int, agora time.Time) error {
	if dias < 1 || dias > 7 {
		return errors.New("meta fora de 1 a 7 dias")
	}
	inicio := s.motor.InicioDaSemana(agora)
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.SalvarMetaSemanal(ctx, db.SalvarMetaSemanalParams{
			UserID: uid, ValidFrom: pgtype.Date{Time: time.Date(inicio.Year(), inicio.Month(), inicio.Day(), 0, 0, 0, 0, time.UTC), Valid: true},
			Days: int16(dias),
		}); err != nil {
			return err
		}
		_, err := s.motor.AvaliarSemana(ctx, q, uid, agora)
		return err
	})
}
