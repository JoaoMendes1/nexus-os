-- Consultas de login. O sqlc gera as funções Go em internal/db a partir daqui
-- (ver sqlc.yaml). Depois de mudar este arquivo: docker compose run --rm sqlc

-- name: ContarUsuarios :one
SELECT count(*) FROM users;

-- name: ListarIDsDeUsuarios :many
SELECT id FROM users ORDER BY created_at;

-- name: CriarUsuario :one
INSERT INTO users (id, display_name) VALUES ($1, $2)
RETURNING id, display_name;

-- name: BuscarUsuario :one
SELECT id, display_name FROM users WHERE id = $1;

-- name: ListarCredenciaisDoUsuario :many
SELECT id, data FROM credentials WHERE user_id = $1 ORDER BY created_at;

-- name: CriarCredencial :exec
INSERT INTO credentials (id, user_id, data, nickname) VALUES ($1, $2, $3, $4);

-- name: AtualizarCredencialUsada :exec
UPDATE credentials SET data = $2, last_used_at = now()
WHERE id = $1 AND user_id = $3;

-- name: CriarSessao :exec
INSERT INTO sessions (token_hash, user_id, expires_at, user_agent) VALUES ($1, $2, $3, $4);

-- name: BuscarSessaoValida :one
SELECT user_id, expires_at FROM sessions
WHERE token_hash = $1 AND expires_at > now();

-- name: MarcarSessaoVista :exec
UPDATE sessions SET last_seen_at = now() WHERE token_hash = $1;

-- name: ApagarSessao :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: ApagarSessoesVencidas :exec
DELETE FROM sessions WHERE expires_at <= now();

-- Códigos de recuperação

-- name: ApagarCodigosDeRecuperacao :exec
DELETE FROM recovery_codes WHERE user_id = $1;

-- name: CriarCodigoDeRecuperacao :exec
INSERT INTO recovery_codes (code_hash, user_id) VALUES ($1, $2);

-- Usa o código numa operação só: dois pedidos com o mesmo código não entram os dois.
-- name: UsarCodigoDeRecuperacao :one
UPDATE recovery_codes SET used_at = now()
WHERE code_hash = $1 AND used_at IS NULL
RETURNING user_id;

-- name: ContarCodigosDeRecuperacao :one
SELECT count(*) FILTER (WHERE used_at IS NULL) AS restantes, count(*) AS total
FROM recovery_codes WHERE user_id = $1;
