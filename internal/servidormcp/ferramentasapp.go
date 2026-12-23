package servidormcp

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/JoaoMendes1/nexus-os/internal/academia"
)

// Ferramentas que levam para a conversa o resto do que o app faz: ver e editar o plano,
// cadastrar exercício, fechar ou descartar o treino ao vivo, corrigir e apagar série, trocar
// exercício, marcar descanso, apagar cardio, ver o XP e mudar a meta da semana. Todas chamam
// as mesmas regras de domínio que a API do app.

type entradaItemPlano struct {
	Exercicio         string   `json:"exercicio" jsonschema:"nome do exercício no catálogo (veja listar_exercicios); se não existir, cadastre antes com cadastrar_exercicio"`
	Series            *int32   `json:"series,omitempty" jsonschema:"número de séries; vazio mantém o que o treino já tinha (obrigatório para exercício novo no treino)"`
	RepsMin           *int32   `json:"reps_min,omitempty" jsonschema:"repetições mínimas da faixa; vazio mantém (obrigatório para exercício novo, junto ou não com reps_max)"`
	RepsMax           *int32   `json:"reps_max,omitempty" jsonschema:"repetições máximas da faixa; vazio mantém, ou fica igual a reps_min em exercício novo"`
	CargaKg           *float64 `json:"carga_kg,omitempty" jsonschema:"carga alvo total em kg; vazio mantém"`
	CargaPorLadoKg    *float64 `json:"carga_por_lado_kg,omitempty" jsonschema:"carga alvo de um lado em kg; o total é o dobro"`
	SemCarga          bool     `json:"sem_carga,omitempty" jsonschema:"true tira a carga alvo"`
	DescansoS         *int32   `json:"descanso_s,omitempty" jsonschema:"descanso entre séries em segundos (10 a 900); vazio mantém"`
	Notas             *string  `json:"notas,omitempty" jsonschema:"observação do plano para o exercício (ex.: pés altos na plataforma); vazio mantém, texto vazio apaga"`
	SugerirProgressao *bool    `json:"sugerir_progressao,omitempty" jsonschema:"se o app sugere subir carga; vazio mantém (padrão true em exercício novo)"`
}

type entradaEditarPlano struct {
	Treino     string             `json:"treino" jsonschema:"nome do treino do plano ativo (ex.: Legs B)"`
	Exercicios []entradaItemPlano `json:"exercicios" jsonschema:"o treino inteiro como deve ficar, na ordem; exercício que não vier sai do treino"`
}

type entradaCadastrarExercicio struct {
	Nome         string   `json:"nome" jsonschema:"nome do exercício como o usuário quer ver no app (ex.: Agachamento no Smith)"`
	Grupo        string   `json:"grupo,omitempty" jsonschema:"grupo muscular, de preferência um que já exista no catálogo (veja listar_exercicios)"`
	Equipamento  string   `json:"equipamento,omitempty" jsonschema:"barra, halter, máquina, polia, smith, peso do corpo..."`
	PorLado      bool     `json:"por_lado,omitempty" jsonschema:"true para halteres ou aparelho em que a carga se anota por lado"`
	PesoCorporal bool     `json:"peso_corporal,omitempty" jsonschema:"true quando não há carga em kg (barra fixa, flexão)"`
	PorTempo     bool     `json:"por_tempo,omitempty" jsonschema:"true quando se conta segundos em vez de repetições (prancha)"`
	IncrementoKg *float64 `json:"incremento_kg,omitempty" jsonschema:"menor salto de carga no aparelho, em kg (por lado se por_lado); vazio usa o padrão"`
}

type entradaConcluir struct {
	Notas string `json:"notas,omitempty" jsonschema:"observações do usuário sobre o treino, com as palavras dele"`
}

type entradaCorrigirSerie struct {
	Exercicio      string   `json:"exercicio" jsonschema:"exercício do treino em andamento"`
	Serie          int32    `json:"serie" jsonschema:"número da série (1 = a primeira)"`
	CargaKg        *float64 `json:"carga_kg,omitempty" jsonschema:"carga total certa em kg; vazio mantém"`
	CargaPorLadoKg *float64 `json:"carga_por_lado_kg,omitempty" jsonschema:"carga certa de um lado; o total é o dobro"`
	Reps           *int32   `json:"reps,omitempty" jsonschema:"repetições certas; vazio mantém"`
	RIR            *int32   `json:"rir,omitempty" jsonschema:"repetições em reserva; vazio mantém"`
}

type entradaTrocar struct {
	Exercicio string `json:"exercicio" jsonschema:"exercício do treino em andamento que sai"`
	Por       string `json:"por" jsonschema:"exercício que entra no lugar: um nome de trocas (treino_do_dia) ou outro do catálogo"`
}

type entradaPular struct {
	Exercicio string `json:"exercicio" jsonschema:"exercício do treino em andamento que o usuário vai pular"`
	Motivo    string `json:"motivo,omitempty" jsonschema:"o motivo, com as palavras do usuário (até 200 letras); obrigatório, menos para desfazer ou com sugestao"`
	Sugestao  bool   `json:"sugestao,omitempty" jsonschema:"true aceita a sugestão do app de tirar este exercício por excesso (o tirar em treino_do_dia); não precisa de motivo"`
	Desfazer  bool   `json:"desfazer,omitempty" jsonschema:"true volta o exercício para a lista do que falta"`
}

type entradaObservacao struct {
	Exercicio  string `json:"exercicio" jsonschema:"exercício do treino em andamento"`
	Observacao string `json:"observacao" jsonschema:"a observação inteira, com as palavras do usuário (até 500 letras); substitui a que já existia, e vazia apaga"`
}

type entradaJuntar struct {
	Sai  string `json:"sai" jsonschema:"nome exato do exercício que deixa de existir (veja listar_exercicios)"`
	Fica string `json:"fica" jsonschema:"nome exato do exercício que continua e recebe o histórico do outro"`
}

type entradaDescanso struct {
	Dia    string `json:"dia,omitempty" jsonschema:"AAAA-MM-DD, hoje, amanhã, ontem ou nome do dia da semana (o mais recente); vazio é hoje"`
	Motivo string `json:"motivo,omitempty" jsonschema:"motivo curto, se o usuário disser (até 80 letras)"`
}

type entradaApagarCardio struct {
	CardioID int64 `json:"cardio_id" jsonschema:"o id do cardio, como vem na ferramenta historico"`
}

type entradaMeta struct {
	Dias int `json:"dias" jsonschema:"dias de treino por semana, de 1 a 7"`
}

// itemNoPlano é um exercício do treino do plano, com o nome, para mostrar o antes e o depois.
type itemNoPlano struct {
	Exercicio         string   `json:"exercicio"`
	Series            int32    `json:"series"`
	RepsMin           int32    `json:"reps_min"`
	RepsMax           int32    `json:"reps_max"`
	CargaKg           *float64 `json:"carga_kg"`
	PorLado           bool     `json:"por_lado"`
	DescansoS         *int32   `json:"descanso_s"`
	SugerirProgressao bool     `json:"sugerir_progressao"`
	Notas             *string  `json:"notas"`
}

func resumirItens(itens []academia.ItemDoPlano) []itemNoPlano {
	r := make([]itemNoPlano, 0, len(itens))
	for _, it := range itens {
		r = append(r, itemNoPlano{
			Exercicio: it.Exercicio.Nome, Series: it.Series, RepsMin: it.RepsMin, RepsMax: it.RepsMax,
			CargaKg: it.CargaKg, PorLado: it.Exercicio.PorLado, DescansoS: it.DescansoS,
			SugerirProgressao: it.SugerirProgressao, Notas: it.Notas,
		})
	}
	return r
}

// treinoDoPlanoAtivo acha o treino pelo nome, com os exercícios que ele tem hoje.
func (s *Servidor) treinoDoPlanoAtivo(ctx context.Context, c chamador, nome string) (academia.TreinoComExercicios, error) {
	planos, err := s.academia.Planos(ctx, c.uid)
	if err != nil {
		return academia.TreinoComExercicios{}, err
	}
	for _, p := range planos {
		if !p.Ativo {
			continue
		}
		nomes := make([]string, 0, len(p.Treinos))
		for _, t := range p.Treinos {
			nomes = append(nomes, t.Nome)
		}
		if escolhido, ok := academia.EscolherPorNome(nomes, nome); ok {
			for _, t := range p.Treinos {
				if t.Nome == escolhido {
					return t, nil
				}
			}
		}
		return academia.TreinoComExercicios{}, &academia.Erro{Status: http.StatusNotFound, Mensagem: fmt.Sprintf("nenhum treino do plano chamado %q; os treinos são: %v", nome, nomes)}
	}
	return academia.TreinoComExercicios{}, &academia.Erro{Status: http.StatusNotFound, Mensagem: "não há plano ativo"}
}

// itemPedido monta o item como deve ficar: parte do que o treino já tinha e troca só o que veio.
func itemPedido(in entradaItemPlano, ex academia.Exercicio, atual *academia.ItemDoPlano) (academia.ItemPlanoPedido, error) {
	p := academia.ItemPlanoPedido{ExercicioID: ex.ID, SugerirProgressao: true}
	if atual != nil {
		p = academia.ItemPlanoPedido{
			ExercicioID: ex.ID, Series: atual.Series, RepsMin: atual.RepsMin, RepsMax: atual.RepsMax,
			CargaKg: atual.CargaKg, DescansoS: atual.DescansoS, SugerirProgressao: atual.SugerirProgressao, Notas: atual.Notas,
		}
	} else {
		if in.Series == nil || (in.RepsMin == nil && in.RepsMax == nil) {
			return p, &academia.Erro{Status: http.StatusBadRequest, Mensagem: fmt.Sprintf("%s é novo neste treino: informe séries e repetições (pergunte ao usuário se ele não disse)", ex.Nome)}
		}
		switch {
		case in.RepsMin == nil:
			in.RepsMin = in.RepsMax
		case in.RepsMax == nil:
			in.RepsMax = in.RepsMin
		}
	}
	if in.Series != nil {
		p.Series = *in.Series
	}
	if in.RepsMin != nil {
		p.RepsMin = *in.RepsMin
	}
	if in.RepsMax != nil {
		p.RepsMax = *in.RepsMax
	}
	carga, err := cargaTotal(in.CargaKg, in.CargaPorLadoKg)
	if err != nil {
		return p, err
	}
	if in.SemCarga {
		if carga != nil {
			return p, &academia.Erro{Status: http.StatusBadRequest, Mensagem: "sem_carga com carga informada: escolha um dos dois"}
		}
		p.CargaKg = nil
	} else if carga != nil {
		p.CargaKg = carga
	}
	if in.DescansoS != nil {
		p.DescansoS = in.DescansoS
	}
	if in.Notas != nil {
		if strings.TrimSpace(*in.Notas) == "" {
			p.Notas = nil
		} else {
			p.Notas = in.Notas
		}
	}
	if in.SugerirProgressao != nil {
		p.SugerirProgressao = *in.SugerirProgressao
	}
	return p, nil
}

// exercicioDoTreinoAberto acha, no treino em andamento, o exercício pelo nome dito.
func exercicioDoTreinoAberto(e academia.Estado, nome string) (academia.ExercicioDaSessao, error) {
	if e.Sessao == nil {
		return academia.ExercicioDaSessao{}, &academia.Erro{Status: http.StatusNotFound, Mensagem: "nenhum treino em andamento"}
	}
	nomes := make([]string, 0, len(e.Sessao.Exercicios))
	for _, it := range e.Sessao.Exercicios {
		nomes = append(nomes, it.Exercicio.Nome)
	}
	if escolhido, ok := academia.EscolherPorNome(nomes, nome); ok {
		for _, it := range e.Sessao.Exercicios {
			if it.Exercicio.Nome == escolhido {
				return it, nil
			}
		}
	}
	return academia.ExercicioDaSessao{}, &academia.Erro{Status: http.StatusNotFound, Mensagem: fmt.Sprintf("nenhum exercício chamado %q no treino em andamento; o treino tem: %v", nome, nomes)}
}

type entradaResposta struct {
	Motivo string `json:"motivo" jsonschema:"descanso (foi folga), sem_tempo, cansaco (ou doença), dor, compromisso (viagem, evento) ou sem_vontade"`
	Grupo  string `json:"grupo,omitempty" jsonschema:"só com motivo dor: o grupo muscular (ex.: Ombros) ou a região (Joelho, Quadril, Tornozelo, Lombar, Ombro, Cotovelo, Punho, Pescoço)"`
	Tipo   string `json:"tipo,omitempty" jsonschema:"só com motivo dor: dor, dor_muscular, lesao_leve ou lesao; vazio é dor"`
	Alerta bool   `json:"alerta,omitempty" jsonschema:"só com motivo dor: há sinal de alerta (veja pausar_grupo)"`
	Dias   int    `json:"dias,omitempty" jsonschema:"só com motivo dor: quantos dias pausar, contando hoje; vazio usa o padrão do tipo"`
}

type entradaPausa struct {
	Grupo   string `json:"grupo" jsonschema:"grupo muscular do catálogo (ex.: Ombros) ou região (Joelho, Quadril, Tornozelo, Lombar, Ombro, Cotovelo, Punho, Pescoço)"`
	Tipo    string `json:"tipo,omitempty" jsonschema:"dor_muscular (dor de treino, 2 dias), dor (7), lesao_leve (7, e mais 7 voltando aos poucos) ou lesao (14, e mais 14 voltando); vazio é dor"`
	Alerta  bool   `json:"alerta,omitempty" jsonschema:"true se houver sinal de alerta: dor muito forte ou piorando, inchaço grande, estalo na hora, deformação, dormência ou formigamento, perda de força, ou não conseguir apoiar o peso"`
	Dias    int    `json:"dias,omitempty" jsonschema:"quantos dias pausar, contando hoje (1 a 60); vazio usa o padrão do tipo"`
	Retomar bool   `json:"retomar,omitempty" jsonschema:"true acaba com a pausa antes da hora; lesão passa antes pela volta aos poucos"`
}

type entradaComoEstou struct {
	Sono       int `json:"sono" jsonschema:"1 dormiu mal, 2 normal, 3 dormiu bem"`
	Disposicao int `json:"disposicao" jsonschema:"1 baixa, 2 normal, 3 alta"`
}

type entradaSemana struct {
	Dias int `json:"dias" jsonschema:"treinos nesta semana, contando os já feitos (1 a 7); 0 volta ao plano e à meta de sempre"`
}

type entradaMarcarEsporte struct {
	Tipo        string `json:"tipo,omitempty" jsonschema:"futebol, futevolei, volei, volei_praia, corrida, corrida_praia, bicicleta, caminhada, natacao, basquete, tenis, beach_tennis, luta, eliptico ou remo"`
	Data        string `json:"data,omitempty" jsonschema:"o dia, AAAA-MM-DD, para um jogo só; não use junto com dia_da_semana"`
	DiaDaSemana int    `json:"dia_da_semana,omitempty" jsonschema:"1 (segunda) a 7 (domingo), para o que se repete toda semana"`
	Minutos     int    `json:"minutos,omitempty" jsonschema:"duração prevista"`
	Esforco     string `json:"esforco,omitempty" jsonschema:"leve, medio ou forte; vazio se o usuário não disse"`
	Desmarcar   int64  `json:"desmarcar,omitempty" jsonschema:"id de um esporte marcado (\"marcadas\" do treinador) para tirar; os outros campos são ignorados"`
}

func (s *Servidor) registrarFerramentasDoApp() {
	ferramenta(s, "responder_treinador", EscopoRegistrar,
		"Grava por que o usuário não treinou nos dias que o treinador perguntou (\"perguntar\" em treino_do_dia). Descanso tira "+
			"os dias das faltas; dor põe o grupo em pausa, e os exercícios dele saem dos próximos treinos.",
		func(ctx context.Context, c chamador, in entradaResposta) (string, error) {
			t, err := s.academia.ResponderFalta(ctx, c.uid, academia.RespostaDaFalta{
				Motivo: in.Motivo, Dor: academia.Dor{Onde: in.Grupo, Tipo: in.Tipo, Dias: in.Dias, Alerta: in.Alerta},
			}, time.Now())
			if err != nil {
				return "", err
			}
			return emJSON(t)
		})

	ferramenta(s, "pausar_grupo", EscopoRegistrar,
		"Tira dos treinos, por alguns dias, o que usa um grupo muscular ou uma região com dor ou lesão, ou o traz de volta "+
			"(retomar). O resto do treino continua e o plano não muda. Não dê diagnóstico: pergunte pelos sinais de alerta e, se "+
			"houver algum, diga para procurar atendimento antes de voltar.",
		func(ctx context.Context, c chamador, in entradaPausa) (string, error) {
			var t academia.Treinador
			var err error
			if in.Retomar {
				t, err = s.academia.RetomarGrupo(ctx, c.uid, in.Grupo, time.Now())
			} else {
				t, err = s.academia.PausarGrupo(ctx, c.uid, academia.Dor{Onde: in.Grupo, Tipo: in.Tipo, Dias: in.Dias, Alerta: in.Alerta}, time.Now())
			}
			if err != nil {
				return "", err
			}
			return emJSON(t)
		})

	ferramenta(s, "como_estou", EscopoRegistrar,
		"Grava como o usuário acordou hoje (sono e disposição) e devolve o que o treinador recomenda: treino normal, leve ou "+
			"descanso, com o porquê. Só com o que ele disse.",
		func(ctx context.Context, c chamador, in entradaComoEstou) (string, error) {
			t, err := s.academia.SalvarCheckin(ctx, c.uid, academia.Checkin{Sono: in.Sono, Disposicao: in.Disposicao}, time.Now())
			if err != nil {
				return "", err
			}
			return emJSON(t)
		})

	ferramenta(s, "adaptar_semana", EscopoRegistrar,
		"Diz quantos treinos o usuário quer fazer nesta semana (ex.: 3, numa semana corrida). Com 4 ou menos, e menos do que o "+
			"plano tem, o app monta treinos com os exercícios do próprio plano para nenhum músculo ficar de fora. Vale só até "+
			"domingo: o plano e a meta de sempre não mudam. A \"sugestao\" em treinador.semana diz quando vale a pena oferecer.",
		func(ctx context.Context, c chamador, in entradaSemana) (string, error) {
			t, err := s.academia.AdaptarSemana(ctx, c.uid, in.Dias, time.Now())
			if err != nil {
				return "", err
			}
			return emJSON(t)
		})

	ferramenta(s, "marcar_esporte", EscopoRegistrar,
		"Marca um esporte que ainda vai acontecer (um jogo no sábado, ou futebol toda quarta), para os treinos em volta pouparem "+
			"os músculos dele, ou desmarca. O que já aconteceu vai em registrar_cardio.",
		func(ctx context.Context, c chamador, in entradaMarcarEsporte) (string, error) {
			var t academia.Treinador
			var err error
			if in.Desmarcar != 0 {
				t, err = s.academia.ApagarAtividadePlanejada(ctx, c.uid, in.Desmarcar, time.Now())
			} else {
				t, err = s.academia.PlanejarAtividade(ctx, c.uid, academia.PlanoDeAtividade{
					Data: in.Data, DiaDaSemana: in.DiaDaSemana, Tipo: in.Tipo, Minutos: in.Minutos, Esforco: &in.Esforco,
				}, time.Now())
			}
			if err != nil {
				return "", err
			}
			return emJSON(t)
		})

	ferramenta(s, "ver_plano", EscopoLer,
		"Mostra os planos de treino do usuário, como a tela Plano do app: cada treino (Push A, Legs B...) com os "+
			"exercícios na ordem, séries, faixa de repetições, carga alvo (total em kg), descanso, notas e se o app sugere "+
			"subir carga. Use antes de editar_treino_do_plano.",
		func(ctx context.Context, c chamador, _ semEntrada) (string, error) {
			planos, err := s.academia.Planos(ctx, c.uid)
			if err != nil {
				return "", err
			}
			return emJSON(map[string]any{"planos": planos})
		})

	ferramenta(s, "editar_treino_do_plano", EscopoRegistrar,
		"Edita um treino do plano ativo (\"no Legs B, tira o stiff e põe agachamento no Smith 3x10\"): adicionar, tirar, "+
			"trocar e reordenar exercícios, mudar séries, repetições, carga alvo, descanso e notas. Mande o treino inteiro "+
			"como deve ficar, na ordem; o que não vier sai. Para um exercício que já estava, campo vazio mantém o valor de "+
			"hoje; exercício novo no treino precisa de séries e repetições ditas pelo usuário. Exercício fora do catálogo: "+
			"cadastre antes com cadastrar_exercicio. Variação de execução (pés altos, pegada) pode ir em notas em vez de "+
			"virar exercício novo; pergunte ao usuário se não estiver claro. Antes de chamar, mostre o antes e o depois "+
			"e peça confirmação. Muda só o plano: treinos já feitos e o treino em andamento não mudam.",
		func(ctx context.Context, c chamador, in entradaEditarPlano) (string, error) {
			treino, err := s.treinoDoPlanoAtivo(ctx, c, in.Treino)
			if err != nil {
				return "", err
			}
			atuais := map[int64]*academia.ItemDoPlano{}
			for i := range treino.Exercicios {
				atuais[treino.Exercicios[i].Exercicio.ID] = &treino.Exercicios[i]
			}
			itens := make([]academia.ItemPlanoPedido, 0, len(in.Exercicios))
			for _, e := range in.Exercicios {
				ex, err := s.academia.ExercicioPorNome(ctx, c.uid, e.Exercicio)
				if err != nil {
					return "", err
				}
				item, err := itemPedido(e, ex, atuais[ex.ID])
				if err != nil {
					return "", err
				}
				itens = append(itens, item)
			}
			if err := s.academia.DefinirExerciciosDoTreino(ctx, c.uid, treino.ID, itens); err != nil {
				return "", err
			}
			depois, err := s.treinoDoPlanoAtivo(ctx, c, treino.Nome)
			if err != nil {
				return "", err
			}
			return emJSON(map[string]any{"treino": treino.Nome, "antes": resumirItens(treino.Exercicios), "agora": resumirItens(depois.Exercicios)})
		})

	ferramenta(s, "cadastrar_exercicio", EscopoRegistrar,
		"Cadastra um exercício novo no catálogo (\"Agachamento no Smith\"). Antes, confira com listar_exercicios que ele "+
			"não existe com outro nome; se existir um parecido, pergunte ao usuário se é o mesmo. Mostre nome, grupo e "+
			"equipamento e peça confirmação antes de chamar. Depois dá para pôr no plano (editar_treino_do_plano) ou "+
			"registrar séries com ele.",
		func(ctx context.Context, c chamador, in entradaCadastrarExercicio) (string, error) {
			p := academia.ExercicioPedido{Nome: in.Nome, PorLado: in.PorLado, IncrementoKg: in.IncrementoKg}
			if g := strings.TrimSpace(in.Grupo); g != "" {
				p.Grupo = &g
			}
			if eq := strings.TrimSpace(in.Equipamento); eq != "" {
				p.Equipamento = &eq
			}
			if in.PesoCorporal {
				p.UnidadeCarga = "peso_corporal"
			}
			if in.PorTempo {
				p.UnidadeReps = "segundos"
			}
			ex, err := s.academia.CriarExercicio(ctx, c.uid, p)
			if err != nil {
				return "", err
			}
			return emJSON(map[string]any{"cadastrado": ex})
		})

	ferramenta(s, "concluir_treino", EscopoRegistrar,
		"Conclui o treino em andamento, como o botão Concluir do app: fecha o treino, procura recordes e credita o XP. "+
			"Confirme com o usuário antes: depois de concluído, só dá para mudar com corrigir_treino. Conte ao usuário "+
			"os recordes e o XP que voltarem.",
		func(ctx context.Context, c chamador, in entradaConcluir) (string, error) {
			sessao, err := s.academia.SessaoAbertaID(ctx, c.uid)
			if err != nil {
				return "", err
			}
			var notas *string
			if strings.TrimSpace(in.Notas) != "" {
				notas = &in.Notas
			}
			concl, err := s.academia.Concluir(ctx, c.uid, sessao, notas)
			if err != nil {
				return "", err
			}
			return emJSON(map[string]any{"concluido": true, "sessao_id": sessao, "recordes": concl.Recordes, "xp": concl.Creditos})
		})

	ferramenta(s, "descartar_treino", EscopoRegistrar,
		"Descarta o treino em andamento aberto por engano. Só funciona sem nenhuma série registrada; com séries, o "+
			"caminho é concluir_treino (ou apagar as séries antes, se o usuário pedir).",
		func(ctx context.Context, c chamador, _ semEntrada) (string, error) {
			sessao, err := s.academia.SessaoAbertaID(ctx, c.uid)
			if err != nil {
				return "", err
			}
			if err := s.academia.Descartar(ctx, c.uid, sessao); err != nil {
				return "", err
			}
			return emJSON(map[string]any{"descartado": true})
		})

	ferramenta(s, "corrigir_serie", EscopoRegistrar,
		"Corrige uma série do treino em andamento (\"a segunda do supino foi 9, não 10\"). Campo vazio mantém o valor "+
			"registrado. Para um treino já concluído, use corrigir_treino.",
		func(ctx context.Context, c chamador, in entradaCorrigirSerie) (string, error) {
			e, err := s.academia.EstadoDoTreino(ctx, c.uid)
			if err != nil {
				return "", err
			}
			it, err := exercicioDoTreinoAberto(e, in.Exercicio)
			if err != nil {
				return "", err
			}
			var alvo *academia.Serie
			for i := range it.Series {
				if it.Series[i].Numero == in.Serie {
					alvo = &it.Series[i]
				}
			}
			if alvo == nil {
				return "", &academia.Erro{Status: http.StatusNotFound, Mensagem: fmt.Sprintf("%s tem %d série(s) hoje; não existe a série %d", it.Exercicio.Nome, len(it.Series), in.Serie)}
			}
			carga, err := cargaTotal(in.CargaKg, in.CargaPorLadoKg)
			if err != nil {
				return "", err
			}
			if carga == nil {
				carga = alvo.CargaKg
			}
			reps, rir := alvo.Reps, alvo.RIR
			if in.Reps != nil {
				reps = in.Reps
			}
			if in.RIR != nil {
				rir = in.RIR
			}
			if err := s.academia.CorrigirSerie(ctx, c.uid, alvo.ID, carga, reps, rir); err != nil {
				return "", err
			}
			return s.seriesDeHoje(ctx, c, it.Exercicio.Nome)
		})

	ferramenta(s, "apagar_ultima_serie", EscopoRegistrar,
		"Apaga a última série de um exercício do treino em andamento (registrada duas vezes, série que não aconteceu). "+
			"Só a última; as outras se corrigem com corrigir_serie.",
		func(ctx context.Context, c chamador, in entradaExercicio) (string, error) {
			e, err := s.academia.EstadoDoTreino(ctx, c.uid)
			if err != nil {
				return "", err
			}
			it, err := exercicioDoTreinoAberto(e, in.Exercicio)
			if err != nil {
				return "", err
			}
			if len(it.Series) == 0 {
				return "", &academia.Erro{Status: http.StatusNotFound, Mensagem: it.Exercicio.Nome + " não tem série registrada hoje"}
			}
			if err := s.academia.ApagarSerie(ctx, c.uid, it.Series[len(it.Series)-1].ID); err != nil {
				return "", err
			}
			return s.seriesDeHoje(ctx, c, it.Exercicio.Nome)
		})

	ferramenta(s, "trocar_exercicio", EscopoRegistrar,
		"No treino em andamento, põe outro exercício no lugar de um que ainda não teve série (aparelho ocupado, dor). "+
			"Muda só o treino de hoje; para mudar o plano, use editar_treino_do_plano. Se o exercício já tem séries, "+
			"registre o substituto com registrar_serie, que o põe no fim. Prefira os substitutos de \"trocas\" no treino_do_dia, "+
			"já aprovados e com o motivo; o que ainda não estiver no catálogo é cadastrado sozinho.",
		func(ctx context.Context, c chamador, in entradaTrocar) (string, error) {
			e, err := s.academia.EstadoDoTreino(ctx, c.uid)
			if err != nil {
				return "", err
			}
			it, err := exercicioDoTreinoAberto(e, in.Exercicio)
			if err != nil {
				return "", err
			}
			novo, aprovado, err := s.academia.ExercicioAprovado(ctx, c.uid, in.Por)
			if err == nil && !aprovado {
				var ex academia.Exercicio
				ex, err = s.academia.ExercicioPorNome(ctx, c.uid, in.Por)
				novo = academia.Referencia{ID: ex.ID, Nome: ex.Nome}
			}
			if err != nil {
				return "", err
			}
			if err := s.academia.TrocarNoTreinoAberto(ctx, c.uid, e.Sessao.ID, it.ID, novo.ID); err != nil {
				return "", err
			}
			return emJSON(map[string]any{"saiu": it.Exercicio.Nome, "entrou": novo.Nome})
		})

	ferramenta(s, "pular_exercicio", EscopoRegistrar,
		"No treino em andamento, marca um exercício como pulado, com o motivo (\"a academia fecha em 10 minutos\", dor, "+
			"aparelho ocupado). O motivo aparece na agenda e no historico. Não apaga séries já feitas nem muda o plano. "+
			"Pergunte o motivo se o usuário não disser. Registrar uma série depois desfaz o pulo; desfazer=true também.",
		func(ctx context.Context, c chamador, in entradaPular) (string, error) {
			e, err := s.academia.EstadoDoTreino(ctx, c.uid)
			if err != nil {
				return "", err
			}
			it, err := exercicioDoTreinoAberto(e, in.Exercicio)
			if err != nil {
				return "", err
			}
			if in.Desfazer {
				if err := s.academia.DesfazerPulo(ctx, c.uid, e.Sessao.ID, it.ID); err != nil {
					return "", err
				}
				return emJSON(map[string]any{"exercicio": it.Exercicio.Nome, "pulado": false})
			}
			if in.Sugestao {
				if err := s.academia.DecidirExcesso(ctx, c.uid, e.Sessao.ID, it.ID, true); err != nil {
					return "", err
				}
				return emJSON(map[string]any{"exercicio": it.Exercicio.Nome, "tirado": true})
			}
			if err := s.academia.PularNoTreinoAberto(ctx, c.uid, e.Sessao.ID, it.ID, in.Motivo); err != nil {
				return "", err
			}
			return emJSON(map[string]any{"exercicio": it.Exercicio.Nome, "pulado": true, "motivo": strings.TrimSpace(in.Motivo), "series_que_ficam": len(it.Series)})
		})

	ferramenta(s, "anotar_observacao", EscopoRegistrar,
		"Anota uma observação num exercício do treino em andamento (dor, execução, regulagem, como foi). Ela volta como "+
			"lembrete na próxima vez do exercício e aparece na agenda e no historico. Substitui a observação que já houver: "+
			"veja a atual em treino_do_dia e mande o texto completo se for acrescentar. Para o treino inteiro, use as notas "+
			"de concluir_treino.",
		func(ctx context.Context, c chamador, in entradaObservacao) (string, error) {
			e, err := s.academia.EstadoDoTreino(ctx, c.uid)
			if err != nil {
				return "", err
			}
			it, err := exercicioDoTreinoAberto(e, in.Exercicio)
			if err != nil {
				return "", err
			}
			if err := s.academia.AnotarNoTreinoAberto(ctx, c.uid, e.Sessao.ID, it.ID, in.Observacao); err != nil {
				return "", err
			}
			return emJSON(map[string]any{"exercicio": it.Exercicio.Nome, "observacao": strings.TrimSpace(in.Observacao), "antes": it.Observacao})
		})

	ferramenta(s, "juntar_exercicios", EscopoRegistrar,
		"Junta dois cadastros do mesmo aparelho com nomes diferentes: tudo do que sai (séries, notas, plano, treino em "+
			"andamento) passa para o que fica, sem regravar nada, e o que sai deixa de existir. Não dá para desfazer. "+
			"Só use quando o usuário disser que é o mesmo aparelho; mostre qual nome fica e qual sai e peça confirmação "+
			"antes de chamar. Se por_lado_diferente vier true, avise que a carga passa a aparecer do jeito do que ficou.",
		func(ctx context.Context, c chamador, in entradaJuntar) (string, error) {
			sai, err := s.exercicioPeloNomeExato(ctx, c, in.Sai)
			if err != nil {
				return "", err
			}
			fica, err := s.exercicioPeloNomeExato(ctx, c, in.Fica)
			if err != nil {
				return "", err
			}
			r, err := s.academia.JuntarExercicios(ctx, c.uid, sai.ID, fica.ID)
			if err != nil {
				return "", err
			}
			return emJSON(map[string]any{"juntado": r})
		})

	ferramenta(s, "marcar_descanso", EscopoRegistrar,
		"Marca um dia como descanso na agenda (passado ou futuro), como o app faz. O dia aparece como descanso, não "+
			"como falta. Confirme com o usuário a data que voltar.",
		func(ctx context.Context, c chamador, in entradaDescanso) (string, error) {
			dia, err := s.diaDoDescanso(in.Dia)
			if err != nil {
				return "", err
			}
			var motivo *string
			if strings.TrimSpace(in.Motivo) != "" {
				motivo = &in.Motivo
			}
			if err := s.academia.MarcarDescanso(ctx, c.uid, dia, motivo); err != nil {
				return "", err
			}
			return emJSON(map[string]any{"descanso": dia})
		})

	ferramenta(s, "desmarcar_descanso", EscopoRegistrar,
		"Tira a marcação de descanso de um dia da agenda.",
		func(ctx context.Context, c chamador, in entradaDescanso) (string, error) {
			dia, err := s.diaDoDescanso(in.Dia)
			if err != nil {
				return "", err
			}
			if err := s.academia.DesmarcarDescanso(ctx, c.uid, dia); err != nil {
				return "", err
			}
			return emJSON(map[string]any{"desmarcado": dia})
		})

	ferramenta(s, "apagar_cardio", EscopoRegistrar,
		"Apaga um cardio registrado por engano. Pegue o cardio_id na ferramenta historico e confirme com o usuário "+
			"qual é (dia, tipo, minutos) antes de chamar.",
		func(ctx context.Context, c chamador, in entradaApagarCardio) (string, error) {
			if err := s.academia.ApagarCardio(ctx, c.uid, in.CardioID); err != nil {
				return "", err
			}
			return emJSON(map[string]any{"apagado": in.CardioID})
		})

	ferramenta(s, "meu_xp", EscopoLer,
		"O lado de jogo do app: nível, patente, atributos, a semana (dias treinados contra a meta e as missões), a liga "+
			"e os últimos créditos de XP.",
		func(ctx context.Context, c chamador, _ semEntrada) (string, error) {
			r, err := s.xp.Resumo(ctx, c.uid, time.Now())
			if err != nil {
				return "", err
			}
			return emJSON(r)
		})

	ferramenta(s, "mudar_meta_semanal", EscopoRegistrar,
		"Muda a meta de dias de treino por semana (1 a 7), a partir desta semana, como em Ajustes do app. Confirme "+
			"o número com o usuário antes.",
		func(ctx context.Context, c chamador, in entradaMeta) (string, error) {
			if in.Dias < 1 || in.Dias > 7 {
				return "", &academia.Erro{Status: http.StatusBadRequest, Mensagem: "a meta precisa ficar entre 1 e 7 dias por semana"}
			}
			if err := s.xp.MudarMeta(ctx, c.uid, in.Dias, time.Now()); err != nil {
				return "", err
			}
			return emJSON(map[string]any{"meta_dias_por_semana": in.Dias})
		})
}

// exercicioPeloNomeExato não aceita nome parcial: a junção não se desfaz, então um nome que só
// combina em parte não pode escolher o exercício.
func (s *Servidor) exercicioPeloNomeExato(ctx context.Context, c chamador, nome string) (academia.Exercicio, error) {
	lista, err := s.academia.Exercicios(ctx, c.uid)
	if err != nil {
		return academia.Exercicio{}, err
	}
	for _, ex := range lista {
		if academia.MesmoNome(ex.Nome, nome) {
			return ex, nil
		}
	}
	return academia.Exercicio{}, &academia.Erro{Status: http.StatusNotFound, Mensagem: fmt.Sprintf("nenhum exercício com o nome exato %q; veja listar_exercicios", nome)}
}

// diaDoDescanso entende o dia dito; "amanhã" vale aqui, porque descanso se marca adiantado.
func (s *Servidor) diaDoDescanso(dito string) (string, error) {
	agora := time.Now()
	t := strings.ToLower(strings.TrimSpace(dito))
	if t == "amanhã" || t == "amanha" {
		hoje, err := academia.DiaDito("hoje", agora, s.academia.Fuso())
		if err != nil {
			return "", err
		}
		d, _ := time.Parse("2006-01-02", hoje)
		return d.AddDate(0, 0, 1).Format("2006-01-02"), nil
	}
	return academia.DiaDito(dito, agora, s.academia.Fuso())
}

// seriesDeHoje devolve as séries do exercício no treino em andamento, para o Claude confirmar.
func (s *Servidor) seriesDeHoje(ctx context.Context, c chamador, nome string) (string, error) {
	e, err := s.academia.EstadoDoTreino(ctx, c.uid)
	if err != nil {
		return "", err
	}
	var series any = []academia.Serie{}
	if e.Sessao != nil {
		for _, it := range e.Sessao.Exercicios {
			if it.Exercicio.Nome == nome {
				series = it.Series
			}
		}
	}
	return emJSON(map[string]any{"exercicio": nome, "series_de_hoje": series})
}
