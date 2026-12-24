package academia

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

// Cansaço do esporte: futebol, corrida ou vôlei também usam os músculos do plano. Aqui a
// atividade vira "por quantos dias cada grupo ainda está cansado", e a recomendação foge deles.
//
// O sinal é tempo x esforço percebido (o método session-RPE), não calorias: caloria não diz qual
// músculo trabalhou, e a estimativa erra muito. O que vem de estudo e o que é escolha de projeto
// (os pesos por músculo e os limites abaixo) está em docs/DECISIONS.md.

const (
	esforcoLeve  = "leve"
	esforcoMedio = "medio"
	esforcoForte = "forte"

	cargaQueCansa  = 180 // 36 min médios num músculo que a atividade usa por inteiro
	cargaPesada    = 300 // uma hora média de futebol
	cargaMuito     = 600 // uma partida inteira, forte
	diasSemJogar   = 21  // depois disto, a primeira volta cansa mais
	cansacoMaximo  = 3   // dias
	janelaDeVoltas = diasSemJogar + cansacoMaximo + 1
	parteVespera   = 0.5 // peso do desconto na véspera de um esporte marcado
)

// percepcao traduz o esforço para a escala de 0 a 10.
var percepcao = map[string]int{esforcoLeve: 3, esforcoMedio: 5, esforcoForte: 8}

// esporte diz o nome na tela, o gasto (MET leve, médio, forte) e quanto usa cada grupo, de 0 a 1.
// Impacto: corrida, salto e freada causam mais dano muscular do que pedalar ou nadar.
type esporte struct {
	Nome     string
	MET      [3]float64
	Impacto  bool
	Musculos map[string]float64
}

var esportes = map[string]esporte{
	"futebol":      {"Futebol", [3]float64{5, 7, 9.5}, true, map[string]float64{"pernas": 1, "panturrilha": 1}},
	"futevolei":    {"Futevôlei", [3]float64{5, 7, 8}, true, map[string]float64{"pernas": 1, "panturrilha": 1, "abdomen": 0.5}},
	"volei":        {"Vôlei", [3]float64{3, 4, 6}, true, map[string]float64{"pernas": 0.75, "panturrilha": 0.75, "ombros": 0.75}},
	"volei_praia":  {"Vôlei de praia", [3]float64{5, 7, 8}, true, map[string]float64{"pernas": 1, "panturrilha": 1, "ombros": 0.75}},
	"basquete":     {"Basquete", [3]float64{6, 7.5, 8}, true, map[string]float64{"pernas": 1, "panturrilha": 1}},
	"tenis":        {"Tênis", [3]float64{5, 6.8, 8}, true, map[string]float64{"pernas": 0.75, "ombros": 0.75, "antebraco": 0.75}},
	"beach_tennis": {"Beach tennis", [3]float64{5, 6, 8}, true, map[string]float64{"pernas": 0.75, "panturrilha": 0.75, "ombros": 0.75, "antebraco": 0.5}},
	"luta":         {"Luta", [3]float64{5.3, 7.3, 10.3}, true, map[string]float64{"pernas": 0.75, "costas": 0.75, "ombros": 0.75, "antebraco": 0.75, "abdomen": 0.5}},
	"corrida":      {"Corrida", [3]float64{7, 9, 11}, true, map[string]float64{"pernas": 1, "panturrilha": 1}},
	"corrida_praia": {"Corrida na praia", [3]float64{8, 10, 12}, true, map[string]float64{
		"pernas": 1, "panturrilha": 1.25}}, // a areia exige mais da panturrilha
	"bicicleta": {"Bicicleta", [3]float64{4, 7, 10}, false, map[string]float64{"pernas": 0.5}},
	"caminhada": {"Caminhada", [3]float64{3, 3.8, 5}, false, map[string]float64{"pernas": 0.25, "panturrilha": 0.25}},
	"natacao":   {"Natação", [3]float64{5, 6, 9}, false, map[string]float64{"ombros": 0.75, "costas": 0.75}},
	"eliptico":  {"Elíptico", [3]float64{4, 5, 7}, false, map[string]float64{"pernas": 0.5}},
	"remo":      {"Remo", [3]float64{5, 7, 8.5}, false, map[string]float64{"costas": 0.75, "pernas": 0.5}},
}

// partesDaPerna: catálogos que separam a perna em músculos usam o peso de "pernas".
var partesDaPerna = []string{"quadriceps", "posterior", "posterior de coxa", "posteriores", "gluteos", "gluteo", "adutores", "abdutores", "isquiotibiais"}

func (e esporte) uso(grupo string) float64 {
	g := normalizar(grupo)
	if slices.Contains(partesDaPerna, g) {
		g = "pernas"
	}
	return e.Musculos[g]
}

func cargaDaAtividade(minutos int, esforco *string) int {
	p := percepcao[esforcoMedio]
	if esforco != nil {
		p = percepcao[*esforco]
	}
	return minutos * p
}

// tipoEfetivo reconhece o esporte escrito à mão em registros antigos ("outro": "futebol").
func tipoEfetivo(tipo string, notas *string) string {
	if tipo != "outro" || notas == nil {
		return tipo
	}
	nome, _, _ := strings.Cut(*notas, " · ")
	if t, ok := TipoDeCardio(nome); ok {
		return t
	}
	return tipo
}

// diasCansado é por quantos dias, depois do dia da atividade, o grupo ainda está cansado. Numa
// volta depois de semanas sem o esporte, um dia a mais: o músculo se protege com a repetição.
func diasCansado(tipo string, minutos int, esforco *string, volta bool, grupo string) int {
	e, ok := esportes[tipo]
	if !ok {
		return 0
	}
	carga := float64(cargaDaAtividade(minutos, esforco)) * e.uso(grupo)
	dias := 0
	switch {
	case carga < cargaQueCansa:
		return 0
	case !e.Impacto:
		if dias = 1; carga >= cargaMuito {
			dias = 2
		}
		return dias
	case carga >= cargaMuito:
		dias = 3
	case carga >= cargaPesada:
		dias = 2
	default:
		dias = 1
	}
	if volta {
		dias++
	}
	return min(dias, cansacoMaximo)
}

// cansaco é um grupo do plano cansado (ou poupado, na véspera) entre dois dias, incluídos.
type cansaco struct {
	grupo   string
	de, ate time.Time
	esporte string
	dia     time.Time // o dia do esporte
	volta   bool      // primeira vez em semanas
	vespera bool      // poupar o músculo para um esporte marcado
}

// atividadeNoDia é um esporte feito ou marcado.
type atividadeNoDia struct {
	dia     time.Time
	tipo    string
	minutos int
	esforco *string
	marcada bool // ainda não aconteceu
}

// montarCansacos cruza as atividades (em ordem de data) com os grupos do plano.
func montarCansacos(grupos []string, atividades []atividadeNoDia) []cansaco {
	var lista []cansaco
	ultima := map[string]time.Time{}
	for _, a := range atividades {
		e, ok := esportes[a.tipo]
		if !ok {
			continue
		}
		antes, jogou := ultima[a.tipo]
		volta := !jogou || diasEntre(antes, a.dia) > diasSemJogar
		ultima[a.tipo] = a.dia
		for _, g := range grupos {
			dias := diasCansado(a.tipo, a.minutos, a.esforco, volta, g)
			if dias == 0 {
				continue
			}
			c := cansaco{grupo: g, de: a.dia, ate: a.dia.AddDate(0, 0, dias), esporte: e.Nome, dia: a.dia, volta: volta && e.Impacto}
			if a.marcada {
				v := c
				v.de, v.ate, v.vespera = a.dia.AddDate(0, 0, -1), a.dia, true
				lista = append(lista, v)
				c.de = a.dia.AddDate(0, 0, 1)
			}
			lista = append(lista, c)
		}
	}
	return lista
}

// cansacoDe é o que cansa o grupo no dia que os fatos olham; o que dura mais ganha, e cansaço de
// verdade ganha de véspera.
func cansacoDe(f fatos, grupo string) *cansaco {
	var pior *cansaco
	for i := range f.cansacos {
		c := &f.cansacos[i]
		if c.grupo != grupo || f.hoje.Before(c.de) || f.hoje.After(c.ate) {
			continue
		}
		if pior == nil || (pior.vespera && !c.vespera) || (pior.vespera == c.vespera && c.ate.After(pior.ate)) {
			pior = c
		}
	}
	return pior
}

// parteCansada é a parte das séries do treino em grupos cansados pelo esporte.
func parteCansada(f fatos, c candidato) float64 {
	var total, cansado float64
	for g, s := range c.grupos {
		if emPausa(f, g) {
			continue
		}
		total += float64(s)
		if k := cansacoDe(f, g); k != nil && !k.vespera {
			cansado += float64(s)
		}
	}
	if total == 0 {
		return 0
	}
	return cansado / total
}

// fraseDoCansaco explica, em uma frase, por que o esporte pesou na escolha; vazia se não pesou.
func fraseDoCansaco(f fatos, escolhido candidato) string {
	var pior *cansaco
	var grupos []string
	for _, c := range f.candidatos {
		for g := range c.grupos {
			k := cansacoDe(f, g)
			if k == nil || emPausa(f, g) || slices.Contains(grupos, g) {
				continue
			}
			if pior == nil || (pior.vespera && !k.vespera) {
				pior, grupos = k, nil
			}
			if k.esporte == pior.esporte && k.dia.Equal(pior.dia) && k.vespera == pior.vespera {
				grupos = append(grupos, g)
			}
		}
	}
	if pior == nil {
		return ""
	}
	slices.Sort(grupos)
	usa := false
	for _, g := range grupos {
		usa = usa || escolhido.grupos[g] > 0
	}
	esporte, nome := strings.ToLower(pior.esporte), listar(grupos)
	if pior.vespera {
		quando := "Hoje"
		if pior.dia.After(f.hoje) {
			quando = "Amanhã"
		}
		if usa {
			return fmt.Sprintf("%s tem %s: pegue leve em %s.", quando, esporte, nome)
		}
		return fmt.Sprintf("%s tem %s: este treino poupa %s.", quando, esporte, nome)
	}
	volta := ""
	if pior.volta {
		volta = " (o primeiro em semanas pesa mais)"
	}
	frase := fmt.Sprintf("%s teve %s, que cansou %s%s", quandoFoi(pior.dia, f.hoje), esporte, nome, volta)
	if usa {
		return frase + ": vá com menos."
	}
	return frase + ": este treino poupa esses músculos."
}

// quandoFoi: "Hoje", "Ontem", "Na quarta", "No sábado".
func quandoFoi(dia, hoje time.Time) string {
	switch diasEntre(dia, hoje) {
	case 0:
		return "Hoje"
	case 1:
		return "Ontem"
	}
	if d := dia.Weekday(); d == time.Saturday || d == time.Sunday {
		return "No " + nomesDosDias[d]
	}
	return "Na " + nomesDosDias[dia.Weekday()]
}

// kcalEstimada é MET x peso x horas. É aproximação de população: serve de noção, e nenhuma regra
// usa. Sem peso registrado, nil.
func kcalEstimada(tipo string, minutos int, esforco *string, peso float64) *int {
	e, ok := esportes[tipo]
	if !ok || peso <= 0 {
		return nil
	}
	i := 1
	if esforco != nil {
		i = map[string]int{esforcoLeve: 0, esforcoMedio: 1, esforcoForte: 2}[*esforco]
	}
	k := int(math.Round(e.MET[i]*peso*float64(minutos)/60/10)) * 10
	return &k
}

// gruposDosCandidatos são os grupos do plano, sem repetir.
func gruposDosCandidatos(candidatos []candidato) []string {
	var lista []string
	for _, c := range candidatos {
		for g := range c.grupos {
			if !slices.Contains(lista, g) {
				lista = append(lista, g)
			}
		}
	}
	return lista
}
