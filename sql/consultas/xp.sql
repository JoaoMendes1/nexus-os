-- Consultas do motor de XP (internal/xp).

-- Evento repetido (mesmo fato) não grava de novo: devolve nada.
-- name: GravarEvento :one
INSERT INTO events (user_id, type, source_key, payload, occurred_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, type, source_key) DO NOTHING
RETURNING id;

-- name: CreditarXP :exec
INSERT INTO xp_ledger (user_id, event_id, attribute, amount, reason) VALUES ($1, $2, $3, $4, $5);

-- Já houve crédito desta regra num evento deste tipo dentro do intervalo? (um por dia)
-- name: HouveCreditoNoIntervalo :one
SELECT EXISTS (
    SELECT 1 FROM xp_ledger x JOIN events e ON e.id = x.event_id AND e.user_id = x.user_id
    WHERE x.user_id = @user_id AND e.type = @type AND x.reason = @reason
      AND e.occurred_at >= @desde AND e.occurred_at < @ate
);

-- name: SomarXPPorAtributo :many
SELECT attribute, sum(amount)::bigint AS total FROM xp_ledger WHERE user_id = $1 GROUP BY attribute;

-- detalhe: o nome da missão, quando o crédito é de missão.
-- name: UltimosCreditos :many
SELECT x.attribute, x.amount, x.reason, e.occurred_at, COALESCE(e.payload->>'titulo', '')::text AS detalhe
FROM xp_ledger x JOIN events e ON e.id = x.event_id AND e.user_id = x.user_id
WHERE x.user_id = $1
ORDER BY x.created_at DESC, x.id DESC
LIMIT $2;

-- O XP rendido por tudo o que aconteceu num intervalo (o dia), na ordem em que foi creditado.
-- name: CreditosNoIntervalo :many
SELECT x.attribute, x.amount, x.reason
FROM xp_ledger x JOIN events e ON e.id = x.event_id AND e.user_id = x.user_id
WHERE x.user_id = @user_id AND e.occurred_at >= @desde AND e.occurred_at < @ate
ORDER BY x.id;

-- Treinos concluídos num intervalo (a semana): o motor tira deles as métricas das missões.
-- name: TreinosNoIntervalo :many
SELECT payload, occurred_at FROM events
WHERE user_id = @user_id AND type = 'workout.session_finished'
  AND occurred_at >= @desde AND occurred_at < @ate
ORDER BY occurred_at, id;

-- Quando houve treino com alguma série, desde sempre: dias por semana, para a liga.
-- name: MomentosDeTreino :many
SELECT occurred_at FROM events
WHERE user_id = $1 AND type = 'workout.session_finished'
  AND COALESCE((payload->>'series')::int, 0) > 0
ORDER BY occurred_at;

-- Eventos de um tipo com chave começando por um prefixo (ex.: as missões de uma semana).
-- name: ChavesDeEventos :many
SELECT source_key FROM events WHERE user_id = $1 AND type = $2 AND source_key LIKE @prefixo::text || '%';

-- name: MetasSemanais :many
SELECT valid_from, days FROM weekly_goals WHERE user_id = $1 ORDER BY valid_from;

-- name: SalvarMetaSemanal :exec
INSERT INTO weekly_goals (user_id, valid_from, days) VALUES ($1, $2, $3)
ON CONFLICT (user_id, valid_from) DO UPDATE SET days = EXCLUDED.days;

-- name: ResumoDeEventosDoUsuario :one
SELECT
    count(*) FILTER (WHERE type = 'workout.session_finished' AND COALESCE((payload->>'series')::int, 0) > 0)::int AS treinos,
    count(*) FILTER (WHERE type = 'workout.session_finished' AND COALESCE((payload->>'registro_exato')::boolean, false))::int AS treinos_exatos,
    count(*) FILTER (WHERE type = 'workout.session_finished' AND COALESCE((payload->>'completo')::boolean, false))::int AS treinos_completos,
    COALESCE(sum((payload->>'recordes')::int) FILTER (WHERE type = 'workout.session_finished'), 0)::int AS recordes,
    count(*) FILTER (WHERE type = 'week.goal_met')::int AS metas_semanais,
    count(*) FILTER (WHERE type = 'mission.completed')::int AS missoes_cumpridas,
    count(*) FILTER (WHERE type = 'activity.logged')::int AS dias_atividade
FROM events
WHERE user_id = $1;
