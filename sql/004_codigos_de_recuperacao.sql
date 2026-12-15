-- 004_codigos_de_recuperacao.sql
--
-- O que muda: códigos de recuperação, a reserva para quando as passkeys se perdem.
-- Por quê: sem eles, perder o celular é perder a conta (docs/ARQUITETURA.md, "Autenticação").
-- Ordem em relação ao deploy: antes (o código novo usa a tabela).
-- Se for revertido: os códigos somem; quem perder a passkey fica sem entrada.

-- Só o SHA-256 do código fica no banco, como no token da sessão. O código tem cerca de 78
-- bits aleatórios: não há como adivinhar pelo hash, então não precisa de hash lento.
CREATE TABLE recovery_codes (
    code_hash  bytea       PRIMARY KEY CHECK (length(code_hash) = 32),
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    -- Cada código vale uma vez.
    used_at    timestamptz
);

CREATE INDEX recovery_codes_por_usuario ON recovery_codes (user_id);

-- Conferência: SELECT count(*) FROM recovery_codes;  -- 0 num banco novo
