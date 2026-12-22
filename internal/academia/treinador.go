package academia

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
	"github.com/JoaoMendes1/nexus-os/internal/xp"
)

// Treinador: a parte do app que fala com o usuário. Percebe os dias sem treino, pergunta o
// motivo e reage a ele, e diz como fica a semana até bater a meta. Os textos são regras, não
// IA: funcionam sem chave de provedor, nunca inventam número e podem ser testados.
//
// O tom é parte da regra: falta não é bronca, e nenhum texto manda treinar em dia de folga.

const (
	semanasDeFalta    = 2  // até onde olhar para trás procurando faltas
	diasDeDestreino   = 14 // a partir daqui, sugere voltar com menos carga
	faltasRepetidas   = 3  // mesmo motivo tantas vezes em 30 dias vira conversa sobre a meta
	diasDePausa       = 7
	diasDePausaMax    = 60
	motivoDescanso    = "descanso"
	motivoSemTempo    = "sem_tempo"
	motivoCansaco     = "cansaco"
	motivoDor         = "dor"
	motivoCompromisso = "compromisso"
	motivoSemVontade  = "sem_vontade"
)

var motivosDeFalta = []string{motivoDescanso, motivoSemTempo, motivoCansaco, motivoDor, motivoCompromisso, motivoSemVontade}

// Situações da semana em relação à meta.
const (
	semanaCumprida = "cumprida"
	semanaComFolga = "com_folga"
	semanaSemFolga = "sem_folga"
	semanaNaoFecha = "nao_fecha"
)

// Estados de um dia no plano da semana, além dos da agenda: "treino" é um dia previsto que a
// meta precisa; "livre", um previsto que sobra (folga possível).
const (
	estadoTreino = "treino"
	estadoLivre  = "livre"
)

type Treinador struct {
	Titulo string `json:"titulo"`
	Texto  string `json:"texto"`
	// Perguntar são os dias (AAAA-MM-DD) que faltaram e ainda não têm motivo. Vazio: nada a
	// perguntar.
	Perguntar []string          `json:"perguntar"`
	Semana    SemanaDoTreinador `json:"semana"`
	Pausas    []PausaDeGrupo    `json:"pausas"`
	// Hoje e Amanha dizem o que o corpo pede. Amanha só vem depois de treinar ou jogar hoje.
	Hoje    Prontidao  `json:"hoje"`
	Amanha  *Prontidao `json:"amanha"`
	Checkin *Checkin   `json:"checkin"` // nil: ainda não disse como acordou hoje
	// Marcadas são os esportes marcados; Confirmar, os de ontem sem registro.
	Marcadas  []AtividadePlanejada  `json:"marcadas"`
	Confirmar []AtividadeAConfirmar `json:"confirmar"`
	// Cuidado avisa de um esporte próximo que usa um grupo em pausa; vazio sem nenhum.
	Cuidado string `json:"cuidado"`
	aviso   bool   // vale mandar para o celular: há treino hoje e ele não começou
	hojeTem string // nome do treino de hoje, para o aviso
}

type SemanaDoTreinador struct {
	Meta   int `json:"meta"`
	Feitos int `json:"feitos"`
	// Folgas são os dias que ainda dá para não treinar e bater a meta.
	Folgas   int    `json:"folgas"`
	Situacao string `json:"situacao"`
	Frase    string `json:"frase"`
	// Lembrete avisa de um feriado num dia de treino; vazio sem nenhum.
	Lembrete string `json:"lembrete"`
	// Escolhidos são os treinos que a pessoa quis para esta semana; zero segue a meta de sempre.
	Escolhidos int               `json:"escolhidos"`
	Adaptada   bool              `json:"adaptada"` // os treinos foram montados para caber nos dias
	Sugestao   *SugestaoDaSemana `json:"sugestao"`
	Dias       []DiaDaSemana     `json:"dias"` // segunda a domingo
}

type DiaDaSemana struct {
	Data    string  `json:"data"`
	Hoje    bool    `json:"hoje"`
	Estado  string  `json:"estado"` // feito, faltou, descanso, atividade, vazio, treino, livre
	Treino  *string `json:"treino"` // o feito ou o previsto
	Feriado *string `json:"feriado"`
	// Marcado diz se a folga foi posta pelo usuário e pode ser desfeita.
	Marcado bool `json:"marcado"`
}

type PausaDeGrupo struct {
	Grupo string `json:"grupo"`
	Ate   string `json:"ate"` // último dia da pausa ou da volta aos poucos, incluído
	Tipo  string `json:"tipo"`
	// Voltando: a pausa acabou, e o grupo volta com menos séries até Ate.
	Voltando bool   `json:"voltando"`
	Alerta   bool   `json:"alerta"`
	Conselho string `json:"conselho"`
}

type entradaDoTreinador struct {
	hoje    time.Time
	dias    []DiaDaAgenda // da agenda, até o domingo desta semana
	meta    int
	motivos map[string]string // dia -> motivo
	parado  int               // dias desde o último treino; -1 sem histórico
	grupos  []string          // do treino recomendado
	aberto  bool              // há treino em andamento
	treino  string            // nome do treino em andamento
	pausas  []PausaDeGrupo
	// prontidao e amanha já vêm avaliadas; checkin, marcadas e confirmar vão como estão.
	prontidao Prontidao
	amanha    *Prontidao
	checkin   *Checkin
	marcadas  []AtividadePlanejada
	confirmar []AtividadeAConfirmar
	cuidado   string
}

func montarTreinador(e entradaDoTreinador) Treinador {
	t := Treinador{Perguntar: []string{}, Pausas: e.pausas, Semana: montarSemana(e)}
	if t.Pausas == nil {
		t.Pausas = []PausaDeGrupo{}
	}
	t.Hoje, t.Checkin, t.Cuidado = e.prontidao, e.checkin, e.cuidado
	t.Marcadas, t.Confirmar = e.marcadas, e.confirmar
	if t.Marcadas == nil {
		t.Marcadas = []AtividadePlanejada{}
	}
	if t.Confirmar == nil {
		t.Confirmar = []AtividadeAConfirmar{}
	}
	var hoje DiaDaAgenda
	var amanha string
	for _, d := range e.dias {
		if d.Hoje {
			hoje = d
		}
	}
	for i, d := range t.Semana.Dias {
		if d.Hoje && i+1 < len(t.Semana.Dias) {
			amanha = fraseDeAmanha(t.Semana.Dias[i+1])
		}
	}
	if hoje.Previsto != nil {
		t.hojeTem = *hoje.Previsto
	}
	if hoje.Estado == estadoFeito || hoje.Estado == estadoAtividade {
		if t.Amanha = e.amanha; t.Amanha != nil && t.Amanha.Nivel != nivelNormal {
			amanha = t.Amanha.Titulo + ". " + t.Amanha.Porque
		}
	}
	faltas := faltasDesdeOUltimoTreino(e.dias)
	for _, d := range faltas {
		if _, ok := e.motivos[d]; !ok {
			t.Perguntar = append(t.Perguntar, d)
		}
	}
	t.aviso = !e.aberto && hoje.Estado == estadoPrevisto && t.Semana.Situacao != semanaCumprida

	switch {
	case e.aberto:
		t.Perguntar = []string{} // no meio do treino não é hora de pergunta
		t.Titulo = "Você está no meio do treino"
		if e.treino != "" {
			t.Titulo = "Você está no meio do " + e.treino
		}
		t.Texto = juntar("Termine no seu ritmo.", amanha)
	case hoje.Estado == estadoFeito:
		t.Perguntar = []string{} // já voltou: a falta ficou para trás
		t.Titulo, t.Texto = "Treino de hoje feito", juntar("Bom trabalho.", amanha)
	case len(t.Perguntar) > 0:
		t.Titulo = tituloDaFalta(t.Perguntar)
		t.Texto = juntar(fraseDeRetorno(e.parado), "O que aconteceu? Com a resposta eu ajusto os próximos treinos.")
	case hoje.Estado == estadoDescanso && t.Semana.Situacao != semanaCumprida:
		t.Titulo, t.Texto = "Hoje é folga", "Aproveite para recuperar. Se mudar de ideia, o treino está logo abaixo."
	case hoje.Estado == estadoAtividade:
		t.Titulo, t.Texto = "Você já se mexeu hoje", juntar("O cardio conta como descanso ativo.", amanha)
	case len(faltas) > 0:
		t.Titulo, t.Texto = "Combinado", respostaDoTreinador(e, e.motivos[faltas[len(faltas)-1]])
	case e.parado < 0:
		t.Titulo, t.Texto = "Vamos começar?", "O treino abaixo é um bom primeiro. Anote cada série e eu cuido do resto."
	case t.Semana.Situacao == semanaCumprida:
		t.Titulo, t.Texto = "Meta da semana batida", "Treinar hoje é bônus, e descansar também vale."
	case t.hojeTem == "":
		t.Titulo, t.Texto = "Falta um plano", "Com um plano de treino ativo eu digo o que fazer em cada dia."
	case t.Hoje.Nivel == nivelDescansar:
		t.Titulo, t.Texto = "Hoje o melhor é descansar", t.Hoje.Porque
	case t.Hoje.Nivel == nivelLeve:
		t.Titulo, t.Texto = "Hoje é "+t.hojeTem+", mais leve", t.Hoje.Porque
	default:
		t.Titulo = "Hoje é dia de " + t.hojeTem
		t.Texto = juntar(fraseDeRetorno(e.parado), "Foco em "+listar(e.grupos[:min(3, len(e.grupos))])+".")
	}
	t.Texto = strings.TrimSpace(t.Texto)
	return t
}

// montarSemana diz, de segunda a domingo, o que foi feito e quais dias a meta ainda precisa.
// Os treinos vão nos primeiros dias possíveis e a folga sobra no fim: se um dia falhar, ainda
// há de onde tirar.
func montarSemana(e entradaDoTreinador) SemanaDoTreinador {
	s := SemanaDoTreinador{Meta: e.meta, Dias: []DiaDaSemana{}}
	segunda := segundaDaSemana(e.hoje).Format(formatoData)
	var semana []DiaDaAgenda
	livres := 0
	for _, d := range e.dias {
		if d.Data < segunda || len(semana) == 7 {
			continue
		}
		semana = append(semana, d)
		switch d.Estado {
		case estadoFeito:
			s.Feitos++
		case estadoPrevisto:
			livres++
		case estadoDescanso:
			// A folga automática (depois de um ciclo seguido) é sugestão: conta como dia possível.
			if d.Data >= e.hoje.Format(formatoData) && d.Descanso != nil && !d.Descanso.Marcado {
				livres++
			}
		}
	}
	faltam := max(e.meta-s.Feitos, 0)
	s.Folgas = max(livres-faltam, 0)
	restam := faltam
	hoje := e.hoje.Format(formatoData)
	for _, d := range semana {
		dia := DiaDaSemana{Data: d.Data, Hoje: d.Hoje, Estado: d.Estado, Feriado: feriado(d.Data)}
		switch d.Estado {
		case estadoFeito:
			dia.Treino = d.Treinos[0].Treino
			for _, t := range d.Treinos { // avulso no mesmo dia não esconde o treino do plano
				if t.Treino != nil {
					dia.Treino = t.Treino
				}
			}
		case estadoPrevisto:
			dia.Treino, dia.Estado = d.Previsto, estadoLivre
			if restam > 0 {
				dia.Estado = estadoTreino
				restam--
			}
		case estadoDescanso:
			dia.Marcado = d.Descanso != nil && d.Descanso.Marcado
			if d.Descanso != nil && d.Descanso.DaSemana && !dia.Marcado && d.Data >= hoje {
				dia.Treino, dia.Estado = d.Previsto, estadoLivre
			}
		}
		if dia.Estado == estadoTreino && dia.Feriado != nil && d.Data >= hoje && s.Lembrete == "" {
			quando := "Hoje"
			if !d.Hoje {
				quando = primeiraMaiuscula(nomeDoDia(d.Data))
			}
			s.Lembrete = fmt.Sprintf("%s é %s. Se for folgar, toque no dia e eu reorganizo.", quando, *dia.Feriado)
		}
		s.Dias = append(s.Dias, dia)
	}

	treinos := plural(faltam, "Falta 1 treino", "Faltam %d treinos")
	dias := plural(livres, "resta 1 dia", "restam %d dias")
	switch {
	case faltam == 0:
		s.Situacao = semanaCumprida
		s.Frase = fmt.Sprintf("Meta batida: %d de %d.", s.Feitos, s.Meta)
	case livres < faltam:
		s.Situacao = semanaNaoFecha
		s.Frase = fmt.Sprintf("A meta de %d não fecha mais nesta semana. ", s.Meta)
		if livres == 0 {
			s.Frase += "Na segunda começa outra."
		} else {
			s.Frase += plural(livres, "Ainda dá para fazer 1 treino", "Ainda dá para fazer %d treinos") + ", e cada um conta."
		}
	case s.Folgas == 0:
		s.Situacao = semanaSemFolga
		s.Frase = fmt.Sprintf("%s e %s: sem folga sobrando.", treinos, dias)
	default:
		s.Situacao = semanaComFolga
		s.Frase = fmt.Sprintf("%s e %s: dá para folgar %d.", treinos, dias, s.Folgas)
	}
	return s
}

// faltasDesdeOUltimoTreino são os dias "faltou" depois do último dia feito, em ordem.
func faltasDesdeOUltimoTreino(dias []DiaDaAgenda) []string {
	var faltas []string
	for _, d := range dias {
		if d.Hoje {
			break
		}
		switch d.Estado {
		case estadoFeito:
			faltas = nil
		case estadoFaltou:
			faltas = append(faltas, d.Data)
		}
	}
	return faltas
}

func tituloDaFalta(dias []string) string {
	if len(dias) > 3 {
		return fmt.Sprintf("Foram %d dias sem treino", len(dias))
	}
	nomes := make([]string, len(dias))
	for i, d := range dias {
		nomes[i] = nomeDoDia(d)
	}
	return "Você não treinou " + listar(nomes)
}

// fraseDeRetorno: a força se mantém por cerca de duas semanas sem treino; depois disso, voltar
// um pouco mais leve evita dor e lesão.
func fraseDeRetorno(parado int) string {
	switch {
	case parado >= diasDeDestreino:
		return fmt.Sprintf("Depois de %d dias parado, comece com uns 10%% a menos de carga e suba aos poucos.", parado)
	case parado >= diasParaRetomada:
		return "Poucos dias parado não tiram a sua força: dá para retomar de onde parou."
	}
	return ""
}

func fraseDeAmanha(d DiaDaSemana) string {
	switch {
	case d.Estado == estadoTreino && d.Treino != nil:
		return "Amanhã é " + *d.Treino + "."
	case d.Estado == estadoLivre || d.Estado == estadoDescanso:
		return "Amanhã você pode folgar."
	}
	return ""
}

func respostaDoTreinador(e entradaDoTreinador, motivo string) string {
	var r string
	switch motivo {
	case motivoSemTempo:
		r = "Quando o tempo apertar, use a versão curta do treino: só os exercícios principais. Ela conta igual para a meta."
	case motivoCansaco:
		r = "Se ainda estiver cansado, faça a versão curta hoje ou marque folga no dia. Descansar faz parte."
	case motivoDor:
		if len(e.pausas) == 0 {
			return "Sem nada em pausa, o treino volta completo. Comece leve no que doía e pare se a dor voltar."
		}
		r = "Tirei do treino o que usa o músculo em pausa. Se a dor for forte ou continuar depois da pausa, procure um profissional de saúde."
	case motivoCompromisso:
		r = "Se já souber de outro dia ocupado nesta semana, toque nele abaixo e eu reorganizo."
	case motivoSemVontade:
		r = "Faça só o primeiro exercício. Se depois dele não der, tudo bem parar: o dia já conta."
	default:
		return "Anotei. Vamos para o próximo."
	}
	limite := e.hoje.AddDate(0, 0, -30).Format(formatoData)
	vezes := 0
	for dia, m := range e.motivos {
		if m == motivo && dia >= limite {
			vezes++
		}
	}
	if motivo != motivoDor && vezes >= faltasRepetidas && e.meta > 1 {
		r += fmt.Sprintf(" Já são %d faltas por esse motivo em 30 dias: talvez a meta de %d esteja alta para esta fase. Dá para mudar em Ajustes.", vezes, e.meta)
	}
	return r
}

var nomesDosDias = [...]string{"domingo", "segunda", "terça", "quarta", "quinta", "sexta", "sábado"}

func nomeDoDia(data string) string {
	d, err := time.Parse(formatoData, data)
	if err != nil {
		return data
	}
	return nomesDosDias[d.Weekday()]
}

// Feriados nacionais de data fixa (mês-dia). Os móveis (Carnaval, Sexta-feira Santa, Corpus
// Christi) ficam de fora: o usuário marca a folga no dia, como em qualquer outro.
var feriadosFixos = map[string]string{
	"01-01": "Ano-Novo", "04-21": "Tiradentes", "05-01": "Dia do Trabalho", "09-07": "Independência",
	"10-12": "Nossa Senhora Aparecida", "11-02": "Finados", "11-15": "Proclamação da República",
	"11-20": "Consciência Negra", "12-25": "Natal",
}

func feriado(data string) *string {
	if len(data) != len(formatoData) {
		return nil
	}
	if nome, ok := feriadosFixos[data[5:]]; ok {
		return &nome
	}
	return nil
}

func primeiraMaiuscula(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	return strings.ToUpper(string(r[:1])) + string(r[1:])
}

func plural(n int, um, varios string) string {
	if n == 1 {
		return um
	}
	return fmt.Sprintf(varios, n)
}

func juntar(frases ...string) string {
	return strings.Join(slices.DeleteFunc(frases, func(f string) bool { return f == "" }), " ")
}

// Treinador lê os fatos e monta o que o treinador diz agora.
func (s *Servico) Treinador(ctx context.Context, uid pgtype.UUID, agora time.Time) (Treinador, error) {
	fuso := s.emissor.Fuso()
	hoje := diaLocal(agora, fuso)
	segunda := segundaDaSemana(hoje)
	inicio, fim := segunda.AddDate(0, 0, -7*semanasDeFalta), segunda.AddDate(0, 0, 7) // um dia a mais: no domingo, amanhã é segunda

	a, err := s.agendaEntre(ctx, uid, inicio, fim, hoje.Month(), agora)
	if err != nil {
		return Treinador{}, err
	}
	f, _, err := s.carregarFatos(ctx, uid, agora)
	if err != nil {
		return Treinador{}, err
	}
	e := entradaDoTreinador{hoje: hoje, dias: a.Dias, motivos: map[string]string{}, parado: -1}
	if len(f.sessoes) > 0 {
		e.parado = diasEntre(f.sessoes[0].dia, hoje)
	}
	if len(f.candidatos) > 0 {
		e.grupos = gruposEmOrdem(f, f.candidatos[escolher(f)])
		if len(f.adaptados) > 0 {
			e.grupos = gruposEmOrdem(f, f.adaptados[0].candidato())
		}
	}
	metas, err := s.q.MetasSemanais(ctx, uid)
	if err != nil {
		return Treinador{}, err
	}
	lista := make([]xp.Meta, 0, len(metas))
	for _, m := range metas {
		lista = append(lista, xp.Meta{Desde: diaDoBanco(m.ValidFrom, fuso), Dias: int(m.Days)})
	}
	e.meta = s.emissor.MetaDaSemana(lista, segunda)
	escolhidos := f.diasEscolhidos[segunda.Format(formatoData)]
	if escolhidos > 0 {
		e.meta = escolhidos
	}

	motivos, err := s.q.MotivosDasFaltas(ctx, db.MotivosDasFaltasParams{UserID: uid, De: dataDoBanco(hoje.AddDate(0, 0, -30))})
	if err != nil {
		return Treinador{}, err
	}
	for _, m := range motivos {
		e.motivos[m.Day.Time.Format(formatoData)] = m.Reason
	}
	pausas, err := s.q.PausasEmVigor(ctx, db.PausasEmVigorParams{UserID: uid, Hoje: dataDoBanco(hoje)})
	if err != nil {
		return Treinador{}, err
	}
	for _, p := range pausas {
		pausa := PausaDeGrupo{Grupo: p.MuscleGroup, Ate: p.Until.Time.Format(formatoData), Tipo: p.Kind, Alerta: p.Alert}
		if diaDoBanco(p.Until, fuso).Before(hoje) {
			pausa.Voltando, pausa.Alerta, pausa.Ate = true, false, p.EasyUntil.Time.Format(formatoData)
		}
		pausa.Conselho = conselhoDaPausa(p.Kind, pausa.Alerta, pausa.Voltando)
		e.pausas = append(e.pausas, pausa)
	}
	if err := s.completarCorpoDoDia(ctx, uid, &e, f); err != nil {
		return Treinador{}, err
	}
	aberta, err := s.q.BuscarSessaoAberta(ctx, uid)
	if err == nil {
		e.aberto, e.treino = true, nomeDaSessao(aberta.PlanWorkoutName, aberta.Variation).String
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return Treinador{}, err
	}
	t := montarTreinador(e)
	t.Semana.Escolhidos, t.Semana.Adaptada = escolhidos, len(f.adaptados) > 0
	if escolhidos == 0 {
		t.Semana.Sugestao = sugerirSemana(f, t.Semana, segunda)
	}
	return t, nil
}

// AvisoDeHoje é a mensagem do dia para o celular. ok é falso quando não há o que lembrar:
// já treinou, está treinando, é folga ou a meta está batida.
func (s *Servico) AvisoDeHoje(ctx context.Context, uid pgtype.UUID, agora time.Time) (titulo, texto string, ok bool, err error) {
	t, err := s.Treinador(ctx, uid, agora)
	if err != nil || !t.aviso || t.hojeTem == "" {
		return "", "", false, err
	}
	titulo, texto = mensagemDoAviso(t)
	return titulo, texto, true, nil
}

func mensagemDoAviso(t Treinador) (titulo, texto string) {
	if len(t.Perguntar) > 0 {
		return t.Titulo, juntar("Hoje tem "+t.hojeTem+".", t.Semana.Frase)
	}
	switch t.Hoje.Nivel {
	case nivelDescansar:
		return "Hoje o melhor é descansar", t.Hoje.Porque
	case nivelLeve:
		return "Hoje é " + t.hojeTem + ", mais leve", t.Hoje.Porque
	}
	return "Hoje é dia de " + t.hojeTem, t.Semana.Frase
}

// RespostaDaFalta é o motivo que o usuário deu para os dias sem treino.
type RespostaDaFalta struct {
	Motivo string `json:"motivo"`
	// Dor só vale com motivo "dor": o que descansa, o tipo e por quantos dias.
	Dor
}

// ResponderFalta grava o motivo dos dias perguntados e age sobre ele: descanso tira os dias
// das faltas; dor põe o grupo em pausa. Os dias saem da própria agenda, nunca do pedido.
func (s *Servico) ResponderFalta(ctx context.Context, uid pgtype.UUID, r RespostaDaFalta, agora time.Time) (Treinador, error) {
	if !slices.Contains(motivosDeFalta, r.Motivo) {
		return Treinador{}, invalido("motivo inválido; use " + strings.Join(motivosDeFalta, ", "))
	}
	t, err := s.Treinador(ctx, uid, agora)
	if err != nil {
		return t, err
	}
	if len(t.Perguntar) == 0 {
		return t, conflito("nenhuma falta esperando resposta")
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		for _, dia := range t.Perguntar {
			d, err := diaDaAgenda(dia)
			if err != nil {
				return err
			}
			if err := q.SalvarMotivoDaFalta(ctx, db.SalvarMotivoDaFaltaParams{UserID: uid, Day: d, Reason: r.Motivo}); err != nil {
				return err
			}
			if r.Motivo == motivoDescanso {
				if err := q.MarcarDescanso(ctx, db.MarcarDescansoParams{UserID: uid, Day: d}); err != nil {
					return err
				}
			}
		}
		if r.Motivo == motivoDor {
			return s.pausar(ctx, q, uid, r.Dor, agora)
		}
		return nil
	})
	if err != nil {
		return t, err
	}
	return s.Treinador(ctx, uid, agora)
}

// PausarGrupo tira dos treinos, por alguns dias, o que usa um grupo ou uma região que dói.
func (s *Servico) PausarGrupo(ctx context.Context, uid pgtype.UUID, d Dor, agora time.Time) (Treinador, error) {
	if err := s.pausar(ctx, s.q, uid, d, agora); err != nil {
		return Treinador{}, err
	}
	return s.Treinador(ctx, uid, agora)
}

// grupoDoUsuario acha o grupo muscular no catálogo do usuário, sem ligar para caixa e acento.
func grupoDoUsuario(ctx context.Context, q *db.Queries, uid pgtype.UUID, grupo string) (string, error) {
	grupos, err := q.GruposMuscularesDoUsuario(ctx, uid)
	if err != nil {
		return "", err
	}
	for _, g := range grupos {
		if normalizar(g) == normalizar(grupo) {
			return g, nil
		}
	}
	return "", invalido("diga qual grupo muscular: " + strings.Join(grupos, ", "))
}

// HTTP

func (s *Servico) treinador(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	t, err := s.Treinador(r.Context(), uid, time.Now())
	responderTreinador(w, t, err, "treinador")
}

func (s *Servico) responderTreinador(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var p RespostaDaFalta
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	t, err := s.ResponderFalta(r.Context(), uid, p, time.Now())
	responderTreinador(w, t, err, "responder ao treinador")
}

func (s *Servico) pausarGrupo(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var p Dor
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	t, err := s.PausarGrupo(r.Context(), uid, p, time.Now())
	responderTreinador(w, t, err, "pausar grupo")
}

func (s *Servico) retomarGrupo(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var p Dor
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	t, err := s.RetomarGrupo(r.Context(), uid, p.Onde, time.Now())
	responderTreinador(w, t, err, "retomar grupo")
}

func responderTreinador(w http.ResponseWriter, t Treinador, err error, operacao string) {
	if err != nil {
		responderErro(w, err, operacao)
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, t)
}
