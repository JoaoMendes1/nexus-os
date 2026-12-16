-- Login OAuth do app do Claude (ver sql/008_oauth.sql).

-- name: RegistrarClienteOAuth :exec
INSERT INTO oauth_clients (id, name, redirect_uris) VALUES ($1, $2, $3);

-- Registro é anônimo: cliente de um dia atrás que nunca virou conexão é lixo.
-- name: LimparClientesOAuthParados :exec
DELETE FROM oauth_clients c
WHERE c.created_at < now() - interval '1 day'
  AND NOT EXISTS (SELECT 1 FROM mcp_tokens t WHERE t.oauth_client_id = c.id)
  AND NOT EXISTS (SELECT 1 FROM oauth_codes o WHERE o.client_id = c.id);

-- name: ContarClientesOAuth :one
SELECT count(*) FROM oauth_clients;

-- name: BuscarClienteOAuth :one
SELECT id, name, redirect_uris FROM oauth_clients WHERE id = $1;

-- name: CriarCodigoOAuth :exec
INSERT INTO oauth_codes (code_hash, user_id, client_id, redirect_uri, code_challenge, scopes, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- Apagar ao ler garante o uso único, mesmo com dois pedidos ao mesmo tempo.
-- name: UsarCodigoOAuth :one
DELETE FROM oauth_codes WHERE code_hash = $1
RETURNING user_id, client_id, redirect_uri, code_challenge, scopes, expires_at;

-- name: CriarConexaoOAuth :one
INSERT INTO mcp_tokens (user_id, name, scopes, oauth_client_id) VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: CriarTokenOAuth :exec
INSERT INTO oauth_tokens (token_hash, user_id, connection_id, kind, expires_at) VALUES ($1, $2, $3, $4, $5);

-- Confere o token de acesso e marca o uso da conexão, numa ida ao banco só.
-- name: UsarTokenDeAcessoOAuth :one
UPDATE mcp_tokens t SET last_used_at = now()
FROM oauth_tokens o
WHERE o.token_hash = sqlc.arg(hash)::bytea AND o.kind = 'acesso' AND o.expires_at > now()
  AND t.id = o.connection_id AND t.user_id = o.user_id AND t.revoked_at IS NULL
RETURNING t.id, t.user_id, t.scopes, o.expires_at;

-- O token de renovação vale uma vez: sai do banco no uso, e um novo entra no lugar. Usado
-- por outro cliente, também sai: quem o apresentou não devia tê-lo.
-- name: UsarTokenDeRenovacaoOAuth :one
WITH usado AS (
    DELETE FROM oauth_tokens
    WHERE token_hash = sqlc.arg(hash)::bytea AND kind = 'renovacao' AND expires_at > now()
    RETURNING connection_id, user_id
)
SELECT t.id, t.user_id, t.scopes
FROM usado u
JOIN mcp_tokens t ON t.id = u.connection_id AND t.user_id = u.user_id
WHERE t.revoked_at IS NULL AND t.oauth_client_id = @client_id::text;

-- name: ApagarTokensVencidosOAuth :exec
DELETE FROM oauth_tokens WHERE expires_at < now();

-- name: ApagarCodigosVencidosOAuth :exec
DELETE FROM oauth_codes WHERE expires_at < now();
