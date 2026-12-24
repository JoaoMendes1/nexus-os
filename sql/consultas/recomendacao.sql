-- Recomendação do treino do dia (#14). As consultas só juntam os fatos; a regra que pesa
-- cada um fica no Go (internal/academia/recomendacao.go), onde é testada sem banco.

-- Quantas séries cada treino do plano ativo dá a cada grupo muscular. Exercício sem grupo
-- conta como "Outros", para não sumir da conta.
-- name: GruposDosTreinosDoPlanoAtivo :many
SELECT pw.id AS plan_workout_id, COALESCE(NULLIF(btrim(e.muscle_group), ''), 'Outros')::text AS grupo,
       sum(pe.sets)::int AS series
FROM plan_exercises pe
JOIN plan_workouts pw ON pw.id = pe.plan_workout_id AND pw.user_id = pe.user_id
JOIN workout_plans wp ON wp.id = pw.plan_id AND wp.user_id = pw.user_id
JOIN exercises e ON e.id = pe.exercise_id AND e.user_id = pe.user_id
WHERE pe.user_id = $1 AND wp.active
GROUP BY pw.id, 2
ORDER BY pw.id, 2;

-- A última vez que cada grupo muscular teve ao menos uma série feita, em treino concluído.
-- Sessão importada conta: é treino que aconteceu.
-- name: UltimoTreinoDeCadaGrupo :many
SELECT COALESCE(NULLIF(btrim(e.muscle_group), ''), 'Outros')::text AS grupo,
       max(ws.started_at)::timestamptz AS ultima
FROM workout_sessions ws
JOIN session_exercises se ON se.session_id = ws.id AND se.user_id = ws.user_id
JOIN exercises e ON e.id = se.exercise_id AND e.user_id = se.user_id
WHERE ws.user_id = $1 AND ws.finished_at IS NOT NULL
  AND EXISTS (SELECT 1 FROM set_logs sl WHERE sl.session_exercise_id = se.id)
GROUP BY 1;

-- A última vez que cada treino do plano foi feito.
-- name: UltimaVezDeCadaTreinoDoPlano :many
SELECT ws.plan_workout_id::bigint AS plan_workout_id, max(ws.started_at)::timestamptz AS ultima
FROM workout_sessions ws
WHERE ws.user_id = $1 AND ws.finished_at IS NOT NULL AND ws.plan_workout_id IS NOT NULL
GROUP BY ws.plan_workout_id;

-- Os exercícios de cada treino do plano ativo, na ordem, e a última vez de cada um. O
-- substituto conta como o exercício do plano: fez o papel dele. Aquecimento não conta.
-- name: UltimaVezDosExerciciosDoPlanoAtivo :many
SELECT pe.plan_workout_id, e.id AS exercise_id, e.name,
       COALESCE(NULLIF(btrim(e.muscle_group), ''), 'Outros')::text AS grupo,
       (SELECT max(ws.started_at) FROM workout_sessions ws
         JOIN session_exercises se ON se.session_id = ws.id AND se.user_id = ws.user_id
         WHERE ws.user_id = pe.user_id AND ws.finished_at IS NOT NULL
           AND e.id IN (se.exercise_id, se.substituted_from_exercise_id)
           AND EXISTS (SELECT 1 FROM set_logs sl WHERE sl.session_exercise_id = se.id AND NOT sl.warmup))::timestamptz AS ultima
FROM plan_exercises pe
JOIN plan_workouts pw ON pw.id = pe.plan_workout_id AND pw.user_id = pe.user_id
JOIN workout_plans wp ON wp.id = pw.plan_id AND wp.user_id = pw.user_id
JOIN exercises e ON e.id = pe.exercise_id AND e.user_id = pe.user_id
WHERE pe.user_id = $1 AND wp.active
ORDER BY pe.plan_workout_id, pe.position;

-- Os treinos concluídos mais recentes, para "ontem foi..." e "dias parado".
-- name: UltimasSessoesConcluidas :many
SELECT ws.started_at, pw.name AS treino, ws.variation
FROM workout_sessions ws
LEFT JOIN plan_workouts pw ON pw.id = ws.plan_workout_id AND pw.user_id = ws.user_id
WHERE ws.user_id = $1 AND ws.finished_at IS NOT NULL
ORDER BY ws.started_at DESC
LIMIT 10;

-- name: PrioridadesDoPlanoAtivo :one
SELECT priority_groups FROM workout_plans WHERE user_id = $1 AND active;

-- name: MudarPrioridadesDoPlano :execrows
UPDATE workout_plans SET priority_groups = @priority_groups WHERE id = @id AND user_id = @user_id;

-- name: GruposMuscularesDoUsuario :many
SELECT DISTINCT btrim(muscle_group)::text AS grupo FROM exercises
WHERE user_id = $1 AND muscle_group IS NOT NULL AND btrim(muscle_group) <> ''
ORDER BY 1;

-- Os exercícios de um treino do plano, com o alvo, para mostrar antes de começar.
-- name: ExerciciosDoTreinoDoPlano :many
SELECT pe.id, pe.position, pe.sets, pe.reps_min, pe.reps_max, pe.target_load_kg AS target_load_kg,
       pe.rest_seconds, pe.suggest_progression, pe.notes,
       e.id AS exercise_id, e.name, e.muscle_group, e.secondary_muscles, e.equipment, e.load_unit,
       e.reps_unit, e.load_step_kg AS load_step_kg, e.per_side, e.video_url, e.setup_notes,
       e.instructions, (e.photo_mime IS NOT NULL)::boolean AS has_photo
FROM plan_exercises pe
JOIN exercises e ON e.id = pe.exercise_id AND e.user_id = pe.user_id
WHERE pe.plan_workout_id = $1 AND pe.user_id = $2
ORDER BY pe.position;

-- As séries da última vez de cada exercício de um treino do plano (mesma regra da sessão).
-- name: UltimaVezDosExerciciosDoTreino :many
SELECT atual.exercise_id, ant.started_at, ant.imported, se2.notes AS notas_exercicio, sl.set_number,
       sl.load_kg AS load_kg, sl.reps, sl.rir, sl.warmup
FROM (SELECT DISTINCT pe.exercise_id FROM plan_exercises pe
       WHERE pe.plan_workout_id = @plan_workout_id AND pe.user_id = @user_id) atual
CROSS JOIN LATERAL (
    SELECT ws.id, ws.started_at, ws.imported
    FROM workout_sessions ws
    JOIN session_exercises se ON se.session_id = ws.id AND se.user_id = ws.user_id
    WHERE ws.user_id = @user_id AND ws.finished_at IS NOT NULL
      AND se.exercise_id = atual.exercise_id
      AND EXISTS (SELECT 1 FROM set_logs s WHERE s.session_exercise_id = se.id)
    ORDER BY ws.started_at DESC
    LIMIT 1
) ant
JOIN session_exercises se2 ON se2.session_id = ant.id AND se2.user_id = @user_id
     AND se2.exercise_id = atual.exercise_id
JOIN set_logs sl ON sl.session_exercise_id = se2.id AND sl.user_id = @user_id
ORDER BY atual.exercise_id, se2.position, sl.set_number;

-- O que cada treino do plano ativo pedia e o que foi feito dele, nos treinos concluídos de um
-- período. Parte do plano, não da sessão: exercício cortado pela versão curta também faltou.
-- Vale o exercício feito ou o que ele substituiu: o plano pode ter adotado o substituto depois.
-- name: PedidoEFeitoNoPeriodo :many
SELECT ws.id AS sessao_id, ws.started_at, pw.id AS plan_workout_id, pw.name AS treino,
       pe.exercise_id, e.name AS exercicio, COALESCE(NULLIF(btrim(e.muscle_group), ''), 'Outros')::text AS grupo,
       -- O treino leve e a volta de uma lesão pedem menos que o plano: vale o que foi pedido no dia.
       COALESCE((SELECT min(se.target_sets) FROM session_exercises se
         WHERE se.session_id = ws.id AND se.user_id = ws.user_id
           AND pe.exercise_id IN (se.exercise_id, se.substituted_from_exercise_id)), pe.sets)::int AS pedidas,
       (SELECT count(*) FROM set_logs sl
         JOIN session_exercises se ON se.id = sl.session_exercise_id AND se.user_id = sl.user_id
         WHERE se.session_id = ws.id AND se.user_id = ws.user_id AND NOT sl.warmup
           AND pe.exercise_id IN (se.exercise_id, se.substituted_from_exercise_id))::int AS feitas,
       COALESCE((SELECT max(se.skip_reason) FROM session_exercises se
         WHERE se.session_id = ws.id AND se.user_id = ws.user_id
           AND pe.exercise_id IN (se.exercise_id, se.substituted_from_exercise_id)), '')::text AS motivo
FROM workout_sessions ws
JOIN plan_workouts pw ON pw.id = ws.plan_workout_id AND pw.user_id = ws.user_id
JOIN workout_plans wp ON wp.id = pw.plan_id AND wp.user_id = pw.user_id AND wp.active
JOIN plan_exercises pe ON pe.plan_workout_id = pw.id AND pe.user_id = pw.user_id
JOIN exercises e ON e.id = pe.exercise_id AND e.user_id = pe.user_id
WHERE ws.user_id = @user_id AND ws.finished_at IS NOT NULL
  AND ws.started_at >= @de AND ws.started_at < @ate
  -- O que o app tirou por excesso não faltou.
  AND NOT EXISTS (SELECT 1 FROM session_exercises se
                   WHERE se.session_id = ws.id AND se.user_id = ws.user_id AND se.trim_choice = 'tirado'
                     AND pe.exercise_id IN (se.exercise_id, se.substituted_from_exercise_id))
ORDER BY ws.started_at, ws.id, pe.position;
