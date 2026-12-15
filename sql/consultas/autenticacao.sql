-- Consultas de login. O sqlc gera as funções Go em internal/db a partir daqui
-- (ver sqlc.yaml). Depois de mudar este arquivo: docker compose run --rm sqlc

-- name: ContarUsuarios :one
SELECT count(*) FROM users;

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
