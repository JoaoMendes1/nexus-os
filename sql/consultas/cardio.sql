-- Cardio (#23): atividades com tipo e duração num dia. A agenda mostra o dia como "atividade"
-- (descanso ativo), não "faltou".

-- name: RegistrarCardio :one
INSERT INTO cardio_sessions (user_id, day, kind, minutes, notes)
VALUES (@user_id, @day, @kind, @minutes, @notes)
RETURNING id, day, kind, minutes, notes;

-- name: CardioDoPeriodo :many
SELECT id, day, kind, minutes, notes FROM cardio_sessions
WHERE user_id = @user_id AND day >= @de AND day <= @ate
ORDER BY day, id;

-- name: ApagarCardio :execrows
DELETE FROM cardio_sessions WHERE user_id = @user_id AND id = @id;
