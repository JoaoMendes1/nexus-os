package xp

// Patente, missões da semana e liga pessoal (docs/GAMIFICACAO.md). Tudo aqui é regra pura,
// testada sem banco: recebe os fatos (treinos da semana, metas) e devolve o resultado.
//
// Tudo mede constância e qualidade, nunca volume: missão de "treinar mais" não existe, e a
// liga olha a meta de dias que o próprio usuário escolheu.

import (
	"hash/fnv"
	"math/rand/v2"
	"slices"
	"time"
)

// Tipos de missão: cada um lê uma métrica da semana.
const (
	MissaoTreinosExatos    = "treinos_exatos"
	MissaoRecordes         = "recordes"
	MissaoMelhorados       = "melhorados"
	MissaoGruposDoPlano    = "grupos_do_plano"
	MissaoTreinosCompletos = "treinos_completos"
)

type FaixaPatente struct {
	Rank        string `json:"rank"`
	Titulo      string `json:"titulo"`
	NivelMinimo int64  `json:"nivel_minimo"`
}

type Patente struct {
	FaixaPatente
	// Próxima faixa, ou nil na última.
	Proxima *FaixaPatente `json:"proxima"`
}

type ItemMissao struct {
	ID   string `json:"id"`
	Tipo string `json:"tipo"`
	// Meta 0 em grupos_do_plano: todos os grupos do plano ativo.
	Meta      int    `json:"meta"`
	XP        int32  `json:"xp"`
	Titulo    string `json:"titulo"`
	Descricao string `json:"descricao"`
}

type RegrasSemana struct {
	Atributo         string `json:"atributo"`
	MetaPadrao       int    `json:"meta_padrao"`
	MetaCumprida     int32  `json:"meta_cumprida"`
	MissoesPorSemana int    `json:"missoes_por_semana"`
	InicioDoRodizio  string `json:"inicio_do_rodizio"`
}

type RegrasLiga struct {
	Divisoes        []string `json:"divisoes"`
	DesceComFaltaDe int      `json:"desce_com_falta_de"`
}

// Patente lê o nível geral em faixas: não é uma moeda à parte.
func (m *Motor) Patente(nivel int64) Patente {
	faixas := m.regras.Patentes
	p := Patente{FaixaPatente: faixas[0]}
	for i, f := range faixas {
		if nivel >= f.NivelMinimo {
			p.FaixaPatente = f
			p.Proxima = nil
			if i+1 < len(faixas) {
				prox := faixas[i+1]
				p.Proxima = &prox
			}
		}
	}
	return p
}

// InicioDaSemana devolve a segunda-feira, 0h, da semana de "quando", no fuso das regras.
func (m *Motor) InicioDaSemana(quando time.Time) time.Time {
	t := quando.In(m.fuso)
	dia := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, m.fuso)
	return dia.AddDate(0, 0, -((int(dia.Weekday()) + 6) % 7))
}

// MissoesDaSemana sorteia as missões da semana que começa em "inicio" (uma segunda-feira).
// O sorteio é determinístico (a mesma semana sempre dá as mesmas missões) e não repete as
// da semana anterior: por isso anda semana a semana desde o início do rodízio. São poucas
// dezenas de semanas por ano, então o custo é desprezível. Duas missões do mesmo tipo (ex.:
// 1 e 3 recordes) não caem na mesma semana.
func (m *Motor) MissoesDaSemana(inicio time.Time) []ItemMissao {
	inicio = m.InicioDaSemana(inicio)
	semana := m.inicioRodizio
	var anteriores []ItemMissao
	if !inicio.After(semana) {
		return m.sortear(inicio, nil)
	}
	for !semana.After(inicio) {
		anteriores = m.sortear(semana, anteriores)
		semana = semana.AddDate(0, 0, 7)
	}
	return anteriores
}

func (m *Motor) sortear(semana time.Time, evitar []ItemMissao) []ItemMissao {
	h := fnv.New64a()
	h.Write([]byte(semana.Format(time.DateOnly)))
	rng := rand.New(rand.NewPCG(h.Sum64(), 0x6e65787573))
	ordem := rng.Perm(len(m.regras.Missoes))
	escolhidas := make([]ItemMissao, 0, m.regras.Semana.MissoesPorSemana)
	evitadas := []ItemMissao{}
	for _, i := range ordem {
		item := m.regras.Missoes[i]
		repetida := slices.ContainsFunc(evitar, func(e ItemMissao) bool { return e.ID == item.ID }) ||
			slices.ContainsFunc(escolhidas, func(e ItemMissao) bool { return e.Tipo == item.Tipo })
		if repetida {
			evitadas = append(evitadas, item)
			continue
		}
		if len(escolhidas) < cap(escolhidas) {
			escolhidas = append(escolhidas, item)
		}
	}
	// Catálogo pequeno demais para tanta regra: completa com as que sobraram.
	for _, item := range evitadas {
		if len(escolhidas) == cap(escolhidas) {
			break
		}
		escolhidas = append(escolhidas, item)
	}
	return escolhidas
}

// Metricas resume os treinos de uma semana para as missões.
type Metricas struct {
	Dias             int
	TreinosExatos    int
	Recordes         int
	Melhorados       int
	TreinosCompletos int
	GruposFeitos     int // dos grupos do plano, quantos tiveram série na semana
	GruposDoPlano    int
}

// TreinoDaSemana é um treino concluído: o momento e o que a academia contou dele.
type TreinoDaSemana struct {
	Quando  time.Time
	Payload TreinoConcluidoPayload
}

func (m *Motor) Metricas(treinos []TreinoDaSemana) Metricas {
	var r Metricas
	dias := map[string]bool{}
	feitos := map[string]bool{}
	var doPlano []string
	for _, t := range treinos {
		p := t.Payload
		if p.Series == 0 {
			continue
		}
		dias[t.Quando.In(m.fuso).Format(time.DateOnly)] = true
		if p.RegistroExato {
			r.TreinosExatos++
		}
		r.Recordes += p.Recordes
		r.Melhorados += p.Melhorados
		if p.Completo {
			r.TreinosCompletos++
		}
		for _, g := range p.Grupos {
			feitos[g] = true
		}
		// O plano pode mudar no meio da semana: vale o do treino mais recente.
		if len(p.GruposDoPlano) > 0 {
			doPlano = p.GruposDoPlano
		}
	}
	r.Dias = len(dias)
	r.GruposDoPlano = len(doPlano)
	for _, g := range doPlano {
		if feitos[g] {
			r.GruposFeitos++
		}
	}
	return r
}

// Progresso de uma missão: quanto já foi feito e a meta (a meta 0 de "grupos do plano" vira
// o número de grupos do plano).
func (it ItemMissao) Progresso(met Metricas) (feito, meta int) {
	meta = it.Meta
	switch it.Tipo {
	case MissaoTreinosExatos:
		feito = met.TreinosExatos
	case MissaoRecordes:
		feito = met.Recordes
	case MissaoMelhorados:
		feito = met.Melhorados
	case MissaoTreinosCompletos:
		feito = met.TreinosCompletos
	case MissaoGruposDoPlano:
		feito = met.GruposFeitos
		if meta == 0 {
			meta = met.GruposDoPlano
		}
	}
	return min(feito, max(meta, 0)), meta
}

// Cumprida: meta 0 (plano sem grupos) nunca conta como cumprida.
func (it ItemMissao) Cumprida(met Metricas) bool {
	feito, meta := it.Progresso(met)
	return meta > 0 && feito >= meta
}

// Meta é a meta de dias que vale a partir de uma segunda-feira.
type Meta struct {
	Desde time.Time
	Dias  int
}

// MetaDaSemana devolve a meta em vigor na semana: a última definida até ela, ou a padrão.
func (m *Motor) MetaDaSemana(metas []Meta, inicio time.Time) int {
	dias := m.regras.Semana.MetaPadrao
	for _, mt := range metas {
		if !mt.Desde.After(inicio) {
			dias = mt.Dias
		}
	}
	return dias
}

// SemanaDaLiga é uma semana fechada, com os dias treinados e a meta dela.
type SemanaDaLiga struct {
	Inicio    time.Time `json:"inicio"`
	Dias      int       `json:"dias"`
	Meta      int       `json:"meta"`
	Resultado string    `json:"resultado"` // subiu, manteve, desceu
	Divisao   string    `json:"divisao"`   // depois do resultado
}

const (
	LigaSubiu   = "subiu"
	LigaManteve = "manteve"
	LigaDesceu  = "desceu"
)

// Liga percorre as semanas fechadas, da mais antiga à mais nova, e devolve a divisão atual
// (índice em regras.liga.divisoes) e o resultado de cada semana. Começa na primeira divisão.
// Bateu a meta, sobe; ficou "desce_com_falta_de" dias ou mais abaixo dela, desce; perto, fica.
// O resultado diz o que aconteceu com a divisão: na primeira não há para onde descer, e na
// última não há para onde subir, então ali a semana "fica". A semana do primeiro treino é de
// estreia: só conta se subir, porque quase nunca começa na segunda-feira.
func (m *Motor) Liga(semanas []SemanaDaLiga) (int, []SemanaDaLiga) {
	divisoes := m.regras.Liga.Divisoes
	indice := 0
	saida := make([]SemanaDaLiga, 0, len(semanas))
	for i, s := range semanas {
		antes := indice
		switch {
		case s.Dias >= s.Meta:
			indice = min(indice+1, len(divisoes)-1)
		case s.Meta-s.Dias >= m.regras.Liga.DesceComFaltaDe && i > 0:
			indice = max(indice-1, 0)
		}
		switch {
		case indice > antes:
			s.Resultado = LigaSubiu
		case indice < antes:
			s.Resultado = LigaDesceu
		default:
			s.Resultado = LigaManteve
		}
		s.Divisao = divisoes[indice]
		saida = append(saida, s)
	}
	return indice, saida
}

// SemanasFechadas conta os dias treinados de cada semana, da semana do primeiro treino até a
// semana anterior a "agora". Semanas sem treino entram com 0 dias (e descem na liga).
func (m *Motor) SemanasFechadas(momentos []time.Time, metas []Meta, agora time.Time) []SemanaDaLiga {
	if len(momentos) == 0 {
		return nil
	}
	diasPorSemana := map[time.Time]map[string]bool{}
	primeira := m.InicioDaSemana(momentos[0])
	for _, q := range momentos {
		s := m.InicioDaSemana(q)
		if s.Before(primeira) {
			primeira = s
		}
		if diasPorSemana[s] == nil {
			diasPorSemana[s] = map[string]bool{}
		}
		diasPorSemana[s][q.In(m.fuso).Format(time.DateOnly)] = true
	}
	atual := m.InicioDaSemana(agora)
	var semanas []SemanaDaLiga
	for s := primeira; s.Before(atual); s = s.AddDate(0, 0, 7) {
		semanas = append(semanas, SemanaDaLiga{Inicio: s, Dias: len(diasPorSemana[s]), Meta: m.MetaDaSemana(metas, s)})
	}
	return semanas
}
