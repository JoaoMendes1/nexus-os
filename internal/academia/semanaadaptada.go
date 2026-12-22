package academia

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
)

// Semana adaptada: numa semana com menos dias do que o plano tem treinos, seguir a fila deixa
// músculo de fora (três treinos de um Push/Pull/Legs dão uma vez cada). Aqui os exercícios do
// próprio plano são redistribuídos: até 3 dias, corpo todo; 4, superior e inferior. Com 5 ou
// mais, ou com dias bastantes para o plano inteiro, nada é montado.
//
// O volume é a mesma fatia do plano que esses dias dariam (metade dos dias, metade das séries
// de cada grupo), então os treinos ficam do tamanho de sempre. Tudo é refeito a cada leitura:
// treinar, faltar, folgar ou jogar bola muda o resto da semana sozinho. Na segunda volta o plano.

const (
	// idAdaptado é o "treino do plano" de um treino montado para a semana: não existe na tabela.
	idAdaptado       = 0
	diasDoCorpoTodo  = 3
	diasDaDivisao    = 4 // superior e inferior; acima disso, o plano serve
	seriesPorBloco   = 4 // séries de um exercício antes de abrir outro do mesmo grupo
	parteQueImporta  = 0.1
	tipoCorpoTodo    = "Corpo todo"
	tipoSuperior     = "Superior"
	tipoInferior     = "Inferior"
	planoDaAdaptacao = "Semana adaptada"
)

// gruposDeBaixo: pernas (e suas partes) e o que costuma ir com elas.
var gruposDeBaixo = append([]string{"pernas", "panturrilha", "panturrilhas", "abdomen", "core"}, partesDaPerna...)

// treinoAdaptado é um treino montado para um dia desta semana.
type treinoAdaptado struct {
	nome   string
	data   time.Time
	grupos map[string]int32
	itens  []ItemDoDia
}

func (t treinoAdaptado) candidato() candidato {
	return candidato{treino: TreinoDoPlano{ID: idAdaptado, Nome: t.nome, Plano: planoDaAdaptacao}, grupos: t.grupos}
}

// exercicioDoCiclo é um exercício do plano, uma vez só, com as séries somadas dos treinos em que
// aparece.
type exercicioDoCiclo struct {
	item    ItemDoDia
	grupo   string
	series  int
	posicao int // no treino dele: os principais vêm antes
}

type entradaDaAdaptacao struct {
	fatos      fatos
	dias       int // treinos na semana
	noPlano    int // treinos no plano
	exercicios []exercicioDoCiclo
	porGrupo   map[string]int // séries feitas nesta semana
	porExerc   map[int64]int
	feitos     []string    // nomes dos treinos desta semana
	datas      []time.Time // dos treinos que faltam
}

// precisaAdaptar: com 5 dias ou mais, a fila do plano já passa por tudo quase toda semana.
func precisaAdaptar(dias, noPlano int) bool { return dias <= diasDaDivisao && dias < noPlano }

// distribuirDias escolhe em quais dos dias possíveis treinar: um sim, um não, e começando
// amanhã se ontem ou hoje teve treino e há folga para isso.
func distribuirDias(possiveis []time.Time, quantos int, ultimo time.Time) []time.Time {
	quantos = min(quantos, len(possiveis))
	if quantos <= 0 {
		return nil
	}
	if len(possiveis) > quantos && diasEntre(ultimo, possiveis[0]) <= 1 {
		possiveis = possiveis[1:]
	}
	passo := 1
	if quantos > 1 {
		passo = min(2, max(1, (len(possiveis)-1)/(quantos-1)))
	}
	datas := make([]time.Time, quantos)
	for i := range datas {
		datas[i] = possiveis[i*passo]
	}
	return datas
}

// montarTreinosAdaptados distribui as séries que faltam na semana pelos dias escolhidos. É pura.
func montarTreinosAdaptados(e entradaDaAdaptacao) []treinoAdaptado {
	doGrupo := map[string][]exercicioDoCiclo{}
	ciclo := map[string]int{}
	var grupos []string
	total := 0
	for _, x := range e.exercicios {
		if foraPorDor(e.fatos, x.item.Exercicio.Nome, x.grupo) || slices.ContainsFunc(x.item.Exercicio.MusculosSecundarios, func(m string) bool { return emPausa(e.fatos, m) }) {
			continue
		}
		if doGrupo[x.grupo] == nil {
			grupos = append(grupos, x.grupo)
		}
		doGrupo[x.grupo] = append(doGrupo[x.grupo], x)
		ciclo[x.grupo] += x.series
		total += x.series
	}
	if total == 0 || len(e.datas) == 0 {
		return nil
	}
	for _, g := range grupos {
		// O que ainda não foi feito nesta semana vem primeiro; depois, os principais do plano.
		sort.SliceStable(doGrupo[g], func(i, j int) bool {
			a, b := doGrupo[g][i], doGrupo[g][j]
			if fa, fb := e.porExerc[a.item.Exercicio.ID] > 0, e.porExerc[b.item.Exercicio.ID] > 0; fa != fb {
				return fb
			}
			return a.posicao < b.posicao
		})
	}
	sort.SliceStable(grupos, func(i, j int) bool {
		a, b := grupos[i], grupos[j]
		if pa, pb := e.fatos.prioridades[normalizar(a)], e.fatos.prioridades[normalizar(b)]; pa != pb {
			return pa
		}
		return ciclo[a] > ciclo[b]
	})

	tipos := tiposDaSemana(e, grupos)
	treinos := make([]treinoAdaptado, len(e.datas))
	carga := make([]int, len(e.datas))
	blocos := make([]map[string][]ItemDoDia, len(e.datas))
	for i := range treinos {
		treinos[i] = treinoAdaptado{data: e.datas[i], grupos: map[string]int32{}}
		blocos[i] = map[string][]ItemDoDia{}
	}
	for _, g := range grupos {
		alvo := int(math.Round(float64(ciclo[g]) * float64(e.dias) / float64(e.noPlano)))
		falta := max(alvo, seriesLevesMin) - e.porGrupo[g]
		if falta < reporAoMenos {
			continue
		}
		onde := diasDoGrupo(e, tipos, g)
		vezes := min(len(onde), (falta+seriesPorBloco-1)/seriesPorBloco)
		sort.SliceStable(onde, func(i, j int) bool { return carga[onde[i]] < carga[onde[j]] })
		onde = onde[:vezes]
		slices.Sort(onde)
		proximo := 0
		for i, t := range onde {
			series := falta / vezes
			if i < falta%vezes {
				series++
			}
			n := min((series+seriesPorBloco-1)/seriesPorBloco, len(doGrupo[g]))
			for k := range n {
				it := doGrupo[g][proximo%len(doGrupo[g])].item
				proximo++
				s := series / n
				if k < series%n {
					s++
				}
				it.Alvo.Series = int32(max(seriesLevesMin, min(s, seriesPorBloco+1)))
				blocos[t][g] = append(blocos[t][g], it)
				treinos[t].grupos[g] += it.Alvo.Series
				carga[t] += int(it.Alvo.Series)
			}
		}
	}

	letra := map[string]int{}
	for _, nome := range e.feitos {
		for _, tipo := range []string{tipoCorpoTodo, tipoSuperior, tipoInferior} {
			if strings.HasPrefix(nome, tipo+" ") {
				letra[tipo]++
			}
		}
	}
	prontos := treinos[:0]
	for i, t := range treinos {
		// Cada treino começa por um grupo grande diferente: o primeiro da lista rende mais.
		for k := range grupos {
			g := grupos[k]
			if grandes := min(3, len(grupos)); k < grandes {
				g = grupos[(k+i)%grandes]
			}
			t.itens = append(t.itens, blocos[i][g]...)
		}
		if len(t.itens) == 0 {
			continue
		}
		t.nome = fmt.Sprintf("%s %c", tipos[i], 'A'+letra[tipos[i]])
		letra[tipos[i]]++
		prontos = append(prontos, t)
	}
	return prontos
}

func deBaixo(grupo string) bool { return slices.Contains(gruposDeBaixo, normalizar(grupo)) }

// tiposDaSemana: corpo todo, ou superior e inferior alternados, começando pela metade que está
// parada há mais tempo.
func tiposDaSemana(e entradaDaAdaptacao, grupos []string) []string {
	tipos := make([]string, len(e.datas))
	parado, quantos := map[bool]int{}, map[bool]int{}
	for _, g := range grupos {
		f := e.fatos
		f.hoje = e.datas[0]
		parado[deBaixo(g)] += diasDesdeGrupo(f, g)
		quantos[deBaixo(g)]++
	}
	dividir := e.dias == diasDaDivisao && quantos[true] > 0 && quantos[false] > 0
	baixo := dividir && parado[true]*quantos[false] > parado[false]*quantos[true]
	for i := range tipos {
		switch {
		case !dividir:
			tipos[i] = tipoCorpoTodo
		case baixo:
			tipos[i] = tipoInferior
		default:
			tipos[i] = tipoSuperior
		}
		baixo = !baixo
	}
	return tipos
}

// diasDoGrupo são os treinos em que o grupo cabe: os do tipo dele, longe de esporte que o canse e
// de um treino na véspera. Se nenhum servir, valem todos do tipo.
func diasDoGrupo(e entradaDaAdaptacao, tipos []string, grupo string) []int {
	var doTipo, bons []int
	for i, d := range e.datas {
		if (tipos[i] == tipoSuperior && deBaixo(grupo)) || (tipos[i] == tipoInferior && !deBaixo(grupo)) {
			continue
		}
		doTipo = append(doTipo, i)
		f := e.fatos
		f.hoje = d
		if cansacoDe(f, grupo) == nil && diasDesdeGrupo(f, grupo) > 1 {
			bons = append(bons, i)
		}
	}
	if len(bons) > 0 {
		return bons
	}
	return doTipo
}

// carregarSemanaAdaptada põe nos fatos os dias escolhidos para cada semana e, se a atual pedir,
// os treinos montados para ela.
func (s *Servico) carregarSemanaAdaptada(ctx context.Context, uid pgtype.UUID, f *fatos, semana []TreinoDaSemana) error {
	segunda := segundaDaSemana(f.hoje)
	linhas, err := s.q.SemanasComDiasEscolhidos(ctx, db.SemanasComDiasEscolhidosParams{UserID: uid, De: dataDoBanco(segunda.AddDate(0, 0, -7*53))})
	if err != nil {
		return err
	}
	f.diasEscolhidos = map[string]int{}
	for _, l := range linhas {
		f.diasEscolhidos[l.Week.Time.Format(formatoData)] = int(l.Days)
	}
	dias, escolheu := f.diasEscolhidos[segunda.Format(formatoData)]
	if !escolheu || !precisaAdaptar(dias, len(f.candidatos)) {
		return nil
	}

	treinados := map[string]bool{}
	e := entradaDaAdaptacao{fatos: *f, dias: dias, noPlano: len(f.candidatos), porGrupo: map[string]int{}, porExerc: map[int64]int{}}
	for _, t := range semana {
		treinados[t.Data] = true
		if t.Treino != nil {
			e.feitos = append(e.feitos, *t.Treino)
		}
	}
	domingo := segunda.AddDate(0, 0, 6)
	descansos, err := s.q.DescansosDoPeriodo(ctx, db.DescansosDoPeriodoParams{UserID: uid, De: dataDoBanco(f.hoje), Ate: dataDoBanco(domingo)})
	if err != nil {
		return err
	}
	folga := map[string]bool{}
	for _, d := range descansos {
		folga[d.Day.Time.Format(formatoData)] = true
	}
	var possiveis []time.Time
	for d := f.hoje; !d.After(domingo); d = d.AddDate(0, 0, 1) {
		if k := d.Format(formatoData); !folga[k] && !treinados[k] {
			possiveis = append(possiveis, d)
		}
	}
	var ultimo time.Time
	if len(f.sessoes) > 0 {
		ultimo = f.sessoes[0].dia
	}
	if e.datas = distribuirDias(possiveis, dias-len(treinados), ultimo); len(e.datas) == 0 {
		return nil
	}

	ts := func(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
	series, err := s.q.SeriesValidasNoPeriodo(ctx, db.SeriesValidasNoPeriodoParams{UserID: uid, De: ts(segunda), Ate: ts(f.hoje.AddDate(0, 0, 1))})
	if err != nil {
		return err
	}
	for _, l := range series {
		e.porGrupo[l.Grupo]++
		e.porExerc[l.ExerciseID]++
	}
	if e.exercicios, err = s.exerciciosDoCiclo(ctx, uid, f.candidatos); err != nil {
		return err
	}
	f.adaptados = montarTreinosAdaptados(e)
	return nil
}

func (s *Servico) exerciciosDoCiclo(ctx context.Context, uid pgtype.UUID, candidatos []candidato) ([]exercicioDoCiclo, error) {
	var lista []exercicioDoCiclo
	indice := map[int64]int{}
	for _, c := range candidatos {
		itens, err := s.exerciciosDoTreino(ctx, uid, c.treino.ID)
		if err != nil {
			return nil, err
		}
		for pos, it := range itens {
			if i, ok := indice[it.Exercicio.ID]; ok {
				lista[i].series += int(it.Alvo.Series)
				continue
			}
			grupo := "Outros"
			if it.Exercicio.Grupo != nil && strings.TrimSpace(*it.Exercicio.Grupo) != "" {
				grupo = strings.TrimSpace(*it.Exercicio.Grupo)
			}
			indice[it.Exercicio.ID] = len(lista)
			lista = append(lista, exercicioDoCiclo{item: it, grupo: grupo, series: int(it.Alvo.Series), posicao: pos})
		}
	}
	return lista, nil
}

// motivoAdaptado explica o treino montado, com o esporte na frente se ele pesou.
func motivoAdaptado(f fatos, t treinoAdaptado) string {
	dias := f.diasEscolhidos[segundaDaSemana(f.hoje).Format(formatoData)]
	frase := fmt.Sprintf("Semana de %d treinos: juntei os exercícios do seu plano para nenhum músculo ficar de fora.", dias)
	if dias == 1 {
		frase = "Semana de 1 treino: juntei os principais exercícios do seu plano."
	}
	return juntar(fraseDoCansaco(f, t.candidato()), frase)
}

// SugestaoDaSemana aparece quando seguir a fila do plano deixaria músculo sem treino na semana.
type SugestaoDaSemana struct {
	Dias   int    `json:"dias"`
	Porque string `json:"porque"`
}

// sugerirSemana olha os treinos feitos e os que ainda cabem: grupo importante do plano sem nenhum
// treino nesses dias vira sugestão de semana adaptada.
func sugerirSemana(f fatos, s SemanaDoTreinador, segunda time.Time) *SugestaoDaSemana {
	var total int32
	ciclo, coberto := map[string]int32{}, map[string]bool{}
	previstos := 0
	for _, d := range s.Dias {
		if d.Estado != estadoTreino || d.Treino == nil {
			continue
		}
		previstos++
		for _, c := range f.candidatos {
			if c.treino.Nome == *d.Treino {
				for g := range c.grupos {
					coberto[g] = true
				}
			}
		}
	}
	dias := s.Feitos + previstos
	if previstos == 0 || !precisaAdaptar(dias, len(f.candidatos)) {
		return nil
	}
	for _, c := range f.candidatos {
		for g, n := range c.grupos {
			ciclo[g] += n
			total += n
		}
	}
	var fora []string
	for g, n := range ciclo {
		ultimo, treinou := f.ultimoGrupo[g]
		if coberto[g] || (treinou && !ultimo.Before(segunda)) || emPausa(f, g) || float64(n) < parteQueImporta*float64(total) {
			continue
		}
		fora = append(fora, g)
	}
	if len(fora) == 0 {
		return nil
	}
	slices.Sort(fora)
	return &SugestaoDaSemana{Dias: dias, Porque: fmt.Sprintf(
		"Com %d treinos nesta semana, seguir a ordem do plano deixa %s sem treino. Posso juntar os exercícios para caber tudo.", dias, listar(fora))}
}

// AdaptarSemana guarda quantos treinos a pessoa quer nesta semana; zero volta ao plano e à meta.
// A meta de sempre, que vale para a liga, não muda.
func (s *Servico) AdaptarSemana(ctx context.Context, uid pgtype.UUID, dias int, agora time.Time) (Treinador, error) {
	if dias < 0 || dias > 7 {
		return Treinador{}, invalido("a semana tem de 1 a 7 treinos; 0 volta ao plano")
	}
	segunda := dataDoBanco(segundaDaSemana(diaLocal(agora, s.emissor.Fuso())))
	var err error
	if dias == 0 {
		err = s.q.VoltarAoPlanoNaSemana(ctx, db.VoltarAoPlanoNaSemanaParams{UserID: uid, Week: segunda})
	} else {
		err = s.q.EscolherDiasDaSemana(ctx, db.EscolherDiasDaSemanaParams{UserID: uid, Week: segunda, Days: int16(dias)})
	}
	if err != nil {
		return Treinador{}, err
	}
	return s.Treinador(ctx, uid, agora)
}

// treinoAdaptadoDeAgora é o próximo treino montado, para começar ou anotar.
func (s *Servico) treinoAdaptadoDeAgora(ctx context.Context, uid pgtype.UUID, agora time.Time) (treinoAdaptado, fatos, error) {
	f, _, err := s.carregarFatos(ctx, uid, agora)
	if err != nil {
		return treinoAdaptado{}, f, err
	}
	if len(f.adaptados) == 0 {
		return treinoAdaptado{}, f, naoEncontrado("esta semana não tem treino adaptado; escolha quantos treinos quer fazer")
	}
	return f.adaptados[0], f, nil
}

// nomeDaSessao é o treino do plano ou o montado para a semana; inválido em treino livre.
func nomeDaSessao(doPlano, variacao pgtype.Text) pgtype.Text {
	if doPlano.Valid {
		return doPlano
	}
	return variacao
}

func (s *Servico) adaptarSemana(w http.ResponseWriter, r *http.Request) {
	var p struct {
		Dias int `json:"dias"`
	}
	s.comTreinador(w, r, "adaptar a semana", &p, func(uid pgtype.UUID) (Treinador, error) {
		return s.AdaptarSemana(r.Context(), uid, p.Dias, time.Now())
	})
}
