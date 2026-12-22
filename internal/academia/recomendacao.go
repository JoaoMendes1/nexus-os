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
//   - recuperação: desconto pela parte do treino que foi treinada hoje ou ontem.
// Quase empate (notas a até margemDoCiclo da melhor) vai para o treino feito há mais tempo,
// com "nunca feito" primeiro: assim o ciclo se completa (Pull A e Pull B se alternam, em vez
// de o A ganhar sempre por meio ponto). Depois a nota, depois a ordem do plano. O usuário
// sempre pode escolher outro: isto é sugestão, não trava.

const (
	diasMaximos      = 14   // um grupo parado há 14 dias ou mais conta igual a "nunca"
	pesoPrioridade   = 3.0  // dias de bônus para um treino todo de grupos prioritários
	pesoRecuperacao  = 10.0 // dias de desconto para um treino todo de grupos de ontem
	diasParaRetomada = 3    // a partir daqui, "você está há N dias sem treinar"
	parteQueCansa    = 0.25 // até esta parte do treino treinada ontem, ainda "descansado"
	// margemDoCiclo: notas a até 2 pontos (uns 2 dias de descanso) da melhor contam como
	// quase empate. Menor que o desconto de recuperação, então nunca traz o grupo de ontem.
	margemDoCiclo = 2.0
)

// Recomendacao é o treino do dia, o porquê e o que fazer em cada exercício.
type Recomendacao struct {
	Treino TreinoDoPlano `json:"treino"`
	// Motivo é uma ou duas frases curtas, prontas para a tela e para o Claude.
	Motivo string `json:"motivo"`
	// Grupos são os grupos musculares do treino, do que tem mais séries ao que tem menos.
	Grupos     []string    `json:"grupos"`
	Exercicios []ItemDoDia `json:"exercicios"`
}

// ItemDoDia é um exercício do treino recomendado, com a meta do plano e a última vez.
type ItemDoDia struct {
	Exercicio  Exercicio   `json:"exercicio"`
	Alvo       Alvo        `json:"alvo"`
	UltimaVez  *UltimaVez  `json:"ultima_vez"`
	Progressao *Progressao `json:"progressao"`
	// Parecido só vem quando falta peso no histórico (ver ExercicioDaSessao.Parecido).
	Parecido *Parecido `json:"parecido,omitempty"`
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
}

type fatos struct {
	hoje         time.Time // meia-noite local
	candidatos   []candidato
	ultimoGrupo  map[string]time.Time // dia local
	ultimoTreino map[int64]time.Time  // dia local
	sessoes      []sessaoRecente      // mais recente primeiro
	prioridades  map[string]bool
}

type sessaoRecente struct {
	dia    time.Time
	treino string
}

type escolha struct {
	indice int
	nota   float64
}

// escolher devolve o índice do candidato recomendado. Sem candidatos, -1.
func escolher(f fatos) int {
	if len(f.candidatos) == 0 {
		return -1
	}
	notas := make([]escolha, len(f.candidatos))
	for i, c := range f.candidatos {
		notas[i] = escolha{i, nota(f, c)}
	}
	melhor := notas[0].nota
	for _, n := range notas[1:] {
		melhor = max(melhor, n.nota)
	}
	perto := notas[:0:0]
	for _, n := range notas {
		if n.nota >= melhor-margemDoCiclo-1e-9 {
			perto = append(perto, n)
		}
	}
	sort.SliceStable(perto, func(a, b int) bool {
		na, nb := perto[a], perto[b]
		da := diasDesdeTreino(f, f.candidatos[na.indice].treino.ID)
		db := diasDesdeTreino(f, f.candidatos[nb.indice].treino.ID)
		if da != db {
			return da > db
		}
		if math.Abs(na.nota-nb.nota) > 1e-9 {
			return na.nota > nb.nota
		}
		return f.candidatos[na.indice].ordem < f.candidatos[nb.indice].ordem
	})
	return perto[0].indice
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
	var total, descanso, prioridade, cansado float64
	for g, series := range c.grupos {
		s := float64(series)
		total += s
		dias := diasDesdeGrupo(f, g)
		descanso += s * float64(dias)
		if f.prioridades[normalizar(g)] {
			prioridade += s
		}
		if dias <= 1 {
			cansado += s
		}
	}
	if total == 0 {
		return 0
	}
	return descanso/total + pesoPrioridade*prioridade/total - pesoRecuperacao*cansado/total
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

// gruposEmOrdem: do grupo com mais séries ao com menos; empate em ordem alfabética.
func gruposEmOrdem(c candidato) []string {
	grupos := make([]string, 0, len(c.grupos))
	for g := range c.grupos {
		grupos = append(grupos, g)
	}
	sort.Slice(grupos, func(a, b int) bool {
		if c.grupos[grupos[a]] != c.grupos[grupos[b]] {
			return c.grupos[grupos[a]] > c.grupos[grupos[b]]
		}
		return grupos[a] < grupos[b]
	})
	return grupos
}

// motivo explica a escolha em linguagem simples, em no máximo duas frases.
func motivo(f fatos, c candidato) string {
	if len(f.sessoes) == 0 {
		return "Primeiro treino registrado: comece por este."
	}
	grupos := gruposEmOrdem(c)
	principal := grupos[0]
	var frases []string

	if f.sessoes[0].dia.Equal(f.hoje) {
		frases = append(frases, "Você já treinou hoje; este é o próximo.")
	}
	if passouNaFrente(f, c) {
		if feito := diasDesdeTreino(f, c.treino.ID); feito == math.MaxInt32 {
			frases = append(frases, fmt.Sprintf("Você ainda não fez o %s.", c.treino.Nome))
		} else {
			frases = append(frases, fmt.Sprintf("Faz %d dias que você não faz o %s.", feito, c.treino.Nome))
		}
	}

	dias := diasDesdeGrupo(f, principal)
	nome := strings.ToLower(principal)
	var frase string
	switch {
	case dias >= diasMaximos:
		frase = fmt.Sprintf("Faz mais de duas semanas que você não treina %s", nome)
		if _, ok := f.ultimoGrupo[principal]; !ok {
			frase = fmt.Sprintf("Você ainda não treinou %s", nome)
		}
	case dias == 1:
		frase = fmt.Sprintf("Você treinou %s ontem, mas é o que está mais em dia no plano", nome)
	default:
		frase = fmt.Sprintf("Faz %d dias que você não treina %s", dias, nome)
	}
	if f.prioridades[normalizar(principal)] {
		frase += ", uma das suas prioridades"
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

// Recomendar monta a recomendação do treino do dia para o usuário. Sem plano ativo, nil.
func (s *Servico) Recomendar(ctx context.Context, uid pgtype.UUID, agora time.Time) (*Recomendacao, []TreinoDaSemana, error) {
	f, semana, err := s.carregarFatos(ctx, uid, agora)
	if err != nil {
		return nil, nil, err
	}
	if len(f.candidatos) == 0 {
		return nil, semana, nil
	}
	escolhido := f.candidatos[escolher(f)]
	rec := &Recomendacao{Treino: escolhido.treino, Motivo: motivo(f, escolhido), Grupos: gruposEmOrdem(escolhido)}
	rec.Exercicios, err = s.exerciciosDoTreino(ctx, uid, escolhido.treino.ID)
	if err != nil {
		return nil, nil, err
	}
	return rec, semana, nil
}

// carregarFatos junta do banco os fatos que a recomendação pesa, vistos a partir de agora, e
// os treinos da semana atual. Sem plano ativo, os fatos voltam sem candidatos. A agenda do
// mês (agenda.go) usa os mesmos fatos para prever os próximos dias.
func (s *Servico) carregarFatos(ctx context.Context, uid pgtype.UUID, agora time.Time) (fatos, []TreinoDaSemana, error) {
	fuso := s.emissor.Fuso()
	hoje := diaLocal(agora, fuso)
	f := fatos{hoje: hoje, ultimoGrupo: map[string]time.Time{}, ultimoTreino: map[int64]time.Time{}, prioridades: map[string]bool{}}

	sessoes, err := s.q.UltimasSessoesConcluidas(ctx, uid)
	if err != nil {
		return f, nil, err
	}
	semana := []TreinoDaSemana{}
	segunda := hoje.AddDate(0, 0, -((int(hoje.Weekday()) + 6) % 7))
	for _, l := range sessoes {
		d := diaLocal(l.StartedAt.Time, fuso)
		f.sessoes = append(f.sessoes, sessaoRecente{dia: d, treino: l.Treino.String})
		if !d.Before(segunda) {
			semana = append(semana, TreinoDaSemana{Data: d.Format("2006-01-02"), Treino: texto(l.Treino)})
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
	for i, t := range treinos {
		c := candidato{treino: TreinoDoPlano{ID: t.ID, Nome: t.Name, Plano: t.PlanName}, ordem: i, grupos: porTreino[t.ID]}
		if c.grupos == nil {
			c.grupos = map[string]int32{}
		}
		f.candidatos = append(f.candidatos, c)
	}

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
	return f, semana, nil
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
