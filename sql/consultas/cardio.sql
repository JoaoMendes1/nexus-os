-- Cardio (#23): atividades com tipo e duração num dia. A agenda mostra o dia como "atividade"
-- (descanso ativo), não "faltou".

-- name: RegistrarCardio :one
INSERT INTO cardio_sessions (user_id, day, kind, minutes, notes, effort)
VALUES (@user_id, @day, @kind, @minutes, @notes, sqlc.narg(effort))
RETURNING id, day, kind, minutes, notes, effort;

-- name: CardioDoPeriodo :many
SELECT id, day, kind, minutes, notes, effort FROM cardio_sessions
WHERE user_id = @user_id AND day >= @de AND day <= @ate
ORDER BY day, id;

-- name: ApagarCardio :execrows
DELETE FROM cardio_sessions WHERE user_id = @user_id AND id = @id;

-- Esporte marcado para um dia ou de toda semana.
-- name: AtividadesPlanejadas :many
SELECT id, day, weekday, kind, minutes, effort, declined_on, created_at FROM planned_activities
WHERE user_id = @user_id AND (day IS NULL OR day >= @de)
ORDER BY weekday, day, id;

-- name: PlanejarAtividade :one
INSERT INTO planned_activities (user_id, day, weekday, kind, minutes, effort)
VALUES (@user_id, sqlc.narg(day), sqlc.narg(weekday), @kind, @minutes, sqlc.narg(effort))
RETURNING id;

-- name: ApagarAtividadePlanejada :execrows
DELETE FROM planned_activities WHERE user_id = @user_id AND id = @id;

-- name: RecusarAtividadePlanejada :execrows
UPDATE planned_activities SET declined_on = @dia::date WHERE user_id = @user_id AND id = @id;

-- O peso mais recente, para estimar calorias. Sem medida, sem estimativa.
-- name: PesoMaisRecente :one
SELECT value FROM body_measurements WHERE user_id = @user_id AND kind = 'peso'
ORDER BY day DESC LIMIT 1;
