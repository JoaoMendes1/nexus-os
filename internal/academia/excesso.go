package academia

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Excesso: o app confere o próprio treino antes de sugerir. Conta as séries de cada músculo,
// inclusive as que ele faz ajudando (o tríceps no supino vale meia série), e quando passam do
// ponto tira do dia o exercício que menos faz falta, dizendo o porquê. O plano não muda, e a
// pessoa sempre pode fazer mesmo assim.
//
// O grupo do cadastro é largo demais para isso: "Pernas" junta a frente e a parte de trás da
// coxa, e doze séries ali não são excesso de nada. Por isso o músculo sai do nome do exercício;
// o que não for reconhecido num grupo largo fica fora da conta, em vez de gerar aviso falso.

const (
	// limiteNoDia: acima disto, a série a mais no mesmo treino não mostra ganho detectável.
	limiteNoDia = 11.0
	// limiteNaSemana: daqui em diante a série rende o mínimo, e há poucos estudos.
	limiteNaSemana = 30.0
	// tetoMinimo e folgaDoCorte são escolhas de projeto: com a semana cheia o dia encolhe, mas não
	// some, e um corte nunca leva o músculo muito abaixo do limite.
	tetoMinimo   = 6.0
	folgaDoCorte = 3.0
	pesoDeAjuda  = 0.5
	// diasDaDecisao: por quanto tempo "quero fazer mesmo assim" continua valendo.
	diasDaDecisao = 28

	enxugoTirado  = "tirado"
	enxugoMantido = "mantido"
)

// Corte é um exercício que sai do treino de hoje, e o porquê.
type Corte struct {
	Musculo string `json:"musculo"`
	Porque  string `json:"porque"`
	resumo  string // vai para o histórico, no lugar do motivo de pular
}

// Excesso é um músculo que passou do ponto.
type Excesso struct {
	Musculo string  `json:"musculo"`
	Series  float64 `json:"series"`
	Limite  float64 `json:"limite"`
	Texto   string  `json:"texto"`
	// NaSemana: passou do ponto na soma da semana, e não num treino só.
	NaSemana bool `json:"na_semana,omitempty"`
}

const (
	peito        = "peito"
	ombroFrente  = "frente do ombro"
	ombroLado    = "lateral do ombro"
	ombroTras    = "parte de trás do ombro"
	triceps      = "tríceps"
	biceps       = "bíceps"
	antebraco    = "antebraço"
	dorsais      = "dorsais"
	costasMeio   = "meio das costas"
	quadriceps   = "quadríceps"
	posterior    = "parte de trás da coxa"
	gluteos      = "glúteos"
	panturrilhas = "panturrilha"
	abdomen      = "abdômen"
)

// grupoDeUmMusculo: grupos do cadastro que já dizem o músculo.
var grupoDeUmMusculo = map[string]string{
	"peito": peito, "triceps": triceps, "biceps": biceps, "antebraco": antebraco, "antebracos": antebraco,
	"panturrilha": panturrilhas, "panturrilhas": panturrilhas, "abdomen": abdomen, "core": abdomen,
	"quadriceps": quadriceps, "posterior": posterior, "posterior de coxa": posterior, "posteriores": posterior,
	"isquiotibiais": posterior, "gluteo": gluteos, "gluteos": gluteos,
}

// movimento reconhece um exercício pelo grupo e por um trecho do nome. Dois exercícios com o
// mesmo nome de movimento repetem o estímulo.
type movimento struct {
	palavras []string
	nome     string // vazio: não dá para dizer que repete outro
	musculo  string // vazio: o do grupo
	ajudam   []string
}

// Em cada grupo vale a primeira linha que combinar: a mais específica vem antes.
var movimentos = map[string][]movimento{
	"peito": {
		{[]string{"voador", "crucifixo", "crossover", "cross over", "peck", "fly"}, "abertura", "", nil},
		{[]string{"inclinad"}, "supino inclinado", "", []string{triceps, ombroFrente}},
		{[]string{"supino", "press", "flexao", "mergulho", "paralela"}, "supino", "", []string{triceps, ombroFrente}},
	},
	"ombros": {
		{[]string{"face pull", "invertid", "invers", "posterior", "revers"}, "abertura para trás", ombroTras, []string{costasMeio}},
		{[]string{"lateral", "remada alta"}, "elevação lateral", ombroLado, nil},
		{[]string{"frontal"}, "elevação frontal", ombroFrente, nil},
		{[]string{"desenvolvimento", "press", "militar", "arnold"}, "desenvolvimento", ombroFrente, []string{ombroLado, triceps}},
	},
	"triceps": {
		{[]string{"supino", "mergulho", "paralela", "banco"}, "empurrar com o braço fechado", "", []string{peito, ombroFrente}},
		{[]string{"testa", "frances", "overhead", "acima da cabeca", "nuca"}, "extensão alongada", "", nil},
		{[]string{"corda", "barra", "polia", "pulley", "pushdown", "coice", "kickback"}, "extensão com o braço junto do corpo", "", nil},
	},
	"biceps": {
		{[]string{"martelo", "neutra"}, "rosca martelo", "", []string{antebraco}},
		{[]string{"scott", "concentrada", "spider"}, "rosca com o braço à frente", "", nil},
		{[]string{"inclinad"}, "rosca com o braço atrás", "", nil},
		{[]string{"rosca"}, "rosca", "", nil},
	},
	"antebraco": {
		{[]string{"punho inversa", "punho invertida"}, "rosca de punho inversa", "", nil},
		{[]string{"punho"}, "rosca de punho", "", nil},
		{[]string{"inversa", "invertida"}, "rosca inversa", "", nil},
	},
	"costas": {
		{[]string{"voador", "crucifixo", "face pull"}, "abertura para trás", ombroTras, []string{costasMeio}},
		{[]string{"pullover", "pull over"}, "pullover", dorsais, nil},
		{[]string{"barra fixa", "puxada", "pulldown", "pulley"}, "puxada", dorsais, []string{costasMeio, biceps}},
		{[]string{"remada", "serrote"}, "remada", costasMeio, []string{dorsais, ombroTras, biceps}},
	},
	"pernas": {
		{[]string{"extensora"}, "extensora", quadriceps, nil},
		{[]string{"flexora"}, "flexora", posterior, nil},
		{[]string{"stiff", "romeno", "terra", "good morning"}, "levantamento", posterior, []string{gluteos}},
		{[]string{"afundo", "passada", "avanco", "bulgaro"}, "afundo", quadriceps, []string{gluteos}},
		{[]string{"agachamento", "hack"}, "agachamento", quadriceps, []string{gluteos}},
		{[]string{"leg press"}, "leg press", quadriceps, []string{gluteos}},
		{[]string{"abdutora", "pelvica", "gluteo"}, "", gluteos, nil},
	},
}

// usoDoExercicio diz que músculos o exercício trabalha: 1 no principal, meio em quem ajuda.
type usoDoExercicio struct {
	principal string
	movimento string
	pesos     map[string]float64
}

func usoDe(nome string, grupo *string, secundarios []string) usoDoExercicio {
	u := usoDoExercicio{pesos: map[string]float64{}}
	if grupo == nil {
		return u
	}
	g, n := normalizar(*grupo), normalizar(nome)
	u.principal = grupoDeUmMusculo[g]
	lista := movimentos[g]
	if slices.Contains(partesDaPerna, g) {
		lista = movimentos["pernas"]
	}
	if g == "ombro" {
		lista = movimentos["ombros"]
	}
	for _, m := range lista {
		if !slices.ContainsFunc(m.palavras, func(p string) bool { return strings.Contains(n, p) }) {
			continue
		}
		u.movimento = m.nome
		if u.principal == "" {
			u.principal = m.musculo
		}
		for _, a := range m.ajudam {
			u.pesos[a] = pesoDeAjuda
		}
		break
	}
	for _, s := range secundarios {
		if m := grupoDeUmMusculo[normalizar(s)]; m != "" {
			u.pesos[m] = pesoDeAjuda
		}
	}
	if u.principal != "" {
		u.pesos[u.principal] = 1
	}
	return u
}

// itemNaConta é um exercício do dia, no plano ou no treino aberto.
type itemNaConta struct {
	nome   string
	uso    usoDoExercicio
	series int
	// fixo: já começou, ou a pessoa pôs no treino por conta própria. Conta, mas não sai.
	fixo       bool
	prioridade bool
	// mantido: a pessoa já quis fazer mesmo assim. O músculo dele não se discute mais.
	mantido bool
}

func cargaPorMusculo(itens []itemNaConta, fora map[int]Corte) map[string]float64 {
	total := map[string]float64{}
	for i, it := range itens {
		if _, saiu := fora[i]; saiu {
			continue
		}
		for m, p := range it.uso.pesos {
			total[m] += p * float64(it.series)
		}
	}
	return total
}

// tetoDe é quanto o músculo ainda aceita hoje; pelaSemana diz se foi ela que apertou.
func tetoDe(naSemana float64) (teto float64, pelaSemana bool) {
	if resta := limiteNaSemana - naSemana; resta < limiteNoDia {
		return max(tetoMinimo, resta), true
	}
	return limiteNoDia, false
}

// enxugar escolhe o que sai do treino e o que só merece aviso. É pura: testada sem banco.
func enxugar(itens []itemNaConta, semana map[string]float64) (map[int]Corte, []Excesso) {
	cortes := map[int]Corte{}
	var excessos []Excesso
	total := cargaPorMusculo(itens, cortes)
	musculos := make([]string, 0, len(total))
	for m := range total {
		musculos = append(musculos, m)
	}
	// Do que mais passa ao que menos passa: um corte pode resolver dois músculos.
	sort.Slice(musculos, func(i, j int) bool {
		if total[musculos[i]] != total[musculos[j]] {
			return total[musculos[i]] > total[musculos[j]]
		}
		return musculos[i] < musculos[j]
	})
	for _, m := range musculos {
		teto, pelaSemana := tetoDe(semana[m])
		for {
			agora := cargaPorMusculo(itens, cortes)[m]
			if agora <= teto {
				break
			}
			sai, repete := quemSai(itens, cortes, m, agora, teto)
			if sai < 0 {
				excessos = append(excessos, Excesso{Musculo: m, Series: agora, Limite: teto, Texto: textoDoExcesso(itens, m, agora, semana[m], pelaSemana)})
				break
			}
			cortes[sai] = novoCorte(itens, cortes, sai, repete, m, agora, semana[m], pelaSemana)
		}
	}
	return cortes, excessos
}

// quemSai escolhe entre os exercícios que têm o músculo como principal: primeiro o que repete o
// movimento de outro, depois o último do treino. Devolve -1 se nenhum pode sair.
func quemSai(itens []itemNaConta, cortes map[int]Corte, m string, agora, teto float64) (sai, repete int) {
	sai, repete = -1, -1
	var diretos []int
	for i, it := range itens {
		if _, saiu := cortes[i]; saiu || it.uso.principal != m || it.series == 0 {
			continue
		}
		if it.mantido {
			return -1, -1
		}
		diretos = append(diretos, i)
	}
	if len(diretos) < 2 {
		return -1, -1
	}
	for _, i := range diretos {
		it := itens[i]
		if it.fixo || it.prioridade || agora-float64(it.series) < teto-folgaDoCorte {
			continue
		}
		igual := -1
		for _, j := range diretos {
			if j != i && it.uso.movimento != "" && itens[j].uso.movimento == it.uso.movimento {
				igual = j
				break
			}
		}
		if sai < 0 || igual >= 0 || repete < 0 {
			sai, repete = i, igual
		}
	}
	return sai, repete
}

func novoCorte(itens []itemNaConta, cortes map[int]Corte, sai, repete int, m string, agora, naSemana float64, pelaSemana bool) Corte {
	c := Corte{Musculo: m, resumo: fmt.Sprintf("Tirado pelo app: o treino passaria do ponto em %s", m)}
	var frases []string
	if pelaSemana {
		frases = append(frases, fmt.Sprintf("Esta semana já teve %s séries de %s, e a partir de %s cada uma rende muito pouco.",
			numero(naSemana), m, numero(limiteNaSemana)))
	} else {
		frases = append(frases, fmt.Sprintf("Com ele, o treino teria %s séries de %s%s. Acima de %s no mesmo dia, série a mais quase não rende.",
			numero(agora), m, quemAjuda(itens, cortes, m), numero(limiteNoDia)))
	}
	if repete >= 0 {
		frases = append(frases, fmt.Sprintf("E ele repete o movimento de %s.", itens[repete].nome))
	}
	c.Porque = strings.Join(frases, " ")
	return c
}

// quemAjuda explica de onde vêm as séries que não são do próprio músculo.
func quemAjuda(itens []itemNaConta, cortes map[int]Corte, m string) string {
	var nomes []string
	series := 0
	for i, it := range itens {
		if _, saiu := cortes[i]; saiu || it.uso.principal == m || it.uso.pesos[m] == 0 || it.series == 0 {
			continue
		}
		nomes = append(nomes, it.nome)
		series += it.series
	}
	if len(nomes) == 0 {
		return ""
	}
	onde := juntarE(nomes)
	if len(nomes) > 2 {
		onde = "outros exercícios"
	}
	return fmt.Sprintf(", contando metade das %d de %s", series, onde)
}

func textoDoExcesso(itens []itemNaConta, m string, agora, naSemana float64, pelaSemana bool) string {
	texto := fmt.Sprintf("%s: %s séries no treino. Acima de %s no mesmo dia, série a mais quase não rende.", primeiraMaiuscula(m), numero(agora), numero(limiteNoDia))
	if pelaSemana {
		texto = fmt.Sprintf("%s: %s séries nesta semana, fora as de hoje. A partir de %s, cada uma rende muito pouco.", primeiraMaiuscula(m), numero(naSemana), numero(limiteNaSemana))
	}
	for _, it := range itens {
		if it.uso.principal != m {
			continue
		}
		if it.mantido {
			return texto + fmt.Sprintf(" Você preferiu fazer %s, então deixei.", it.nome)
		}
		if it.prioridade {
			return texto + " É prioridade sua, então não tirei nada: pare antes se sentir cansaço."
		}
	}
	return texto + " Se cansar, pode parar antes."
}

func numero(v float64) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', -1, 64), ".", ",", 1)
}

func contaDoItem(it ItemDoDia) itemNaConta {
	ex := it.Exercicio
	return itemNaConta{nome: ex.Nome, uso: usoDe(ex.Nome, ex.Grupo, ex.MusculosSecundarios), series: int(it.Alvo.Series)}
}

// enxugarItens marca com Tirar o que sai do treino que ainda não começou, e devolve os avisos.
func (s *Servico) enxugarItens(ctx context.Context, uid pgtype.UUID, f fatos, itens []ItemDoDia) ([]Excesso, error) {
	semana, mantidos, err := s.semanaPorMusculo(ctx, uid, f.hoje)
	if err != nil {
		return nil, err
	}
	conta := make([]itemNaConta, len(itens))
	for i, it := range itens {
		conta[i] = contaDoItem(it)
		conta[i].mantido = mantidos[it.Exercicio.ID]
		conta[i].prioridade = it.Exercicio.Grupo != nil && f.prioridades[normalizar(*it.Exercicio.Grupo)]
	}
	cortes, excessos := enxugar(conta, semana)
	for i, c := range cortes {
		itens[i].Tirar = &c
	}
	return naoNulo(excessos), nil
}

func naoNulo(e []Excesso) []Excesso {
	if e == nil {
		return []Excesso{}
	}
	return e
}

// cabeRepor diz se o exercício reposto entra sem nenhum músculo passar do ponto hoje.
func cabeRepor(itens []ItemDoDia, novo ItemDoDia) bool {
	var conta []itemNaConta
	for _, it := range itens {
		if it.Tirar == nil {
			conta = append(conta, contaDoItem(it))
		}
	}
	n := contaDoItem(novo)
	total := cargaPorMusculo(append(conta, n), nil)
	for m := range n.uso.pesos {
		if total[m] > limiteNoDia {
			return false
		}
	}
	return true
}

// naoCabe troca o destino do que voltaria hoje e passaria do ponto.
func (r *Reposicao) naoCabe(exercicio int64) {
	repor := 0
	for i := range r.Exercicios {
		f := &r.Exercicios[i]
		if f.ExercicioID == exercicio {
			f.Destino, f.Em = destinoPassar, nil
			f.Porque = "O treino de hoje já tem séries bastantes desse músculo. Volta com o plano."
		}
		if f.Destino == destinoRepor {
			repor++
		}
	}
	r.Frase = fraseDaReposicao(repor, len(r.Exercicios))
}

// semanaPorMusculo soma as séries dos treinos concluídos desde segunda-feira e diz que
// exercícios a pessoa preferiu manter nas últimas semanas.
func (s *Servico) semanaPorMusculo(ctx context.Context, uid pgtype.UUID, hoje time.Time) (map[string]float64, map[int64]bool, error) {
	ts := func(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
	series, err := s.q.SeriesValidasNoPeriodo(ctx, db.SeriesValidasNoPeriodoParams{UserID: uid, De: ts(segundaDaSemana(hoje)), Ate: ts(hoje.AddDate(0, 0, 1))})
	if err != nil {
		return nil, nil, err
	}
	semana := map[string]float64{}
	for _, l := range series {
		for m, p := range usoDe(l.Exercicio, &l.Grupo, l.SecondaryMuscles).pesos {
			semana[m] += p
		}
	}
	decisoes, err := s.q.DecisoesDeEnxugo(ctx, db.DecisoesDeEnxugoParams{UserID: uid, De: ts(hoje.AddDate(0, 0, -diasDaDecisao))})
	if err != nil {
		return nil, nil, err
	}
	mantidos := map[int64]bool{}
	for _, d := range decisoes {
		mantidos[d.ExerciseID] = d.Decisao == enxugoMantido
	}
	return semana, mantidos, nil
}

// avaliarSessao refaz a conta com o treino aberto: vale o que foi feito, mais o que ainda falta.
// Aqui o app só sugere, porque tirar um exercício no meio do treino confundiria.
func (s *Servico) avaliarSessao(ctx context.Context, uid pgtype.UUID, itens []ExercicioDaSessao) error {
	prioridades, err := s.prioridadesDoPlano(ctx, uid)
	if err != nil {
		return err
	}
	semana, mantidos, err := s.semanaPorMusculo(ctx, uid, diaLocal(time.Now(), s.emissor.Fuso()))
	if err != nil {
		return err
	}
	conta := make([]itemNaConta, len(itens))
	decidido := map[string]bool{}
	for i, it := range itens {
		feitas := 0
		for _, sr := range it.Series {
			if !sr.Aquecimento {
				feitas++
			}
		}
		c := itemNaConta{
			nome: it.Exercicio.Nome, uso: usoDe(it.Exercicio.Nome, it.Exercicio.Grupo, it.Exercicio.MusculosSecundarios),
			series: feitas, fixo: feitas > 0 || it.Alvo == nil || it.Pulado != nil,
			prioridade: it.Exercicio.Grupo != nil && prioridades[normalizar(*it.Exercicio.Grupo)],
			mantido:    it.Pulado == nil && (it.mantido || mantidos[it.Exercicio.ID]),
		}
		if it.Alvo != nil && it.Pulado == nil {
			c.series = max(feitas, int(it.Alvo.Series))
		}
		if c.mantido {
			decidido[c.uso.principal] = true
		}
		conta[i] = c
	}
	cortes, excessos := enxugar(conta, semana)
	for i, c := range cortes {
		itens[i].Tirar = &c
	}
	for _, e := range excessos {
		if decidido[e.Musculo] {
			continue // já respondeu sobre este músculo: insistir seria chato
		}
		for i := range itens {
			if conta[i].uso.principal == e.Musculo && itens[i].Pulado == nil {
				itens[i].Excesso = &e
			}
		}
	}
	return nil
}

func (s *Servico) prioridadesDoPlano(ctx context.Context, uid pgtype.UUID) (map[string]bool, error) {
	planos, err := s.q.ListarPlanos(ctx, uid)
	if err != nil {
		return nil, err
	}
	m := map[string]bool{}
	for _, p := range planos {
		if !p.Active {
			continue
		}
		for _, g := range p.PriorityGroups {
			m[normalizar(g)] = true
		}
	}
	return m, nil
}

// excessosDoPlano avalia um treino do plano sozinho, para a tela Plano.
func excessosDoPlano(itens []ItemDoPlano, prioridades []string) []Excesso {
	conta := make([]itemNaConta, len(itens))
	for i, it := range itens {
		ex := it.Exercicio
		conta[i] = itemNaConta{nome: ex.Nome, uso: usoDe(ex.Nome, ex.Grupo, ex.MusculosSecundarios), series: int(it.Series)}
		conta[i].prioridade = ex.Grupo != nil && slices.ContainsFunc(prioridades, func(p string) bool { return MesmoNome(p, *ex.Grupo) })
	}
	total := cargaPorMusculo(conta, nil)
	cortes, excessos := enxugar(conta, nil)
	for i := range conta {
		if c, ok := cortes[i]; ok {
			excessos = append(excessos, Excesso{Musculo: c.Musculo, Series: total[c.Musculo], Limite: limiteNoDia,
				Texto: fmt.Sprintf("%s: %s séries neste treino, contando as de quem ajuda. Acima de %s, quase não rende. Se quiser tirar um, comece por %s.",
					primeiraMaiuscula(c.Musculo), numero(total[c.Musculo]), numero(limiteNoDia), conta[i].nome)})
		}
	}
	return naoNulo(excessos)
}

// excessosDaSemana olha o que já foi feito: o músculo que passou do ponto na semana ou num dia.
func excessosDaSemana(linhas []db.SeriesValidasNoPeriodoRow, segunda time.Time, fuso *time.Location) []Excesso {
	semana := map[string]float64{}
	dias := map[string]map[string]float64{} // músculo -> dia -> séries
	for _, l := range linhas {
		if l.StartedAt.Time.Before(segunda) {
			continue
		}
		dia := diaLocal(l.StartedAt.Time, fuso).Format(formatoData)
		for m, p := range usoDe(l.Exercicio, &l.Grupo, l.SecondaryMuscles).pesos {
			semana[m] += p
			if dias[m] == nil {
				dias[m] = map[string]float64{}
			}
			dias[m][dia] += p
		}
	}
	lista := []Excesso{}
	for m, total := range semana {
		if total >= limiteNaSemana {
			lista = append(lista, Excesso{Musculo: m, Series: total, Limite: limiteNaSemana, NaSemana: true, Texto: fmt.Sprintf(
				"%s séries na semana. A partir de %s, cada uma rende muito pouco: dá para folgar esse músculo até domingo.", numero(total), numero(limiteNaSemana))})
			continue
		}
		pior := ""
		for d, n := range dias[m] {
			if n > limiteNoDia && (pior == "" || n > dias[m][pior] || (n == dias[m][pior] && d < pior)) {
				pior = d
			}
		}
		if pior != "" {
			lista = append(lista, Excesso{Musculo: m, Series: dias[m][pior], Limite: limiteNoDia, Texto: fmt.Sprintf(
				"%s séries num dia só (%s). Acima de %s no mesmo dia, série a mais quase não rende.", numero(dias[m][pior]), nomeDoDia(pior), numero(limiteNoDia))})
		}
	}
	sort.Slice(lista, func(i, j int) bool {
		if lista[i].Series != lista[j].Series {
			return lista[i].Series > lista[j].Series
		}
		return lista[i].Musculo < lista[j].Musculo
	})
	return lista
}

// DecidirExcesso aceita (tirar) ou recusa a sugestão de deixar um exercício de fora hoje.
func (s *Servico) DecidirExcesso(ctx context.Context, uid pgtype.UUID, sessao, item int64, tirar bool) error {
	estado, err := s.montarEstado(ctx, uid)
	if err != nil {
		return err
	}
	if estado.Sessao == nil || estado.Sessao.ID != sessao {
		return naoEncontrado("treino em andamento não encontrado")
	}
	i := slices.IndexFunc(estado.Sessao.Exercicios, func(e ExercicioDaSessao) bool { return e.ID == item })
	if i < 0 {
		return naoEncontrado("exercício não encontrado neste treino")
	}
	corte := estado.Sessao.Exercicios[i].Tirar
	if corte == nil {
		return conflito("não há sugestão de tirar este exercício")
	}
	p := db.DecidirEnxugoParams{Decisao: enxugoMantido, ID: item, UserID: uid, SessionID: sessao}
	if tirar {
		p.Decisao, p.Motivo = enxugoTirado, pgtype.Text{String: corte.resumo, Valid: true}
	}
	_, err = s.q.DecidirEnxugo(ctx, p)
	return err
}

func (s *Servico) decidirExcesso(w http.ResponseWriter, r *http.Request) {
	uid, sessao, ok := s.sessaoAberta(w, r)
	if !ok {
		return
	}
	item, ok := idDaURL(w, r, "exercicio")
	if !ok {
		return
	}
	var p struct {
		Tirar bool `json:"tirar"`
	}
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if err := s.DecidirExcesso(r.Context(), uid, sessao, item, p.Tirar); err != nil {
		responderErro(w, err, "decidir exercício em excesso")
		return
	}
	s.responderEstado(w, r, uid, http.StatusOK)
}
