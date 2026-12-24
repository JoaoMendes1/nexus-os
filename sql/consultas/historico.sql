-- Histórico por período: o que o Claude lê pela ferramenta `historico` do MCP. Traz
-- cada treino concluído com exercícios, séries e notas; inclusive exercício sem série
-- (só com nota), para o Claude ver que o exercício apareceu e por que ficou sem número.

-- name: SeriesDoPeriodo :many
SELECT ws.id AS sessao_id, ws.started_at, ws.imported, ws.notes AS notas_treino, pw.name AS treino, ws.variation,
       se.id AS item_id, e.name AS exercicio, e.per_side, se.notes AS notas_exercicio, se.skip_reason,
       sl.set_number, sl.load_kg, sl.reps, sl.rir, sl.warmup
FROM workout_sessions ws
LEFT JOIN plan_workouts pw     ON pw.id = ws.plan_workout_id AND pw.user_id = ws.user_id
LEFT JOIN session_exercises se ON se.session_id = ws.id AND se.user_id = ws.user_id
LEFT JOIN exercises e          ON e.id = se.exercise_id AND e.user_id = se.user_id
LEFT JOIN set_logs sl          ON sl.session_exercise_id = se.id AND sl.user_id = ws.user_id
WHERE ws.user_id = @user_id AND ws.finished_at IS NOT NULL
  AND ws.started_at >= @de AND ws.started_at < @ate
ORDER BY ws.started_at, ws.id, se.position, sl.set_number;

-- name: ResumoDoHistorico :one
-- Tudo o que existe, sem filtro de período: o Claude usa para saber se o que não vê está
-- fora do período pedido ou simplesmente não existe.
SELECT
    (SELECT count(*) FROM workout_sessions ws
      WHERE ws.user_id = @user_id AND ws.finished_at IS NOT NULL)::int AS treinos,
    (SELECT min(started_at) FROM workout_sessions ws
      WHERE ws.user_id = @user_id AND ws.finished_at IS NOT NULL)::timestamptz AS primeiro_treino,
    (SELECT max(started_at) FROM workout_sessions ws
      WHERE ws.user_id = @user_id AND ws.finished_at IS NOT NULL)::timestamptz AS ultimo_treino,
    (SELECT count(*) FROM cardio_sessions c WHERE c.user_id = @user_id)::int AS cardios,
    (SELECT min(day) FROM cardio_sessions c WHERE c.user_id = @user_id)::date AS primeiro_cardio,
    (SELECT max(day) FROM cardio_sessions c WHERE c.user_id = @user_id)::date AS ultimo_cardio;
