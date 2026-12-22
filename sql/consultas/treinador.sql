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
INSERT INTO muscle_pauses (user_id, muscle_group, until, kind, alert, easy_until)
VALUES (@user_id, @muscle_group, @until, @kind, @alert, sqlc.narg(easy_until))
ON CONFLICT (user_id, muscle_group) DO UPDATE
SET until = EXCLUDED.until, kind = EXCLUDED.kind, alert = EXCLUDED.alert, easy_until = EXCLUDED.easy_until;

-- name: RetomarGrupo :execrows
DELETE FROM muscle_pauses WHERE user_id = @user_id AND muscle_group = @muscle_group;

-- Em pausa ou ainda na volta aos poucos.
-- name: PausasEmVigor :many
SELECT muscle_group, until, kind, alert, easy_until FROM muscle_pauses
WHERE user_id = @user_id AND (until >= @hoje OR easy_until >= @hoje)
ORDER BY muscle_group;

-- name: SalvarCheckin :exec
INSERT INTO daily_checkins (user_id, day, sleep, energy) VALUES (@user_id, @day, @sleep, @energy)
ON CONFLICT (user_id, day) DO UPDATE SET sleep = EXCLUDED.sleep, energy = EXCLUDED.energy;

-- name: CheckinDoDia :one
SELECT sleep, energy FROM daily_checkins WHERE user_id = @user_id AND day = @day;

-- Quantos treinos a pessoa quer numa semana, quando não é a meta de sempre.
-- name: EscolherDiasDaSemana :exec
INSERT INTO adapted_weeks (user_id, week, days) VALUES (@user_id, @week, @days)
ON CONFLICT (user_id, week) DO UPDATE SET days = EXCLUDED.days;

-- name: VoltarAoPlanoNaSemana :exec
DELETE FROM adapted_weeks WHERE user_id = @user_id AND week = @week;

-- name: SemanasComDiasEscolhidos :many
SELECT week, days FROM adapted_weeks WHERE user_id = @user_id AND week >= @de ORDER BY week;
