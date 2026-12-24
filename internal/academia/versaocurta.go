package academia

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Versão curta do treino e corte por grupo em pausa: as duas formas de o treino do dia se
// adaptar sem mexer no plano.

const (
	minutosCurta      = 35
	economiaMinima    = 15 // a versão curta só aparece se poupar ao menos isto
	segundosPorSerie  = 45
	descansoPadraoSeg = 90
)

// segundosDoItem estima o tempo de um exercício (a mesma conta de duracaoEstimada, na tela).
func segundosDoItem(it ItemDoDia) int {
	descanso := descansoPadraoSeg
	if it.Alvo.DescansoS != nil {
		descanso = int(*it.Alvo.DescansoS)
	}
	return int(it.Alvo.Series) * (segundosPorSerie + descanso)
}

// marcarVersaoCurta escolhe o que fazer com pouco tempo: primeiro um exercício de cada grupo,
// na ordem do plano (os principais vêm antes), depois o que ainda couber. Marca os escolhidos
// e devolve a duração em minutos, ou nil quando encurtar não vale a pena.
func marcarVersaoCurta(itens []ItemDoDia) *int {
	limite := minutosCurta * 60
	total, usado := 0, 0
	grupos := map[string]bool{}
	marcar := func(i int) bool {
		if itens[i].Tirar != nil {
			return false
		}
		custo := segundosDoItem(itens[i])
		// O primeiro entra sempre: um exercício longo sozinho ainda é o treino mais curto possível.
		if usado > 0 && usado+custo > limite {
			return false
		}
		itens[i].NaCurta = true
		usado += custo
		return true
	}
	for i, it := range itens {
		if it.Tirar == nil {
			total += segundosDoItem(it)
		}
		if g := grupoDoItem(it); !grupos[g] && marcar(i) {
			grupos[g] = true
		}
	}
	if total-usado < economiaMinima*60 {
		for i := range itens {
			itens[i].NaCurta = false
		}
		return nil
	}
	for i := range itens {
		if !itens[i].NaCurta {
			marcar(i)
		}
	}
	if total-usado < economiaMinima*60 {
		for i := range itens {
			itens[i].NaCurta = false
		}
		return nil
	}
	min := (usado + 30) / 60
	return &min
}

func grupoDoItem(it ItemDoDia) string {
	if it.Exercicio.Grupo == nil {
		return ""
	}
	return normalizar(*it.Exercicio.Grupo)
}

// cortarPausados tira os exercícios que usam um grupo ou uma região em pausa, como músculo
// principal ou secundário, e alivia os que estão na volta aos poucos. Se nada sobrasse, devolve o treino inteiro: quem escolheu assim mesmo decide.
func cortarPausados(f fatos, itens []ItemDoDia) (ficam []ItemDoDia, cortados []string) {
	ficam, cortados = []ItemDoDia{}, []string{}
	for _, it := range itens {
		grupo := ""
		if it.Exercicio.Grupo != nil {
			grupo = *it.Exercicio.Grupo
		}
		usaPausado := foraPorDor(f, it.Exercicio.Nome, grupo)
		for _, m := range it.Exercicio.MusculosSecundarios {
			usaPausado = usaPausado || emPausa(f, m)
		}
		if usaPausado {
			cortados = append(cortados, it.Exercicio.Nome)
			continue
		}
		if emVolta(f, it.Exercicio) {
			aliviar(&it)
		}
		it.SeriesLeves = seriesLeves(it.Alvo.Series)
		ficam = append(ficam, it)
	}
	if len(ficam) == 0 {
		return itens, []string{}
	}
	return ficam, cortados
}

// itensParaComecar são os exercícios que entram na sessão: os mesmos que a tela mostrou.
func (s *Servico) itensParaComecar(ctx context.Context, uid pgtype.UUID, treinoID int64, como ComoComecar) ([]ItemDoDia, error) {
	agora := time.Now()
	f, _, err := s.carregarFatos(ctx, uid, agora)
	if err != nil {
		return nil, err
	}
	itens, err := s.exerciciosDoTreino(ctx, uid, treinoID)
	if err != nil {
		return nil, err
	}
	itens, _ = cortarPausados(f, itens)
	if _, err := s.enxugarItens(ctx, uid, f, itens); err != nil {
		return nil, err
	}
	var repor *ItemDoDia
	if !como.Curto && !como.SemReposicao && !como.Leve {
		r, err := s.Repor(ctx, uid, agora)
		if err != nil {
			return nil, err
		}
		if repor, err = s.itemParaRepor(ctx, uid, r, treinoID, agora); err != nil {
			return nil, err
		}
		if repor != nil && !cabeRepor(itens, *repor) {
			repor = nil
		}
	}
	itens = versaoEscolhida(itens, como)
	if repor != nil {
		itens = encaixar(itens, *repor)
	}
	return itens, nil
}

// versaoEscolhida aplica a versão curta e a leve, juntas ou separadas, e a escolha sobre o que
// saiu por excesso: na leve não sobra excesso, então nada sai.
func versaoEscolhida(itens []ItemDoDia, como ComoComecar) []ItemDoDia {
	curta := como.Curto && marcarVersaoCurta(itens) != nil
	escolhidos := itens[:0:0]
	for _, it := range itens {
		if curta && !it.NaCurta && (it.Tirar == nil || como.Leve || como.SemEnxugar) {
			continue
		}
		if como.SemEnxugar && it.Tirar != nil {
			it.Tirar, it.mantido = nil, true
		}
		if como.Leve {
			it.Tirar = nil
		}
		if como.Leve && !it.SegurarCarga { // na volta de uma lesão, já está aliviado
			aliviar(&it)
		}
		escolhidos = append(escolhidos, it)
	}
	return escolhidos
}
