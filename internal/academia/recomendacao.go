package academia

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
)

// Recomendação do treino do dia (#14). Substitui "o próximo da sequência": depois de faltas,
// a sequência fixa mandava treinar costas com perna uma semana parada. Aqui cada treino do
// plano ganha uma nota a partir de fatos do histórico, e o de maior nota é o recomendado.
//
// A nota de um treino, olhando os grupos musculares dele (pesados pelas séries do plano):
//   - descanso: quantos dias, em média, esses grupos estão sem treino (até 14);
//   - prioridade: bônus pela parte do treino que é grupo prioritário do plano;
//   - foco: bônus pelos dias sem o exercício principal do treino (foco.go). O peito treinado
//     num dia de ombro conta para a recuperação, mas não faz o papel do supino;
//   - recuperação: desconto pela parte do treino que foi treinada hoje ou ontem, e metade dele
//     quando o grupo do foco foi treinado anteontem;
//   - pausa: grupo em pausa por dor (corpododia.go) sai da conta, e o treino que depende dele
//     perde pontos na proporção das séries que não vão acontecer;
//   - esporte: o grupo que o futebol ou a corrida cansou conta como treinado ontem (cansaco.go),
//     e na véspera de um esporte marcado leva meio desconto.
// A melhor nota decide o que treinar. Entre os treinos parecidos com ela (os mesmos músculos)
// e em quase empate (até margemDoCiclo), vai o feito há mais tempo, com "nunca feito"
// primeiro: assim Pull A e Pull B se alternam, em vez de o A ganhar sempre por meio ponto. Só
// entre parecidos: o Pull A não passa na frente do peito parado há mais tempo só porque o
// Push B foi feito um dia depois dele. O usuário sempre pode escolher outro: isto é sugestão,
// não trava.

const (
	diasMaximos      = 14   // um grupo parado há 14 dias ou mais conta igual a "nunca"
	pesoPrioridade   = 3.0  // dias de bônus para um treino todo de grupos prioritários
	pesoRecuperacao  = 10.0 // dias de desconto para um treino todo de grupos de ontem
	parteAnteontem   = 0.5  // parte do desconto que vale para o grupo do foco treinado anteontem
	diasParaRetomada = 3    // a partir daqui, "você está há N dias sem treinar"
	parteQueCansa    = 0.25 // até esta parte do treino treinada ontem, ainda "descansado"
	// margemDoCiclo: notas a até 2 pontos (uns 2 dias de descanso) da melhor contam como
	// quase empate. Menor que o desconto de recuperação, então nunca traz o grupo de ontem.
	margemDoCiclo = 2.0
	// parteParecida: dois treinos são do mesmo tipo quando dividem ao menos esta parte das séries.
	parteParecida    = 0.5
	pesoPausa        = 15.0 // desconto para um treino todo de grupos em pausa
	diasParaOProximo = 14   // até onde procurar o próximo dia de treino
	// parteRelevante: grupo com menos séries que isto não aparece no motivo ("faz N dias...").
	parteRelevante = 0.2
)

// Recomendacao é o treino do dia, o porquê e o que fazer em cada exercício.
type Recomendacao struct {
	Treino TreinoDoPlano `json:"treino"`
	// Data é o dia para o qual a recomendação vale (AAAA-MM-DD): hoje, ou o próximo dia de
	// treino quando hoje já teve um.
	Data string `json:"data"`
	// Motivo é uma ou duas frases curtas, prontas para a tela e para o Claude.
	Motivo string `json:"motivo"`
	// Grupos são os grupos musculares do treino, do que tem mais séries ao que tem menos.
	Grupos     []string    `json:"grupos"`
	Exercicios []ItemDoDia `json:"exercicios"`
	// Cortados são os exercícios do plano que ficam de fora hoje, por grupo em pausa.
	Cortados []string `json:"cortados"`
	// Excessos são os músculos que passam do ponto hoje e ficaram como estão, com o porquê.
	Excessos []Excesso `json:"excessos"`
	// MinutosCurta é a duração da versão curta (os exercícios com na_curta); nil quando ela
	// quase não economiza tempo.
	MinutosCurta *int `json:"minutos_curta"`
	// Prontidao diz se hoje é dia de treino normal, leve ou de descansar. É a do treinador, que
	// conhece a semana; vem preenchida no estado do treino.
	Prontidao Prontidao `json:"prontidao"`
}

// ItemDoDia é um exercício do treino recomendado, com a meta do plano e a última vez.
type ItemDoDia struct {
	Exercicio  Exercicio   `json:"exercicio"`
	Alvo       Alvo        `json:"alvo"`
	UltimaVez  *UltimaVez  `json:"ultima_vez"`
	Progressao *Progressao `json:"progressao"`
	// Parecido só vem quando falta peso no histórico (ver ExercicioDaSessao.Parecido).
	Parecido *Parecido `json:"parecido,omitempty"`
	// NaCurta diz se o exercício entra na versão curta do treino.
	NaCurta bool `json:"na_curta"`
	// SeriesLeves é quanto fazer na versão leve do treino.
	SeriesLeves int32 `json:"series_leves"`
	// SegurarCarga: volta aos poucos depois de uma lesão. Menos séries e a carga da última vez.
	SegurarCarga bool `json:"segurar_carga,omitempty"`
	// Tirar vem quando o exercício sai do treino de hoje: o músculo dele já tem séries demais.
	Tirar *Corte `json:"tirar,omitempty"`
	// Repor vem quando o exercício não é deste treino: ficou faltando em outro da semana.
	Repor *OrigemDaReposicao `json:"repor,omitempty"`
	// mantido: o app sugeriu tirar e a pessoa quis fazer.
	mantido bool
}

// TreinoDaSemana é um treino concluído na semana atual (segunda a domingo).
type TreinoDaSemana struct {
	Data   string  `json:"data"` // AAAA-MM-DD no fuso do usuário
	Treino *string `json:"treino"`
}

type candidato struct {
	treino TreinoDoPlano
	ordem  int
	grupos map[string]int32 // grupo -> séries do plano
	// exercicios do plano, na ordem; o principal sai deles (foco.go).
	exercicios []exercicioDoPlano
}

type fatos struct {
	hoje         time.Time // meia-noite local
	lendo        time.Time // o dia de quem lê, quando hoje é um dia futuro; zero é o próprio hoje
	candidatos   []candidato
	ultimoGrupo  map[string]time.Time // dia local
	ultimoTreino map[int64]time.Time  // dia local
	// ultimoExercicio: exercício do plano -> último dia em que ele, ou um substituto, foi feito.
	ultimoExercicio map[int64]time.Time
	sessoes         []sessaoRecente // mais recente primeiro
	prioridades     map[string]bool
	pausas          map[string]time.Time // grupo normalizado -> último dia da pausa, incluído
	voltando        map[string]time.Time // grupo normalizado -> último dia da volta aos poucos
	evitar          []restricao          // exercícios que forçam uma região em pausa
	aliviar         []restricao          // os mesmos, na volta aos poucos
	cansacos        []cansaco
	// diasEscolhidos: segunda-feira -> treinos que a pessoa quer naquela semana.
	diasEscolhidos map[string]int
	adaptados      []treinoAdaptado // montados para esta semana, em ordem de data
}

type sessaoRecente struct {
	dia    time.Time
	treino string
}

// escolher devolve o índice do candidato recomendado. Sem candidatos, -1.
func escolher(f fatos) int {
	if len(f.candidatos) == 0 {
		return -1
	}
	const igual = 1e-9
	notas := make([]float64, len(f.candidatos))
	parado := make([]int, len(f.candidatos))
	for i, c := range f.candidatos {
		notas[i], parado[i] = nota(f, c), diasDesdeTreino(f, c.treino.ID)
	}
	// Os candidatos estão na ordem do plano: em empate total, fica o primeiro.
	melhor := 0
	for i := range notas {
		if notas[i] > notas[melhor]+igual || (math.Abs(notas[i]-notas[melhor]) <= igual && parado[i] > parado[melhor]) {
			melhor = i
		}
	}
	escolhido := melhor
	for i, c := range f.candidatos {
		if notas[i] < notas[melhor]-margemDoCiclo-igual || !parecidos(c, f.candidatos[melhor]) {
			continue
		}
		if parado[i] > parado[escolhido] || (parado[i] == parado[escolhido] && notas[i] > notas[escolhido]+igual) {
			escolhido = i
		}
	}
	return escolhido
}

// parecidos diz se dois treinos trabalham os mesmos músculos: soma, grupo a grupo, a parte
// das séries que os dois têm em comum.
func parecidos(a, b candidato) bool {
	var totalA, totalB, comum float64
	for _, s := range a.grupos {
		totalA += float64(s)
	}
	for _, s := range b.grupos {
		totalB += float64(s)
	}
	if totalA == 0 || totalB == 0 {
		return false
	}
	for g, s := range a.grupos {
		comum += min(float64(s)/totalA, float64(b.grupos[g])/totalB)
	}
	return comum >= parteParecida
}

// emPausa diz se o grupo está em pausa por dor no dia que os fatos olham.
func emPausa(f fatos, grupo string) bool {
	ate, ok := f.pausas[normalizar(grupo)]
	return ok && !f.hoje.After(ate)
}

// passouNaFrente diz se c foi escolhido pelo ciclo, mesmo com nota menor que a de outro.
func passouNaFrente(f fatos, c candidato) bool {
	minha := nota(f, c)
	for _, o := range f.candidatos {
		if nota(f, o) > minha+1e-9 {
			return true
		}
	}
	return false
}

func nota(f fatos, c candidato) float64 {
	var total, pausado, descanso, prioridade, cansado float64
	foco, _ := principal(c)
	for g, series := range c.grupos {
		s := float64(series)
		if emPausa(f, g) {
			pausado += s
			continue
		}
		total += s
		dias, vespera := diasDesdeGrupo(f, g), false
		if k := cansacoDe(f, g); k != nil {
			if !k.vespera {
				dias = min(dias, 1)
			} else if dias > 1 {
				cansado += parteVespera * s
				vespera = true
			}
		}
		descanso += s * float64(dias)
		if f.prioridades[normalizar(g)] {
			prioridade += s
		}
		switch {
		case dias <= 1:
			cansado += s
		case dias == 2 && g == foco.grupo && !vespera:
			cansado += parteAnteontem * s
		}
	}
	if total == 0 {
		return -pesoPausa * pausado // todo em pausa: só se não houver mais nada
	}
	return descanso/total + pesoPrioridade*prioridade/total - pesoRecuperacao*cansado/total - pesoPausa*pausado/(total+pausado) + bonusDoFoco(f, c)
}

func diasDesdeGrupo(f fatos, grupo string) int {
	d, ok := f.ultimoGrupo[grupo]
	if !ok {
		return diasMaximos
	}
	return min(diasEntre(d, f.hoje), diasMaximos)
}

func diasDesdeTreino(f fatos, id int64) int {
	d, ok := f.ultimoTreino[id]
	if !ok {
		return math.MaxInt32
	}
	return diasEntre(d, f.hoje)
}

// diasEntre conta dias de calendário entre duas meias-noites locais.
func diasEntre(de, ate time.Time) int {
	a := time.Date(de.Year(), de.Month(), de.Day(), 0, 0, 0, 0, time.UTC)
	b := time.Date(ate.Year(), ate.Month(), ate.Day(), 0, 0, 0, 0, time.UTC)
	return int(b.Sub(a).Hours() / 24)
}

// gruposEmOrdem: do grupo com mais séries ao com menos; empate em ordem alfabética. Grupo em
// pausa fica de fora, a não ser que o treino inteiro esteja em pausa.
func gruposEmOrdem(f fatos, c candidato) []string {
	grupos := make([]string, 0, len(c.grupos))
	for g := range c.grupos {
		if !emPausa(f, g) {
			grupos = append(grupos, g)
		}
	}
	if len(grupos) == 0 {
		for g := range c.grupos {
			grupos = append(grupos, g)
		}
	}
	sort.Slice(grupos, func(a, b int) bool {
		if c.grupos[grupos[a]] != c.grupos[grupos[b]] {
			return c.grupos[grupos[a]] > c.grupos[grupos[b]]
		}
		return grupos[a] < grupos[b]
	})
	return grupos
}

// maisParados são os grupos relevantes do treino parados há mais tempo (até três), e há
// quantos dias. São eles que explicam a escolha, não só o grupo com mais séries.
func maisParados(f fatos, c candidato) ([]string, int) {
	grupos := gruposEmOrdem(f, c)
	var total int32
	for _, g := range grupos {
		total += c.grupos[g]
	}
	var nomes []string
	maior := -1
	for _, g := range grupos {
		if float64(c.grupos[g]) < parteRelevante*float64(total) {
			continue
		}
		dias := diasDesdeGrupo(f, g)
		if dias > maior {
			nomes, maior = nil, dias
		}
		if dias == maior && len(nomes) < 3 {
			nomes = append(nomes, g)
		}
	}
	if len(nomes) == 0 && len(grupos) > 0 { // treino pulverizado: nenhum grupo passa do corte
		return grupos[:1], diasDesdeGrupo(f, grupos[0])
	}
	return nomes, maior
}

// listar junta nomes por extenso, em minúsculas: "peito, ombros e tríceps".
func listar(nomes []string) string {
	m := make([]string, len(nomes))
	for i, n := range nomes {
		m[i] = strings.ToLower(n)
	}
	if len(m) < 2 {
		return strings.Join(m, "")
	}
	return strings.Join(m[:len(m)-1], ", ") + " e " + m[len(m)-1]
}

// motivo explica a escolha em linguagem simples, em no máximo duas frases.
func motivo(f fatos, c candidato) string {
	if len(f.sessoes) == 0 {
		return "Primeiro treino registrado: comece por este."
	}
	if len(c.grupos) == 0 {
		return "É o próximo treino do plano."
	}
	grupos, dias := maisParados(f, c)
	var frases []string

	esporte := fraseDoCansaco(f, c)
	if foco := fraseDoFoco(f, c); foco != "" && esporte == "" {
		if parado := diasEntre(f.sessoes[0].dia, f.hoje); parado >= diasParaRetomada {
			foco += fmt.Sprintf(" Você está há %d dias sem treinar: aqueça bem antes.", parado)
		}
		return foco
	}
	if esporte != "" {
		frases = append(frases, esporte)
	}
	if esporte == "" && passouNaFrente(f, c) {
		if feito := diasDesdeTreino(f, c.treino.ID); feito == math.MaxInt32 {
			frases = append(frases, fmt.Sprintf("Você ainda não fez o %s.", c.treino.Nome))
		} else {
			frases = append(frases, fmt.Sprintf("Faz %d dias que você não faz o %s.", feito, c.treino.Nome))
		}
	}

	nome := listar(grupos)
	var frase string
	switch {
	case dias >= diasMaximos:
		frase = fmt.Sprintf("Faz mais de duas semanas que você não treina %s", nome)
		if _, ok := f.ultimoGrupo[grupos[0]]; !ok {
			frase = fmt.Sprintf("Você ainda não treinou %s", nome)
		}
	case dias == 1:
		frase = fmt.Sprintf("Você treinou %s ontem, mas é o que está mais em dia no plano", nome)
	default:
		frase = fmt.Sprintf("Faz %d dias que você não treina %s", dias, nome)
	}
	for _, g := range grupos {
		if !f.prioridades[normalizar(g)] {
			continue
		}
		if len(grupos) == 1 {
			frase += ", uma das suas prioridades"
		} else {
			frase += fmt.Sprintf(" (%s é prioridade sua)", strings.ToLower(g))
		}
		break
	}
	frases = append(frases, frase+".")

	parado := diasEntre(f.sessoes[0].dia, f.hoje)
	ontem := f.sessoes[0].dia.Equal(f.hoje.AddDate(0, 0, -1))
	switch {
	case ontem && f.sessoes[0].treino != "" && parteTreinadaOntem(f, c) <= parteQueCansa:
		frases = append(frases, fmt.Sprintf("Ontem foi %s, que quase não usa esses músculos.", f.sessoes[0].treino))
	case parado >= diasParaRetomada:
		frases = append(frases, fmt.Sprintf("Você está há %d dias sem treinar: aqueça bem antes.", parado))
	}
	if len(frases) > 2 {
		frases = frases[:2]
	}
	return strings.Join(frases, " ")
}

// motivoDoProximo explica o treino que vem depois do de hoje. f já olha o dia desse treino, mas
// quem lê ainda está no dia anterior: por isso "até lá", e não "faz N dias".
func motivoDoProximo(f fatos, c candidato) string {
	if len(c.grupos) == 0 {
		return "É o próximo treino do plano."
	}
	if foco := fraseDoFoco(f, c); foco != "" {
		return foco
	}
	grupos, dias := maisParados(f, c)
	nome := listar(grupos)
	if _, ok := f.ultimoGrupo[grupos[0]]; !ok {
		return fmt.Sprintf("Você ainda não treinou %s.", nome)
	}
	switch {
	case dias >= diasMaximos:
		return fmt.Sprintf("Faz mais de duas semanas que você não treina %s.", nome)
	case dias <= 1:
		return "É o que está mais em dia no plano."
	}
	return "Até lá, " + plural(dias-1, "1 dia", "%d dias") + " de descanso para " + nome + "."
}

// parteTreinadaOntem é a parte das séries do treino em grupos treinados hoje ou ontem.
func parteTreinadaOntem(f fatos, c candidato) float64 {
	var total, cansado float64
	for g, s := range c.grupos {
		total += float64(s)
		if diasDesdeGrupo(f, g) <= 1 {
			cansado += float64(s)
		}
	}
	if total == 0 {
		return 0
	}
	return cansado / total
}

func normalizar(s string) string { return normalizarNome(s) }

// Recomendar monta a recomendação do treino do dia para o usuário. Quem já treinou hoje recebe a
// do próximo dia de treino, com a data. Sem plano ativo, nil.
func (s *Servico) Recomendar(ctx context.Context, uid pgtype.UUID, agora time.Time) (*Recomendacao, []TreinoDaSemana, error) {
	f, semana, err := s.carregarFatos(ctx, uid, agora)
	if err != nil {
		return nil, nil, err
	}
	if len(f.candidatos) == 0 {
		return nil, semana, nil
	}
	motivoDe, doProximo := motivo, false
	if len(f.sessoes) > 0 && f.sessoes[0].dia.Equal(f.hoje) {
		// Olhar o histórico com os olhos de hoje escolheria outro treino que não o da Agenda: os
		// músculos ainda não descansaram o que vão descansar até lá.
		f.lendo = f.hoje
		if f.hoje, err = s.proximoDiaDeTreino(ctx, uid, agora); err != nil {
			return nil, nil, err
		}
		motivoDe = motivoDoProximo
		doProximo = true
	}
	data := f.hoje.Format(formatoData)
	if len(f.adaptados) > 0 {
		t := f.adaptados[0]
		paraMotivo := f
		if doProximo {
			paraMotivo.cansacos = nil // a frase do esporte diz "ontem" pelo dia do treino; a prontidão já conta
		}
		rec := &Recomendacao{Treino: t.candidato().treino, Data: data, Motivo: motivoAdaptado(paraMotivo, t), Grupos: gruposEmOrdem(f, t.candidato())}
		rec.Exercicios, rec.Cortados = cortarPausados(f, t.itens)
		if rec.Excessos, err = s.enxugarItens(ctx, uid, f, rec.Exercicios); err != nil {
			return nil, nil, err
		}
		rec.MinutosCurta = marcarVersaoCurta(rec.Exercicios)
		return rec, semana, nil
	}
	escolhido := f.candidatos[escolher(f)]
	rec := &Recomendacao{Treino: escolhido.treino, Data: data, Motivo: motivoDe(f, escolhido), Grupos: gruposEmOrdem(f, escolhido)}
	itens, err := s.exerciciosDoTreino(ctx, uid, escolhido.treino.ID)
	if err != nil {
		return nil, nil, err
	}
	rec.Exercicios, rec.Cortados = cortarPausados(f, itens)
	if rec.Excessos, err = s.enxugarItens(ctx, uid, f, rec.Exercicios); err != nil {
		return nil, nil, err
	}
	rec.MinutosCurta = marcarVersaoCurta(rec.Exercicios)
	return rec, semana, nil
}

// proximoDiaDeTreino é o primeiro dia, depois de hoje, em que a Agenda prevê treino: pula as
// folgas marcadas e as que sobram quando a meta da semana já fechou.
func (s *Servico) proximoDiaDeTreino(ctx context.Context, uid pgtype.UUID, agora time.Time) (time.Time, error) {
	hoje := diaLocal(agora, s.emissor.Fuso())
	a, err := s.agendaEntre(ctx, uid, hoje, hoje.AddDate(0, 0, diasParaOProximo), hoje.Month(), agora)
	if err != nil {
		return hoje, err
	}
	for _, d := range a.Dias {
		if d.Estado == estadoPrevisto && !d.Hoje {
			return time.ParseInLocation(formatoData, d.Data, hoje.Location())
		}
	}
	return hoje.AddDate(0, 0, 1), nil // tudo marcado como folga: a sugestão fica para quem mudar de ideia
}

// carregarFatos junta do banco os fatos que a recomendação pesa, vistos a partir de agora, e
// os treinos da semana atual. Sem plano ativo, os fatos voltam sem candidatos. A agenda do
// mês (agenda.go) usa os mesmos fatos para prever os próximos dias.
func (s *Servico) carregarFatos(ctx context.Context, uid pgtype.UUID, agora time.Time) (fatos, []TreinoDaSemana, error) {
	fuso := s.emissor.Fuso()
	hoje := diaLocal(agora, fuso)
	f := fatos{hoje: hoje, ultimoGrupo: map[string]time.Time{}, ultimoTreino: map[int64]time.Time{}, ultimoExercicio: map[int64]time.Time{}, prioridades: map[string]bool{}}

	pausas, err := s.q.PausasEmVigor(ctx, db.PausasEmVigorParams{UserID: uid, Hoje: dataDoBanco(hoje)})
	if err != nil {
		return f, nil, err
	}
	aplicarPausas(&f, pausas)
	sessoes, err := s.q.UltimasSessoesConcluidas(ctx, uid)
	if err != nil {
		return f, nil, err
	}
	semana := []TreinoDaSemana{}
	segunda := hoje.AddDate(0, 0, -((int(hoje.Weekday()) + 6) % 7))
	for _, l := range sessoes {
		d := diaLocal(l.StartedAt.Time, fuso)
		f.sessoes = append(f.sessoes, sessaoRecente{dia: d, treino: nomeDaSessao(l.Treino, l.Variation).String})
		if !d.Before(segunda) {
			semana = append(semana, TreinoDaSemana{Data: d.Format("2006-01-02"), Treino: texto(nomeDaSessao(l.Treino, l.Variation))})
		}
	}

	treinos, err := s.q.ListarTreinosDoPlanoAtivo(ctx, uid)
	if err != nil {
		return f, nil, err
	}
	if len(treinos) == 0 {
		return f, semana, nil
	}
	grupos, err := s.q.GruposDosTreinosDoPlanoAtivo(ctx, uid)
	if err != nil {
		return f, nil, err
	}
	porTreino := map[int64]map[string]int32{}
	for _, g := range grupos {
		if porTreino[g.PlanWorkoutID] == nil {
			porTreino[g.PlanWorkoutID] = map[string]int32{}
		}
		porTreino[g.PlanWorkoutID][g.Grupo] = g.Series
	}
	linhas, err := s.q.UltimaVezDosExerciciosDoPlanoAtivo(ctx, uid)
	if err != nil {
		return f, nil, err
	}
	exercicios := map[int64][]exercicioDoPlano{}
	for _, l := range linhas {
		exercicios[l.PlanWorkoutID] = append(exercicios[l.PlanWorkoutID], exercicioDoPlano{id: l.ExerciseID, nome: l.Name, grupo: l.Grupo})
		if l.Ultima.Valid {
			f.ultimoExercicio[l.ExerciseID] = diaLocal(l.Ultima.Time, fuso)
		}
	}
	for i, t := range treinos {
		c := candidato{exercicios: exercicios[t.ID], treino: TreinoDoPlano{ID: t.ID, Nome: t.Name, Plano: t.PlanName}, ordem: i, grupos: porTreino[t.ID]}
		if c.grupos == nil {
			c.grupos = map[string]int32{}
		}
		f.candidatos = append(f.candidatos, c)
	}

	atividades, err := s.atividadesParaCansaco(ctx, uid, hoje)
	if err != nil {
		return f, nil, err
	}
	f.cansacos = montarCansacos(gruposDosCandidatos(f.candidatos), atividades)

	ultimosGrupos, err := s.q.UltimoTreinoDeCadaGrupo(ctx, uid)
	if err != nil {
		return f, nil, err
	}
	for _, l := range ultimosGrupos {
		f.ultimoGrupo[l.Grupo] = diaLocal(l.Ultima.Time, fuso)
	}
	ultimosTreinos, err := s.q.UltimaVezDeCadaTreinoDoPlano(ctx, uid)
	if err != nil {
		return f, nil, err
	}
	for _, l := range ultimosTreinos {
		f.ultimoTreino[l.PlanWorkoutID] = diaLocal(l.Ultima.Time, fuso)
	}
	prioridades, err := s.q.PrioridadesDoPlanoAtivo(ctx, uid)
	if err != nil {
		return f, nil, err
	}
	for _, p := range prioridades {
		f.prioridades[normalizar(p)] = true
	}
	return f, semana, s.carregarSemanaAdaptada(ctx, uid, &f, semana)
}

// diaLocal é a meia-noite, no fuso do usuário, do dia em que t cai.
func diaLocal(t time.Time, fuso *time.Location) time.Time {
	l := t.In(fuso)
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, fuso)
}

// exerciciosDoTreino lista os exercícios de um treino do plano com a meta, a última vez e
// a sugestão de carga, para ver antes de começar.
func (s *Servico) exerciciosDoTreino(ctx context.Context, uid pgtype.UUID, treinoID int64) ([]ItemDoDia, error) {
	itens, err := s.q.ExerciciosDoTreinoDoPlano(ctx, db.ExerciciosDoTreinoDoPlanoParams{PlanWorkoutID: treinoID, UserID: uid})
	if err != nil {
		return nil, err
	}
	anteriores, err := s.q.UltimaVezDosExerciciosDoTreino(ctx, db.UltimaVezDosExerciciosDoTreinoParams{PlanWorkoutID: treinoID, UserID: uid})
	if err != nil {
		return nil, err
	}
	ultima := map[int64]*UltimaVez{}
	for _, l := range anteriores {
		u := ultima[l.ExerciseID]
		if u == nil {
			u = &UltimaVez{Data: l.StartedAt.Time, Importado: l.Imported, Notas: texto(l.NotasExercicio)}
			ultima[l.ExerciseID] = u
		}
		u.Series = append(u.Series, SerieAnterior{
			Numero: l.SetNumber, CargaKg: decimal(l.LoadKg), Reps: inteiro(l.Reps), RIR: inteiro(l.Rir),
			Aquecimento: l.Warmup,
		})
	}
	lista := make([]ItemDoDia, 0, len(itens))
	for _, it := range itens {
		item := ItemDoDia{
			Exercicio: Exercicio{
				ID: it.ExerciseID, Nome: it.Name, Grupo: texto(it.MuscleGroup), MusculosSecundarios: it.SecondaryMuscles,
				Equipamento: texto(it.Equipment), UnidadeCarga: it.LoadUnit, UnidadeReps: it.RepsUnit,
				IncrementoKg: decimal(it.LoadStepKg), PorLado: it.PerSide, VideoURL: texto(it.VideoUrl),
				NotasSetup: texto(it.SetupNotes), Instrucoes: texto(it.Instructions), TemFoto: it.HasPhoto,
			},
			Alvo: Alvo{
				Series: it.Sets, RepsMin: it.RepsMin, RepsMax: it.RepsMax, CargaKg: decimal(it.TargetLoadKg),
				DescansoS: inteiro(it.RestSeconds), Notas: texto(it.Notes),
			},
			UltimaVez: ultima[it.ExerciseID],
		}
		if it.SuggestProgression {
			item.Progressao = progressaoDupla(item.Exercicio, item.Alvo, item.UltimaVez)
		}
		lista = append(lista, item)
	}

	noTreino, faltaPeso := map[int64]bool{}, false
	for _, it := range lista {
		noTreino[it.Exercicio.ID] = true
		faltaPeso = faltaPeso || !temCarga(it.UltimaVez)
	}
	if faltaPeso {
		candidatos, err := s.exerciciosComCarga(ctx, uid)
		if err != nil {
			return nil, err
		}
		for i := range lista {
			if it := &lista[i]; !temCarga(it.UltimaVez) {
				it.Parecido = maisParecido(it.Exercicio, candidatos, noTreino)
			}
		}
	}
	return lista, nil
}
