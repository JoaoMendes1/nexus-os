package academia

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
	"github.com/JoaoMendes1/nexus-os/internal/xp"
)

// Agenda do mês (#21, #50): cada dia é feito, atividade, faltou, descanso, previsto ou vazio.
//
//   - feito: há treino concluído no dia (vence um descanso marcado no mesmo dia);
//   - atividade: sem treino de musculação, mas com cardio (#23). É descanso ativo: não é
//     falta e, como o descanso, quebra a sequência que leva ao descanso automático. O que a
//     atividade cansa entra na recomendação (cansaco.go);
//   - descanso: marcado pelo usuário, com motivo opcional; automático depois de um ciclo
//     inteiro seguido (tantos dias de treino em sequência quantos treinos o plano tem: no
//     PPL de seis, seis dias e um de folga); ou folga da semana (abaixo);
//   - faltou: dia passado sem treino nem descanso, a partir do primeiro treino registrado,
//     quando as folgas da semana já acabaram;
//   - previsto: de hoje em diante, o treino que a recomendação daria naquele dia se o usuário
//     treinasse até a meta da semana e folgasse no fim dela. É a mesma regra do treino do dia, rodada dia a
//     dia: por isso, se ele faltar, a agenda anda junto sozinha;
//   - vazio: antes do primeiro treino, sem plano ativo, ou longe demais para prever.
//
// Folgas da semana: sete dias menos a meta (meta de 5, duas folgas). De segunda a domingo,
// cada dia passado sem musculação gasta uma, seja vazio, descanso ou só cardio. Dia vazio com
// folga sobrando é descanso; só o excedente é falta. Quem cumpre a meta nunca tem falta.

const (
	diasParaPrever  = 92 // a previsão para aqui: mais longe que isso, o dia fica vazio
	diasAntesDoGrid = 14 // o descanso automático olha a sequência de treinos antes do mês
	motivoMaximo    = 80
	formatoMes      = "2006-01"
	estadoFeito     = "feito"
	estadoAtividade = "atividade"
	estadoFaltou    = "faltou"
	estadoDescanso  = "descanso"
	estadoPrevisto  = "previsto"
	estadoVazio     = "vazio"
	anoMinimoAgenda = 2000
	anoMaximoAgenda = 2100
)

// Agenda é o mês em semanas de segunda a domingo, com os dias das pontas dos meses vizinhos.
type Agenda struct {
	Mes    string         `json:"mes"`  // AAAA-MM
	Hoje   string         `json:"hoje"` // AAAA-MM-DD no fuso do usuário
	Dias   []DiaDaAgenda  `json:"dias"`
	Resumo ResumoDaAgenda `json:"resumo"`
}

// ResumoDaAgenda conta os dias do mês (sem os dos meses vizinhos).
type ResumoDaAgenda struct {
	Feitos     int `json:"feitos"`
	Atividades int `json:"atividades"`
	Faltas     int `json:"faltas"`
	Descansos  int `json:"descansos"`
	Previstos  int `json:"previstos"`
}

type DiaDaAgenda struct {
	Data     string           `json:"data"` // AAAA-MM-DD
	DoMes    bool             `json:"do_mes"`
	Hoje     bool             `json:"hoje"`
	Estado   string           `json:"estado"`
	Treinos  []TreinoDaAgenda `json:"treinos"`
	Previsto *string          `json:"previsto"`
	Descanso *Descanso        `json:"descanso"`
	Cardio   []Cardio         `json:"cardio"` // atividades do dia, em qualquer estado
	// Marcadas são os esportes marcados para o dia, de hoje em diante, ainda não registrados.
	Marcadas []AtividadePlanejada `json:"marcadas"`
}

// Descanso de um dia. Automatico cobre o descanso depois de um ciclo seguido e a folga da
// semana (DaSemana); Marcado diz se há marcação manual (que pode ser desfeita).
type Descanso struct {
	Motivo     *string `json:"motivo"`
	Automatico bool    `json:"automatico"`
	Marcado    bool    `json:"marcado"`
	DaSemana   bool    `json:"da_semana,omitempty"`
}

// TreinoDaAgenda é o resumo de um treino concluído, para tocar no dia e ver o que foi feito.
type TreinoDaAgenda struct {
	ID          int64        `json:"id"`
	Treino      *string      `json:"treino"` // nil é treino livre
	Importado   bool         `json:"importado"`
	Minutos     *int         `json:"minutos"` // nil quando registrado depois (sem duração real)
	Exercicios  []string     `json:"exercicios"`
	Series      int          `json:"series"`
	Pulados     []Pulado     `json:"pulados,omitempty"`
	Observacoes []Observacao `json:"observacoes,omitempty"`
}

// Pulado é um exercício que ficou de fora do treino, com o motivo que o usuário deu (vazio
// quando ele concluiu sem dizer nada).
type Pulado struct {
	Exercicio string `json:"exercicio"`
	Motivo    string `json:"motivo"`
}

// Observacao é o que o usuário anotou num exercício durante o treino.
type Observacao struct {
	Exercicio string `json:"exercicio"`
	Texto     string `json:"texto"`
}

// entradaDaAgenda são os fatos já lidos do banco; montarAgenda é pura, testada sem banco.
type entradaDaAgenda struct {
	inicio, fim time.Time // dias do grid, inclusive (meia-noite local)
	mes         time.Month
	hoje        time.Time
	primeiro    time.Time // dia do primeiro treino concluído; zero se nenhum
	feitos      map[string][]TreinoDaAgenda
	marcados    map[string]*string // dia -> motivo (nil sem motivo)
	cardio      map[string][]Cardio
	planejadas  []AtividadePlanejada
	fatos       fatos // fatos da recomendação vistos de hoje
	metas       []xp.Meta
	metaPadrao  int
	aberto      string // treino do plano em andamento agora; vazio se nenhum
}

func segundaDaSemana(d time.Time) time.Time {
	return d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7))
}

func metaNaSemana(e entradaDaAgenda, segunda time.Time) int {
	if d, ok := e.fatos.diasEscolhidos[segunda.Format(formatoData)]; ok {
		return d
	}
	dias := e.metaPadrao
	for _, mt := range e.metas {
		if !mt.Desde.After(segunda) {
			dias = mt.Dias
		}
	}
	return dias
}

// treinoDoPlanoPrimeiro ordena os treinos de um dia: o do plano dá nome ao dia, mesmo com um
// avulso (abdominal, flexão) registrado antes dele. Devolve uma cópia.
func treinoDoPlanoPrimeiro(treinos []TreinoDaAgenda) []TreinoDaAgenda {
	var doPlano, avulsos []TreinoDaAgenda
	for _, t := range treinos {
		if t.Treino != nil {
			doPlano = append(doPlano, t)
		} else {
			avulsos = append(avulsos, t)
		}
	}
	return append(doPlano, avulsos...)
}

func montarAgenda(e entradaDaAgenda) Agenda {
	// O grid começa até seis dias antes do dia 1, então uma semana depois já é o mês.
	a := Agenda{Mes: e.inicio.AddDate(0, 0, 7).Format(formatoMes), Hoje: e.hoje.Format(formatoData), Dias: []DiaDaAgenda{}}
	ciclo := len(e.fatos.candidatos)
	f := copiarFatos(e.fatos)
	limite := e.hoje.AddDate(0, 0, diasParaPrever)

	// Percorre desde antes do grid (ou de antes de hoje, se o mês é futuro), alinhado à
	// segunda-feira para contar dias treinados e sequência antes do mês.
	comeco := e.inicio
	if e.hoje.Before(comeco) {
		comeco = e.hoje
	}
	comeco = segundaDaSemana(comeco.AddDate(0, 0, -diasAntesDoGrid))

	adaptados := map[string]treinoAdaptado{}
	for _, t := range e.fatos.adaptados {
		adaptados[t.data.Format(formatoData)] = t
	}
	domingo := segundaDaSemana(e.hoje).AddDate(0, 0, 6)
	seguidos, folgas, naSemana := 0, 0, 0
	for d := comeco; !d.After(e.fim); d = d.AddDate(0, 0, 1) {
		chave := d.Format(formatoData)
		dia := DiaDaAgenda{Data: chave, DoMes: d.Month() == e.mes, Hoje: d.Equal(e.hoje), Treinos: []TreinoDaAgenda{}, Cardio: []Cardio{}, Marcadas: []AtividadePlanejada{}}
		if c := e.cardio[chave]; len(c) > 0 {
			dia.Cardio = c
		}
		if !d.Before(e.hoje) {
			for _, p := range e.planejadas {
				if p.caiEm(d) && !registrada(p.Tipo, d, []DiaDaAgenda{dia}) {
					dia.Marcadas = append(dia.Marcadas, p)
				}
			}
		}
		motivo, marcado := e.marcados[chave]
		if marcado {
			dia.Descanso = &Descanso{Motivo: motivo, Marcado: true}
		}
		cicloCompleto := ciclo > 0 && seguidos >= ciclo
		futuro := !d.Before(e.hoje)
		comecou := !e.primeiro.IsZero() && !d.Before(e.primeiro)
		if d.Weekday() == time.Monday {
			folgas, naSemana = 7-metaNaSemana(e, d), 0
		}
		adaptado, montado := adaptados[chave]
		// Na semana adaptada, os dias já estão escolhidos; nas outras, a meta diz quando parar.
		sobra := naSemana >= metaNaSemana(e, segundaDaSemana(d))
		if len(adaptados) > 0 && !d.After(domingo) {
			sobra = !montado
		}

		switch {
		case len(e.feitos[chave]) > 0:
			dia.Estado = estadoFeito
			dia.Treinos = treinoDoPlanoPrimeiro(e.feitos[chave])
		case len(dia.Cardio) > 0:
			dia.Estado = estadoAtividade
		case marcado:
			dia.Estado = estadoDescanso
		case cicloCompleto && (futuro || !d.Before(e.primeiro)):
			dia.Estado = estadoDescanso
			dia.Descanso = &Descanso{Automatico: true}
		case !futuro && !comecou:
			dia.Estado = estadoVazio
		case !futuro && folgas > 0:
			dia.Estado = estadoDescanso
			dia.Descanso = &Descanso{Automatico: true, DaSemana: true}
		case !futuro:
			dia.Estado = estadoFaltou
		case ciclo > 0 && d.Before(limite) && sobra:
			dia.Estado = estadoDescanso
			dia.Descanso = &Descanso{Automatico: true, DaSemana: true}
		case ciclo > 0 && d.Before(limite):
			dia.Estado = estadoPrevisto
		default:
			dia.Estado = estadoVazio
		}
		if !futuro && comecou && dia.Estado != estadoFeito {
			folgas--
		}

		// Hoje sem treino recebe o treino previsto mesmo em dia de descanso: é a sugestão
		// para quem quiser treinar assim mesmo. A folga da semana também a mostra; os outros
		// descansos, não.
		if ciclo > 0 && futuro && len(dia.Treinos) == 0 && d.Before(limite) && (dia.Estado == estadoPrevisto || dia.Hoje || (dia.Descanso != nil && dia.Descanso.DaSemana)) {
			c := f.candidatos[escolherNoDia(&f, d)]
			if montado {
				c = adaptado.candidato()
			} else if !d.After(domingo) {
				// Dia livre da semana adaptada: quem treinar adianta o próximo treino montado.
				for _, t := range slices.Backward(e.fatos.adaptados) {
					if t.data.After(d) || dia.Hoje {
						c = t.candidato()
					}
				}
			}
			// Com treino em andamento, o de hoje é ele, e a previsão segue a partir dele.
			if dia.Hoje && e.aberto != "" {
				for _, o := range f.candidatos {
					if o.treino.Nome == e.aberto {
						c = o
					}
				}
			}
			nome := c.treino.Nome
			dia.Previsto = &nome
			if dia.Estado == estadoPrevisto {
				treinarNoDia(&f, c, d)
			}
		}

		if dia.Estado == estadoFeito || dia.Estado == estadoPrevisto {
			seguidos++
			naSemana++
		} else {
			seguidos = 0
		}

		if d.Before(e.inicio) {
			continue
		}
		a.Dias = append(a.Dias, dia)
		if !dia.DoMes {
			continue
		}
		switch dia.Estado {
		case estadoFeito:
			a.Resumo.Feitos++
		case estadoAtividade:
			a.Resumo.Atividades++
		case estadoFaltou:
			a.Resumo.Faltas++
		case estadoDescanso:
			a.Resumo.Descansos++
		case estadoPrevisto:
			a.Resumo.Previstos++
		}
	}
	return a
}

// escolherNoDia roda a recomendação como se fosse o dia d.
func escolherNoDia(f *fatos, d time.Time) int {
	f.hoje = d
	return escolher(*f)
}

// treinarNoDia registra nos fatos simulados que o treino c foi feito no dia d.
func treinarNoDia(f *fatos, c candidato, d time.Time) {
	for g, series := range c.grupos {
		if series > 0 {
			f.ultimoGrupo[g] = d
		}
	}
	f.ultimoTreino[c.treino.ID] = d
	for _, e := range c.exercicios {
		f.ultimoExercicio[e.id] = d
	}
	f.sessoes = append([]sessaoRecente{{dia: d, treino: c.treino.Nome}}, f.sessoes...)
}

// copiarFatos copia os mapas, para a simulação não mexer nos fatos de quem chamou.
func copiarFatos(f fatos) fatos {
	c := f
	c.ultimoGrupo = make(map[string]time.Time, len(f.ultimoGrupo))
	for k, v := range f.ultimoGrupo {
		c.ultimoGrupo[k] = v
	}
	c.ultimoTreino = make(map[int64]time.Time, len(f.ultimoTreino))
	for k, v := range f.ultimoTreino {
		c.ultimoTreino[k] = v
	}
	c.ultimoExercicio = make(map[int64]time.Time, len(f.ultimoExercicio))
	for k, v := range f.ultimoExercicio {
		c.ultimoExercicio[k] = v
	}
	c.sessoes = append([]sessaoRecente(nil), f.sessoes...)
	return c
}

// gridDoMes devolve a segunda-feira antes do dia 1 e o domingo depois do último dia.
func gridDoMes(ano int, mes time.Month, fuso *time.Location) (time.Time, time.Time) {
	primeiro := time.Date(ano, mes, 1, 0, 0, 0, 0, fuso)
	ultimo := primeiro.AddDate(0, 1, -1)
	inicio := primeiro.AddDate(0, 0, -((int(primeiro.Weekday()) + 6) % 7))
	fim := ultimo.AddDate(0, 0, (7-int(ultimo.Weekday()))%7)
	return inicio, fim
}

// AgendaDoMes monta a agenda de um mês ("AAAA-MM"; vazio é o mês atual).
func (s *Servico) AgendaDoMes(ctx context.Context, uid pgtype.UUID, mes string, agora time.Time) (Agenda, error) {
	fuso := s.emissor.Fuso()
	hoje := diaLocal(agora, fuso)
	ano, m := hoje.Year(), hoje.Month()
	if mes != "" {
		t, err := time.ParseInLocation(formatoMes, mes, fuso)
		if err != nil || t.Year() < anoMinimoAgenda || t.Year() > anoMaximoAgenda {
			return Agenda{}, invalido("mês inválido; use AAAA-MM")
		}
		ano, m = t.Year(), t.Month()
	}
	inicio, fim := gridDoMes(ano, m, fuso)
	return s.agendaEntre(ctx, uid, inicio, fim, m, agora)
}

// agendaEntre monta a agenda de um intervalo qualquer de dias. É a do mês, e é também de onde
// o treinador (treinador.go) tira as faltas e o plano da semana: as duas telas nunca discordam.
func (s *Servico) agendaEntre(ctx context.Context, uid pgtype.UUID, inicio, fim time.Time, m time.Month, agora time.Time) (Agenda, error) {
	fuso := s.emissor.Fuso()
	hoje := diaLocal(agora, fuso)
	f, _, err := s.carregarFatos(ctx, uid, agora)
	if err != nil {
		return Agenda{}, err
	}
	e := entradaDaAgenda{inicio: inicio, fim: fim, mes: m, hoje: hoje, fatos: f,
		feitos: map[string][]TreinoDaAgenda{}, marcados: map[string]*string{}, cardio: map[string][]Cardio{},
		metaPadrao: s.emissor.MetaDaSemana(nil, inicio)}

	aberta, err := s.q.BuscarSessaoAberta(ctx, uid)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Agenda{}, err
	}
	e.aberto = nomeDaSessao(aberta.PlanWorkoutName, aberta.Variation).String

	metasDB, err := s.q.MetasSemanais(ctx, uid)
	if err != nil {
		return Agenda{}, err
	}
	for _, mt := range metasDB {
		d := mt.ValidFrom.Time
		e.metas = append(e.metas, xp.Meta{
			Desde: time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, fuso),
			Dias:  int(mt.Days),
		})
	}

	comeco := inicio
	if hoje.Before(comeco) {
		comeco = hoje
	}
	comeco = segundaDaSemana(comeco.AddDate(0, 0, -diasAntesDoGrid))
	depois := fim.AddDate(0, 0, 1)

	primeiro, err := s.q.PrimeiroTreinoConcluido(ctx, uid)
	if err != nil {
		return Agenda{}, err
	}
	if primeiro.Valid {
		e.primeiro = diaLocal(primeiro.Time, fuso)
	}

	periodo := func(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
	treinos, err := s.q.TreinosDoPeriodo(ctx, db.TreinosDoPeriodoParams{UserID: uid, De: periodo(comeco), Ate: periodo(depois)})
	if err != nil {
		return Agenda{}, err
	}
	nomes, err := s.q.ExerciciosDosTreinosDoPeriodo(ctx, db.ExerciciosDosTreinosDoPeriodoParams{UserID: uid, De: periodo(comeco), Ate: periodo(depois)})
	if err != nil {
		return Agenda{}, err
	}
	exercicios := map[int64][]string{}
	for _, n := range nomes {
		exercicios[n.SessionID] = append(exercicios[n.SessionID], n.Name)
	}
	linhasPulados, err := s.q.PuladosDosTreinosDoPeriodo(ctx, db.PuladosDosTreinosDoPeriodoParams{UserID: uid, De: periodo(comeco), Ate: periodo(depois)})
	if err != nil {
		return Agenda{}, err
	}
	pulados := map[int64][]Pulado{}
	for _, p := range linhasPulados {
		pulados[p.SessionID] = append(pulados[p.SessionID], Pulado{Exercicio: p.Name, Motivo: p.Motivo})
	}
	linhasObservacoes, err := s.q.ObservacoesDosTreinosDoPeriodo(ctx, db.ObservacoesDosTreinosDoPeriodoParams{UserID: uid, De: periodo(comeco), Ate: periodo(depois)})
	if err != nil {
		return Agenda{}, err
	}
	observacoes := map[int64][]Observacao{}
	for _, o := range linhasObservacoes {
		observacoes[o.SessionID] = append(observacoes[o.SessionID], Observacao{Exercicio: o.Name, Texto: o.Observacao})
	}
	for _, t := range treinos {
		item := TreinoDaAgenda{Pulados: pulados[t.ID], Observacoes: observacoes[t.ID], ID: t.ID, Treino: texto(nomeDaSessao(t.Treino, t.Variation)), Importado: t.Imported, Series: int(t.Series), Exercicios: exercicios[t.ID]}
		if item.Exercicios == nil {
			item.Exercicios = []string{}
		}
		// Treino registrado depois tem início igual ao fim: sem duração real para mostrar.
		if t.FinishedAt.Valid && t.FinishedAt.Time.After(t.StartedAt.Time) {
			min := int(t.FinishedAt.Time.Sub(t.StartedAt.Time).Round(time.Minute).Minutes())
			item.Minutos = &min
		}
		chave := diaLocal(t.StartedAt.Time, fuso).Format(formatoData)
		e.feitos[chave] = append(e.feitos[chave], item)
	}

	descansos, err := s.q.DescansosDoPeriodo(ctx, db.DescansosDoPeriodoParams{UserID: uid, De: dataDoBanco(comeco), Ate: dataDoBanco(fim)})
	if err != nil {
		return Agenda{}, err
	}
	for _, d := range descansos {
		e.marcados[d.Day.Time.Format(formatoData)] = texto(d.Reason)
	}
	cardio, err := s.q.CardioDoPeriodo(ctx, db.CardioDoPeriodoParams{UserID: uid, De: dataDoBanco(comeco), Ate: dataDoBanco(fim)})
	if err != nil {
		return Agenda{}, err
	}
	peso, err := s.pesoAtual(ctx, uid)
	if err != nil {
		return Agenda{}, err
	}
	for _, c := range cardio {
		item := cardioDaLinha(c, peso)
		e.cardio[item.Data] = append(e.cardio[item.Data], item)
	}
	if e.planejadas, err = s.atividadesPlanejadas(ctx, uid, hoje); err != nil {
		return Agenda{}, err
	}
	return montarAgenda(e), nil
}

// MarcarDescanso marca (ou troca o motivo de) um dia de descanso, passado ou futuro.
func (s *Servico) MarcarDescanso(ctx context.Context, uid pgtype.UUID, dia string, motivo *string) error {
	d, err := diaDaAgenda(dia)
	if err != nil {
		return err
	}
	var m pgtype.Text
	if motivo != nil {
		limpo := strings.TrimSpace(*motivo)
		if len([]rune(limpo)) > motivoMaximo {
			return invalido("motivo longo demais (até 80 letras)")
		}
		if limpo != "" {
			m = pgtype.Text{String: limpo, Valid: true}
		}
	}
	return s.q.MarcarDescanso(ctx, db.MarcarDescansoParams{UserID: uid, Day: d, Reason: m})
}

// DesmarcarDescanso tira a marcação de descanso de um dia. Sem marcação, 404.
func (s *Servico) DesmarcarDescanso(ctx context.Context, uid pgtype.UUID, dia string) error {
	d, err := diaDaAgenda(dia)
	if err != nil {
		return err
	}
	n, err := s.q.DesmarcarDescanso(ctx, db.DesmarcarDescansoParams{UserID: uid, Day: d})
	if err != nil {
		return err
	}
	if n == 0 {
		return naoEncontrado("esse dia não está marcado como descanso")
	}
	return nil
}

// dataDoBanco e diaDoBanco convertem entre a meia-noite local e a coluna date, que não tem fuso.
func dataDoBanco(t time.Time) pgtype.Date {
	return pgtype.Date{Time: time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), Valid: true}
}

func diaDoBanco(d pgtype.Date, fuso *time.Location) time.Time {
	return time.Date(d.Time.Year(), d.Time.Month(), d.Time.Day(), 0, 0, 0, 0, fuso)
}

func diaDaAgenda(dia string) (pgtype.Date, error) {
	t, err := time.Parse(formatoData, dia)
	if err != nil || t.Year() < anoMinimoAgenda || t.Year() > anoMaximoAgenda {
		return pgtype.Date{}, invalido("data inválida; use AAAA-MM-DD")
	}
	return pgtype.Date{Time: t, Valid: true}, nil
}

// HTTP

func (s *Servico) agenda(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	a, err := s.AgendaDoMes(r.Context(), uid, r.URL.Query().Get("mes"), time.Now())
	if err != nil {
		responderErro(w, err, "agenda do mês")
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, a)
}

type pedidoDescanso struct {
	Motivo *string `json:"motivo"`
}

func (s *Servico) marcarDescanso(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var p pedidoDescanso
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if err := s.MarcarDescanso(r.Context(), uid, chi.URLParam(r, "dia"), p.Motivo); err != nil {
		responderErro(w, err, "marcar descanso")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Servico) desmarcarDescanso(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	if err := s.DesmarcarDescanso(r.Context(), uid, chi.URLParam(r, "dia")); err != nil {
		responderErro(w, err, "desmarcar descanso")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
