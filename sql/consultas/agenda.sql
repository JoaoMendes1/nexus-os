-- Agenda do mês (#21): os treinos feitos e os descansos de um período. A regra que decide
-- "faltou", "descanso" e "previsto" fica no Go (internal/academia/agenda.go).

-- Os treinos concluídos entre dois instantes, com o tamanho de cada um.
-- name: TreinosDoPeriodo :many
SELECT ws.id, ws.started_at, ws.finished_at, ws.imported, pw.name AS treino, ws.variation,
       (SELECT count(*) FROM session_exercises se
         WHERE se.session_id = ws.id AND se.user_id = ws.user_id)::int AS exercicios,
       (SELECT count(*) FROM set_logs sl
         JOIN session_exercises se ON se.id = sl.session_exercise_id AND se.user_id = sl.user_id
         WHERE se.session_id = ws.id AND se.user_id = ws.user_id)::int AS series
FROM workout_sessions ws
LEFT JOIN plan_workouts pw ON pw.id = ws.plan_workout_id AND pw.user_id = ws.user_id
WHERE ws.user_id = @user_id AND ws.finished_at IS NOT NULL
  AND ws.started_at >= @de AND ws.started_at < @ate
ORDER BY ws.started_at;

-- Os nomes dos exercícios de cada treino do período, na ordem feita, para o resumo do dia.
-- name: ExerciciosDosTreinosDoPeriodo :many
SELECT se.session_id, e.name
FROM session_exercises se
JOIN workout_sessions ws ON ws.id = se.session_id AND ws.user_id = se.user_id
JOIN exercises e ON e.id = se.exercise_id AND e.user_id = se.user_id
WHERE se.user_id = @user_id AND ws.finished_at IS NOT NULL
  AND ws.started_at >= @de AND ws.started_at < @ate
  AND EXISTS (SELECT 1 FROM set_logs sl WHERE sl.session_exercise_id = se.id)
ORDER BY se.session_id, se.position;

-- Os exercícios pulados e o motivo, inclusive os que tiveram alguma série antes de parar, e os
-- que ficaram no treino sem nenhuma série (motivo vazio). Treino importado fica de fora
-- do segundo caso: lá, sem série quer dizer que o registro original não informou.
-- name: PuladosDosTreinosDoPeriodo :many
SELECT se.session_id, e.name, COALESCE(se.skip_reason, '')::text AS motivo
FROM session_exercises se
JOIN workout_sessions ws ON ws.id = se.session_id AND ws.user_id = se.user_id
JOIN exercises e ON e.id = se.exercise_id AND e.user_id = se.user_id
WHERE se.user_id = @user_id AND ws.finished_at IS NOT NULL
  AND ws.started_at >= @de AND ws.started_at < @ate
  AND (se.skip_reason IS NOT NULL
       OR (NOT ws.imported
           AND NOT EXISTS (SELECT 1 FROM set_logs sl WHERE sl.session_exercise_id = se.id)))
ORDER BY se.session_id, se.position;

-- As observações anotadas em cada exercício. Treino importado fica de fora: lá as notas explicam
-- a transcrição do registro.
-- name: ObservacoesDosTreinosDoPeriodo :many
SELECT se.session_id, e.name, se.notes::text AS observacao
FROM session_exercises se
JOIN workout_sessions ws ON ws.id = se.session_id AND ws.user_id = se.user_id
JOIN exercises e ON e.id = se.exercise_id AND e.user_id = se.user_id
WHERE se.user_id = @user_id AND ws.finished_at IS NOT NULL AND NOT ws.imported
  AND ws.started_at >= @de AND ws.started_at < @ate
  AND btrim(se.notes) <> ''
ORDER BY se.session_id, se.position;

-- O primeiro treino concluído: antes dele, dia sem treino não é "faltou".
-- name: PrimeiroTreinoConcluido :one
SELECT min(started_at)::timestamptz AS primeiro FROM workout_sessions
WHERE user_id = $1 AND finished_at IS NOT NULL;

-- name: DescansosDoPeriodo :many
SELECT day, reason FROM rest_days
WHERE user_id = @user_id AND day >= @de AND day <= @ate
ORDER BY day;

-- name: MarcarDescanso :exec
INSERT INTO rest_days (user_id, day, reason) VALUES (@user_id, @day, @reason)
ON CONFLICT (user_id, day) DO UPDATE SET reason = EXCLUDED.reason;

-- name: DesmarcarDescanso :execrows
DELETE FROM rest_days WHERE user_id = @user_id AND day = @day;
