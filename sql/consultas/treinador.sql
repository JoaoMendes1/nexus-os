-- Treinador: motivos das faltas e grupos em pausa. As regras ficam no Go
-- (internal/academia/treinador.go).

-- name: SalvarMotivoDaFalta :exec
INSERT INTO absence_reasons (user_id, day, reason) VALUES (@user_id, @day, @reason)
ON CONFLICT (user_id, day) DO UPDATE SET reason = EXCLUDED.reason, created_at = now();

-- name: MotivosDasFaltas :many
SELECT day, reason FROM absence_reasons
WHERE user_id = @user_id AND day >= @de
ORDER BY day;

-- name: PausarGrupo :exec
INSERT INTO muscle_pauses (user_id, muscle_group, until) VALUES (@user_id, @muscle_group, @until)
ON CONFLICT (user_id, muscle_group) DO UPDATE SET until = EXCLUDED.until;

-- name: RetomarGrupo :execrows
DELETE FROM muscle_pauses WHERE user_id = @user_id AND muscle_group = @muscle_group;

-- name: PausasEmVigor :many
SELECT muscle_group, until FROM muscle_pauses
WHERE user_id = @user_id AND until >= @hoje
ORDER BY muscle_group;
