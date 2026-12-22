package academia

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
)

// Reposição: o que fazer com os exercícios que ficaram sem fazer num treino desta semana.
//
// A conta é por séries do grupo muscular na semana, não por exercício: é esse total que mais
// explica o ganho de músculo, e dividi-lo de outro jeito entre os dias muda pouco. Então só
// volta o que ainda fará falta depois dos treinos que já estão por vir. Repetir o treino
// inteiro, ou trocar o próximo do mesmo grupo pelo que faltou, tiraria mais séries do que põe.
//
// Os limites são de projeto, escolhidos para o lado seguro (docs/DECISIONS.md): um exercício a
// mais por treino, poucas séries, e longe de outro dia do mesmo grupo. O que não couber passa: na
// segunda-feira a conta recomeça, porque uma semana um pouco abaixo da meta não tira músculo.

const (
	seriesParaRepor = 3 // no máximo, por treino
	reporAoMenos    = 2 // uma série solta não paga o aquecimento e a fila do aparelho
	// tetoDoGrupo: séries do mesmo grupo num treino a partir das quais uma a mais rende pouco.
	tetoDoGrupo = 8
)

// Destinos de um exercício que ficou faltando.
const (
	destinoRepor   = "repor"   // volta num treino desta semana
	destinoCoberto = "coberto" // o resto da semana já fecha as séries do grupo
	destinoPassar  = "passar"  // falta um pouco, mas repor custaria mais do que rende
	destinoDor     = "dor"     // ficou de fora por dor, ou o grupo está em pausa
)

type Reposicao struct {
	// Frase resume o que fazer, pronta para a tela e para o Claude.
	Frase      string              `json:"frase"`
	Exercicios []ExercicioFaltando `json:"exercicios"`
}

type ExercicioFaltando struct {
	ExercicioID int64  `json:"exercicio_id"`
	Nome        string `json:"nome"`
	Grupo       string `json:"grupo"`
	Treino      string `json:"treino"` // onde faltou
	Data        string `json:"data"`
	Pedidas     int    `json:"series_do_plano"`
	Faltam      int    `json:"series_que_faltaram"`
	Destino     string `json:"destino"`
	Porque      string `json:"porque"`
	// Em só vem com destino "repor".
	Em *DiaDeRepor `json:"em"`

	treinoID int64
	motivo   string
}

type DiaDeRepor struct {
	Data   string `json:"data"`
	Treino string `json:"treino"`
	Series int    `json:"series"`

	treinoID int64
}

// OrigemDaReposicao marca, no treino do dia, o exercício que veio de outro treino.
type OrigemDaReposicao struct {
	Treino string `json:"treino"`
	Data   string `json:"data"`
}

// treinoPorVir é um dia da semana em que a meta ainda conta com treino.
type treinoPorVir struct {
	data       time.Time
	treino     TreinoDoPlano
	grupos     map[string]int32 // grupo -> séries do plano
	exercicios map[int64]bool
}

type entradaDaReposicao struct {
	faltas   []ExercicioFaltando // na ordem em que apareceriam no treino
	volume   map[string]VolumeDoGrupo
	treinado map[string]map[string]bool // grupo -> dias (AAAA-MM-DD) em que teve série
	porVir   []treinoPorVir             // em ordem de data
	pausado  func(exercicio, grupo string) bool
}

// Só palavras inteiras: "dor" não pode casar com "computador".
var motivoDeDor = regexp.MustCompile(`\b(dor|dores|doendo|doeu|doi|desconforto|lesao|machuquei|machucado)\b`)

// planejarReposicao decide o destino de cada exercício que faltou. É pura: testada sem banco.
func planejarReposicao(e entradaDaReposicao) *Reposicao {
	if len(e.faltas) == 0 {
		return nil
	}
	faltas := slices.Clone(e.faltas)
	previstas := map[string]int{}
	for _, d := range e.porVir {
		for g, s := range d.grupos {
			previstas[g] += int(s)
		}
	}
	dias := map[string]map[string]bool{} // cópia: a reposição também conta como dia do grupo
	marcar := func(grupo, dia string) {
		if dias[grupo] == nil {
			dias[grupo] = map[string]bool{}
		}
		dias[grupo][dia] = true
	}
	for g, ds := range e.treinado {
		for d := range ds {
			marcar(g, d)
		}
	}
	for _, d := range e.porVir {
		for g := range d.grupos {
			marcar(g, d.data.Format(formatoData))
		}
	}

	porGrupo := map[string][]int{}
	var grupos []string
	for i, f := range faltas {
		if motivoDeDor.MatchString(normalizar(f.motivo)) || e.pausado(f.Nome, f.Grupo) {
			faltas[i].Destino = destinoDor
			faltas[i].Porque = "Ficou de fora por causa da dor. Volta com o plano, quando não doer."
			continue
		}
		if len(porGrupo[f.Grupo]) == 0 {
			grupos = append(grupos, f.Grupo)
		}
		porGrupo[f.Grupo] = append(porGrupo[f.Grupo], i)
	}
	falta := map[string]int{}
	for _, g := range grupos {
		falta[g] = e.volume[g].PrevistoNoPlano - e.volume[g].Series - previstas[g]
	}
	// As vagas são poucas: primeiro os grupos prioritários do plano, depois o mais longe da meta.
	parte := func(g string) float64 {
		return float64(falta[g]) / float64(max(e.volume[g].PrevistoNoPlano, 1))
	}
	sort.SliceStable(grupos, func(i, j int) bool {
		a, b := grupos[i], grupos[j]
		if e.volume[a].Prioridade != e.volume[b].Prioridade {
			return e.volume[a].Prioridade
		}
		return parte(a) > parte(b)
	})

	ocupado := make([]bool, len(e.porVir))
	repostas := map[string]int{}
	for _, g := range grupos {
		for _, i := range porGrupo[g] {
			d, series := diaParaRepor(e, dias[g], ocupado, faltas[i], falta[g]-repostas[g])
			if d < 0 {
				continue
			}
			dia := e.porVir[d]
			ocupado[d] = true
			repostas[g] += series
			marcar(g, dia.data.Format(formatoData))
			faltas[i].Destino = destinoRepor
			faltas[i].Em = &DiaDeRepor{Data: dia.data.Format(formatoData), Treino: dia.treino.Nome, Series: series, treinoID: dia.treino.ID}
		}
	}

	repor := 0
	for i := range faltas {
		f := &faltas[i]
		if f.Destino == destinoDor {
			continue
		}
		v := e.volume[f.Grupo]
		fecha := v.Series + previstas[f.Grupo] + repostas[f.Grupo]
		switch {
		case f.Destino == destinoRepor:
			repor++
			f.Porque = fmt.Sprintf("Sem isso, a semana fecharia com %d de %d séries de %s.",
				fecha-repostas[f.Grupo], v.PrevistoNoPlano, nomeDoGrupo(f.Grupo))
			if v.Prioridade {
				f.Porque += " É prioridade sua."
			}
		case fecha >= v.PrevistoNoPlano && repostas[f.Grupo] == 0:
			f.Destino = destinoCoberto
			f.Porque = fmt.Sprintf("Com os próximos treinos, a semana fecha com %d séries de %s, e a meta é %d.",
				fecha, nomeDoGrupo(f.Grupo), v.PrevistoNoPlano)
		case fecha >= v.PrevistoNoPlano:
			f.Destino = destinoCoberto
			f.Porque = fmt.Sprintf("Com o que vai ser reposto, a semana já fecha as %d séries de %s.", v.PrevistoNoPlano, nomeDoGrupo(f.Grupo))
		default:
			f.Destino = destinoPassar
			f.Porque = fmt.Sprintf("A semana fecha com %d de %d séries de %s, e repor cansaria mais do que ajuda. Volta no próximo %s.",
				fecha, v.PrevistoNoPlano, nomeDoGrupo(f.Grupo), f.Treino)
		}
	}
	return &Reposicao{Frase: fraseDaReposicao(repor, len(faltas)), Exercicios: faltas}
}

// diaParaRepor acha o melhor treino para um exercício e quantas séries pôr nele; -1 sem lugar.
// Primeiro um treino que já trabalha o grupo (já aquecido, sem gastar outro dia de recuperação);
// depois o mais próximo que não encoste num dia do grupo.
func diaParaRepor(e entradaDaReposicao, diasDoGrupo map[string]bool, ocupado []bool, f ExercicioFaltando, falta int) (int, int) {
	outro, seriesDoOutro := -1, 0
	for i, d := range e.porVir {
		if ocupado[i] || d.exercicios[f.ExercicioID] {
			continue
		}
		noDia := int(d.grupos[f.Grupo])
		series := min(seriesParaRepor, f.Faltam, falta, tetoDoGrupo-noDia)
		if series < reporAoMenos {
			continue
		}
		if noDia > 0 {
			return i, series
		}
		vizinho := diasDoGrupo[d.data.AddDate(0, 0, -1).Format(formatoData)] ||
			diasDoGrupo[d.data.AddDate(0, 0, 1).Format(formatoData)]
		if outro < 0 && !vizinho && !diasDoGrupo[d.data.Format(formatoData)] {
			outro, seriesDoOutro = i, series
		}
	}
	return outro, seriesDoOutro
}

func nomeDoGrupo(g string) string { return listar([]string{g}) }

func fraseDaReposicao(repor, total int) string {
	switch {
	case repor == 0:
		return "Siga o plano normalmente: não precisa refazer nada nem trocar o próximo treino."
	case repor == total:
		return plural(repor, "Ele volta", "Os %d voltam") + " nesta semana, sem dobrar nem trocar nenhum treino."
	}
	return plural(repor, "1 volta", "%d voltam") + " nesta semana, em poucas séries. " +
		plural(total-repor, "O outro pode", "Os outros %d podem") + " passar. Não troque nem dobre nenhum treino."
}

// Repor lê a semana e monta o plano de reposição; nil quando nada ficou faltando.
func (s *Servico) Repor(ctx context.Context, uid pgtype.UUID, agora time.Time) (*Reposicao, error) {
	fuso := s.emissor.Fuso()
	hoje := diaLocal(agora, fuso)
	segunda := segundaDaSemana(hoje)
	ts := func(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
	amanha := ts(hoje.AddDate(0, 0, 1))

	pedidos, err := s.q.PedidoEFeitoNoPeriodo(ctx, db.PedidoEFeitoNoPeriodoParams{UserID: uid, De: ts(segunda), Ate: amanha})
	if err != nil || len(pedidos) == 0 {
		return nil, err
	}
	// Desde o domingo anterior: a segunda-feira precisa saber se o grupo foi treinado na véspera.
	series, err := s.q.SeriesValidasNoPeriodo(ctx, db.SeriesValidasNoPeriodoParams{UserID: uid, De: ts(segunda.AddDate(0, 0, -7)), Ate: amanha})
	if err != nil {
		return nil, err
	}
	e := entradaDaReposicao{volume: map[string]VolumeDoGrupo{}, treinado: map[string]map[string]bool{}}
	e.faltas = faltasDaSemana(pedidos, series, segunda, fuso)
	if len(e.faltas) == 0 {
		return nil, nil
	}
	for _, l := range series {
		if e.treinado[l.Grupo] == nil {
			e.treinado[l.Grupo] = map[string]bool{}
		}
		e.treinado[l.Grupo][diaLocal(l.StartedAt.Time, fuso).Format(formatoData)] = true
	}

	planos, err := s.montarPlanos(ctx, uid)
	if err != nil {
		return nil, err
	}
	t, err := s.Treinador(ctx, uid, agora)
	if err != nil {
		return nil, err
	}
	var resumo ResumoDaSemana
	for _, v := range volumeDaSemana(series, planos, t.Semana.Meta, segunda, &resumo) {
		e.volume[v.Grupo] = v
	}
	f, _, err := s.carregarFatos(ctx, uid, agora)
	if err != nil {
		return nil, err
	}
	if len(f.adaptados) > 0 {
		return nil, nil // a semana adaptada já redistribui o que falta
	}
	e.pausado = func(ex, g string) bool { return foraPorDor(f, ex, g) }
	exercicios := map[int64]map[int64]bool{}
	for _, p := range planos {
		for _, tr := range p.Treinos {
			exercicios[tr.ID] = map[int64]bool{}
			for _, it := range tr.Exercicios {
				exercicios[tr.ID][it.Exercicio.ID] = true
			}
		}
	}
	for _, d := range t.Semana.Dias {
		if d.Estado != estadoTreino || d.Treino == nil {
			continue
		}
		data, err := time.ParseInLocation(formatoData, d.Data, fuso)
		if err != nil {
			return nil, err
		}
		for _, c := range f.candidatos {
			if c.treino.Nome == *d.Treino {
				e.porVir = append(e.porVir, treinoPorVir{data: data, treino: c.treino, grupos: c.grupos, exercicios: exercicios[c.treino.ID]})
				break
			}
		}
	}
	return planejarReposicao(e), nil
}

// faltasDaSemana junta o que faltou por exercício e desconta as séries feitas depois, num
// treino que não pedia aquele exercício (reposição, avulso).
func faltasDaSemana(pedidos []db.PedidoEFeitoNoPeriodoRow, series []db.SeriesValidasNoPeriodoRow, segunda time.Time, fuso *time.Location) []ExercicioFaltando {
	type par struct{ sessao, exercicio int64 }
	pedido := map[par]bool{}
	for _, l := range pedidos {
		pedido[par{l.SessaoID, l.ExerciseID}] = true
	}
	extras := map[int64]int{}
	for _, l := range series {
		if !l.StartedAt.Time.Before(segunda) && !pedido[par{l.SessaoID, l.ExerciseID}] {
			extras[l.ExerciseID]++
		}
	}
	var lista []ExercicioFaltando
	posicao := map[int64]int{}
	for _, l := range pedidos {
		f := ExercicioFaltando{
			ExercicioID: l.ExerciseID, Nome: l.Exercicio, Grupo: l.Grupo, Treino: l.Treino,
			Data: diaLocal(l.StartedAt.Time, fuso).Format(formatoData), Pedidas: int(l.Pedidas),
			Faltam: int(l.Pedidas - l.Feitas), treinoID: l.PlanWorkoutID, motivo: l.Motivo,
		}
		if i, ok := posicao[l.ExerciseID]; ok {
			// Pedido em dois treinos da semana: séries a mais num compensam as do outro.
			lista[i].Faltam += f.Faltam
			continue
		}
		posicao[l.ExerciseID] = len(lista)
		lista = append(lista, f)
	}
	for i := range lista {
		lista[i].Faltam -= extras[lista[i].ExercicioID]
	}
	return slices.DeleteFunc(lista, func(f ExercicioFaltando) bool { return f.Faltam <= 0 })
}

// itemParaRepor é o exercício reposto no treino de hoje, com a meta do plano e só as séries que
// faltam; nil quando não há o que repor nele.
func (s *Servico) itemParaRepor(ctx context.Context, uid pgtype.UUID, r *Reposicao, treinoID int64, agora time.Time) (*ItemDoDia, error) {
	if r == nil {
		return nil, nil
	}
	hoje := diaLocal(agora, s.emissor.Fuso()).Format(formatoData)
	for _, f := range r.Exercicios {
		if f.Em == nil || f.Em.Data != hoje || f.Em.treinoID != treinoID {
			continue
		}
		itens, err := s.exerciciosDoTreino(ctx, uid, f.treinoID)
		if err != nil {
			return nil, err
		}
		for _, it := range itens {
			if it.Exercicio.ID == f.ExercicioID {
				it.Alvo.Series = int32(f.Em.Series)
				it.Repor = &OrigemDaReposicao{Treino: f.Treino, Data: f.Data}
				return &it, nil
			}
		}
	}
	return nil, nil
}

// encaixar põe o exercício reposto depois do último do mesmo grupo, para não ser o primeiro a
// cair se o tempo acabar; sem outro do grupo, vai no fim, para não cansar o que vem depois.
func encaixar(itens []ItemDoDia, novo ItemDoDia) []ItemDoDia {
	lugar := len(itens)
	for i, it := range itens {
		if grupoDoItem(it) == grupoDoItem(novo) {
			lugar = i + 1
		}
	}
	return slices.Insert(slices.Clone(itens), lugar, novo)
}
