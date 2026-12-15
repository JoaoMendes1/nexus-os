-- 002_autenticacao.sql
--
-- O que muda: nome de exibição do usuário, passkeys (credentials) e sessões de login.
-- Por quê: login com passkey (docs/ARQUITETURA.md, "Autenticação").
-- Ordem em relação ao deploy: antes (o código novo depende destas tabelas).
-- Se for revertido: todas as passkeys e sessões se perdem; o usuário precisa do código de
-- primeiro acesso para cadastrar uma passkey de novo.

ALTER TABLE users ADD COLUMN display_name text NOT NULL DEFAULT 'Jogador'
    CHECK (btrim(display_name) <> '' AND length(display_name) <= 60);

-- Uma linha por passkey. "data" guarda a credencial inteira como a biblioteca go-webauthn a
-- devolve (chave pública, contador, flags): o formato acompanha a biblioteca, sem uma
-- coluna por campo para manter em dia.
CREATE TABLE credentials (
    id           bytea       PRIMARY KEY,
    user_id      uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    data         jsonb       NOT NULL,
    nickname     text        CHECK (length(nickname) <= 60),
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz
);

CREATE INDEX credentials_por_usuario ON credentials (user_id);

-- Sessões de login. O banco guarda só o SHA-256 do token: quem lê o banco não consegue se
-- passar pelo usuário. Apagar a linha revoga a sessão na hora.
CREATE TABLE sessions (
    token_hash   bytea       PRIMARY KEY CHECK (length(token_hash) = 32),
    user_id      uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at   timestamptz NOT NULL DEFAULT now(),
    expires_at   timestamptz NOT NULL,
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    user_agent   text,
    CHECK (expires_at > created_at)
);

CREATE INDEX sessions_por_usuario ON sessions (user_id);

-- Conferência (rodar depois de aplicar):
-- SELECT column_name FROM information_schema.columns
--  WHERE table_name = 'users' AND column_name = 'display_name';     -- 1 linha
-- SELECT to_regclass('credentials'), to_regclass('sessions');       -- os dois preenchidos
