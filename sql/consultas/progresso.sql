-- Progresso por exercício: só conta treino concluído (o aberto ainda pode mudar) e série com
-- reps (série sem reps não diz nada sobre evolução).

-- name: ResumoDoProgresso :many
-- Um item por exercício já feito, do feito mais recentemente para o mais antigo. "Melhor"
-- é a série de maior carga; no empate, a de mais reps.
SELECT e.id, e.name, e.load_unit, e.reps_unit, e.per_side,
       count(DISTINCT ws.id)::int  AS treinos,
       max(ws.started_at)::timestamptz AS ultima_vez,
       melhor.load_kg AS melhor_carga,
       melhor.reps    AS melhor_reps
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
      AND w2.finished_at IS NOT NULL AND s2.reps IS NOT NULL
    ORDER BY s2.load_kg DESC NULLS LAST, s2.reps DESC
    LIMIT 1
) melhor
WHERE e.user_id = $1 AND ws.finished_at IS NOT NULL AND sl.reps IS NOT NULL
GROUP BY e.id, melhor.load_kg, melhor.reps
ORDER BY ultima_vez DESC, lower(e.name);

-- name: BuscarExercicio :one
SELECT id, name, muscle_group, equipment, load_unit, reps_unit,
       load_step_kg AS load_step_kg, per_side
FROM exercises
WHERE id = $1 AND user_id = $2;

-- name: HistoricoDoExercicio :many
-- Todas as séries do exercício, do treino mais antigo para o mais novo.
SELECT ws.id AS sessao_id, ws.started_at, ws.imported, pw.name AS treino,
       sl.load_kg, sl.reps, sl.rir
FROM set_logs sl
JOIN session_exercises se ON se.id = sl.session_exercise_id AND se.user_id = sl.user_id
JOIN workout_sessions ws  ON ws.id = se.session_id AND ws.user_id = se.user_id
LEFT JOIN plan_workouts pw ON pw.id = ws.plan_workout_id AND pw.user_id = ws.user_id
WHERE sl.user_id = @user_id AND se.exercise_id = @exercise_id
  AND ws.finished_at IS NOT NULL AND sl.reps IS NOT NULL
ORDER BY ws.started_at, ws.id, se.position, sl.set_number;
