-- Medidas do corpo: uma linha por medida e dia.

-- name: MedidasDoCorpo :many
SELECT day, kind, value FROM body_measurements
WHERE user_id = @user_id
ORDER BY day, kind;

-- name: SalvarMedida :exec
INSERT INTO body_measurements (user_id, day, kind, value)
VALUES (@user_id, @day, @kind, @value)
ON CONFLICT (user_id, day, kind) DO UPDATE SET value = EXCLUDED.value, updated_at = now();

-- name: ApagarMedida :execrows
DELETE FROM body_measurements WHERE user_id = @user_id AND day = @day AND kind = @kind;

-- name: ApagarMedidasDoDia :execrows
DELETE FROM body_measurements WHERE user_id = @user_id AND day = @day;
