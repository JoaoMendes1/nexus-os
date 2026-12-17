package xp

import (
	"slices"
	"testing"
	"time"
)

func motorDeTeste(t *testing.T) *Motor {
	t.Helper()
	m, err := NovoMotor()
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func dia(t *testing.T, m *Motor, s string) time.Time {
	t.Helper()
	d, err := time.ParseInLocation("2006-01-02 15:04", s, m.fuso)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestPatente(t *testing.T) {
	m := motorDeTeste(t)
	casos := []struct {
		nivel         int64
		rank, proxima string
	}{
		{1, "F", "E"}, {4, "F", "E"}, {5, "E", "D"}, {14, "D", "C"}, {15, "C", "B"}, {45, "SS", ""}, {90, "SS", ""},
	}
	for _, c := range casos {
		p := m.Patente(c.nivel)
		prox := ""
		if p.Proxima != nil {
			prox = p.Proxima.Rank
		}
		if p.Rank != c.rank || prox != c.proxima {
			t.Errorf("nível %d: %s (próxima %q)", c.nivel, p.Rank, prox)
		}
	}
}

func TestInicioDaSemanaNoFuso(t *testing.T) {
	m := motorDeTeste(t)
	// Domingo 23h em São Paulo já é segunda em UTC: continua na semana do domingo.
	domingo := dia(t, m, "2026-12-20 23:30")
	if got := m.InicioDaSemana(domingo).Format(time.DateOnly); got != "2026-12-14" {
		t.Fatalf("semana de domingo: %s", got)
	}
	if got := m.InicioDaSemana(dia(t, m, "2026-12-14 00:00")).Format(time.DateOnly); got != "2026-12-14" {
		t.Fatalf("semana de segunda: %s", got)
	}
}

func TestMissoesDaSemanaSemRepetir(t *testing.T) {
	m := motorDeTeste(t)
	semana := dia(t, m, "2026-11-02 00:00")
	var anteriores []string
	for range 80 {
		missoes := m.MissoesDaSemana(semana)
		if len(missoes) != m.regras.Semana.MissoesPorSemana {
			t.Fatalf("%s: %d missões", semana.Format(time.DateOnly), len(missoes))
		}
		ids, tipos := []string{}, []string{}
		for _, it := range missoes {
			if slices.Contains(anteriores, it.ID) {
				t.Fatalf("%s repetiu %s da semana anterior", semana.Format(time.DateOnly), it.ID)
			}
			if slices.Contains(tipos, it.Tipo) {
				t.Fatalf("%s tem duas missões do tipo %s", semana.Format(time.DateOnly), it.Tipo)
			}
			ids, tipos = append(ids, it.ID), append(tipos, it.Tipo)
		}
		// O mesmo sorteio para a mesma semana, de qualquer dia dela.
		deNovo := m.MissoesDaSemana(semana.AddDate(0, 0, 3))
		for i := range deNovo {
			if deNovo[i].ID != ids[i] {
				t.Fatalf("%s: sorteio mudou", semana.Format(time.DateOnly))
			}
		}
		anteriores = ids
		semana = semana.AddDate(0, 0, 7)
	}
}

func TestProgressoDasMissoes(t *testing.T) {
	m := motorDeTeste(t)
	seg := dia(t, m, "2026-12-14 08:00")
	treinos := []TreinoDaSemana{
		{Quando: seg, Payload: TreinoConcluidoPayload{Series: 10, RegistroExato: true, Recordes: 2, Melhorados: 3, Completo: true,
			Grupos: []string{"Peito", "Tríceps"}, GruposDoPlano: []string{"Costas", "Peito", "Tríceps"}}},
		// Segundo treino no mesmo dia: conta para as missões, não para os dias.
		{Quando: seg.Add(8 * time.Hour), Payload: TreinoConcluidoPayload{Series: 4, Grupos: []string{"Costas"}, GruposDoPlano: []string{"Costas", "Peito", "Tríceps"}}},
		// Treino sem série não conta para nada.
		{Quando: seg.AddDate(0, 0, 1), Payload: TreinoConcluidoPayload{Series: 0, RegistroExato: true}},
	}
	met := m.Metricas(treinos)
	if met.Dias != 1 || met.TreinosExatos != 1 || met.Recordes != 2 || met.Melhorados != 3 || met.TreinosCompletos != 1 ||
		met.GruposFeitos != 3 || met.GruposDoPlano != 3 {
		t.Fatalf("métricas: %+v", met)
	}
	corpo := ItemMissao{Tipo: MissaoGruposDoPlano}
	if feito, meta := corpo.Progresso(met); feito != 3 || meta != 3 || !corpo.Cumprida(met) {
		t.Fatalf("corpo inteiro: %d de %d", feito, meta)
	}
	recordes := ItemMissao{Tipo: MissaoRecordes, Meta: 3}
	if recordes.Cumprida(met) {
		t.Fatal("2 recordes não cumprem a meta de 3")
	}
	// Plano sem grupos: a missão nunca se cumpre sozinha.
	if corpo.Cumprida(Metricas{}) {
		t.Fatal("meta 0 cumprida")
	}
}

func TestLiga(t *testing.T) {
	m := motorDeTeste(t)
	semanas := []SemanaDaLiga{
		{Dias: 0, Meta: 4}, // estreia: não desce
		{Dias: 4, Meta: 4}, // sobe: Prata
		{Dias: 5, Meta: 4}, // sobe: Ouro
		{Dias: 3, Meta: 4}, // fica
		{Dias: 2, Meta: 4}, // desce: Prata
		{Dias: 0, Meta: 3}, // desce: Bronze
		{Dias: 0, Meta: 3}, // já no Bronze: fica
	}
	indice, hist := m.Liga(semanas)
	esperado := []string{"manteve Bronze", "subiu Prata", "subiu Ouro", "manteve Ouro", "desceu Prata", "desceu Bronze", "manteve Bronze"}
	for i, s := range hist {
		if s.Resultado+" "+s.Divisao != esperado[i] {
			t.Errorf("semana %d: %s %s", i, s.Resultado, s.Divisao)
		}
	}
	if indice != 0 {
		t.Fatalf("divisão final %d", indice)
	}
	// Não passa do Diamante.
	muitas := make([]SemanaDaLiga, 10)
	for i := range muitas {
		muitas[i] = SemanaDaLiga{Dias: 4, Meta: 4}
	}
	if indice, _ := m.Liga(muitas); indice != len(m.regras.Liga.Divisoes)-1 {
		t.Fatalf("passou do topo: %d", indice)
	}
}

func TestSemanasFechadasComMetaQueMuda(t *testing.T) {
	m := motorDeTeste(t)
	momentos := []time.Time{
		dia(t, m, "2026-11-30 10:00"), dia(t, m, "2026-12-01 10:00"), dia(t, m, "2026-12-01 18:00"),
		// Semana de 07/12 sem treino.
		dia(t, m, "2026-12-15 10:00"),
	}
	metas := []Meta{{Desde: dia(t, m, "2026-12-07 00:00"), Dias: 2}}
	semanas := m.SemanasFechadas(momentos, metas, dia(t, m, "2026-12-23 12:00"))
	type linha struct {
		inicio     string
		dias, meta int
	}
	esperado := []linha{{"2026-11-30", 2, 4}, {"2026-12-07", 0, 2}, {"2026-12-14", 1, 2}}
	if len(semanas) != len(esperado) {
		t.Fatalf("%d semanas", len(semanas))
	}
	for i, s := range semanas {
		got := linha{s.Inicio.Format(time.DateOnly), s.Dias, s.Meta}
		if got != esperado[i] {
			t.Errorf("semana %d: %+v", i, got)
		}
	}
}
