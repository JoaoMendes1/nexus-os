package academia

// Progressão dupla (regra de treino, não de XP).
// Primeiro sobem as reps dentro da faixa do plano; quando todas as séries chegam ao topo da
// faixa com a mesma carga, sobe a carga e as reps voltam ao começo da faixa.

type Progressao struct {
	// "subir": todas as séries chegaram ao topo da faixa; "manter": ainda não.
	Acao string `json:"acao"`
	// Carga de trabalho da última vez: a usada em mais séries.
	CargaAnteriorKg float64 `json:"carga_anterior_kg"`
	// Carga sugerida. Ao subir sem incremento cadastrado, fica null: o app não adivinha qual
	// é o próximo peso disponível na academia.
	CargaKg *float64 `json:"carga_kg"`
	// Reps a buscar: o começo da faixa ao subir, o topo ao manter.
	RepsAlvo int32 `json:"reps_alvo"`
}

// progressaoDupla olha só a última vez do exercício. Devolve nil quando não há o que
// sugerir: exercício sem carga, sem histórico ou sem nenhuma série com carga e reps.
func progressaoDupla(ex Exercicio, alvo Alvo, ultima *UltimaVez) *Progressao {
	if ex.UnidadeCarga != "kg" || ultima == nil {
		return nil
	}
	// Carga de trabalho: a usada em mais séries (no empate, a maior). Uma série isolada mais
	// pesada, como 40 × 5 antes de 36 × 8 e 36 × 8, não vira a referência.
	contagem := map[int64]int{}
	trabalho := int64(-1)
	for _, s := range ultima.Series {
		if s.Aquecimento || s.CargaKg == nil || s.Reps == nil {
			continue
		}
		c := centavos(*s.CargaKg)
		contagem[c]++
		if trabalho < 0 || contagem[c] > contagem[trabalho] || (contagem[c] == contagem[trabalho] && c > trabalho) {
			trabalho = c
		}
	}
	if trabalho < 0 {
		return nil
	}
	naCarga, noTopo := int32(0), true
	for _, s := range ultima.Series {
		if s.Aquecimento || s.CargaKg == nil || s.Reps == nil || centavos(*s.CargaKg) != trabalho {
			continue
		}
		naCarga++
		if *s.Reps < alvo.RepsMax {
			noTopo = false
		}
	}
	anterior := float64(trabalho) / 100

	if naCarga < alvo.Series || !noTopo {
		return &Progressao{Acao: "manter", CargaAnteriorKg: anterior, CargaKg: &anterior, RepsAlvo: alvo.RepsMax}
	}
	p := &Progressao{Acao: "subir", CargaAnteriorKg: anterior, RepsAlvo: alvo.RepsMin}
	if ex.IncrementoKg != nil && *ex.IncrementoKg > 0 {
		// O incremento é anotado como a carga: por lado quando o aparelho é por lado.
		passo := *ex.IncrementoKg
		if ex.PorLado {
			passo *= 2
		}
		nova := float64(centavos(anterior+passo)) / 100
		p.CargaKg = &nova
	}
	return p
}
