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

-- name: UltimosCreditos :many
SELECT x.attribute, x.amount, x.reason, e.occurred_at
FROM xp_ledger x JOIN events e ON e.id = x.event_id AND e.user_id = x.user_id
WHERE x.user_id = $1
ORDER BY x.created_at DESC, x.id DESC
LIMIT $2;
