-- Progresso por exercício: só conta treino concluído (o aberto ainda pode mudar) e série com
-- reps (série sem reps não diz nada sobre evolução).

-- name: ResumoDoProgresso :many
-- Um item por exercício já feito, do feito mais recentemente para o mais antigo. "Melhor"
-- é a série válida de maior carga; no empate, a de mais reps. "Primeira carga" é a maior
-- carga válida do primeiro treino, para séries de aquecimento não distorcerem a subida.
-- "Reps na estreia" são as da melhor série no primeiro treino com a melhor carga: a diferença
-- para melhor_reps é o que evoluiu sem mudar o peso.
SELECT e.id, e.name, e.muscle_group, e.secondary_muscles, e.equipment, e.load_unit, e.reps_unit,
       e.load_step_kg AS load_step_kg, e.per_side, e.video_url, e.setup_notes, e.instructions,
       (e.photo_mime IS NOT NULL)::boolean AS has_photo,
       count(DISTINCT ws.id)::int  AS treinos,
       max(ws.started_at)::timestamptz AS ultima_vez,
       melhor.load_kg AS melhor_carga,
       melhor.reps    AS melhor_reps,
       primeira.load_kg::numeric AS primeira_carga,
       estreia.reps   AS reps_na_estreia
FROM exercises e
JOIN session_exercises se ON se.exercise_id = e.id AND se.user_id = e.user_id
JOIN workout_sessions ws  ON ws.id = se.session_id AND ws.user_id = se.user_id
JOIN set_logs sl          ON sl.session_exercise_id = se.id AND sl.user_id = se.user_id
CROSS JOIN LATERAL (
    SELECT s2.load_kg, s2.reps
    FROM set_logs s2
    JOIN session_exercises x2 ON x2.id = s2.session_exercise_id AND x2.user_id = s2.user_id
    JOIN workout_sessions w2  ON w2.id = x2.session_id AND w2.user_id = x2.user_id
    WHERE x2.exercise_id = e.id AND x2.user_id = e.user_id
      AND w2.finished_at IS NOT NULL AND s2.reps IS NOT NULL AND NOT s2.warmup
    ORDER BY s2.load_kg DESC NULLS LAST, s2.reps DESC
    LIMIT 1
) melhor
CROSS JOIN LATERAL (
    SELECT max(s3.load_kg) AS load_kg
    FROM set_logs s3
    JOIN session_exercises x3 ON x3.id = s3.session_exercise_id AND x3.user_id = s3.user_id
    WHERE x3.user_id = e.user_id AND x3.exercise_id = e.id AND s3.reps IS NOT NULL AND NOT s3.warmup
      AND x3.session_id = (
          SELECT w3.id FROM workout_sessions w3
          JOIN session_exercises y3 ON y3.session_id = w3.id AND y3.user_id = w3.user_id
          WHERE y3.exercise_id = e.id AND w3.user_id = e.user_id AND w3.finished_at IS NOT NULL
            AND EXISTS (SELECT 1 FROM set_logs z3 WHERE z3.session_exercise_id = y3.id AND z3.reps IS NOT NULL AND NOT z3.warmup)
          ORDER BY w3.started_at
          LIMIT 1)
) primeira
CROSS JOIN LATERAL (
    SELECT s4.reps
    FROM set_logs s4
    JOIN session_exercises x4 ON x4.id = s4.session_exercise_id AND x4.user_id = s4.user_id
    JOIN workout_sessions w4  ON w4.id = x4.session_id AND w4.user_id = x4.user_id
    WHERE x4.exercise_id = e.id AND x4.user_id = e.user_id
      AND w4.finished_at IS NOT NULL AND s4.reps IS NOT NULL AND NOT s4.warmup
      AND s4.load_kg IS NOT DISTINCT FROM melhor.load_kg
    ORDER BY w4.started_at, w4.id, s4.reps DESC
    LIMIT 1
) estreia
WHERE e.user_id = $1 AND ws.finished_at IS NOT NULL AND sl.reps IS NOT NULL AND NOT sl.warmup
GROUP BY e.id, melhor.load_kg, melhor.reps, primeira.load_kg, estreia.reps
ORDER BY ultima_vez DESC, lower(e.name);

-- name: BuscarExercicio :one
SELECT id, name, muscle_group, secondary_muscles, equipment, load_unit, reps_unit,
       load_step_kg AS load_step_kg, per_side, video_url, setup_notes, instructions,
       (photo_mime IS NOT NULL)::boolean AS has_photo
FROM exercises
WHERE id = $1 AND user_id = $2;

-- name: HistoricoDoExercicio :many
-- Todas as séries do exercício, do treino mais antigo para o mais novo.
SELECT ws.id AS sessao_id, ws.started_at, ws.imported, pw.name AS treino, ws.variation,
       sl.load_kg, sl.reps, sl.rir, sl.warmup
FROM set_logs sl
JOIN session_exercises se ON se.id = sl.session_exercise_id AND se.user_id = sl.user_id
JOIN workout_sessions ws  ON ws.id = se.session_id AND ws.user_id = se.user_id
LEFT JOIN plan_workouts pw ON pw.id = ws.plan_workout_id AND pw.user_id = ws.user_id
WHERE sl.user_id = @user_id AND se.exercise_id = @exercise_id
  AND ws.finished_at IS NOT NULL AND sl.reps IS NOT NULL
ORDER BY ws.started_at, ws.id, se.position, sl.set_number;

-- name: SeriesValidasNoPeriodo :many
SELECT ws.id AS sessao_id, ws.started_at,
       COALESCE(NULLIF(btrim(e.muscle_group), ''), 'Outros')::text AS grupo,
       e.id AS exercise_id, e.name AS exercicio, e.secondary_muscles, e.load_unit, e.per_side,
       sl.load_kg AS load_kg, sl.reps, sl.rir
FROM set_logs sl
JOIN session_exercises se ON se.id = sl.session_exercise_id AND se.user_id = sl.user_id
JOIN workout_sessions ws  ON ws.id = se.session_id AND ws.user_id = se.user_id
JOIN exercises e          ON e.id = se.exercise_id AND e.user_id = se.user_id
WHERE sl.user_id = @user_id
  AND ws.finished_at IS NOT NULL
  AND NOT sl.warmup
  AND ws.started_at >= @de AND ws.started_at < @ate
ORDER BY ws.started_at, ws.id, se.position, sl.set_number;
