package academia

import (
	"context"
	"math"
	"net/http"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
	"github.com/JoaoMendes1/nexus-os/internal/xp"
)

// Análise geral, pensada para a tela grande: volume da semana por grupo, platôs e constância
// do ano. Tudo é calculado do registro (set_logs); nada aqui é gravado. Séries de aquecimento
// ficam de fora por regra da consulta.

const (
	// Janela usada para procurar platô: recente o bastante para ainda ser o treino atual.
	diasJanelaPlato = 60
	// Sessões seguidas sem melhora para chamar de platô.
	sessoesPlato  = 3
	semanasDoMapa = 52
)

type Analise struct {
	Semana ResumoDaSemana  `json:"semana"`
	Volume []VolumeDoGrupo `json:"volume"`
	// Excessos são os músculos que passaram do ponto num dia ou na semana.
	Excessos []Excesso `json:"excessos"`
	Platos   []Plato   `json:"platos"`
	Mapa     MapaAnual `json:"mapa"`
}

type ResumoDaSemana struct {
	Inicio        string  `json:"inicio"`
	Treinos       int     `json:"treinos"`
	Meta          int     `json:"meta"`
	SeriesValidas int     `json:"series_validas"`
	VolumeKg      float64 `json:"volume_kg"`
}

// VolumeDoGrupo compara as séries válidas da semana com o que o plano ativo prevê.
type VolumeDoGrupo struct {
	Grupo           string  `json:"grupo"`
	Series          int     `json:"series"`
	SeriesAnterior  int     `json:"series_semana_anterior"`
	VolumeKg        float64 `json:"volume_kg"`
	PrevistoNoPlano int     `json:"previsto_no_plano"`
	Prioridade      bool    `json:"prioridade"`
}

// Plato é um exercício que não melhorou nas últimas sessões, cruzado com o esforço (RIR).
type Plato struct {
	ExercicioID int64    `json:"exercicio_id"`
	Exercicio   string   `json:"exercicio"`
	Metrica     string   `json:"metrica"` // "1rm_estimado" ou "reps"
	Melhor      float64  `json:"melhor"`
	Ultima      float64  `json:"ultima"`
	Sessoes     int      `json:"sessoes"`
	RIRMedio    *float64 `json:"rir_medio"`
	Sugestao    string   `json:"sugestao"`
}

type MapaAnual struct {
	Inicio string      `json:"inicio"`
	Fim    string      `json:"fim"`
	Dias   []DiaDoMapa `json:"dias"`
}

// DiaDoMapa traz só os dias com algo registrado; o resto da grade é vazio.
type DiaDoMapa struct {
	Data      string `json:"data"`
	Treinos   int    `json:"treinos"`
	Series    int    `json:"series"`
	CardioMin int    `json:"cardio_min"`
	Descanso  bool   `json:"descanso"`
}

func (s *Servico) analise(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	a, err := s.Analise(r.Context(), uid, time.Now())
	if err != nil {
		responderErro(w, err, "montar análise")
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, a)
}

// Analise monta o painel de análise do usuário na data de agora.
func (s *Servico) Analise(ctx context.Context, uid pgtype.UUID, agora time.Time) (Analise, error) {
	fuso := s.emissor.Fuso()
	hoje := diaLocal(agora, fuso)
	segunda := segundaDaSemana(hoje)
	amanha := hoje.AddDate(0, 0, 1)
	ts := func(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
	a := Analise{Volume: []VolumeDoGrupo{}, Platos: []Plato{}}

	metas, err := s.metasDoUsuario(ctx, uid)
	if err != nil {
		return a, err
	}
	meta := s.emissor.MetaDaSemana(metas, segunda)
	a.Semana = ResumoDaSemana{Inicio: segunda.Format(formatoData), Meta: meta}

	semana, err := s.q.SeriesValidasNoPeriodo(ctx, db.SeriesValidasNoPeriodoParams{UserID: uid, De: ts(segunda.AddDate(0, 0, -7)), Ate: ts(amanha)})
	if err != nil {
		return a, err
	}
	planos, err := s.montarPlanos(ctx, uid)
	if err != nil {
		return a, err
	}
	a.Excessos = excessosDaSemana(semana, segunda, fuso)
	a.Volume = volumeDaSemana(semana, planos, meta, segunda, &a.Semana)

	janela, err := s.q.SeriesValidasNoPeriodo(ctx, db.SeriesValidasNoPeriodoParams{UserID: uid, De: ts(hoje.AddDate(0, 0, -diasJanelaPlato)), Ate: ts(amanha)})
	if err != nil {
		return a, err
	}
	a.Platos = detectarPlatos(janela)

	inicioMapa := segunda.AddDate(0, 0, -7*(semanasDoMapa-1))
	a.Mapa, err = s.mapaAnual(ctx, uid, inicioMapa, hoje)
	return a, err
}

func (s *Servico) metasDoUsuario(ctx context.Context, uid pgtype.UUID) ([]xp.Meta, error) {
	fuso := s.emissor.Fuso()
	linhas, err := s.q.MetasSemanais(ctx, uid)
	if err != nil {
		return nil, err
	}
	metas := make([]xp.Meta, 0, len(linhas))
	for _, mt := range linhas {
		d := mt.ValidFrom.Time
		metas = append(metas, xp.Meta{Desde: time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, fuso), Dias: int(mt.Days)})
	}
	return metas, nil
}

// volumeDaSemana soma séries válidas e tonelagem por grupo na semana atual e conta as séries
// da anterior. O previsto vem do plano ativo: as séries de um ciclo de treinos, escaladas pela
// meta de dias (ciclo de 3 treinos com meta de 6 dias roda duas vezes na semana).
func volumeDaSemana(linhas []db.SeriesValidasNoPeriodoRow, planos []Plano, meta int, segunda time.Time, resumo *ResumoDaSemana) []VolumeDoGrupo {
	porGrupo := map[string]*VolumeDoGrupo{}
	grupo := func(nome string) *VolumeDoGrupo {
		g, ok := porGrupo[nome]
		if !ok {
			g = &VolumeDoGrupo{Grupo: nome}
			porGrupo[nome] = g
		}
		return g
	}
	sessoes := map[int64]bool{}
	for _, l := range linhas {
		g := grupo(l.Grupo)
		if l.StartedAt.Time.Before(segunda) {
			g.SeriesAnterior++
			continue
		}
		g.Series++
		resumo.SeriesValidas++
		sessoes[l.SessaoID] = true
		if l.LoadUnit == "kg" && l.LoadKg.Valid && l.Reps.Valid {
			v := l.LoadKg.Float64 * float64(l.Reps.Int32)
			g.VolumeKg += v
			resumo.VolumeKg += v
		}
	}
	resumo.Treinos = len(sessoes)
	resumo.VolumeKg = arredondar(resumo.VolumeKg)

	for _, p := range planos {
		if !p.Ativo {
			continue
		}
		prioridade := map[string]bool{}
		for _, nome := range p.Prioridades {
			prioridade[normalizarNome(nome)] = true
		}
		ciclo := map[string]int{}
		for _, t := range p.Treinos {
			for _, it := range t.Exercicios {
				nome := "Outros"
				if it.Exercicio.Grupo != nil && *it.Exercicio.Grupo != "" {
					nome = *it.Exercicio.Grupo
				}
				ciclo[nome] += int(it.Series)
			}
		}
		fator := 1.0
		if len(p.Treinos) > 0 && meta > 0 {
			fator = float64(meta) / float64(len(p.Treinos))
		}
		for nome, series := range ciclo {
			grupo(nome).PrevistoNoPlano = int(math.Round(float64(series) * fator))
		}
		for _, g := range porGrupo {
			g.Prioridade = prioridade[normalizarNome(g.Grupo)]
		}
	}

	lista := make([]VolumeDoGrupo, 0, len(porGrupo))
	for _, g := range porGrupo {
		g.VolumeKg = arredondar(g.VolumeKg)
		lista = append(lista, *g)
	}
	sort.Slice(lista, func(i, j int) bool {
		if lista[i].Series != lista[j].Series {
			return lista[i].Series > lista[j].Series
		}
		return lista[i].Grupo < lista[j].Grupo
	})
	return lista
}

type sessaoDoExercicio struct {
	id      int64
	melhor  float64
	rirs    []int32
	usaCarg bool
}

// detectarPlatos procura exercícios cuja melhor marca não subiu nas últimas sessões. A marca é
// o 1RM estimado (Epley) para exercício com carga e as reps máximas para peso corporal.
func detectarPlatos(linhas []db.SeriesValidasNoPeriodoRow) []Plato {
	nomes := map[int64]string{}
	ordem := []int64{}
	porExercicio := map[int64][]*sessaoDoExercicio{}
	for _, l := range linhas {
		if !l.Reps.Valid {
			continue
		}
		if _, ok := nomes[l.ExerciseID]; !ok {
			nomes[l.ExerciseID] = l.Exercicio
			ordem = append(ordem, l.ExerciseID)
		}
		lista := porExercicio[l.ExerciseID]
		if len(lista) == 0 || lista[len(lista)-1].id != l.SessaoID {
			lista = append(lista, &sessaoDoExercicio{id: l.SessaoID, usaCarg: l.LoadUnit == "kg"})
			porExercicio[l.ExerciseID] = lista
		}
		atual := lista[len(lista)-1]
		valor := float64(l.Reps.Int32)
		if atual.usaCarg {
			valor = estimarUmRM(l.LoadKg.Float64, l.Reps.Int32)
		}
		atual.melhor = math.Max(atual.melhor, valor)
		if l.Rir.Valid {
			atual.rirs = append(atual.rirs, l.Rir.Int32)
		}
	}

	platos := []Plato{}
	for _, id := range ordem {
		sessoes := porExercicio[id]
		if len(sessoes) < sessoesPlato {
			continue
		}
		ultimas := sessoes[len(sessoes)-sessoesPlato:]
		referencia := ultimas[0].melhor
		if referencia <= 0 {
			continue
		}
		melhorDepois := 0.0
		for _, se := range ultimas[1:] {
			melhorDepois = math.Max(melhorDepois, se.melhor)
		}
		if melhorDepois > referencia {
			continue
		}
		var soma, n float64
		for _, se := range ultimas {
			for _, r := range se.rirs {
				soma += float64(r)
				n++
			}
		}
		p := Plato{
			ExercicioID: id, Exercicio: nomes[id], Metrica: "reps",
			Melhor: arredondar(referencia), Ultima: arredondar(ultimas[len(ultimas)-1].melhor), Sessoes: sessoesPlato,
		}
		if ultimas[0].usaCarg {
			p.Metrica = "1rm_estimado"
		}
		if n > 0 {
			m := math.Round(soma/n*10) / 10
			p.RIRMedio = &m
		}
		p.Sugestao = sugestaoDePlato(p.RIRMedio)
		platos = append(platos, p)
	}
	return platos
}

// sugestaoDePlato lê o esforço: longe da falha, falta intensidade; perto da falha, falta
// recuperação ou variação. Sem RIR registrado, pede o dado em vez de supor.
func sugestaoDePlato(rir *float64) string {
	switch {
	case rir == nil:
		return "Registre o RIR das séries: sem ele não dá para saber se falta esforço ou recuperação."
	case *rir >= 3:
		return "As séries estão longe da falha: leve as últimas para RIR 1–2 antes de mudar o exercício."
	case *rir <= 1:
		return "O esforço já está alto: considere uma semana mais leve ou trocar a variação do exercício."
	default:
		return "Esforço adequado: ajuste a faixa de repetições ou o descanso entre séries para destravar."
	}
}

func (s *Servico) mapaAnual(ctx context.Context, uid pgtype.UUID, inicio, hoje time.Time) (MapaAnual, error) {
	fuso := s.emissor.Fuso()
	m := MapaAnual{Inicio: inicio.Format(formatoData), Fim: hoje.Format(formatoData), Dias: []DiaDoMapa{}}
	dias := map[string]*DiaDoMapa{}
	dia := func(chave string) *DiaDoMapa {
		d, ok := dias[chave]
		if !ok {
			d = &DiaDoMapa{Data: chave}
			dias[chave] = d
		}
		return d
	}
	ts := func(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
	data := func(t time.Time) pgtype.Date {
		return pgtype.Date{Time: time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), Valid: true}
	}
	treinos, err := s.q.TreinosDoPeriodo(ctx, db.TreinosDoPeriodoParams{UserID: uid, De: ts(inicio), Ate: ts(hoje.AddDate(0, 0, 1))})
	if err != nil {
		return m, err
	}
	for _, t := range treinos {
		d := dia(diaLocal(t.StartedAt.Time, fuso).Format(formatoData))
		d.Treinos++
		d.Series += int(t.Series)
	}
	cardio, err := s.q.CardioDoPeriodo(ctx, db.CardioDoPeriodoParams{UserID: uid, De: data(inicio), Ate: data(hoje)})
	if err != nil {
		return m, err
	}
	for _, c := range cardio {
		dia(c.Day.Time.Format(formatoData)).CardioMin += int(c.Minutes)
	}
	descansos, err := s.q.DescansosDoPeriodo(ctx, db.DescansosDoPeriodoParams{UserID: uid, De: data(inicio), Ate: data(hoje)})
	if err != nil {
		return m, err
	}
	for _, d := range descansos {
		dia(d.Day.Time.Format(formatoData)).Descanso = true
	}
	for _, d := range dias {
		m.Dias = append(m.Dias, *d)
	}
	sort.Slice(m.Dias, func(i, j int) bool { return m.Dias[i].Data < m.Dias[j].Data })
	return m, nil
}

func arredondar(v float64) float64 { return math.Round(v*10) / 10 }
