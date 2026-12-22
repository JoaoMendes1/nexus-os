package academia

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
)

// Histórico por período: o que foi feito entre duas datas, com detalhe série por
// série, o cardio e os descansos marcados. Existe para o Claude (ferramenta `historico` do
// MCP): o `treino_do_dia` só traz a semana atual, e o Claude lia aquilo como se fosse tudo.
// Por isso a resposta sempre traz também o resumo de tudo o que existe, fora do período.

const (
	diasPadraoDoHistorico  = 30
	diasMaximosDoHistorico = 366
)

// Historico é a resposta da ferramenta.
type Historico struct {
	De        string              `json:"de"`  // AAAA-MM-DD, incluído
	Ate       string              `json:"ate"` // AAAA-MM-DD, incluído
	Treinos   []TreinoDoHistorico `json:"treinos"`
	Cardio    []Cardio            `json:"cardio"`
	Descansos []DescansoMarcado   `json:"descansos_marcados"`
	// Tudo, sem olhar o período: diz se o que não aparece está fora dele ou não existe.
	Geral ResumoGeral `json:"tudo_registrado"`
}

type TreinoDoHistorico struct {
	SessaoID   int64                  `json:"sessao_id"` // para corrigir o treino (corrigir_treino)
	Data       string                 `json:"data"`      // AAAA-MM-DD no fuso do usuário
	Treino     *string                `json:"treino"`
	Importado  bool                   `json:"importado"`
	Notas      *string                `json:"notas"`
	Exercicios []ExercicioDoHistorico `json:"exercicios"`
}

type ExercicioDoHistorico struct {
	Nome    string          `json:"nome"`
	PorLado bool            `json:"por_lado"`
	Notas   *string         `json:"notas"`
	Pulado  *string         `json:"pulado,omitempty"` // motivo, quando o usuário pulou ou parou no meio
	Series  []SerieAnterior `json:"series"`           // pode vir vazia: aí as notas ou o motivo do pulo dizem o porquê
}

type DescansoMarcado struct {
	Data   string  `json:"data"`
	Motivo *string `json:"motivo"`
}

type ResumoGeral struct {
	Treinos        int     `json:"treinos"`
	PrimeiroTreino *string `json:"primeiro_treino"`
	UltimoTreino   *string `json:"ultimo_treino"`
	Cardios        int     `json:"cardios"`
	PrimeiroCardio *string `json:"primeiro_cardio"`
	UltimoCardio   *string `json:"ultimo_cardio"`
}

// periodoDoHistorico resolve o período pedido. As datas aceitam o mesmo que DiaDito
// (AAAA-MM-DD, hoje, ontem, nome do dia). Sem "ate", é hoje; sem "de", 30 dias antes de "ate".
func periodoDoHistorico(de, ate string, agora time.Time, fuso *time.Location) (time.Time, time.Time, error) {
	var fim time.Time
	if ate == "" {
		fim = diaLocal(agora, fuso)
	} else {
		d, err := DiaDito(ate, agora, fuso)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		fim, _ = time.ParseInLocation(formatoData, d, fuso)
	}
	inicio := fim.AddDate(0, 0, -(diasPadraoDoHistorico - 1))
	if de != "" {
		d, err := DiaDito(de, agora, fuso)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		inicio, _ = time.ParseInLocation(formatoData, d, fuso)
	}
	if inicio.After(fim) {
		return time.Time{}, time.Time{}, invalido("o início do período vem depois do fim")
	}
	if diasEntre(inicio, fim) >= diasMaximosDoHistorico {
		return time.Time{}, time.Time{}, invalido("período longo demais; peça no máximo um ano")
	}
	return inicio, fim, nil
}

// HistoricoDoPeriodo lê o que foi feito entre de e ate (incluídos).
func (s *Servico) HistoricoDoPeriodo(ctx context.Context, uid pgtype.UUID, de, ate string, agora time.Time) (Historico, error) {
	fuso := s.emissor.Fuso()
	inicio, fim, err := periodoDoHistorico(de, ate, agora, fuso)
	if err != nil {
		return Historico{}, err
	}
	h := Historico{
		De: inicio.Format(formatoData), Ate: fim.Format(formatoData),
		Treinos: []TreinoDoHistorico{}, Cardio: []Cardio{}, Descansos: []DescansoMarcado{},
	}

	instante := func(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
	linhas, err := s.q.SeriesDoPeriodo(ctx, db.SeriesDoPeriodoParams{
		UserID: uid, De: instante(inicio), Ate: instante(fim.AddDate(0, 0, 1)),
	})
	if err != nil {
		return Historico{}, err
	}
	h.Treinos = montarTreinosDoHistorico(linhas, fuso)

	data := func(t time.Time) pgtype.Date {
		return pgtype.Date{Time: time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), Valid: true}
	}
	cardio, err := s.q.CardioDoPeriodo(ctx, db.CardioDoPeriodoParams{UserID: uid, De: data(inicio), Ate: data(fim)})
	if err != nil {
		return Historico{}, err
	}
	peso, err := s.pesoAtual(ctx, uid)
	if err != nil {
		return Historico{}, err
	}
	for _, c := range cardio {
		h.Cardio = append(h.Cardio, cardioDaLinha(c, peso))
	}
	descansos, err := s.q.DescansosDoPeriodo(ctx, db.DescansosDoPeriodoParams{UserID: uid, De: data(inicio), Ate: data(fim)})
	if err != nil {
		return Historico{}, err
	}
	for _, d := range descansos {
		h.Descansos = append(h.Descansos, DescansoMarcado{Data: d.Day.Time.Format(formatoData), Motivo: texto(d.Reason)})
	}

	h.Geral, err = s.ResumoGeral(ctx, uid)
	return h, err
}

// ResumoGeral conta tudo o que está registrado, do primeiro ao último dia.
func (s *Servico) ResumoGeral(ctx context.Context, uid pgtype.UUID) (ResumoGeral, error) {
	fuso := s.emissor.Fuso()
	r, err := s.q.ResumoDoHistorico(ctx, uid)
	if err != nil {
		return ResumoGeral{}, err
	}
	dia := func(t pgtype.Timestamptz) *string {
		if !t.Valid {
			return nil
		}
		d := diaLocal(t.Time, fuso).Format(formatoData)
		return &d
	}
	data := func(d pgtype.Date) *string {
		if !d.Valid {
			return nil
		}
		t := d.Time.Format(formatoData)
		return &t
	}
	return ResumoGeral{
		Treinos: int(r.Treinos), PrimeiroTreino: dia(r.PrimeiroTreino), UltimoTreino: dia(r.UltimoTreino),
		Cardios: int(r.Cardios), PrimeiroCardio: data(r.PrimeiroCardio), UltimoCardio: data(r.UltimoCardio),
	}, nil
}

// montarTreinosDoHistorico junta as linhas (uma por série, ou uma por exercício sem série,
// ou uma por treino sem exercício) em treinos e exercícios, na ordem em que vieram.
func montarTreinosDoHistorico(linhas []db.SeriesDoPeriodoRow, fuso *time.Location) []TreinoDoHistorico {
	treinos := []TreinoDoHistorico{}
	var sessaoAtual, itemAtual int64 = -1, -1
	for _, l := range linhas {
		if l.SessaoID != sessaoAtual {
			sessaoAtual, itemAtual = l.SessaoID, -1
			treinos = append(treinos, TreinoDoHistorico{
				SessaoID: l.SessaoID,
				Data:     diaLocal(l.StartedAt.Time, fuso).Format(formatoData), Treino: texto(nomeDaSessao(l.Treino, l.Variation)),
				Importado: l.Imported, Notas: texto(l.NotasTreino), Exercicios: []ExercicioDoHistorico{},
			})
		}
		t := &treinos[len(treinos)-1]
		if !l.ItemID.Valid {
			continue
		}
		if l.ItemID.Int64 != itemAtual {
			itemAtual = l.ItemID.Int64
			t.Exercicios = append(t.Exercicios, ExercicioDoHistorico{
				Nome: l.Exercicio.String, PorLado: l.PerSide.Bool, Notas: texto(l.NotasExercicio), Pulado: texto(l.SkipReason), Series: []SerieAnterior{},
			})
		}
		if !l.SetNumber.Valid {
			continue
		}
		e := &t.Exercicios[len(t.Exercicios)-1]
		e.Series = append(e.Series, SerieAnterior{
			Numero: l.SetNumber.Int32, CargaKg: decimal(l.LoadKg), Reps: inteiro(l.Reps), RIR: inteiro(l.Rir),
			Aquecimento: l.Warmup.Valid && l.Warmup.Bool,
		})
	}
	return treinos
}
