package academia

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Dados inventados.

func diaAgenda(data, estado, previsto string) DiaDaAgenda {
	d := DiaDaAgenda{Data: data, Estado: estado, Treinos: []TreinoDaAgenda{}}
	if previsto != "" {
		d.Previsto = &previsto
	}
	if estado == estadoFeito {
		nome := "Legs B"
		d.Treinos = []TreinoDaAgenda{{Treino: &nome}}
	}
	return d
}

// Semana com Natal na sexta: treino na sexta anterior, sábado, domingo e segunda sem treino,
// e hoje é terça.
func entradaDeExemplo() entradaDoTreinador {
	e := entradaDoTreinador{hoje: diaDe("2026-12-22"), meta: 5, parado: 4, motivos: map[string]string{}, grupos: []string{"Peito", "Tríceps"}}
	e.dias = []DiaDaAgenda{
		diaAgenda("2026-12-18", estadoFeito, ""), diaAgenda("2026-12-19", estadoFaltou, ""), diaAgenda("2026-12-20", estadoFaltou, ""),
		diaAgenda("2026-12-21", estadoFaltou, ""), diaAgenda("2026-12-22", estadoPrevisto, "Push B"),
		diaAgenda("2026-12-23", estadoPrevisto, "Pull A"), diaAgenda("2026-12-24", estadoPrevisto, "Legs A"),
		diaAgenda("2026-12-25", estadoPrevisto, "Push A"), diaAgenda("2026-12-26", estadoPrevisto, "Pull B"),
		diaAgenda("2026-12-27", estadoPrevisto, "Legs B"),
	}
	e.dias[4].Hoje = true
	return e
}

func TestTreinadorPerguntaPelasFaltasEReorganizaASemana(t *testing.T) {
	tr := montarTreinador(entradaDeExemplo())
	if tr.Titulo != "Você não treinou sábado, domingo e segunda" || len(tr.Perguntar) != 3 {
		t.Fatalf("pergunta: %q %v", tr.Titulo, tr.Perguntar)
	}
	if tr.Semana.Situacao != semanaComFolga || tr.Semana.Frase != "Faltam 5 treinos e restam 6 dias: dá para folgar 1." {
		t.Fatalf("semana: %+v", tr.Semana)
	}
	if !strings.HasPrefix(tr.Semana.Lembrete, "Sexta é Natal.") {
		t.Fatalf("lembrete: %q", tr.Semana.Lembrete)
	}
	var estados []string
	for _, d := range tr.Semana.Dias {
		estados = append(estados, d.Estado)
	}
	if got := strings.Join(estados, " "); got != "faltou treino treino treino treino treino livre" {
		t.Fatalf("a folga sobra no fim: %s", got)
	}
	if titulo, texto := mensagemDoAviso(tr); !tr.aviso || titulo != tr.Titulo || !strings.HasPrefix(texto, "Hoje tem Push B. Faltam 5") {
		t.Fatalf("aviso: %v %q %q", tr.aviso, titulo, texto)
	}
}

func TestTreinadorSituacoesDaSemana(t *testing.T) {
	folga := func(e *entradaDoTreinador, i int) {
		e.dias[i] = diaAgenda(e.dias[i].Data, estadoDescanso, "")
		e.dias[i].Descanso = &Descanso{Marcado: true}
	}
	e := entradaDeExemplo()
	e.dias[9] = diaAgenda(e.dias[9].Data, estadoDescanso, "")
	e.dias[9].Descanso = &Descanso{Automatico: true}
	if s := montarTreinador(e).Semana; s.Folgas != 1 {
		t.Fatalf("a folga automática do domingo é uma das folgas possíveis: %+v", s)
	}
	e = entradaDeExemplo()
	folga(&e, 7) // Natal
	s := montarTreinador(e).Semana
	if s.Situacao != semanaSemFolga || s.Lembrete != "" || !s.Dias[4].Marcado || s.Dias[6].Estado != estadoTreino {
		t.Fatalf("com o Natal de folga, o domingo entra: %+v", s)
	}
	folga(&e, 8)
	if s := montarTreinador(e).Semana; s.Situacao != semanaNaoFecha || !strings.Contains(s.Frase, "Ainda dá para fazer 4 treinos") {
		t.Fatalf("duas folgas: %+v", s)
	}
	e = entradaDeExemplo()
	e.meta = 1
	e.dias[4] = diaAgenda("2026-12-22", estadoFeito, "")
	e.dias[4].Hoje = true
	tr := montarTreinador(e)
	if tr.Semana.Situacao != semanaCumprida || tr.aviso || len(tr.Perguntar) != 0 || tr.Titulo != "Treino de hoje feito" {
		t.Fatalf("meta batida e treino feito: %+v", tr)
	}
}

func TestTreinadorRespostaEDestreino(t *testing.T) {
	e := entradaDeExemplo()
	e.motivos = map[string]string{"2026-12-19": motivoSemTempo, "2026-12-20": motivoSemTempo, "2026-12-21": motivoSemTempo}
	tr := montarTreinador(e)
	if tr.Titulo != "Combinado" || !strings.Contains(tr.Texto, "versão curta") || !strings.Contains(tr.Texto, "3 faltas por esse motivo") {
		t.Fatalf("resposta: %+v", tr)
	}
	for dia := range e.motivos {
		e.motivos[dia] = motivoDor
	}
	if tr := montarTreinador(e); !strings.Contains(tr.Texto, "volta completo") {
		t.Fatalf("dor sem pausa em vigor: %q", tr.Texto)
	}
	e = entradaDeExemplo()
	e.parado = 20
	if tr := montarTreinador(e); !strings.Contains(tr.Texto, "20 dias parado") || !strings.Contains(tr.Texto, "10%") {
		t.Fatalf("destreino: %q", tr.Texto)
	}
	e.aberto, e.treino = true, "Pull A"
	if tr := montarTreinador(e); tr.Titulo != "Você está no meio do Pull A" || len(tr.Perguntar) != 0 || tr.aviso {
		t.Fatalf("treino aberto: %+v", tr)
	}
}

// O caso que originou a mudança: peito e tríceps parados há 7 dias, costas há 5, e o Pull A
// feito um dia antes do Push B. O ciclo só desempata entre treinos parecidos.
func TestCicloNaoPassaNaFrenteDeOutroGrupo(t *testing.T) {
	cs := pplDeExemplo()
	f := fatos{
		hoje: diaDe("2026-03-21"), candidatos: cs,
		ultimoGrupo: map[string]time.Time{
			"Costas": diaDe("2026-03-16"), "Bíceps": diaDe("2026-03-16"), "Antebraço": diaDe("2026-03-16"), "Ombros": diaDe("2026-03-16"),
			"Peito": diaDe("2026-03-14"), "Tríceps": diaDe("2026-03-14"),
			"Pernas": diaDe("2026-03-18"), "Panturrilha": diaDe("2026-03-18"), "Abdômen": diaDe("2026-03-18"),
		},
		ultimoTreino: map[int64]time.Time{
			1: diaDe("2026-03-14"), 2: diaDe("2026-03-09"), 3: diaDe("2026-03-15"),
			4: diaDe("2026-03-10"), 5: diaDe("2026-03-16"), 6: diaDe("2026-03-18"),
		},
		sessoes:     []sessaoRecente{{diaDe("2026-03-18"), "Legs B"}},
		prioridades: map[string]bool{"pernas": true, "antebraco": true},
	}
	c := f.candidatos[escolher(f)]
	if c.treino.Nome != "Push B" {
		t.Fatalf("recomendou %s, esperado Push B", c.treino.Nome)
	}
	if m := motivo(f, c); !strings.Contains(m, "Faz 7 dias que você não treina peito e tríceps") {
		t.Fatalf("motivo: %q", m)
	}

	// Em pausa, peito, ombros e tríceps deixam os Push por último, até a pausa vencer.
	ate := diaDe("2026-03-23")
	f.pausas = map[string]time.Time{"peito": ate, "ombros": ate, "triceps": ate}
	if c := f.candidatos[escolher(f)]; strings.HasPrefix(c.treino.Nome, "Push") {
		t.Fatalf("recomendou %s com os grupos em pausa", c.treino.Nome)
	}
	f.hoje = diaDe("2026-03-24")
	if c := f.candidatos[escolher(f)]; c.treino.Nome != "Push B" {
		t.Fatalf("pausa vencida: %s", c.treino.Nome)
	}
}

func TestVersaoCurta(t *testing.T) {
	item := func(nome, grupo string, series, descanso int32) ItemDoDia {
		return ItemDoDia{Exercicio: Exercicio{Nome: nome, Grupo: &grupo}, Alvo: Alvo{Series: series, DescansoS: &descanso}}
	}
	itens := []ItemDoDia{
		item("Barra", "Costas", 4, 150), item("Puxada", "Costas", 3, 150), item("Remada", "Costas", 3, 150),
		item("Rosca", "Bíceps", 3, 75), item("Martelo", "Bíceps", 3, 75), item("Punho", "Antebraço", 3, 75),
	}
	m := marcarVersaoCurta(itens)
	if m == nil || *m > minutosCurta || !itens[0].NaCurta || !itens[3].NaCurta || !itens[5].NaCurta || itens[2].NaCurta || itens[4].NaCurta {
		t.Fatalf("um de cada grupo primeiro: %v %+v", m, itens)
	}
	poucos := []ItemDoDia{item("Barra", "Costas", 3, 60), item("Rosca", "Bíceps", 3, 60)}
	if m := marcarVersaoCurta(poucos); m != nil || poucos[0].NaCurta {
		t.Fatalf("treino que já é curto não tem versão curta: %v", m)
	}
}

// semFolga põe a meta em 7 dias desde sempre: todo dia vazio é falta, qualquer que seja o dia
// da semana em que o teste roda.
func (a *ambiente) semFolga(uid pgtype.UUID) {
	a.t.Helper()
	if _, err := a.pool.Exec(context.Background(), "INSERT INTO weekly_goals (user_id, valid_from, days) VALUES ($1, '2024-01-01', 7)", uid); err != nil {
		a.t.Fatal(err)
	}
}

// Ponta a ponta com banco: a falta é perguntada, a dor pausa o grupo, o treino do dia perde o
// exercício, e outra pessoa não é afetada.
func TestTreinadorComBanco(t *testing.T) {
	a := novoAmbiente(t)
	uid, outro := a.usuario("Teste"), a.usuario("Outra pessoa")
	a.semFolga(uid)
	supino := a.exercicio(uid, pedidoExercicio{Nome: "Supino de exemplo", Grupo: ptr("Peito")})
	desenv := a.exercicio(uid, pedidoExercicio{Nome: "Desenvolvimento de exemplo", Grupo: ptr("Ombros")})
	a.plano(uid, map[string][]int64{"A": {supino, desenv}, "B": {supino, desenv}, "C": {supino, desenv}, "D": {supino, desenv}}, []string{"A", "B", "C", "D"})
	fuso := a.motor.Fuso()
	hoje := diaLocal(time.Now(), fuso)
	if st := a.pedir(uid, "POST", "/treinos-feitos", map[string]any{
		"data":       hoje.AddDate(0, 0, -3).Format(formatoData),
		"exercicios": []map[string]any{{"exercicio_id": supino, "series": []map[string]any{{"carga_kg": 20, "reps": 10}}}},
	}, nil); st != 201 {
		t.Fatalf("treino de três dias atrás: %d", st)
	}

	var tr Treinador
	a.pedir(uid, "GET", "/treinador", nil, &tr)
	if len(tr.Perguntar) != 2 || len(tr.Semana.Dias) != 7 {
		t.Fatalf("dois dias sem treino: %+v", tr)
	}
	if st := a.pedir(uid, "POST", "/treinador/resposta", map[string]any{"motivo": "preguica"}, nil); st != 400 {
		t.Fatalf("motivo desconhecido: %d", st)
	}
	if st := a.pedir(uid, "POST", "/treinador/resposta", map[string]any{"motivo": "dor"}, nil); st != 400 {
		t.Fatalf("dor sem grupo: %d", st)
	}
	a.pedir(uid, "GET", "/treinador", nil, &tr)
	if len(tr.Perguntar) != 2 {
		t.Fatalf("resposta recusada não pode gravar metade: %+v", tr.Perguntar)
	}
	if st := a.pedir(uid, "POST", "/treinador/resposta", map[string]any{"motivo": "dor", "grupo": "ombros", "dias": 3}, &tr); st != 200 {
		t.Fatalf("dor no ombro: %d", st)
	}
	if len(tr.Perguntar) != 0 || len(tr.Pausas) != 1 || tr.Pausas[0].Ate != hoje.AddDate(0, 0, 2).Format(formatoData) || tr.Titulo != "Combinado" {
		t.Fatalf("depois da resposta: %+v", tr)
	}
	if st := a.pedir(uid, "POST", "/treinador/resposta", map[string]any{"motivo": "dor", "grupo": "ombros"}, nil); st != 409 {
		t.Fatalf("sem pergunta aberta: %d", st)
	}

	var e Estado
	a.pedir(uid, "GET", "/treino-atual", nil, &e)
	if len(e.Recomendacao.Exercicios) != 1 || len(e.Recomendacao.Cortados) != 1 || e.Recomendacao.Grupos[0] != "Peito" {
		t.Fatalf("ombros fora do treino: %+v", e.Recomendacao)
	}
	a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": e.Recomendacao.Treino.ID}, &e)
	if len(e.Sessao.Exercicios) != 1 {
		t.Fatalf("a sessão começa com o que a tela mostrou: %+v", e.Sessao.Exercicios)
	}

	if st := a.pedir(outro, "POST", "/treinador/retomar", map[string]any{"grupo": "Ombros"}, nil); st != 400 {
		t.Fatalf("outra pessoa: %d", st)
	}
	if st := a.pedir(uid, "POST", "/treinador/retomar", map[string]any{"grupo": "Ombros"}, &tr); st != 200 || len(tr.Pausas) != 0 {
		t.Fatalf("retomar: %d %+v", st, tr.Pausas)
	}
	var vazio Treinador
	if st := a.pedir(outro, "GET", "/treinador", nil, &vazio); st != 200 || len(vazio.Perguntar) != 0 {
		t.Fatalf("conta sem histórico: %d %+v", st, vazio)
	}
	if b, _ := json.Marshal(vazio); strings.Contains(string(b), "null,\"semana\"") {
		t.Fatalf("lista vazia vira [], nunca null: %s", b)
	}
}

// Descanso como resposta tira os dias das faltas da agenda.
func TestRespostaDescansoViraFolga(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	a.semFolga(uid)
	supino := a.exercicio(uid, pedidoExercicio{Nome: "Supino de exemplo", Grupo: ptr("Peito")})
	a.plano(uid, map[string][]int64{"A": {supino}, "B": {supino}}, []string{"A", "B"})
	ontem := diaLocal(time.Now(), a.motor.Fuso()).AddDate(0, 0, -1).Format(formatoData)
	a.pedir(uid, "POST", "/treinos-feitos", map[string]any{
		"data":       diaLocal(time.Now(), a.motor.Fuso()).AddDate(0, 0, -2).Format(formatoData),
		"exercicios": []map[string]any{{"exercicio_id": supino, "series": []map[string]any{{"carga_kg": 20, "reps": 10}}}},
	}, nil)
	var tr Treinador
	if st := a.pedir(uid, "POST", "/treinador/resposta", map[string]any{"motivo": "descanso"}, &tr); st != 200 || len(tr.Perguntar) != 0 {
		t.Fatalf("descanso: %d %+v", st, tr)
	}
	var n int
	if err := a.pool.QueryRow(context.Background(), "SELECT count(*) FROM rest_days WHERE user_id = $1 AND day = $2", uid, ontem).Scan(&n); err != nil || n != 1 {
		t.Fatalf("folga marcada em %s: %d %v", ontem, n, err)
	}
}

// Quem começa às 22h e termina depois da meia-noite treinou no dia em que começou.
func TestXPContaNoDiaEmQueOTreinoComecou(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	supino := a.exercicio(uid, pedidoExercicio{Nome: "Supino de exemplo", Grupo: ptr("Peito")})
	treinos := a.plano(uid, map[string][]int64{"A": {supino}}, []string{"A"})
	var e Estado
	a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": treinos["A"]}, &e)
	a.pedir(uid, "POST", "/sessoes/"+itoa(e.Sessao.ID)+"/series", map[string]any{"sessao_exercicio_id": e.Sessao.Exercicios[0].ID, "carga_kg": 20, "reps": 10}, nil)
	ctx := context.Background()
	if _, err := a.pool.Exec(ctx, "UPDATE workout_sessions SET started_at = started_at - interval '1 day' WHERE id = $1", e.Sessao.ID); err != nil {
		t.Fatal(err)
	}
	if st := a.pedir(uid, "POST", "/sessoes/"+itoa(e.Sessao.ID)+"/concluir", map[string]any{}, nil); st != 200 {
		t.Fatalf("concluir: %d", st)
	}
	var igual bool
	if err := a.pool.QueryRow(ctx, `SELECT e.occurred_at = ws.started_at FROM events e, workout_sessions ws
		WHERE e.type = 'workout.session_finished' AND e.user_id = $1 AND ws.id = $2`, uid, e.Sessao.ID).Scan(&igual); err != nil || !igual {
		t.Fatalf("o evento tem de ser do dia em que o treino começou: %v %v", igual, err)
	}
}
