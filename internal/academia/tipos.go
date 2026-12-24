package academia

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/xp"
)

// Tipos das respostas da API. Ponteiro nil vira null no JSON: "não informado", nunca zero.

type Exercicio struct {
	ID                  int64    `json:"id"`
	Nome                string   `json:"nome"`
	Grupo               *string  `json:"grupo"`
	MusculosSecundarios []string `json:"musculos_secundarios,omitempty"`
	Equipamento         *string  `json:"equipamento"`
	UnidadeCarga        string   `json:"unidade_carga"`
	UnidadeReps         string   `json:"unidade_reps"`
	IncrementoKg        *float64 `json:"incremento_kg"`
	PorLado             bool     `json:"por_lado"`
	VideoURL            *string  `json:"video_url,omitempty"`
	NotasSetup          *string  `json:"notas_setup,omitempty"`
	Instrucoes          *string  `json:"instrucoes,omitempty"`
	TemFoto             bool     `json:"tem_foto"`
}

type Serie struct {
	ID          int64    `json:"id"`
	Numero      int32    `json:"numero"`
	CargaKg     *float64 `json:"carga_kg"`
	Reps        *int32   `json:"reps"`
	RIR         *int32   `json:"rir"`
	Aquecimento bool     `json:"aquecimento"`
}

type SerieAnterior struct {
	Numero      int32    `json:"numero"`
	CargaKg     *float64 `json:"carga_kg"`
	Reps        *int32   `json:"reps"`
	RIR         *int32   `json:"rir"`
	Aquecimento bool     `json:"aquecimento,omitempty"`
}

type UltimaVez struct {
	Data   time.Time       `json:"data"`
	Series []SerieAnterior `json:"series"`
	// Importado diz se o treino veio da importação do histórico (antes do app).
	Importado bool `json:"importado"`
	// Notas do exercício naquele treino: explicam, por exemplo, uma carga que ficou sem
	// número porque o registro original era ambíguo.
	Notas *string `json:"notas"`
}

// Alvo é o que o plano pede para o exercício.
type Alvo struct {
	Series    int32    `json:"series"`
	RepsMin   int32    `json:"reps_min"`
	RepsMax   int32    `json:"reps_max"`
	CargaKg   *float64 `json:"carga_kg"`
	DescansoS *int32   `json:"descanso_s"`
	Notas     *string  `json:"notas"`
}

type Referencia struct {
	ID   int64  `json:"id"`
	Nome string `json:"nome"`
}

// MemoriaCurta é uma observação recente ligada ao exercício (dor, pegada, ajuste de banco).
type MemoriaCurta struct {
	ID     int64  `json:"id"`
	Tipo   string `json:"tipo"`
	Titulo string `json:"titulo"`
	Texto  string `json:"texto"`
	Data   string `json:"data"`
}

type ExercicioDaSessao struct {
	ID         int64       `json:"id"`
	Posicao    int32       `json:"posicao"`
	Exercicio  Exercicio   `json:"exercicio"`
	Substituiu *Referencia `json:"substituiu"`
	Alvo       *Alvo       `json:"alvo"`
	// Reposicao diz que o exercício veio de outro treino da semana, onde ficou faltando.
	Reposicao bool `json:"reposicao,omitempty"`
	// Leve: hoje tem menos séries que o plano, e a carga não sobe.
	Leve bool `json:"leve,omitempty"`
	// Pulado é o motivo de não fazer (ou de parar no meio); nil quando não foi pulado.
	Pulado *string `json:"pulado"`
	// Tirado: quem pulou foi o app, porque o músculo já tinha séries demais.
	Tirado bool `json:"tirado,omitempty"`
	// Tirar sugere deixar o exercício de fora: o músculo dele passou do ponto depois de começar.
	Tirar *Corte `json:"tirar,omitempty"`
	// Excesso avisa que o músculo passou do ponto, sem nada que valha tirar.
	Excesso *Excesso `json:"excesso,omitempty"`
	mantido bool
	// Observacao é o que foi anotado neste exercício hoje; as de outros dias vêm em Memorias.
	Observacao *string    `json:"observacao"`
	Series     []Serie    `json:"series"`
	UltimaVez  *UltimaVez `json:"ultima_vez"`
	// Parecido só vem quando o exercício ainda não tem peso no histórico e há outro próximo que
	// tem. É referência, não sugestão de carga.
	Parecido *Parecido `json:"parecido,omitempty"`
	// Trocas são os substitutos já aprovados; só enquanto o exercício não tem série.
	Trocas []Troca `json:"trocas,omitempty"`
	// Parado: não melhora há alguns treinos; diz o que tentar hoje.
	Parado *Plato `json:"parado,omitempty"`
	// Progressao é a sugestão da progressão dupla; null quando não se aplica.
	Progressao *Progressao `json:"progressao"`
	// Memorias traz observações recentes do exercício para alertar na hora da execução.
	Memorias []MemoriaCurta `json:"memorias,omitempty"`
}

type SessaoAtual struct {
	ID         int64               `json:"id"`
	IniciadaEm time.Time           `json:"iniciada_em"`
	Treino     *string             `json:"treino"`
	Exercicios []ExercicioDaSessao `json:"exercicios"`
}

type TreinoDoPlano struct {
	ID    int64  `json:"id"`
	Nome  string `json:"nome"`
	Plano string `json:"plano"`
}

// Estado é a resposta de toda rota do treino: o que a tela precisa para se desenhar. Cada
// mudança devolve o estado inteiro, então a tela nunca fica com meia informação.
type Estado struct {
	Sessao *SessaoAtual `json:"sessao"`
	// Proximo é o treino recomendado para hoje (nil sem plano ativo). Igual a
	// Recomendacao.Treino; fica para quem só precisa do nome.
	Proximo *TreinoDoPlano `json:"proximo"`
	// Recomendacao é o treino do dia com o porquê e os exercícios; só sem treino aberto.
	Recomendacao *Recomendacao `json:"recomendacao"`
	// Feito resume o treino de hoje; nil enquanto não houver um concluído. Com ele, a
	// Recomendacao é a do próximo dia de treino.
	Feito *TreinoDeHoje `json:"feito"`
	// Reposicao é o que ficou sem fazer nesta semana e o destino de cada exercício; só sem
	// treino aberto, e nil quando nada faltou.
	Reposicao *Reposicao `json:"reposicao"`
	// Semana são os treinos concluídos desde segunda-feira.
	Semana []TreinoDaSemana `json:"semana"`
	// Treinos são todos os do plano ativo, para escolher outro que não o sugerido.
	Treinos []TreinoDoPlano `json:"treinos"`
	// Concluido só vem na resposta de "concluir": o que o treino rendeu.
	Concluido *Conclusao `json:"concluido,omitempty"`
}

// Conclusao resume o treino que acabou de terminar: recordes e o XP creditado (vazio no
// segundo treino do dia, que não rende XP).
type Conclusao struct {
	Creditos []xp.Credito `json:"creditos"`
	Recordes []Recorde    `json:"recordes"`
}

func texto(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func decimal(f pgtype.Float8) *float64 {
	if !f.Valid {
		return nil
	}
	return &f.Float64
}

func inteiro(i pgtype.Int4) *int32 {
	if !i.Valid {
		return nil
	}
	return &i.Int32
}
