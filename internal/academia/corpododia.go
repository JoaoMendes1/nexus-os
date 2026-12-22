package academia

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Corpo do dia: treinar normal, treinar leve ou descansar. Junta a carga da véspera (musculação
// e esporte), os dias seguidos sem parar e como a pessoa diz que acordou. É sugestão: o treino
// inteiro continua a um toque.

const (
	nivelNormal    = "normal"
	nivelLeve      = "leve"
	nivelDescansar = "descansar"

	cargaPorSerie  = 15  // uma série vale uns 3 min de esforço médio; 20 séries, uma hora
	diaPuxado      = 600 // musculação e uma hora média de esporte no mesmo dia
	diaMuitoPuxado = 900
	seguidosDemais = 6
	seriesLevesMin = 2
)

// Prontidao é o que o app recomenda para um dia, com o porquê.
type Prontidao struct {
	Nivel  string `json:"nivel"` // normal, leve ou descansar
	Titulo string `json:"titulo"`
	// Porque é uma frase; vazia quando o dia é normal.
	Porque string `json:"porque"`
}

// Checkin é como a pessoa acordou: 1 (ruim, baixa), 2 (normal) ou 3 (bom, alta).
type Checkin struct {
	Sono       int `json:"sono"`
	Disposicao int `json:"disposicao"`
}

type entradaDaProntidao struct {
	carga         int      // da véspera
	nomes         []string // o que somou essa carga ("treino", "futebol")
	amanha        bool     // a frase fala do dia seguinte
	seguidos      int      // dias seguidos de treino ou esporte até a véspera
	checkin       *Checkin
	parteCansada  float64 // do treino recomendado
	folgaPossivel bool    // descansar ainda deixa a meta da semana de pé
}

// avaliarProntidao soma sinais; é pura. Um sinal sozinho e pequeno não muda o dia.
func avaliarProntidao(e entradaDaProntidao) Prontidao {
	pontos := 0
	var porque []string
	somar := func(n int, motivo string) {
		pontos += n
		porque = append(porque, motivo)
	}
	vespera := "ontem"
	if e.amanha {
		vespera = "hoje"
	}
	switch {
	case e.carga >= diaMuitoPuxado:
		somar(3, vespera+" foi um dia muito puxado ("+listar(e.nomes)+")")
	case e.carga >= diaPuxado:
		somar(2, vespera+" foi puxado ("+listar(e.nomes)+")")
	}
	if e.parteCansada > 0.5 {
		somar(2, "o treino usa músculos ainda cansados")
	}
	if e.seguidos >= seguidosDemais {
		somar(1, fmt.Sprintf("são %d dias seguidos sem parar", e.seguidos))
	}
	if c := e.checkin; c != nil {
		if c.Sono == 1 {
			somar(1, "você dormiu mal")
		}
		if c.Disposicao == 1 {
			somar(1, "você acordou sem disposição")
		}
		if c.Disposicao == 3 && c.Sono >= 2 && pontos > 0 {
			pontos--
		}
	}
	quando := "Hoje"
	if e.amanha {
		quando = "Amanhã"
	}
	p := Prontidao{Nivel: nivelNormal, Titulo: quando + ": treino normal"}
	switch {
	case pontos >= 4 || (pontos == 3 && e.folgaPossivel):
		p.Nivel, p.Titulo = nivelDescansar, quando+": melhor descansar"
	case pontos >= 2:
		p.Nivel, p.Titulo = nivelLeve, quando+": treino leve"
	default:
		return p
	}
	p.Porque = primeiraMaiuscula(juntarE(porque)) + "."
	if p.Nivel == nivelDescansar {
		p.Porque += " Uma caminhada leve cai bem. Se preferir treinar, faça a versão leve."
	} else {
		p.Porque += " Menos séries, o mesmo peso, e pare umas 3 repetições antes do limite."
	}
	return p
}

// juntarE liga frases com vírgula e "e", sem mudar as maiúsculas.
func juntarE(partes []string) string {
	if len(partes) < 2 {
		return strings.Join(partes, "")
	}
	return strings.Join(partes[:len(partes)-1], ", ") + " e " + partes[len(partes)-1]
}

// seriesLeves: dois terços das séries, sem passar do plano nem cair abaixo de duas.
func seriesLeves(series int32) int32 {
	return min(series, max(seriesLevesMin, (series*2+2)/3))
}

// aliviar reduz as séries de um exercício e segura a carga.
func aliviar(it *ItemDoDia) {
	it.Alvo.Series = seriesLeves(it.Alvo.Series)
	it.SegurarCarga = true
	it.Progressao = segurar(it.Progressao)
}

// segurar troca "suba a carga" por "repita a da última vez".
func segurar(p *Progressao) *Progressao {
	if p == nil || p.Acao != "subir" {
		return p
	}
	carga := p.CargaAnteriorKg
	return &Progressao{Acao: "manter", CargaAnteriorKg: p.CargaAnteriorKg, CargaKg: &carga, RepsAlvo: p.RepsAlvo}
}

// cargaDoDia soma musculação e esporte de um dia da agenda, e diz do que ela veio.
func cargaDoDia(d DiaDaAgenda) (int, []string) {
	total, nomes := 0, []string{}
	for _, t := range d.Treinos {
		total += t.Series * cargaPorSerie
	}
	if total > 0 {
		nomes = append(nomes, "treino")
	}
	for _, c := range d.Cardio {
		total += cargaDaAtividade(c.Minutos, c.Esforco)
		if e, ok := esportes[tipoEfetivo(c.Tipo, c.Notas)]; ok {
			nomes = append(nomes, e.Nome)
		} else {
			nomes = append(nomes, "outra atividade")
		}
	}
	return total, nomes
}

// prontidaoDoDia lê a agenda até o dia i e avalia: a véspera, o que já houve no próprio dia e a
// sequência sem parar.
func prontidaoDoDia(dias []DiaDaAgenda, i int, f fatos, e entradaDaProntidao) Prontidao {
	if i < 0 || i >= len(dias) {
		return avaliarProntidao(e)
	}
	if i > 0 {
		e.carga, e.nomes = cargaDoDia(dias[i-1])
	}
	for j := i - 1; j >= 0; j-- {
		if c, _ := cargaDoDia(dias[j]); c < cargaQueCansa {
			break
		}
		e.seguidos++
	}
	if p := dias[i].Previsto; p != nil {
		if d, err := time.ParseInLocation(formatoData, dias[i].Data, f.hoje.Location()); err == nil {
			f.hoje = d
		}
		candidatos := slices.Clone(f.candidatos)
		for _, t := range f.adaptados {
			candidatos = append(candidatos, t.candidato())
		}
		for _, c := range candidatos {
			if c.treino.Nome == *p {
				e.parteCansada = parteCansada(f, c)
			}
		}
	}
	return avaliarProntidao(e)
}

// SalvarCheckin grava como a pessoa acordou hoje; de novo no mesmo dia, troca.
func (s *Servico) SalvarCheckin(ctx context.Context, uid pgtype.UUID, c Checkin, agora time.Time) (Treinador, error) {
	if c.Sono < 1 || c.Sono > 3 || c.Disposicao < 1 || c.Disposicao > 3 {
		return Treinador{}, invalido("sono e disposição vão de 1 a 3")
	}
	err := s.q.SalvarCheckin(ctx, db.SalvarCheckinParams{
		UserID: uid, Day: dataDoBanco(diaLocal(agora, s.emissor.Fuso())), Sleep: int16(c.Sono), Energy: int16(c.Disposicao),
	})
	if err != nil {
		return Treinador{}, err
	}
	return s.Treinador(ctx, uid, agora)
}

func (s *Servico) checkinDeHoje(ctx context.Context, uid pgtype.UUID, hoje time.Time) (*Checkin, error) {
	l, err := s.q.CheckinDoDia(ctx, db.CheckinDoDiaParams{UserID: uid, Day: dataDoBanco(hoje)})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &Checkin{Sono: int(l.Sleep), Disposicao: int(l.Energy)}, nil
}

// Esporte marcado

// AtividadePlanejada é um esporte de um dia (Data) ou de toda semana (DiaDaSemana, 1 = segunda).
type AtividadePlanejada struct {
	ID          int64   `json:"id"`
	Data        *string `json:"data"`
	DiaDaSemana *int    `json:"dia_da_semana"`
	Tipo        string  `json:"tipo"`
	Nome        string  `json:"nome"`
	Minutos     int     `json:"minutos"`
	Esforco     *string `json:"esforco"`

	recusada, criada time.Time
}

// AtividadeAConfirmar é um esporte marcado para ontem ou hoje sem registro: aconteceu?
type AtividadeAConfirmar struct {
	AtividadePlanejada
	Dia string `json:"dia"`
}

func (a AtividadePlanejada) caiEm(d time.Time) bool {
	if a.Data != nil {
		return *a.Data == d.Format(formatoData)
	}
	return a.DiaDaSemana != nil && *a.DiaDaSemana%7 == int(d.Weekday()) && !a.recusada.Equal(d)
}

func (s *Servico) atividadesPlanejadas(ctx context.Context, uid pgtype.UUID, de time.Time) ([]AtividadePlanejada, error) {
	linhas, err := s.q.AtividadesPlanejadas(ctx, db.AtividadesPlanejadasParams{UserID: uid, De: dataDoBanco(de)})
	if err != nil {
		return nil, err
	}
	lista := make([]AtividadePlanejada, 0, len(linhas))
	for _, l := range linhas {
		a := AtividadePlanejada{ID: l.ID, Tipo: l.Kind, Nome: nomeDaAtividade(l.Kind), Minutos: int(l.Minutes), Esforco: texto(l.Effort), criada: diaLocal(l.CreatedAt.Time, de.Location())}
		if l.Day.Valid {
			d := l.Day.Time.Format(formatoData)
			a.Data = &d
		}
		if l.Weekday.Valid {
			d := int(l.Weekday.Int16)
			a.DiaDaSemana = &d
		}
		if l.DeclinedOn.Valid {
			a.recusada = diaDoBanco(l.DeclinedOn, de.Location())
		}
		lista = append(lista, a)
	}
	return lista, nil
}

func nomeDaAtividade(tipo string) string {
	if e, ok := esportes[tipo]; ok {
		return e.Nome
	}
	return "Outra atividade"
}

// PlanoDeAtividade é o pedido: Data ou DiaDaSemana, nunca os dois.
type PlanoDeAtividade struct {
	Data        string  `json:"data"`
	DiaDaSemana int     `json:"dia_da_semana"`
	Tipo        string  `json:"tipo"`
	Minutos     int     `json:"minutos"`
	Esforco     *string `json:"esforco"`
}

func (s *Servico) PlanejarAtividade(ctx context.Context, uid pgtype.UUID, p PlanoDeAtividade, agora time.Time) (Treinador, error) {
	tipo, ok := TipoDeCardio(p.Tipo)
	if !ok || tipo == "outro" {
		return Treinador{}, invalido("esporte desconhecido; use " + strings.Join(TiposDeCardio[:len(TiposDeCardio)-1], ", "))
	}
	if p.Minutos < 1 || p.Minutos > minutosMaximos {
		return Treinador{}, invalido("duração fora do intervalo (1 a 1440 minutos)")
	}
	esforco, err := esforcoValido(p.Esforco)
	if err != nil {
		return Treinador{}, err
	}
	if (p.Data == "") == (p.DiaDaSemana == 0) {
		return Treinador{}, invalido("diga o dia do jogo ou o dia da semana, só um dos dois")
	}
	dados := db.PlanejarAtividadeParams{UserID: uid, Kind: tipo, Minutes: int32(p.Minutos), Effort: esforco}
	if p.Data != "" {
		if dados.Day, err = diaDaAgenda(p.Data); err != nil {
			return Treinador{}, err
		}
		if p.Data < diaLocal(agora, s.emissor.Fuso()).Format(formatoData) {
			return Treinador{}, invalido("esse dia já passou; registre a atividade na Agenda")
		}
	} else {
		if p.DiaDaSemana < 1 || p.DiaDaSemana > 7 {
			return Treinador{}, invalido("dia da semana vai de 1 (segunda) a 7 (domingo)")
		}
		dados.Weekday = pgtype.Int2{Int16: int16(p.DiaDaSemana), Valid: true}
	}
	if _, err := s.q.PlanejarAtividade(ctx, dados); err != nil {
		return Treinador{}, err
	}
	return s.Treinador(ctx, uid, agora)
}

func (s *Servico) ApagarAtividadePlanejada(ctx context.Context, uid pgtype.UUID, id int64, agora time.Time) (Treinador, error) {
	n, err := s.q.ApagarAtividadePlanejada(ctx, db.ApagarAtividadePlanejadaParams{UserID: uid, ID: id})
	if err != nil {
		return Treinador{}, err
	}
	if n == 0 {
		return Treinador{}, naoEncontrado("esporte marcado não encontrado")
	}
	return s.Treinador(ctx, uid, agora)
}

// RespostaDaAtividade diz se o esporte marcado aconteceu e, se sim, como foi.
type RespostaDaAtividade struct {
	Dia     string  `json:"dia"`
	Fez     bool    `json:"fez"`
	Minutos int     `json:"minutos"` // zero: os marcados
	Esforco *string `json:"esforco"`
}

func (s *Servico) ConfirmarAtividade(ctx context.Context, uid pgtype.UUID, id int64, r RespostaDaAtividade, agora time.Time) (Treinador, error) {
	t, err := s.Treinador(ctx, uid, agora)
	if err != nil {
		return t, err
	}
	for _, a := range t.Confirmar {
		if a.ID != id || a.Dia != r.Dia {
			continue
		}
		if r.Fez {
			if r.Minutos == 0 {
				r.Minutos = a.Minutos
			}
			if _, err := s.RegistrarCardio(ctx, uid, CardioPedido{Data: a.Dia, Tipo: a.Tipo, Minutos: r.Minutos, Esforco: r.Esforco}, agora); err != nil {
				return t, err
			}
		}
		if a.Data != nil { // de um dia só: respondido, não serve mais
			_, err = s.q.ApagarAtividadePlanejada(ctx, db.ApagarAtividadePlanejadaParams{UserID: uid, ID: id})
		} else if !r.Fez {
			d, _ := diaDaAgenda(a.Dia)
			_, err = s.q.RecusarAtividadePlanejada(ctx, db.RecusarAtividadePlanejadaParams{UserID: uid, ID: id, Dia: d})
		}
		if err != nil {
			return t, err
		}
		return s.Treinador(ctx, uid, agora)
	}
	return t, naoEncontrado("nenhum esporte esperando resposta nesse dia")
}

// aConfirmar são os esportes marcados para ontem sem atividade do mesmo tipo registrada.
func aConfirmar(planejadas []AtividadePlanejada, dias []DiaDaAgenda, hoje time.Time) []AtividadeAConfirmar {
	lista := []AtividadeAConfirmar{}
	ontem := hoje.AddDate(0, 0, -1)
	for _, a := range planejadas {
		if a.caiEm(ontem) && !a.criada.After(ontem) && !registrada(a.Tipo, ontem, dias) {
			lista = append(lista, AtividadeAConfirmar{AtividadePlanejada: a, Dia: ontem.Format(formatoData)})
		}
	}
	return lista
}

// completarCorpoDoDia põe na entrada do treinador a prontidão de hoje e de amanhã, os esportes
// marcados e os que esperam confirmação. Pede os dias, a meta e as pausas já preenchidos.
func (s *Servico) completarCorpoDoDia(ctx context.Context, uid pgtype.UUID, e *entradaDoTreinador, f fatos) error {
	todas, err := s.atividadesPlanejadas(ctx, uid, e.hoje.AddDate(0, 0, -1))
	if err != nil {
		return err
	}
	e.confirmar = aConfirmar(todas, e.dias, e.hoje)
	for _, a := range todas {
		if a.Data == nil || *a.Data >= e.hoje.Format(formatoData) {
			e.marcadas = append(e.marcadas, a)
		}
	}
	e.cuidado = cuidadoComEsporte(f, e.marcadas)
	if e.checkin, err = s.checkinDeHoje(ctx, uid, e.hoje); err != nil {
		return err
	}
	folga := montarSemana(*e).Folgas > 0
	for i, d := range e.dias {
		if !d.Hoje {
			continue
		}
		e.prontidao = prontidaoDoDia(e.dias, i, f, entradaDaProntidao{checkin: e.checkin, folgaPossivel: folga})
		if i+1 < len(e.dias) {
			// Na segunda a semana é outra: ainda há folga.
			p := prontidaoDoDia(e.dias, i+1, f, entradaDaProntidao{amanha: true, folgaPossivel: folga || e.hoje.Weekday() == time.Sunday})
			e.amanha = &p
		}
	}
	return nil
}

// cuidadoComEsporte avisa do esporte de hoje ou amanhã que usa um grupo em pausa.
func cuidadoComEsporte(f fatos, marcadas []AtividadePlanejada) string {
	for i, quando := range []string{"hoje", "amanhã"} {
		for _, a := range marcadas {
			if !a.caiEm(f.hoje.AddDate(0, 0, i)) {
				continue
			}
			for g := range esportes[a.Tipo].Musculos {
				if emPausa(f, g) {
					return fmt.Sprintf("Você marcou %s para %s, e isso usa o que está em pausa. Melhor deixar para depois.", strings.ToLower(a.Nome), quando)
				}
			}
		}
	}
	return ""
}

func registrada(tipo string, d time.Time, dias []DiaDaAgenda) bool {
	for _, x := range dias {
		if x.Data != d.Format(formatoData) {
			continue
		}
		for _, c := range x.Cardio {
			if tipoEfetivo(c.Tipo, c.Notas) == tipo {
				return true
			}
		}
	}
	return false
}

func esforcoValido(e *string) (pgtype.Text, error) {
	if e == nil || strings.TrimSpace(*e) == "" {
		return pgtype.Text{}, nil
	}
	v := normalizar(*e)
	if _, ok := percepcao[v]; !ok {
		return pgtype.Text{}, invalido("esforço inválido; use leve, medio ou forte")
	}
	return pgtype.Text{String: v, Valid: true}, nil
}

// atividadesParaCansaco junta as últimas semanas de esporte registrado com o que está marcado
// até o limite da previsão, em ordem de data.
func (s *Servico) atividadesParaCansaco(ctx context.Context, uid pgtype.UUID, hoje time.Time) ([]atividadeNoDia, error) {
	fuso := hoje.Location()
	linhas, err := s.q.CardioDoPeriodo(ctx, db.CardioDoPeriodoParams{
		UserID: uid, De: dataDoBanco(hoje.AddDate(0, 0, -janelaDeVoltas)), Ate: dataDoBanco(hoje),
	})
	if err != nil {
		return nil, err
	}
	lista := make([]atividadeNoDia, 0, len(linhas))
	feitoHoje := map[string]bool{}
	for _, l := range linhas {
		a := atividadeNoDia{dia: diaDoBanco(l.Day, fuso), tipo: tipoEfetivo(l.Kind, texto(l.Notes)), minutos: int(l.Minutes), esforco: texto(l.Effort)}
		if a.dia.Equal(hoje) {
			feitoHoje[a.tipo] = true
		}
		lista = append(lista, a)
	}
	planejadas, err := s.atividadesPlanejadas(ctx, uid, hoje)
	if err != nil || len(planejadas) == 0 {
		return lista, err
	}
	for i := range diasParaPrever {
		d := hoje.AddDate(0, 0, i)
		for _, p := range planejadas {
			if p.caiEm(d) && (i > 0 || !feitoHoje[p.Tipo]) {
				lista = append(lista, atividadeNoDia{dia: d, tipo: p.Tipo, minutos: p.Minutos, esforco: p.Esforco, marcada: true})
			}
		}
	}
	return lista, nil
}

// Dor e lesão

const (
	dorComum    = "dor"
	dorMuscular = "dor_muscular"
	lesaoLeve   = "lesao_leve"
	lesaoSeria  = "lesao"
)

// tiposDeDor: dias de pausa e, depois dela, dias de volta aos poucos. São pontos de partida: a dor
// é que manda, e o usuário encurta ou estende.
var tiposDeDor = map[string]struct{ pausa, volta int }{
	dorComum: {diasDePausa, 0}, dorMuscular: {2, 0}, lesaoLeve: {7, 7}, lesaoSeria: {14, 14},
}

// regiao traduz articulação e coluna, que não são grupo muscular, para o que sai do treino.
type regiao struct {
	nome     string
	grupos   []string
	palavras []string // no nome do exercício
}

var regioes = []regiao{
	{"Joelho", []string{"Pernas"}, nil},
	{"Quadril", []string{"Pernas"}, nil},
	{"Tornozelo", []string{"Panturrilha"}, []string{"agachamento", "afundo", "passada", "avanco", "bulgaro"}},
	{"Lombar", nil, []string{"agachamento", "terra", "stiff", "remada curvada", "good morning", "hiperextensao"}},
	{"Ombro", []string{"Ombros", "Peito"}, []string{"barra fixa", "paralela", "mergulho"}},
	{"Cotovelo", []string{"Bíceps", "Tríceps", "Antebraço"}, nil},
	{"Punho", []string{"Antebraço"}, []string{"rosca", "supino reto com barra", "flexao"}},
	{"Pescoço", nil, []string{"encolhimento", "desenvolvimento", "agachamento"}},
}

func regiaoPorNome(nome string) (regiao, bool) {
	for _, r := range regioes {
		if normalizar(r.nome) == normalizar(nome) {
			return r, true
		}
	}
	return regiao{}, false
}

// restricao é um trecho de nome de exercício fora do treino, ou em volta aos poucos.
type restricao struct {
	palavra string
	ate     time.Time
}

// aplicarPausas leva as linhas do banco para os fatos: o grupo ou a região em pausa sai do
// treino, e o que está em volta aos poucos entra aliviado.
func aplicarPausas(f *fatos, linhas []db.PausasEmVigorRow) {
	f.pausas, f.voltando = map[string]time.Time{}, map[string]time.Time{}
	mais := func(m map[string]time.Time, g string, ate time.Time) {
		if g = normalizar(g); m[g].Before(ate) {
			m[g] = ate
		}
	}
	for _, l := range linhas {
		r, ok := regiaoPorNome(l.MuscleGroup)
		if !ok {
			r = regiao{grupos: []string{l.MuscleGroup}}
		}
		ate := diaDoBanco(l.Until, f.hoje.Location())
		for _, g := range r.grupos {
			mais(f.pausas, g, ate)
			if normalizar(g) == "pernas" {
				for _, p := range partesDaPerna {
					mais(f.pausas, p, ate)
				}
			}
		}
		for _, p := range r.palavras {
			f.evitar = append(f.evitar, restricao{p, ate})
		}
		if !l.EasyUntil.Valid {
			continue
		}
		leve := diaDoBanco(l.EasyUntil, f.hoje.Location())
		for _, g := range r.grupos {
			mais(f.voltando, g, leve)
			if normalizar(g) == "pernas" {
				for _, p := range partesDaPerna {
					mais(f.voltando, p, leve)
				}
			}
		}
		for _, p := range r.palavras {
			f.aliviar = append(f.aliviar, restricao{p, leve})
		}
	}
}

func restrito(lista []restricao, nome string, hoje time.Time) bool {
	n := normalizar(nome)
	for _, r := range lista {
		if !hoje.After(r.ate) && strings.Contains(n, r.palavra) {
			return true
		}
	}
	return false
}

// foraPorDor diz se o exercício usa o que está em pausa.
func foraPorDor(f fatos, nome, grupo string) bool {
	return emPausa(f, grupo) || restrito(f.evitar, nome, f.hoje)
}

// emVolta diz se o exercício está na volta aos poucos depois de uma lesão.
func emVolta(f fatos, ex Exercicio) bool {
	if ex.Grupo != nil {
		if ate, ok := f.voltando[normalizar(*ex.Grupo)]; ok && !f.hoje.After(ate) {
			return true
		}
	}
	return restrito(f.aliviar, ex.Nome, f.hoje)
}

// Dor é o que a pessoa conta: onde, o quê, e se há sinal de alerta.
type Dor struct {
	Onde string `json:"grupo"` // grupo do catálogo ou região (Joelho, Lombar...)
	Tipo string `json:"tipo"`  // dor (vazio), dor_muscular, lesao_leve ou lesao
	Dias int    `json:"dias"`  // zero: o padrão do tipo
	// Alerta: dor muito forte ou piorando, inchaço grande, estalo na hora, deformação, dormência ou
	// formigamento, perda de força, ou não conseguir apoiar o peso.
	Alerta bool `json:"alerta"`
}

func (s *Servico) pausar(ctx context.Context, q *db.Queries, uid pgtype.UUID, d Dor, agora time.Time) error {
	if d.Tipo == "" {
		d.Tipo = dorComum
	}
	tipo, ok := tiposDeDor[d.Tipo]
	if !ok {
		return invalido("tipo de dor inválido; use dor, dor_muscular, lesao_leve ou lesao")
	}
	if d.Dias == 0 {
		d.Dias = tipo.pausa
	}
	if d.Alerta { // sem data de volta: quem libera é um profissional
		d.Dias = diasDePausaMax
	}
	if d.Dias < 1 || d.Dias > diasDePausaMax {
		return invalido(fmt.Sprintf("a pausa vai de 1 a %d dias", diasDePausaMax))
	}
	nome, err := ondeDoi(ctx, q, uid, d.Onde)
	if err != nil {
		return err
	}
	ate := diaLocal(agora, s.emissor.Fuso()).AddDate(0, 0, d.Dias-1)
	p := db.PausarGrupoParams{UserID: uid, MuscleGroup: nome, Until: dataDoBanco(ate), Kind: d.Tipo, Alert: d.Alerta}
	if tipo.volta > 0 {
		p.EasyUntil = dataDoBanco(ate.AddDate(0, 0, tipo.volta))
	}
	return q.PausarGrupo(ctx, p)
}

// ondeDoi aceita um grupo do catálogo ou uma região.
func ondeDoi(ctx context.Context, q *db.Queries, uid pgtype.UUID, onde string) (string, error) {
	if r, ok := regiaoPorNome(onde); ok {
		return r.nome, nil
	}
	return grupoDoUsuario(ctx, q, uid, onde)
}

// RetomarGrupo acaba com a pausa antes da hora. Lesão passa primeiro pela volta aos poucos;
// chamado de novo durante ela, volta tudo ao normal.
func (s *Servico) RetomarGrupo(ctx context.Context, uid pgtype.UUID, onde string, agora time.Time) (Treinador, error) {
	nome, err := ondeDoi(ctx, s.q, uid, onde)
	if err != nil {
		return Treinador{}, err
	}
	hoje := diaLocal(agora, s.emissor.Fuso())
	pausas, err := s.q.PausasEmVigor(ctx, db.PausasEmVigorParams{UserID: uid, Hoje: dataDoBanco(hoje)})
	if err != nil {
		return Treinador{}, err
	}
	for _, p := range pausas {
		if p.MuscleGroup != nome {
			continue
		}
		volta := tiposDeDor[p.Kind].volta
		if volta > 0 && !diaDoBanco(p.Until, hoje.Location()).Before(hoje) {
			err = s.q.PausarGrupo(ctx, db.PausarGrupoParams{
				UserID: uid, MuscleGroup: nome, Until: dataDoBanco(hoje.AddDate(0, 0, -1)), Kind: p.Kind,
				EasyUntil: dataDoBanco(hoje.AddDate(0, 0, volta-1)),
			})
		} else {
			_, err = s.q.RetomarGrupo(ctx, db.RetomarGrupoParams{UserID: uid, MuscleGroup: nome})
		}
		if err != nil {
			return Treinador{}, err
		}
		return s.Treinador(ctx, uid, agora)
	}
	return Treinador{}, naoEncontrado("isso não está em pausa")
}

// conselhoDaPausa: o app não faz diagnóstico. Diz o que faz com o treino e quando procurar ajuda.
func conselhoDaPausa(tipo string, alerta, voltando bool) string {
	switch {
	case alerta:
		return "Com esses sinais, não treine a região e procure atendimento antes de voltar. O app não avalia lesão."
	case voltando:
		return "Voltando aos poucos: menos séries e sem subir a carga. Se doer durante ou no dia seguinte, pause de novo."
	case tipo == dorMuscular:
		return "Dor de treino costuma passar em poucos dias. O resto do corpo treina normal."
	case tipo == lesaoLeve:
		return "O que força a região saiu do treino. Se piorar ou não melhorar em duas semanas, procure um profissional."
	case tipo == lesaoSeria:
		return "O que força a região saiu do treino. Vale uma avaliação profissional antes de voltar."
	}
	return "Se a dor for forte ou continuar depois da pausa, procure um profissional de saúde."
}

// HTTP

func (s *Servico) comTreinador(w http.ResponseWriter, r *http.Request, operacao string, corpo any, agir func(uid pgtype.UUID) (Treinador, error)) {
	uid, ok := s.quem(w, r)
	if !ok || (corpo != nil && !jsonhttp.Ler(w, r, corpo)) {
		return
	}
	t, err := agir(uid)
	responderTreinador(w, t, err, operacao)
}

func (s *Servico) salvarCheckin(w http.ResponseWriter, r *http.Request) {
	var c Checkin
	s.comTreinador(w, r, "salvar como acordou", &c, func(uid pgtype.UUID) (Treinador, error) {
		return s.SalvarCheckin(r.Context(), uid, c, time.Now())
	})
}

func (s *Servico) planejarAtividade(w http.ResponseWriter, r *http.Request) {
	var p PlanoDeAtividade
	s.comTreinador(w, r, "marcar esporte", &p, func(uid pgtype.UUID) (Treinador, error) {
		return s.PlanejarAtividade(r.Context(), uid, p, time.Now())
	})
}

func idDaAtividade(r *http.Request) int64 {
	id, err := strconv.ParseInt(chi.URLParam(r, "atividade"), 10, 64)
	if err != nil {
		return 0 // nenhum registro tem id 0: vira 404
	}
	return id
}

func (s *Servico) apagarAtividadePlanejada(w http.ResponseWriter, r *http.Request) {
	s.comTreinador(w, r, "desmarcar esporte", nil, func(uid pgtype.UUID) (Treinador, error) {
		return s.ApagarAtividadePlanejada(r.Context(), uid, idDaAtividade(r), time.Now())
	})
}

func (s *Servico) confirmarAtividade(w http.ResponseWriter, r *http.Request) {
	var p RespostaDaAtividade
	s.comTreinador(w, r, "confirmar esporte", &p, func(uid pgtype.UUID) (Treinador, error) {
		return s.ConfirmarAtividade(r.Context(), uid, idDaAtividade(r), p, time.Now())
	})
}
