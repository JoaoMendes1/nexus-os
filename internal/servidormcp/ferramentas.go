package servidormcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/JoaoMendes1/nexus-os/internal/academia"
)

// As ferramentas do registro: consultar o treino do dia, o histórico de um período, a agenda do
// mês, o catálogo e a última vez de um exercício, começar treino, registrar série, registrar um
// treino inteiro já feito, corrigir um treino concluído e registrar cardio. O plano, o catálogo,
// o fim do treino, a agenda e o XP ficam em ferramentasapp.go.

type semEntrada struct{}

type entradaExercicio struct {
	Exercicio string `json:"exercicio" jsonschema:"nome do exercício como o usuário disse; maiúsculas e acentos não importam"`
}

type entradaHistorico struct {
	De  string `json:"de,omitempty" jsonschema:"primeiro dia, incluído: AAAA-MM-DD, hoje, ontem ou nome do dia da semana; vazio é 30 dias antes do fim"`
	Ate string `json:"ate,omitempty" jsonschema:"último dia, incluído, no mesmo formato; vazio é hoje. No máximo um ano entre os dois"`
}

type entradaAgenda struct {
	Mes string `json:"mes,omitempty" jsonschema:"mês no formato AAAA-MM; vazio é o mês atual"`
}

// estadoComResumo é o treino do dia com a contagem de tudo o que existe, para o Claude não
// tomar a semana atual pelo histórico inteiro.
type estadoComResumo struct {
	academia.Estado
	Treinador      academia.Treinador   `json:"treinador"`
	TudoRegistrado academia.ResumoGeral `json:"tudo_registrado"`
}

type entradaComecar struct {
	Treino       string `json:"treino,omitempty" jsonschema:"nome do treino do plano (ex.: Push A); vazio começa o recomendado de hoje"`
	Curto        bool   `json:"curto,omitempty" jsonschema:"true quando o usuário tem pouco tempo: só os exercícios principais (os com na_curta em treino_do_dia), uns 35 minutos"`
	SemReposicao bool   `json:"sem_reposicao,omitempty" jsonschema:"true quando o usuário não quer hoje o exercício que ficou faltando em outro treino (o que vem com repor em treino_do_dia)"`
	Leve         bool   `json:"leve,omitempty" jsonschema:"true faz a versão leve: menos séries (series_leves em treino_do_dia) e sem subir a carga. Sugira quando a prontidao vier leve ou descansar, e deixe o usuário decidir"`
	SemEnxugar   bool   `json:"sem_enxugar,omitempty" jsonschema:"true quando o usuário quer fazer também o que o app tirou por excesso (os com tirar em treino_do_dia)"`
}

type entradaSerie struct {
	Exercicio      string   `json:"exercicio" jsonschema:"nome do exercício como o usuário disse"`
	CargaKg        *float64 `json:"carga_kg,omitempty" jsonschema:"carga total em kg"`
	CargaPorLadoKg *float64 `json:"carga_por_lado_kg,omitempty" jsonschema:"carga de um lado em kg (halteres, aparelho por lado); o total é o dobro"`
	Reps           *int32   `json:"reps,omitempty" jsonschema:"repetições feitas (ou segundos, em exercício por tempo)"`
	RIR            *int32   `json:"rir,omitempty" jsonschema:"repetições em reserva, só se o usuário disser"`
	Aquecimento    bool     `json:"aquecimento,omitempty" jsonschema:"true quando a série foi de aquecimento (fica registrada, mas fora de progressão, recorde e volume válido)"`
}

type entradaSerieFeita struct {
	CargaKg        *float64 `json:"carga_kg,omitempty" jsonschema:"carga total em kg"`
	CargaPorLadoKg *float64 `json:"carga_por_lado_kg,omitempty" jsonschema:"carga de um lado em kg (halteres, aparelho por lado); o total é o dobro"`
	Reps           *int32   `json:"reps,omitempty" jsonschema:"repetições feitas (ou segundos, em exercício por tempo)"`
	RIR            *int32   `json:"rir,omitempty" jsonschema:"repetições em reserva, só se o usuário disser"`
	Aquecimento    bool     `json:"aquecimento,omitempty" jsonschema:"true quando a série foi de aquecimento"`
}

type entradaExercicioFeito struct {
	Exercicio string              `json:"exercicio" jsonschema:"nome do exercício no catálogo (veja listar_exercicios)"`
	Series    []entradaSerieFeita `json:"series" jsonschema:"uma entrada por série, na ordem; 4x10 com 60 kg são quatro séries iguais"`
}

type entradaTreinoFeito struct {
	Treino     string                  `json:"treino,omitempty" jsonschema:"nome do treino do plano que foi feito (ex.: Legs A); vazio se foi treino livre ou exercícios avulsos"`
	Data       string                  `json:"data,omitempty" jsonschema:"dia do treino, AAAA-MM-DD; vazio é hoje"`
	Notas      string                  `json:"notas,omitempty" jsonschema:"observações do usuário sobre o treino (execução, dor, aparelho), com as palavras dele"`
	Exercicios []entradaExercicioFeito `json:"exercicios"`
}

type entradaCorrigirTreino struct {
	SessaoID   int64                   `json:"sessao_id" jsonschema:"o sessao_id do treino, como vem na ferramenta historico"`
	Treino     string                  `json:"treino,omitempty" jsonschema:"nome do treino do plano; vazio vira treino livre"`
	Data       string                  `json:"data,omitempty" jsonschema:"novo dia, AAAA-MM-DD; vazio mantém o dia"`
	Notas      string                  `json:"notas,omitempty" jsonschema:"observações do treino; repita as que já existiam se forem continuar"`
	Exercicios []entradaExercicioFeito `json:"exercicios" jsonschema:"o treino inteiro como deve ficar, não só o que mudou"`
}

type entradaCardio struct {
	Tipo    string `json:"tipo" jsonschema:"futebol, futevolei, volei, volei_praia, corrida, corrida_praia, bicicleta, caminhada, natacao, basquete, tenis, beach_tennis, luta, eliptico, remo; apelidos como bike, esteira, pelada e correr na praia também valem. Outra atividade medida em tempo (alongamento, yoga): o nome dela, como o usuário disse"`
	Esforco string `json:"esforco,omitempty" jsonschema:"como foi: leve (dava para conversar), medio ou forte (ofegante); pergunte, e deixe vazio se ele não disser"`
	Minutos int    `json:"minutos" jsonschema:"duração em minutos (1h = 60)"`
	Dia     string `json:"dia,omitempty" jsonschema:"o dia como o usuário disse: AAAA-MM-DD, hoje, ontem, anteontem ou o nome do dia da semana (domingo = o mais recente, hoje incluído); vazio é hoje"`
	Notas   string `json:"notas,omitempty" jsonschema:"detalhes que o usuário disse (distância, intensidade), com as palavras dele"`
}

// treinoPorNome acha o treino do plano ativo pelo nome que o usuário disse.
func treinoPorNome(e academia.Estado, nome string) (academia.TreinoDoPlano, error) {
	nomes := make([]string, 0, len(e.Treinos))
	for _, t := range e.Treinos {
		nomes = append(nomes, t.Nome)
	}
	escolhido, ok := academia.EscolherPorNome(nomes, nome)
	if ok {
		for _, t := range e.Treinos {
			if t.Nome == escolhido {
				return t, nil
			}
		}
	}
	return academia.TreinoDoPlano{}, &academia.Erro{Status: http.StatusNotFound, Mensagem: fmt.Sprintf("nenhum treino do plano chamado %q; os treinos são: %v", nome, nomes)}
}

// cargaTotal junta as duas formas de dizer a carga numa só, o total em kg.
func cargaTotal(total, porLado *float64) (*float64, error) {
	if total != nil && porLado != nil {
		return nil, &academia.Erro{Status: http.StatusBadRequest, Mensagem: "informe carga_kg ou carga_por_lado_kg, não os dois"}
	}
	if porLado != nil {
		t := *porLado * 2
		return &t, nil
	}
	return total, nil
}

func (s *Servidor) registrarFerramentas() {
	defer s.registrarFerramentasDoApp()
	ferramenta(s, "treino_do_dia", EscopoLer,
		"Mostra o treino em andamento (exercícios, alvo do plano, séries feitas, última vez e sugestão de progressão) "+
			"ou, sem treino aberto, a recomendação de hoje: o treino, o motivo (mostre ao usuário) e cada exercício com "+
			"a meta do plano, a última vez e a sugestão de carga. A recomendação olha há quanto tempo cada grupo muscular "+
			"está parado, há quanto tempo o exercício principal de cada treino não é feito (peito treinado num dia de ombro não "+
			"substitui o dia do supino), o descanso dos músculos e as prioridades do plano; o usuário pode escolher outro. "+
			"\"feito\" é o treino de hoje já concluído (tempo, séries, XP e recordes): quando ele vem, a recomendação é do próximo "+
			"dia de treino, em \"data\" (AAAA-MM-DD), e não de hoje; nunca diga que o usuário ainda tem que treinar hoje. "+
			"Cargas em kg, no total; por_lado indica halter ou aparelho com carga por lado. "+
			"\"semana\" traz só os treinos desde a segunda-feira desta semana, não o histórico: para dias anteriores, "+
			"cardio e o detalhe de cada treino, use historico. \"ultima_vez\" nula quer dizer que o exercício nunca teve "+
			"série registrada (comum num treino feito pela primeira vez), não que o histórico sumiu; "+
			"nesse caso o alvo é só a meta do plano e \"parecido\", se vier, traz o que já foi feito num exercício "+
			"próximo: pergunte se é o mesmo aparelho antes de tratar como o mesmo, e nunca suponha a carga. "+
			"\"tudo_registrado\" conta todos os treinos e cardios que existem. "+
			"\"reposicao\" traz o que ficou sem fazer nos treinos desta semana e o destino de cada exercício, já decidido "+
			"pelas séries do grupo na semana: siga o destino e o porquê, sem sugerir dobrar ou trocar treino. O que volta "+
			"no dia da recomendação já está na lista de exercícios, com repor. "+
			"Exercício com \"tirar\" ficou fora do treino de hoje porque o músculo dele já tem séries demais: diga o porquê e não o "+
			"conte como parte do treino; com treino aberto é uma sugestão, que pular_exercicio aceita com sugestao=true. "+
			"\"tirado\" é o que já saiu; \"excessos\" e \"excesso\" são avisos do músculo que passou do ponto. "+
			"\"treinador\" diz como está a semana contra a meta e, em \"perguntar\", os dias sem treino que ainda não têm "+
			"motivo: pergunte sem cobrar e grave com responder_treinador. Em \"hoje\" (e \"amanha\", depois de treinar ou jogar) vem "+
			"se o dia pede treino normal, leve ou descanso, com o porquê: conte e deixe o usuário decidir. \"confirmar\" são "+
			"esportes marcados para ontem sem registro: pergunte se aconteceram, sem supor.",
		func(ctx context.Context, c chamador, _ semEntrada) (string, error) {
			e, err := s.academia.EstadoDoTreino(ctx, c.uid)
			if err != nil {
				return "", err
			}
			geral, err := s.academia.ResumoGeral(ctx, c.uid)
			if err != nil {
				return "", err
			}
			t, err := s.academia.Treinador(ctx, c.uid, time.Now())
			if err != nil {
				return "", err
			}
			return emJSON(estadoComResumo{Estado: e, Treinador: t, TudoRegistrado: geral})
		})

	ferramenta(s, "historico", EscopoLer,
		"Histórico do usuário num período: cada treino concluído com exercícios, séries (carga, reps, RIR) e notas, "+
			"o cardio e os descansos marcados. Use para \"o que eu fiz semana passada\", para conferir um dia "+
			"específico ou antes de dizer que algo não foi registrado. Sem datas, traz os últimos 30 dias. "+
			"Exercício com séries vazias ou carga nula aparece assim de propósito: as notas dizem o porquê (por exemplo, "+
			"carga ambígua no registro original) e \"pulado\" traz o motivo quando o usuário pulou o exercício; conte isso ao usuário em vez de supor um número. "+
			"\"importado\" é treino de antes do app, trazido pela importação.",
		func(ctx context.Context, c chamador, in entradaHistorico) (string, error) {
			h, err := s.academia.HistoricoDoPeriodo(ctx, c.uid, in.De, in.Ate, time.Now())
			if err != nil {
				return "", err
			}
			return emJSON(h)
		})

	ferramenta(s, "agenda", EscopoLer,
		"A agenda de um mês, dia a dia, igual à tela Agenda do app: feito (treino de musculação), atividade (só cardio, "+
			"descanso ativo), descanso (da_semana: folga que cabe nos sete dias menos a meta), faltou (passou das folgas da semana), previsto (o treino que a recomendação daria naquele dia) e vazio. "+
			"Cada dia traz os treinos (nome e exercícios) e o cardio. Sem mês, é o mês atual. Para o detalhe série "+
			"por série, use historico.",
		func(ctx context.Context, c chamador, in entradaAgenda) (string, error) {
			a, err := s.academia.AgendaDoMes(ctx, c.uid, in.Mes, time.Now())
			if err != nil {
				return "", err
			}
			return emJSON(a)
		})

	ferramenta(s, "ultima_vez", EscopoLer,
		"Histórico de um exercício: as séries do último treino em que foi feito, quantos "+
			"treinos o tiveram e os recordes (maior carga por número de reps). ultima_vez nula = nunca registrado.",
		func(ctx context.Context, c chamador, in entradaExercicio) (string, error) {
			ex, err := s.academia.ExercicioPorNome(ctx, c.uid, in.Exercicio)
			if err != nil {
				return "", err
			}
			h, err := s.academia.HistoricoDoExercicio(ctx, c.uid, ex.ID)
			if err != nil {
				return "", err
			}
			resposta := map[string]any{"exercicio": h.Exercicio, "recordes": h.Recordes, "ultima_vez": nil, "treinos_feitos": len(h.Treinos)}
			if n := len(h.Treinos); n > 0 {
				resposta["ultima_vez"] = h.Treinos[n-1]
			}
			return emJSON(resposta)
		})

	ferramenta(s, "comecar_treino", EscopoRegistrar,
		"Começa um treino do plano: o indicado, ou o recomendado para hoje se nenhum for dito. Falha se já houver um treino em andamento.",
		func(ctx context.Context, c chamador, in entradaComecar) (string, error) {
			e, err := s.academia.EstadoDoTreino(ctx, c.uid)
			if err != nil {
				return "", err
			}
			var id *int64
			if in.Treino == "" {
				if e.Proximo == nil {
					return "", &academia.Erro{Status: http.StatusNotFound, Mensagem: "não há plano ativo; diga qual treino começar ou importe um plano no app"}
				}
				id = &e.Proximo.ID
			} else {
				t, err := treinoPorNome(e, in.Treino)
				if err != nil {
					return "", err
				}
				id = &t.ID
			}
			if err := s.academia.Comecar(ctx, c.uid, id, academia.ComoComecar{Curto: in.Curto, SemReposicao: in.SemReposicao, Leve: in.Leve, SemEnxugar: in.SemEnxugar}); err != nil {
				return "", err
			}
			e, err = s.academia.EstadoDoTreino(ctx, c.uid)
			if err != nil {
				return "", err
			}
			return emJSON(e)
		})

	ferramenta(s, "registrar_serie", EscopoRegistrar,
		"Registra uma série no treino em andamento, com a carga e as reps que o usuário disse. Se o exercício não estiver no "+
			"treino, ele entra no fim. Informe carga_kg (total) ou carga_por_lado_kg, nunca os dois.",
		func(ctx context.Context, c chamador, in entradaSerie) (string, error) {
			carga, err := cargaTotal(in.CargaKg, in.CargaPorLadoKg)
			if err != nil {
				return "", err
			}
			nome, err := s.academia.RegistrarPorNome(ctx, c.uid, in.Exercicio, academia.ValoresPorNome{CargaKg: carga, Reps: in.Reps, RIR: in.RIR, Aquecimento: in.Aquecimento})
			if err != nil {
				return "", err
			}
			e, err := s.academia.EstadoDoTreino(ctx, c.uid)
			if err != nil {
				return "", err
			}
			// Devolve as séries de hoje do exercício, para o Claude confirmar com o usuário.
			var series any
			if e.Sessao != nil {
				for _, it := range e.Sessao.Exercicios {
					if it.Exercicio.Nome == nome {
						series = it.Series
					}
				}
			}
			return emJSON(map[string]any{"registrado_em": nome, "series_de_hoje": series})
		})
	ferramenta(s, "listar_exercicios", EscopoLer,
		"Lista o catálogo de exercícios do usuário (nome, grupo muscular, equipamento, por_lado). Use para achar o nome "+
			"certo antes de registrar quando o usuário fala de um jeito diferente do catálogo.",
		func(ctx context.Context, c chamador, _ semEntrada) (string, error) {
			lista, err := s.academia.Exercicios(ctx, c.uid)
			if err != nil {
				return "", err
			}
			return emJSON(map[string]any{"exercicios": lista})
		})

	ferramenta(s, "registrar_treino_feito", EscopoRegistrar,
		"Registra de uma vez um treino que o usuário já fez e conta depois (\"agachamento 4x10 com 60 kg, leg press 3x10 com 180\"). "+
			"O treino entra já concluído, com recordes e XP no dia informado. Grave só o que o usuário disse: série sem carga "+
			"anotada vai sem carga_kg; série sem carga e sem repetições não entra, e você avisa. \"O mesmo\" repete o esquema "+
			"do exercício anterior só se isso ficar claro; na dúvida, pergunte. Antes de chamar, mostre ao usuário a lista "+
			"série por série que vai gravar e peça confirmação. Não serve para o treino em andamento: aí use registrar_serie. Também serve para exercícios avulsos feitos "+
			"fora do treino do dia (\"fiz 3x20 de abdominal de manhã\"): sem treino, com os exercícios e a data; o treino "+
			"que já existe naquele dia não muda. Exercício de força (abdominal, flexão) vai aqui, com séries e repetições; "+
			"registrar_cardio é só para atividade medida em tempo.",
		func(ctx context.Context, c chamador, in entradaTreinoFeito) (string, error) {
			p := academia.TreinoFeitoPedido{Data: in.Data}
			if in.Notas != "" {
				p.Notas = &in.Notas
			}
			if in.Treino != "" {
				id, err := s.idDoTreino(ctx, c, in.Treino)
				if err != nil {
					return "", err
				}
				p.TreinoID = &id
			}
			var nomes []string
			var err error
			p.Exercicios, nomes, err = s.exerciciosFeitos(ctx, c, in.Exercicios)
			if err != nil {
				return "", err
			}
			feito, err := s.academia.RegistrarTreinoFeito(ctx, c.uid, p, time.Now())
			if err != nil {
				return "", err
			}
			return emJSON(map[string]any{"registrado": feito, "exercicios": nomes})
		})

	ferramenta(s, "corrigir_treino", EscopoRegistrar,
		"Corrige um treino já concluído (\"na quarta o supino foi 30 kg, não 28\"): troca o treino inteiro pelo que você "+
			"mandar, então mande todos os exercícios e séries como devem ficar, não só o que mudou. Pegue o sessao_id e o "+
			"conteúdo atual com a ferramenta historico. Exercício que sai do pedido sai do treino. Data vazia mantém o dia. "+
			"O XP do treino não muda. Grave só o que o usuário disse; antes de chamar, mostre série por série como o treino "+
			"vai ficar e peça confirmação. Não serve para o treino em andamento.",
		func(ctx context.Context, c chamador, in entradaCorrigirTreino) (string, error) {
			p := academia.TreinoFeitoPedido{Data: in.Data}
			if in.Notas != "" {
				p.Notas = &in.Notas
			}
			if in.Treino != "" {
				id, err := s.idDoTreino(ctx, c, in.Treino)
				if err != nil {
					return "", err
				}
				p.TreinoID = &id
			}
			var nomes []string
			var err error
			p.Exercicios, nomes, err = s.exerciciosFeitos(ctx, c, in.Exercicios)
			if err != nil {
				return "", err
			}
			editado, err := s.academia.EditarTreino(ctx, c.uid, in.SessaoID, p, time.Now())
			if err != nil {
				return "", err
			}
			return emJSON(map[string]any{"corrigido": editado, "exercicios": nomes})
		})

	ferramenta(s, "registrar_cardio", EscopoRegistrar,
		"Registra uma atividade medida em tempo, fora do treino do plano: cardio (\"domingo fiz 1h de bicicleta\") "+
			"ou outra (\"40 min de futebol\"), com tipo, minutos e dia. Exercício de força com séries e repetições "+
			"(abdominal, flexão) não vai aqui: use registrar_treino_feito sem treino. Pode ser num dia "+
			"que já tem treino: a atividade entra junto. Num dia sem musculação, a agenda mostra atividade (descanso "+
			"ativo), não falta. A primeira atividade de cada dia rende um XP pequeno (volta em \"creditos\"); o esporte e o esforço mudam a recomendação dos dias seguintes. \"kcal\" é estimativa, só com peso registrado. Passe o dia como o usuário disse (\"domingo\", \"ontem\") e confirme com ele a data que "+
			"voltar. Não invente duração: sem ela, pergunte.",
		func(ctx context.Context, c chamador, in entradaCardio) (string, error) {
			agora := time.Now()
			dia, err := academia.DiaDito(in.Dia, agora, s.academia.Fuso())
			if err != nil {
				return "", err
			}
			p := academia.CardioPedido{Data: dia, Tipo: in.Tipo, Minutos: in.Minutos, Esforco: &in.Esforco}
			if in.Notas != "" {
				p.Notas = &in.Notas
			}
			feito, err := s.academia.RegistrarCardio(ctx, c.uid, p, agora)
			if err != nil {
				return "", err
			}
			d, _ := time.Parse("2006-01-02", feito.Data)
			return emJSON(map[string]any{"registrado": feito, "dia_da_semana": diaDaSemana[d.Weekday()]})
		})
}

// idDoTreino acha o treino do plano ativo pelo nome dito.
func (s *Servidor) idDoTreino(ctx context.Context, c chamador, nome string) (int64, error) {
	e, err := s.academia.EstadoDoTreino(ctx, c.uid)
	if err != nil {
		return 0, err
	}
	t, err := treinoPorNome(e, nome)
	return t.ID, err
}

// exerciciosFeitos traduz os exercícios ditos por nome para o pedido do domínio.
func (s *Servidor) exerciciosFeitos(ctx context.Context, c chamador, lista []entradaExercicioFeito) ([]academia.ExercicioFeitoPedido, []string, error) {
	pedidos := make([]academia.ExercicioFeitoPedido, 0, len(lista))
	nomes := make([]string, 0, len(lista))
	for _, ex := range lista {
		achado, err := s.academia.ExercicioPorNome(ctx, c.uid, ex.Exercicio)
		if err != nil {
			return nil, nil, err
		}
		item := academia.ExercicioFeitoPedido{ExercicioID: achado.ID}
		for _, se := range ex.Series {
			carga, err := cargaTotal(se.CargaKg, se.CargaPorLadoKg)
			if err != nil {
				return nil, nil, err
			}
			item.Series = append(item.Series, academia.SerieFeitaPedido{CargaKg: carga, Reps: se.Reps, RIR: se.RIR, Aquecimento: se.Aquecimento})
		}
		pedidos = append(pedidos, item)
		nomes = append(nomes, achado.Nome)
	}
	return pedidos, nomes, nil
}

var diaDaSemana = [...]string{"domingo", "segunda", "terça", "quarta", "quinta", "sexta", "sábado"}

func emJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	return string(b), err
}
