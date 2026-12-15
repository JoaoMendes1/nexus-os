-- name: CriarTokenMCP :one
INSERT INTO mcp_tokens (user_id, name, token_hash, scopes) VALUES ($1, $2, $3, $4)
RETURNING id, created_at;

-- name: ListarTokensMCP :many
SELECT id, name, scopes, created_at, last_used_at FROM mcp_tokens
WHERE user_id = $1 AND revoked_at IS NULL ORDER BY created_at DESC;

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
