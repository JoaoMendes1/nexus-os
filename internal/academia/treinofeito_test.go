package academia

import (
	"context"
	"testing"
	"time"

	"github.com/JoaoMendes1/nexus-os/internal/xp"
)

func TestHoraDoTreino(t *testing.T) {
	fuso := time.FixedZone("BRT", -3*3600)
	agora := time.Date(2026, 12, 16, 1, 30, 0, 0, time.UTC) // 22h30 do dia 15 no fuso

	q, d, err := horaDoTreino("", agora, fuso)
	if err != nil || !q.Equal(agora) || d != "2026-12-15" {
		t.Fatalf("vazio: %v %s %v", q, d, err)
	}
	q, d, err = horaDoTreino("2026-12-14", agora, fuso)
	if err != nil || d != "2026-12-14" || q.In(fuso).Hour() != 12 || q.In(fuso).Day() != 14 {
		t.Fatalf("ontem: %v %s %v", q, d, err)
	}
	for _, ruim := range []string{"2026-12-16", "14/12/2026", "1999-01-01"} {
		if _, _, err := horaDoTreino(ruim, agora, fuso); err == nil {
			t.Fatalf("%s deveria ser recusada", ruim)
		}
	}
}

func TestRegistrarTreinoFeito(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario("Teste")
	agach := a.exercicio(uid, pedidoExercicio{Nome: "Agachamento de teste"})
	leg := a.exercicio(uid, pedidoExercicio{Nome: "Leg press de teste"})
	ids := a.plano(uid, map[string][]int64{"Pernas": {agach, leg}}, []string{"Pernas"})

	// O modelo traz os exercícios do treino com a meta do plano, para preencher a tela.
	var modelo struct {
		Exercicios []ItemDoDia `json:"exercicios"`
	}
	if st := a.pedir(uid, "GET", "/treinos-feitos/modelo?treino="+itoa(ids["Pernas"]), nil, &modelo); st != 200 {
		t.Fatalf("modelo: %d", st)
	}
	if len(modelo.Exercicios) != 2 || modelo.Exercicios[0].Alvo.Series != 3 {
		t.Fatalf("modelo: %+v", modelo)
	}

	ontem := time.Now().In(a.motor.Fuso()).AddDate(0, 0, -1).Format(formatoData)
	treino := ids["Pernas"]
	pedido := TreinoFeitoPedido{
		TreinoID: &treino,
		Data:     ontem,
		Exercicios: []ExercicioFeitoPedido{
			{ExercicioID: agach, Series: []SerieFeitaPedido{{CargaKg: f(60), Reps: n(10)}, {CargaKg: f(60), Reps: n(10)}}},
			{ExercicioID: leg, Series: []SerieFeitaPedido{{CargaKg: f(180), Reps: n(10)}}},
		},
	}
	var feito TreinoFeito
	if st := a.pedir(uid, "POST", "/treinos-feitos", pedido, &feito); st != 201 {
		t.Fatalf("registrar: %d", st)
	}
	if feito.Series != 3 || feito.Data != ontem || len(feito.Concluido.Creditos) == 0 {
		t.Fatalf("resposta: %+v", feito)
	}

	// Nasce concluído, ao meio-dia de ontem, e o XP conta no dia do treino.
	ctx := context.Background()
	var inicio, fim time.Time
	if err := a.pool.QueryRow(ctx, "SELECT started_at, finished_at FROM workout_sessions WHERE id = $1", feito.SessaoID).Scan(&inicio, &fim); err != nil {
		t.Fatal(err)
	}
	if !inicio.Equal(fim) || inicio.In(a.motor.Fuso()).Format(formatoData) != ontem {
		t.Fatalf("horário: %v %v", inicio, fim)
	}
	var quando time.Time
	a.pool.QueryRow(ctx, "SELECT occurred_at FROM events ORDER BY id LIMIT 1").Scan(&quando)
	if !quando.Equal(inicio) {
		t.Fatalf("evento em %v, treino em %v", quando, inicio)
	}

	// Exercícios avulsos no mesmo dia (abdominal de manhã, #39): sem treino do plano, o treino
	// de ontem fica como está, e rendem o XP de atividade extra, uma vez só.
	abdominal := a.exercicio(uid, pedidoExercicio{Nome: "Abdominal de teste", UnidadeCarga: "peso_corporal"})
	avulso := TreinoFeitoPedido{Data: ontem, Exercicios: []ExercicioFeitoPedido{{ExercicioID: abdominal, Series: []SerieFeitaPedido{{Reps: n(20)}, {Reps: n(20)}}}}}
	var extra TreinoFeito
	if st := a.pedir(uid, "POST", "/treinos-feitos", avulso, &extra); st != 201 {
		t.Fatalf("avulso: %d", st)
	}
	if len(extra.Concluido.Creditos) != 1 || extra.Concluido.Creditos[0].Motivo != xp.MotivoAtividade {
		t.Fatalf("XP do avulso: %+v", extra.Concluido.Creditos)
	}
	extra = TreinoFeito{}
	if st := a.pedir(uid, "POST", "/treinos-feitos", avulso, &extra); st != 201 || temMotivo(extra.Concluido.Creditos, xp.MotivoAtividade) {
		t.Fatalf("segundo avulso: %d %+v", st, extra.Concluido.Creditos)
	}
	if _, err := a.pool.Exec(ctx, "DELETE FROM workout_sessions WHERE plan_workout_id IS NULL"); err != nil {
		t.Fatal(err)
	}

	// Não atrapalha o treino ao vivo: hoje ainda dá para começar um e ele rende XP.
	var e Estado
	if st := a.pedir(uid, "POST", "/sessoes", map[string]any{"treino_id": treino}, &e); st >= 300 {
		t.Fatalf("começar depois: %d", st)
	}

	// Recusas: exercício de outro usuário (404), série vazia e data futura (400), treino aberto intocado.
	outro := a.usuario("Outro")
	dele := a.exercicio(outro, pedidoExercicio{Nome: "Exercício do outro"})
	ruins := map[int]TreinoFeitoPedido{
		404: {Exercicios: []ExercicioFeitoPedido{{ExercicioID: dele, Series: []SerieFeitaPedido{{Reps: n(5)}}}}},
		400: {Exercicios: []ExercicioFeitoPedido{{ExercicioID: agach, Series: []SerieFeitaPedido{{}}}}},
	}
	for status, p := range ruins {
		if st := a.pedir(uid, "POST", "/treinos-feitos", p, nil); st != status {
			t.Fatalf("esperava %d, veio %d", status, st)
		}
	}
	amanha := time.Now().In(a.motor.Fuso()).AddDate(0, 0, 1).Format(formatoData)
	p := TreinoFeitoPedido{Data: amanha, Exercicios: []ExercicioFeitoPedido{{ExercicioID: agach, Series: []SerieFeitaPedido{{Reps: n(5)}}}}}
	if st := a.pedir(uid, "POST", "/treinos-feitos", p, nil); st != 400 {
		t.Fatalf("data futura: %d", st)
	}
	if st := a.pedir(outro, "GET", "/treinos-feitos/modelo?treino="+itoa(treino), nil, nil); st != 404 {
		t.Fatalf("modelo de outro usuário: %d", st)
	}
	var sessoes int
	a.pool.QueryRow(ctx, "SELECT count(*) FROM workout_sessions").Scan(&sessoes)
	if sessoes != 2 {
		t.Fatalf("recusas gravaram algo: %d sessões", sessoes)
	}
}

func temMotivo(creditos []xp.Credito, motivo string) bool {
	for _, c := range creditos {
		if c.Motivo == motivo {
			return true
		}
	}
	return false
}
