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
}

// Tipos de evento conhecidos.
const TreinoConcluido = "workout.session_finished"

// Motivos do crédito: aparecem no extrato, e a tela traduz.
const (
	MotivoTreinoConcluido = "treino_concluido"
	MotivoRegistroExato   = "registro_exato"
	MotivoRecorde         = "recorde_pessoal"
)

// Credito é um lançamento de XP, devolvido ao módulo para ele mostrar o que rendeu.
type Credito struct {
	Atributo string `json:"atributo"`
	XP       int32  `json:"xp"`
	Motivo   string `json:"motivo"`
}

// TreinoConcluidoPayload é o que a academia conta quando um treino termina.
type TreinoConcluidoPayload struct {
	SessaoID      int64 `json:"sessao_id"`
	Series        int   `json:"series"`
	RegistroExato bool  `json:"registro_exato"`
	Recordes      int   `json:"recordes"`
}

type Motor struct {
	regras Regras
	fuso   *time.Location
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
	return &Motor{regras: r, fuso: fuso}, nil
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

	var creditos []Credito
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
	}
	for _, c := range creditos {
		if err := q.CreditarXP(ctx, db.CreditarXPParams{
			UserID: uid, EventID: evento, Attribute: c.Atributo, Amount: c.XP, Reason: c.Motivo,
		}); err != nil {
			return nil, err
		}
	}
	return creditos, nil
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
