-- name: CriarTokenMCP :one
INSERT INTO mcp_tokens (user_id, name, token_hash, scopes) VALUES ($1, $2, $3, $4)
RETURNING id, created_at;

-- name: ListarTokensMCP :many
-- app_claude: conexão OAuth feita pelo app do Claude (celular, claude.ai, Desktop), não um
-- token de Ajustes nem um OAuth do Claude Code (loopback). O menu usa isso para abrir o
-- Claude direto em vez de mandar para Ajustes.
SELECT t.id, t.name, t.scopes, t.created_at, t.last_used_at,
       COALESCE(sqlc.arg(callback_do_claude)::text = ANY (c.redirect_uris), false)::boolean AS app_claude
FROM mcp_tokens t
LEFT JOIN oauth_clients c ON c.id = t.oauth_client_id
WHERE t.user_id = sqlc.arg(user_id) AND t.revoked_at IS NULL ORDER BY t.created_at DESC;

-- name: RevogarTokenMCP :execrows
UPDATE mcp_tokens SET revoked_at = now() WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL;

-- name: UsarTokenMCP :one
-- Confere o token e marca o uso, numa ida ao banco só.
UPDATE mcp_tokens SET last_used_at = now()
WHERE token_hash = $1 AND revoked_at IS NULL
RETURNING id, user_id, scopes;

-- name: RegistrarAcaoMCP :exec
INSERT INTO mcp_actions (user_id, token_id, tool, arguments, ok, error)
VALUES ($1, $2, $3, $4, $5, sqlc.narg(error));

-- name: UltimasAcoesMCP :many
SELECT a.tool, a.arguments, a.ok, a.error, a.created_at, t.name AS token_name
FROM mcp_actions a JOIN mcp_tokens t ON t.id = a.token_id AND t.user_id = a.user_id
WHERE a.user_id = $1 ORDER BY a.created_at DESC LIMIT $2;
