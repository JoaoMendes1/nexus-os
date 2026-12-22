-- Avisos no celular (internal/avisos).

-- Duas subidas ao mesmo tempo gravam um par só: a segunda não troca a chave da primeira.
-- name: GuardarChavesPush :exec
INSERT INTO push_keys (public_key, private_key) VALUES (@public_key, @private_key)
ON CONFLICT DO NOTHING;

-- name: ChavesPush :one
SELECT public_key, private_key FROM push_keys;

-- O endereço identifica o navegador do aparelho: quem entrou nele por último é o dono.
-- name: SalvarAparelho :exec
INSERT INTO push_devices (user_id, endpoint, p256dh, auth) VALUES (@user_id, @endpoint, @p256dh, @auth)
ON CONFLICT (endpoint) DO UPDATE SET user_id = EXCLUDED.user_id, p256dh = EXCLUDED.p256dh, auth = EXCLUDED.auth;

-- name: ApagarAparelho :execrows
DELETE FROM push_devices WHERE user_id = @user_id AND endpoint = @endpoint;

-- name: AparelhosDoUsuario :many
SELECT endpoint, p256dh, auth FROM push_devices WHERE user_id = $1 ORDER BY id;

-- name: HoraDoAviso :one
SELECT send_at FROM push_settings WHERE user_id = $1;

-- name: SalvarHoraDoAviso :exec
INSERT INTO push_settings (user_id, send_at) VALUES (@user_id, @send_at)
ON CONFLICT (user_id) DO UPDATE SET send_at = EXCLUDED.send_at;

-- Quem tem aparelho, passou do seu minuto do dia dentro da janela e ainda falta avisar hoje.
-- name: UsuariosParaAvisar :many
SELECT u.id FROM users u
LEFT JOIN push_settings p ON p.user_id = u.id
WHERE EXISTS (SELECT 1 FROM push_devices d WHERE d.user_id = u.id)
  AND p.last_sent IS DISTINCT FROM sqlc.arg(hoje)::date
  AND COALESCE(p.send_at, 1080) <= sqlc.arg(minuto)::int
  AND COALESCE(p.send_at, 1080) > sqlc.arg(minuto)::int - sqlc.arg(janela)::int;

-- name: MarcarAvisado :exec
INSERT INTO push_settings (user_id, last_sent) VALUES (@user_id, @last_sent)
ON CONFLICT (user_id) DO UPDATE SET last_sent = EXCLUDED.last_sent;
