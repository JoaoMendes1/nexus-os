-- 006_mcp.sql
--
-- O que muda: tokens do servidor MCP e o registro de cada ação feita por ele.
-- Por quê: o Claude registra treino por conversa (docs/ARQUITETURA.md, "Servidor MCP"), com
-- token próprio, escopo limitado e rastro do que fez (AGENTS.md).
-- Ordem em relação ao deploy: antes (o código novo usa as tabelas).
-- Se for revertido: os tokens deixam de valer e o registro das ações some.

-- Só o SHA-256 do token fica no banco, como na sessão e nos códigos de recuperação.
CREATE TABLE mcp_tokens (
    id           bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id      uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name         text        NOT NULL CHECK (btrim(name) <> '' AND length(name) <= 60),
    token_hash   bytea       NOT NULL UNIQUE CHECK (length(token_hash) = 32),
    -- "ler": consultar; "registrar": também começar treino e registrar série.
    scopes       text[]      NOT NULL CHECK (scopes <@ ARRAY['ler', 'registrar']::text[] AND cardinality(scopes) > 0),
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz,
    -- Revogado não volta a valer; a linha fica para o registro das ações apontar para ela.
    revoked_at   timestamptz,
    UNIQUE (id, user_id)
);

CREATE INDEX mcp_tokens_por_usuario ON mcp_tokens (user_id);

-- Toda chamada de ferramenta, com o que foi pedido e como terminou.
CREATE TABLE mcp_actions (
    id         bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_id   bigint      NOT NULL,
    tool       text        NOT NULL,
    arguments  jsonb       NOT NULL,
    ok         boolean     NOT NULL,
    error      text,
    created_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (token_id, user_id) REFERENCES mcp_tokens (id, user_id) ON DELETE CASCADE
);

CREATE INDEX mcp_actions_por_usuario ON mcp_actions (user_id, created_at DESC);

-- Conferência: SELECT count(*) FROM mcp_tokens;  -- 0 num banco novo
