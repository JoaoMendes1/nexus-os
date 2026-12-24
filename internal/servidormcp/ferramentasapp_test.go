package servidormcp

import (
	"context"
	"strings"
	"testing"
)

// Dados inventados. A conversa edita o plano, cadastra exercício e faz o resto do que o app faz.

func TestEditarPlanoPelaConversa(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario()
	a.exec(`INSERT INTO exercises (user_id, name, muscle_group) VALUES
	        ($1, 'Stiff de teste', 'Posterior'), ($1, 'Afundo de teste', 'Quadríceps'), ($1, 'Leg press de teste', 'Quadríceps')`, uid)
	a.exec("INSERT INTO workout_plans (user_id, name, active) VALUES ($1, 'Plano de teste', true)", uid)
	a.exec("INSERT INTO plan_workouts (user_id, plan_id, name, sequence) SELECT $1, id, 'Pernas B', 1 FROM workout_plans", uid)
	a.exec(`INSERT INTO plan_exercises (user_id, plan_workout_id, exercise_id, position, sets, reps_min, reps_max, target_load_kg, notes)
	        SELECT $1, pw.id, e.id, CASE e.name WHEN 'Stiff de teste' THEN 1 ELSE 2 END, 3, 8, 12, 60, 'nota antiga'
	        FROM plan_workouts pw, exercises e WHERE e.name IN ('Stiff de teste', 'Afundo de teste')`, uid)
	token, _ := a.criarToken(uid, EscopoLer, EscopoRegistrar)
	s := a.conectar(token)

	if txt, erro := chamar(t, s, "ver_plano", nil); erro || !strings.Contains(txt, "Pernas B") || !strings.Contains(txt, "Stiff de teste") {
		t.Fatalf("ver plano: %s", txt)
	}
	// Exercício fora do catálogo: cadastra; nome repetido (outra caixa) é recusado.
	if txt, erro := chamar(t, s, "cadastrar_exercicio", map[string]any{"nome": "Agachamento no Smith de teste", "grupo": "Quadríceps", "equipamento": "smith"}); erro || !strings.Contains(txt, `"cadastrado"`) {
		t.Fatalf("cadastrar: %s", txt)
	}
	if txt, erro := chamar(t, s, "cadastrar_exercicio", map[string]any{"nome": "agachamento NO smith de teste"}); !erro || !strings.Contains(txt, "já existe") {
		t.Fatalf("cadastro repetido: %s", txt)
	}
	// Exercício novo no treino sem séries: pede ao usuário.
	semSeries := map[string]any{"treino": "pernas b", "exercicios": []map[string]any{{"exercicio": "leg press de teste"}}}
	if txt, erro := chamar(t, s, "editar_treino_do_plano", semSeries); !erro || !strings.Contains(txt, "informe séries") {
		t.Fatalf("novo sem séries: %s", txt)
	}
	// Troca: sai stiff e afundo, entram leg press (com nota) e o Smith; o que fica mantém valores.
	troca := map[string]any{"treino": "pernas b", "exercicios": []map[string]any{
		{"exercicio": "leg press de teste", "series": 4, "reps_min": 10, "reps_max": 12, "notas": "pés altos"},
		{"exercicio": "smith", "series": 3, "reps_min": 8, "carga_por_lado_kg": 20},
	}}
	txt, erro := chamar(t, s, "editar_treino_do_plano", troca)
	if erro || !strings.Contains(txt, `"antes"`) || !strings.Contains(txt, "pés altos") {
		t.Fatalf("editar plano: %s", txt)
	}
	var nomes string
	a.pool.QueryRow(context.Background(), `SELECT string_agg(e.name || ':' || pe.sets || 'x' || pe.reps_min || '-' || pe.reps_max || ':' || coalesce(pe.target_load_kg::text, '-'), ',' ORDER BY pe.position)
	        FROM plan_exercises pe JOIN exercises e ON e.id = pe.exercise_id`).Scan(&nomes)
	if nomes != "Leg press de teste:4x10-12:-,Agachamento no Smith de teste:3x8-8:40.00" {
		t.Fatalf("plano gravado: %s", nomes)
	}
	// Mudar só as séries de um que já estava mantém o resto; reordenar também.
	ajuste := map[string]any{"treino": "pernas b", "exercicios": []map[string]any{
		{"exercicio": "smith"}, {"exercicio": "leg press de teste", "series": 5},
	}}
	if txt, erro := chamar(t, s, "editar_treino_do_plano", ajuste); erro {
		t.Fatalf("ajuste: %s", txt)
	}
	a.pool.QueryRow(context.Background(), `SELECT string_agg(e.name || ':' || pe.sets || ':' || coalesce(pe.notes, '-'), ',' ORDER BY pe.position)
	        FROM plan_exercises pe JOIN exercises e ON e.id = pe.exercise_id`).Scan(&nomes)
	if nomes != "Agachamento no Smith de teste:3:-,Leg press de teste:5:pés altos" {
		t.Fatalf("ajuste gravado: %s", nomes)
	}
	if txt, erro := chamar(t, s, "editar_treino_do_plano", map[string]any{"treino": "push", "exercicios": []map[string]any{{"exercicio": "smith"}}}); !erro || !strings.Contains(txt, "nenhum treino") {
		t.Fatalf("treino inexistente: %s", txt)
	}
}

func TestTreinoAoVivoPelaConversa(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario()
	a.exec("INSERT INTO exercises (user_id, name) VALUES ($1, 'Supino de teste'), ($1, 'Crucifixo de teste'), ($1, 'Remada de teste')", uid)
	a.exec("INSERT INTO workout_plans (user_id, name, active) VALUES ($1, 'Plano de teste', true)", uid)
	a.exec("INSERT INTO plan_workouts (user_id, plan_id, name, sequence) SELECT $1, id, 'Treino A', 1 FROM workout_plans", uid)
	a.exec(`INSERT INTO plan_exercises (user_id, plan_workout_id, exercise_id, position, sets, reps_min, reps_max)
	        SELECT $1, pw.id, e.id, CASE e.name WHEN 'Supino de teste' THEN 1 ELSE 2 END, 3, 8, 12
	        FROM plan_workouts pw, exercises e WHERE e.name IN ('Supino de teste', 'Crucifixo de teste')`, uid)
	token, _ := a.criarToken(uid, EscopoLer, EscopoRegistrar)
	s := a.conectar(token)

	if txt, erro := chamar(t, s, "concluir_treino", nil); !erro || !strings.Contains(txt, "nenhum treino") {
		t.Fatalf("concluir sem treino: %s", txt)
	}
	chamar(t, s, "comecar_treino", map[string]any{})
	if txt, erro := chamar(t, s, "descartar_treino", nil); erro {
		t.Fatalf("descartar: %s", txt)
	}
	chamar(t, s, "comecar_treino", map[string]any{})
	if txt, erro := chamar(t, s, "trocar_exercicio", map[string]any{"exercicio": "crucifixo", "por": "remada"}); erro || !strings.Contains(txt, "Remada de teste") {
		t.Fatalf("trocar: %s", txt)
	}
	chamar(t, s, "registrar_serie", map[string]any{"exercicio": "supino", "carga_kg": 60, "reps": 10})
	chamar(t, s, "registrar_serie", map[string]any{"exercicio": "supino", "carga_kg": 60, "reps": 10})
	chamar(t, s, "registrar_serie", map[string]any{"exercicio": "supino", "carga_kg": 60, "reps": 10})
	// Corrigir só as reps mantém a carga.
	if txt, erro := chamar(t, s, "corrigir_serie", map[string]any{"exercicio": "supino", "serie": 2, "reps": 9}); erro || !strings.Contains(txt, `"carga_kg":60,"reps":9`) {
		t.Fatalf("corrigir série: %s", txt)
	}
	if txt, erro := chamar(t, s, "apagar_ultima_serie", map[string]any{"exercicio": "supino"}); erro || strings.Contains(txt, `"numero":3`) {
		t.Fatalf("apagar série: %s", txt)
	}
	if txt, erro := chamar(t, s, "descartar_treino", nil); !erro || !strings.Contains(txt, "conclua") {
		t.Fatalf("descartar com séries: %s", txt)
	}
	if txt, erro := chamar(t, s, "concluir_treino", map[string]any{"notas": "bom treino"}); erro || !strings.Contains(txt, `"concluido":true`) {
		t.Fatalf("concluir: %s", txt)
	}
	var abertos int
	a.pool.QueryRow(context.Background(), "SELECT count(*) FROM workout_sessions WHERE finished_at IS NULL").Scan(&abertos)
	if abertos != 0 {
		t.Fatalf("treino continua aberto")
	}

	// Agenda, cardio, XP e meta.
	if txt, erro := chamar(t, s, "marcar_descanso", map[string]any{"dia": "amanhã", "motivo": "viagem"}); erro || !strings.Contains(txt, `"descanso"`) {
		t.Fatalf("marcar descanso: %s", txt)
	}
	if txt, erro := chamar(t, s, "desmarcar_descanso", map[string]any{"dia": "amanha"}); erro {
		t.Fatalf("desmarcar descanso: %s", txt)
	}
	chamar(t, s, "registrar_cardio", map[string]any{"tipo": "bike", "minutos": 30})
	var cardio int64
	a.pool.QueryRow(context.Background(), "SELECT id FROM cardio_sessions").Scan(&cardio)
	if txt, erro := chamar(t, s, "apagar_cardio", map[string]any{"cardio_id": cardio}); erro {
		t.Fatalf("apagar cardio: %s", txt)
	}
	if txt, erro := chamar(t, s, "mudar_meta_semanal", map[string]any{"dias": 9}); !erro {
		t.Fatalf("meta 9 aceita: %s", txt)
	}
	if txt, erro := chamar(t, s, "mudar_meta_semanal", map[string]any{"dias": 4}); erro {
		t.Fatalf("meta: %s", txt)
	}
	if txt, erro := chamar(t, s, "meu_xp", nil); erro || !strings.Contains(txt, `"patente"`) || !strings.Contains(txt, `"meta":4`) {
		t.Fatalf("meu xp: %s", txt)
	}
}

func TestPularEJuntarPelaConversa(t *testing.T) {
	a := novoAmbiente(t)
	uid := a.usuario()
	a.exec("INSERT INTO exercises (user_id, name) VALUES ($1, 'Voador de teste'), ($1, 'Voador na máquina de teste')", uid)
	token, _ := a.criarToken(uid, EscopoLer, EscopoRegistrar)
	s := a.conectar(token)
	a.exec("INSERT INTO workout_sessions (user_id, started_at) VALUES ($1, now())", uid)
	chamar(t, s, "registrar_serie", map[string]any{"exercicio": "voador na máquina de teste", "carga_kg": 66, "reps": 12})

	if txt, erro := chamar(t, s, "pular_exercicio", map[string]any{"exercicio": "voador"}); !erro || !strings.Contains(txt, "motivo") {
		t.Fatalf("sem motivo: %s", txt)
	}
	if txt, erro := chamar(t, s, "pular_exercicio", map[string]any{"exercicio": "voador", "motivo": "a academia fecha"}); erro || !strings.Contains(txt, `"pulado":true`) {
		t.Fatalf("pular: %s", txt)
	}
	if txt, erro := chamar(t, s, "pular_exercicio", map[string]any{"exercicio": "voador", "desfazer": true}); erro || !strings.Contains(txt, `"pulado":false`) {
		t.Fatalf("desfazer: %s", txt)
	}
	if txt, erro := chamar(t, s, "anotar_observacao", map[string]any{"exercicio": "voador na máquina", "observacao": "banco no 4"}); erro || !strings.Contains(txt, `"observacao":"banco no 4"`) {
		t.Fatalf("anotar: %s", txt)
	}
	if txt, _ := chamar(t, s, "treino_do_dia", nil); !strings.Contains(txt, `"observacao":"banco no 4"`) {
		t.Fatalf("treino do dia sem a observação: %s", txt)
	}
	// Nome parcial não escolhe exercício numa ação sem volta.
	if txt, erro := chamar(t, s, "juntar_exercicios", map[string]any{"sai": "na máquina", "fica": "Voador de teste"}); !erro || !strings.Contains(txt, "nome exato") {
		t.Fatalf("nome parcial: %s", txt)
	}
	if txt, erro := chamar(t, s, "juntar_exercicios", map[string]any{"sai": "voador na maquina de teste", "fica": "voador de teste"}); erro || !strings.Contains(txt, `"series":1`) {
		t.Fatalf("juntar: %s", txt)
	}
	if txt, _ := chamar(t, s, "listar_exercicios", nil); strings.Contains(txt, "máquina") {
		t.Fatalf("catálogo: %s", txt)
	}
}
