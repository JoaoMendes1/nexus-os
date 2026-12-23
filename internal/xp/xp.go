// Package xp é o motor de gamificação: recebe eventos dos módulos e decide o XP. Os
// módulos só contam o que aconteceu; quanto vale cada coisa está em regras.json.
package xp

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	// Base de fusos dentro do binário: a imagem Alpine não tem /usr/share/zoneinfo, e sem
	// isso o fuso das regras não carrega e o servidor não sobe. Custa uns 450 KB.
	_ "time/tzdata"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
)

//go:embed regras.json
var regrasPadrao []byte

type Regras struct {
	Fuso  string `json:"fuso"`
	Nivel struct {
		Base       int64 `json:"base"`
		Incremento int64 `json:"incremento"`
	} `json:"nivel"`
	Treino struct {
		Atributo          string `json:"atributo"`
		Concluido         int32  `json:"concluido"`
		RegistroExato     int32  `json:"registro_exato"`
		RecordePessoal    int32  `json:"recorde_pessoal"`
		RecordesPorTreino int    `json:"recordes_por_treino"`
	} `json:"treino"`
	// Atividade fora do plano (cardio, abdominal...): um bônus pequeno por dia (#39).
	Atividade struct {
		Atributo string `json:"atributo"`
		XP       int32  `json:"xp"`
	} `json:"atividade"`
	Patentes []FaixaPatente `json:"patentes"`
	Semana   RegrasSemana   `json:"semana"`
	Liga     RegrasLiga     `json:"liga"`
	Missoes  []ItemMissao   `json:"missoes"`
	// Conquistas são marcos permanentes; não rendem XP (conquistas.go).
	Conquistas []ItemConquista `json:"conquistas"`
}

// Tipos de evento conhecidos.
const (
	TreinoConcluido = "workout.session_finished"
	// Atividade fora do plano registrada num dia. A chave é o dia ("dia:AAAA-MM-DD"), então só
	// a primeira atividade de cada dia rende: mais atividades não dão mais XP.
	AtividadeRegistrada = "activity.logged"
	// Gravados pelo próprio motor, quando um treino fecha a meta ou uma missão da semana.
	MissaoCumprida = "mission.completed"
	MetaCumprida   = "week.goal_met"
)

// Motivos do crédito: aparecem no extrato, e a tela traduz.
const (
	MotivoTreinoConcluido = "treino_concluido"
	MotivoRegistroExato   = "registro_exato"
	MotivoRecorde         = "recorde_pessoal"
	MotivoMissao          = "missao_semanal"
	MotivoMeta            = "meta_semanal"
	MotivoAtividade       = "atividade_extra"
)

// Credito é um lançamento de XP, devolvido ao módulo para ele mostrar o que rendeu.
type Credito struct {
	Atributo string `json:"atributo"`
	XP       int32  `json:"xp"`
	Motivo   string `json:"motivo"`
}

// TreinoConcluidoPayload é o que a academia conta quando um treino termina.
// Os campos depois de Recordes alimentam as missões da semana.
type TreinoConcluidoPayload struct {
	SessaoID      int64 `json:"sessao_id"`
	Series        int   `json:"series"`
	RegistroExato bool  `json:"registro_exato"`
	Recordes      int   `json:"recordes"`
	// Grupos musculares com série neste treino, e os do plano ativo naquele momento.
	Grupos        []string `json:"grupos,omitempty"`
	GruposDoPlano []string `json:"grupos_do_plano,omitempty"`
	// Exercícios com mais carga ou mais reps que na última vez em que foram feitos.
	Melhorados int `json:"melhorados,omitempty"`
	// Treino do plano com todas as séries previstas feitas.
	Completo bool `json:"completo,omitempty"`
}

// marcoDaSemana é o payload dos eventos de missão e de meta: o título aparece no extrato.
type marcoDaSemana struct {
	Semana string `json:"semana"`
	Missao string `json:"missao,omitempty"`
	Titulo string `json:"titulo"`
}

type Motor struct {
	regras        Regras
	fuso          *time.Location
	inicioRodizio time.Time
}

// NovoMotor lê as regras embutidas no binário.
func NovoMotor() (*Motor, error) {
	return NovoMotorCom(regrasPadrao)
}

func NovoMotorCom(conteudo []byte) (*Motor, error) {
	var r Regras
	if err := json.Unmarshal(conteudo, &r); err != nil {
		return nil, fmt.Errorf("xp: regras.json inválido: %w", err)
	}
	fuso, err := time.LoadLocation(r.Fuso)
	if err != nil {
		return nil, fmt.Errorf("xp: fuso %q: %w", r.Fuso, err)
	}
	if r.Nivel.Base <= 0 || r.Nivel.Incremento < 0 {
		return nil, errors.New("xp: nível precisa de base positiva")
	}
	if len(r.Patentes) == 0 || r.Patentes[0].NivelMinimo > 1 {
		return nil, errors.New("xp: a primeira patente precisa começar no nível 1")
	}
	if len(r.Liga.Divisoes) == 0 || r.Liga.DesceComFaltaDe < 1 {
		return nil, errors.New("xp: liga precisa de divisões e de uma falta mínima para descer")
	}
	if r.Semana.MetaPadrao < 1 || r.Semana.MetaPadrao > 7 || r.Semana.MissoesPorSemana < 0 {
		return nil, errors.New("xp: meta padrão precisa ficar entre 1 e 7 dias")
	}
	vistos := map[string]bool{}
	for _, it := range r.Missoes {
		if it.ID == "" || vistos[it.ID] || it.XP <= 0 {
			return nil, fmt.Errorf("xp: missão %q repetida, sem id ou sem XP", it.ID)
		}
		vistos[it.ID] = true
	}
	conquistas := map[string]bool{}
	for _, c := range r.Conquistas {
		if c.ID == "" || conquistas[c.ID] || c.Meta < 1 || !tiposDeConquista[c.Tipo] {
			return nil, fmt.Errorf("xp: conquista %q repetida, sem id, sem meta ou de tipo desconhecido", c.ID)
		}
		conquistas[c.ID] = true
	}
	m := &Motor{regras: r, fuso: fuso}
	inicio, err := time.ParseInLocation(time.DateOnly, r.Semana.InicioDoRodizio, fuso)
	if err != nil {
		return nil, fmt.Errorf("xp: inicio_do_rodizio: %w", err)
	}
	m.inicioRodizio = m.InicioDaSemana(inicio)
	return m, nil
}

// Fuso é o fuso das regras: "hoje" e "ontem" do usuário são contados nele.
func (m *Motor) Fuso() *time.Location { return m.fuso }

// Emitir grava o evento e credita o XP que as regras mandam, dentro da transação do
// módulo (q): o treino concluído e o XP dele entram juntos, ou nenhum dos dois. O mesmo
// fato (tipo + chave) só conta uma vez.
func (m *Motor) Emitir(ctx context.Context, q *db.Queries, uid pgtype.UUID, tipo, chave string, quando time.Time, payload any) ([]Credito, error) {
	dados, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	evento, err := q.GravarEvento(ctx, db.GravarEventoParams{
		UserID: uid, Type: tipo, SourceKey: chave, Payload: dados,
		OccurredAt: pgtype.Timestamptz{Time: quando, Valid: true},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil // fato já contado
	}
	if err != nil {
		return nil, err
	}

	var creditos, extra []Credito
	switch tipo {
	case TreinoConcluido:
		var p TreinoConcluidoPayload
		if err := json.Unmarshal(dados, &p); err != nil {
			return nil, err
		}
		creditos, err = m.treinoConcluido(ctx, q, uid, quando, p)
		if err != nil {
			return nil, err
		}
		if creditos == nil && p.Series > 0 {
			// Segundo treino do dia (ex.: abdominal avulso no dia do Pull B): não rende de novo
			// o treino, mas conta como a atividade extra do dia, se ainda não houve uma (#39).
			inicio, _ := m.dia(quando)
			// Emitir já credita no evento da atividade; aqui só volta para a resposta.
			extra, err = m.Emitir(ctx, q, uid, AtividadeRegistrada, "dia:"+inicio.Format(time.DateOnly), quando,
				map[string]any{"sessao_id": p.SessaoID})
			if err != nil {
				return nil, err
			}
		}
	case AtividadeRegistrada:
		if a := m.regras.Atividade; a.XP > 0 {
			creditos = []Credito{{Atributo: a.Atributo, XP: a.XP, Motivo: MotivoAtividade}}
		}
	}
	if err := creditar(ctx, q, uid, evento, creditos); err != nil {
		return nil, err
	}
	creditos = append(creditos, extra...)
	if tipo == TreinoConcluido {
		// O treino pode ter fechado a meta ou uma missão da semana dele.
		daSemana, err := m.AvaliarSemana(ctx, q, uid, quando)
		if err != nil {
			return nil, err
		}
		creditos = append(creditos, daSemana...)
	}
	return creditos, nil
}

// CreditosDoDia é o XP que o dia de "quando" rendeu: treino, atividade, missões e meta.
func (m *Motor) CreditosDoDia(ctx context.Context, q *db.Queries, uid pgtype.UUID, quando time.Time) ([]Credito, error) {
	inicio, fim := m.dia(quando)
	linhas, err := q.CreditosNoIntervalo(ctx, db.CreditosNoIntervaloParams{
		UserID: uid, Desde: pgtype.Timestamptz{Time: inicio, Valid: true}, Ate: pgtype.Timestamptz{Time: fim, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	creditos := make([]Credito, 0, len(linhas))
	for _, l := range linhas {
		creditos = append(creditos, Credito{Atributo: l.Attribute, XP: l.Amount, Motivo: l.Reason})
	}
	return creditos, nil
}

func creditar(ctx context.Context, q *db.Queries, uid pgtype.UUID, evento int64, creditos []Credito) error {
	for _, c := range creditos {
		if err := q.CreditarXP(ctx, db.CreditarXPParams{
			UserID: uid, EventID: evento, Attribute: c.Atributo, Amount: c.XP, Reason: c.Motivo,
		}); err != nil {
			return err
		}
	}
	return nil
}

// AvaliarSemana confere a semana de "quando" e credita a meta de dias e as missões que já
// foram cumpridas. Cada uma é um evento com chave própria, então conferir de novo nunca
// credita duas vezes; o que já foi creditado fica, mesmo que um treino seja apagado depois.
func (m *Motor) AvaliarSemana(ctx context.Context, q *db.Queries, uid pgtype.UUID, quando time.Time) ([]Credito, error) {
	inicio := m.InicioDaSemana(quando)
	semana := inicio.Format(time.DateOnly)
	met, err := m.metricasDaSemana(ctx, q, uid, inicio)
	if err != nil {
		return nil, err
	}
	metas, err := m.metas(ctx, q, uid)
	if err != nil {
		return nil, err
	}
	atributo := m.regras.Semana.Atributo
	var creditos []Credito
	marcar := func(tipo, chave string, marco marcoDaSemana, c Credito) error {
		dados, err := json.Marshal(marco)
		if err != nil {
			return err
		}
		evento, err := q.GravarEvento(ctx, db.GravarEventoParams{
			UserID: uid, Type: tipo, SourceKey: chave, Payload: dados,
			OccurredAt: pgtype.Timestamptz{Time: quando, Valid: true},
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // já creditada
		}
		if err != nil {
			return err
		}
		creditos = append(creditos, c)
		return creditar(ctx, q, uid, evento, []Credito{c})
	}
	if meta := m.MetaDaSemana(metas, inicio); met.Dias >= meta {
		titulo := fmt.Sprintf("Meta de %d dias", meta)
		if err := marcar(MetaCumprida, "semana:"+semana, marcoDaSemana{Semana: semana, Titulo: titulo},
			Credito{Atributo: atributo, XP: m.regras.Semana.MetaCumprida, Motivo: MotivoMeta}); err != nil {
			return nil, err
		}
	}
	for _, it := range m.MissoesDaSemana(inicio) {
		if !it.Cumprida(met) {
			continue
		}
		if err := marcar(MissaoCumprida, "missao:"+semana+":"+it.ID, marcoDaSemana{Semana: semana, Missao: it.ID, Titulo: it.Titulo},
			Credito{Atributo: atributo, XP: it.XP, Motivo: MotivoMissao}); err != nil {
			return nil, err
		}
	}
	return creditos, nil
}

func (m *Motor) metricasDaSemana(ctx context.Context, q *db.Queries, uid pgtype.UUID, inicio time.Time) (Metricas, error) {
	linhas, err := q.TreinosNoIntervalo(ctx, db.TreinosNoIntervaloParams{
		UserID: uid,
		Desde:  pgtype.Timestamptz{Time: inicio, Valid: true},
		Ate:    pgtype.Timestamptz{Time: inicio.AddDate(0, 0, 7), Valid: true},
	})
	if err != nil {
		return Metricas{}, err
	}
	treinos := make([]TreinoDaSemana, 0, len(linhas))
	for _, l := range linhas {
		var p TreinoConcluidoPayload
		if err := json.Unmarshal(l.Payload, &p); err != nil {
			return Metricas{}, err
		}
		treinos = append(treinos, TreinoDaSemana{Quando: l.OccurredAt.Time, Payload: p})
	}
	return m.Metricas(treinos), nil
}

func (m *Motor) metas(ctx context.Context, q *db.Queries, uid pgtype.UUID) ([]Meta, error) {
	linhas, err := q.MetasSemanais(ctx, uid)
	if err != nil {
		return nil, err
	}
	metas := make([]Meta, 0, len(linhas))
	for _, l := range linhas {
		d := l.ValidFrom.Time
		metas = append(metas, Meta{Desde: time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, m.fuso), Dias: int(l.Days)})
	}
	return metas, nil
}

// treinoConcluido: XP premia constância e registro, não volume. Só o primeiro treino do
// dia rende; o segundo fica registrado, sem XP.
func (m *Motor) treinoConcluido(ctx context.Context, q *db.Queries, uid pgtype.UUID, quando time.Time, p TreinoConcluidoPayload) ([]Credito, error) {
	r := m.regras.Treino
	if p.Series == 0 {
		return nil, nil
	}
	inicio, fim := m.dia(quando)
	jaRendeu, err := q.HouveCreditoNoIntervalo(ctx, db.HouveCreditoNoIntervaloParams{
		UserID: uid, Type: TreinoConcluido, Reason: MotivoTreinoConcluido,
		Desde: pgtype.Timestamptz{Time: inicio, Valid: true}, Ate: pgtype.Timestamptz{Time: fim, Valid: true},
	})
	if err != nil || jaRendeu {
		return nil, err
	}
	creditos := []Credito{{Atributo: r.Atributo, XP: r.Concluido, Motivo: MotivoTreinoConcluido}}
	if p.RegistroExato {
		creditos = append(creditos, Credito{Atributo: r.Atributo, XP: r.RegistroExato, Motivo: MotivoRegistroExato})
	}
	for range min(p.Recordes, r.RecordesPorTreino) {
		creditos = append(creditos, Credito{Atributo: r.Atributo, XP: r.RecordePessoal, Motivo: MotivoRecorde})
	}
	return creditos, nil
}

// dia devolve o começo e o fim do dia de "quando" no fuso do usuário.
func (m *Motor) dia(quando time.Time) (time.Time, time.Time) {
	t := quando.In(m.fuso)
	inicio := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, m.fuso)
	return inicio, inicio.AddDate(0, 0, 1)
}

// Nivel transforma XP acumulado em nível. Passar do nível N para o N+1 custa
// base + incremento × (N − 1): cada nível pede um pouco mais que o anterior.
type Nivel struct {
	Nivel     int64 `json:"nivel"`
	XP        int64 `json:"xp"`
	XPNoNivel int64 `json:"xp_no_nivel"`
	XPDoNivel int64 `json:"xp_do_nivel"`
}

func (m *Motor) Nivel(xp int64) Nivel {
	n := Nivel{Nivel: 1, XP: xp}
	resto := xp
	for {
		custo := m.regras.Nivel.Base + m.regras.Nivel.Incremento*(n.Nivel-1)
		if resto < custo {
			n.XPNoNivel, n.XPDoNivel = resto, custo
			return n
		}
		resto -= custo
		n.Nivel++
	}
}
