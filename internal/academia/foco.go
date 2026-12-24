package academia

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Foco do treino: o grupo com mais séries e o exercício principal, que é o primeiro desse grupo
// na ordem do plano. Push A e Push B treinam peito, mas só o A é o dia do supino: olhar apenas o
// grupo fazia o supino sumir por semanas enquanto o peito parecia em dia.

const (
	pesoFoco = 0.25 // dias de bônus por dia sem o principal: no máximo 3,5, menos que a recuperação
	// diasFocoParado: a partir daqui o exercício principal parado aparece no motivo.
	diasFocoParado = 7
)

type exercicioDoPlano struct {
	id    int64
	nome  string
	grupo string
}

// principal devolve o exercício principal do treino; false sem exercícios.
func principal(c candidato) (exercicioDoPlano, bool) {
	var melhor exercicioDoPlano
	achou := false
	for _, e := range c.exercicios {
		if !achou || c.grupos[e.grupo] > c.grupos[melhor.grupo] {
			melhor, achou = e, true
		}
	}
	return melhor, achou
}

// diasSemPrincipal conta os dias desde o último principal. Exercício que nunca foi feito (o plano
// mudou) vale a última vez do treino, para não parecer parado há semanas.
func diasSemPrincipal(f fatos, c candidato, p exercicioDoPlano) int {
	if d, ok := f.ultimoExercicio[p.id]; ok {
		return diasEntre(d, f.hoje)
	}
	return diasDesdeTreino(f, c.treino.ID)
}

func bonusDoFoco(f fatos, c candidato) float64 {
	p, ok := principal(c)
	if !ok || emPausa(f, p.grupo) {
		return 0
	}
	return pesoFoco * float64(min(diasSemPrincipal(f, c, p), diasMaximos))
}

// fraseDoFoco explica a escolha quando só o grupo não explica; vazia nos outros casos.
//   - outro treino está com o principal parado há mais tempo, mas o músculo dele descansou menos:
//     diz quando foi cada um, que é a dúvida de quem lê;
//   - o principal deste treino está parado, embora o músculo tenha sido treinado há menos tempo.
func fraseDoFoco(f fatos, c candidato) string {
	p, ok := principal(c)
	if !ok || emPausa(f, p.grupo) {
		return ""
	}
	sem, grupo := diasSemPrincipal(f, c, p), diasDesdeGrupo(f, p.grupo)
	ultima, treinado := f.ultimoGrupo[p.grupo]

	rival, maior := "", max(sem, diasFocoParado-1)
	for _, o := range f.candidatos {
		op, ok := principal(o)
		if !ok || emPausa(f, op.grupo) || parecidos(o, c) {
			continue
		}
		if d := diasSemPrincipal(f, o, op); d != math.MaxInt32 && d > maior && diasDesdeGrupo(f, op.grupo) < grupo {
			rival, maior = op.grupo, d
		}
	}
	if rival != "" && treinado {
		return fmt.Sprintf("Você treinou %s %s e %s %s.", strings.ToLower(p.grupo), diaDaSemana(f, ultima),
			strings.ToLower(rival), diaDaSemana(f, f.ultimoGrupo[rival]))
	}

	if _, feito := f.ultimoExercicio[p.id]; feito && sem >= diasFocoParado && grupo < sem {
		if !f.lendo.IsZero() {
			return fmt.Sprintf("Até lá, %d dias sem %s.", sem, minusculaInicial(p.nome))
		}
		return fmt.Sprintf("Faz %d dias que você não faz %s.", sem, minusculaInicial(p.nome))
	}
	return ""
}

// diaDaSemana diz o dia do ponto de vista de quem lê: "ontem", "na segunda", "há 9 dias".
func diaDaSemana(f fatos, dia time.Time) string {
	lendo := f.lendo
	if lendo.IsZero() {
		lendo = f.hoje
	}
	switch n := diasEntre(dia, lendo); {
	case n <= 0:
		return "hoje"
	case n == 1:
		return "ontem"
	case n >= 7:
		return fmt.Sprintf("há %d dias", n)
	}
	return [...]string{"no domingo", "na segunda", "na terça", "na quarta", "na quinta", "na sexta", "no sábado"}[dia.Weekday()]
}

// minusculaInicial muda só a primeira letra: "agachamento no Smith" mantém o nome próprio.
func minusculaInicial(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToLower(r)) + s[n:]
}
