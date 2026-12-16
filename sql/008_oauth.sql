-- 008_oauth.sql
--
-- O que muda: login OAuth para o app do Claude (celular, web, Desktop) usar o servidor MCP.
-- Por quê: o app do Claude não aceita colar um token; ele conecta por OAuth 2.1 com PKCE e
-- registro dinâmico de cliente. Detalhes em docs/ARQUITETURA.md ("Login do app do Claude").
-- Ordem em relação ao deploy: antes (o código novo usa as tabelas).
-- Se for revertido: as conexões feitas pelo app do Claude deixam de valer; os tokens
-- criados em Ajustes continuam.
--
-- Uma conexão autorizada é uma linha de mcp_tokens, com oauth_client_id preenchido e sem
-- token_hash: aparece em Ajustes como os outros tokens, revoga-se do mesmo jeito, e o
-- registro de ações aponta para ela. Os tokens de acesso e de renovação dela ficam em
-- oauth_tokens e morrem junto quando ela é revogada.

-- Clientes registrados pelo próprio app do Claude (RFC 7591). Não é dado de usuário: o
-- registro é anônimo, e só a autorização liga um usuário ao cliente.
CREATE TABLE oauth_clients (
    id            text        PRIMARY KEY,
    name          text        NOT NULL CHECK (btrim(name) <> '' AND length(name) <= 60),
    redirect_uris text[]      NOT NULL CHECK (cardinality(redirect_uris) BETWEEN 1 AND 10),
    created_at    timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE mcp_tokens
    ADD COLUMN oauth_client_id text REFERENCES oauth_clients (id) ON DELETE SET NULL,
    ALTER COLUMN token_hash DROP NOT NULL,
    -- Token de Ajustes tem hash; conexão OAuth nasce sem ele (os tokens dela ficam à parte).
    ADD CONSTRAINT mcp_tokens_hash_ou_oauth CHECK (token_hash IS NOT NULL OR oauth_client_id IS NOT NULL);

-- Código de autorização: vale uma vez, por poucos minutos, e só com o code_verifier do PKCE.
CREATE TABLE oauth_codes (
    code_hash      bytea       PRIMARY KEY CHECK (length(code_hash) = 32),
    user_id        uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    client_id      text        NOT NULL REFERENCES oauth_clients (id) ON DELETE CASCADE,
    redirect_uri   text        NOT NULL,
    code_challenge text        NOT NULL,
    scopes         text[]      NOT NULL,
    expires_at     timestamptz NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now()
);

-- Tokens de acesso (curtos) e de renovação (trocados a cada uso) de uma conexão.
CREATE TABLE oauth_tokens (
    token_hash    bytea       PRIMARY KEY CHECK (length(token_hash) = 32),
    user_id       uuid        NOT NULL,
    connection_id bigint      NOT NULL,
    kind          text        NOT NULL CHECK (kind IN ('acesso', 'renovacao')),
    expires_at    timestamptz NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (connection_id, user_id) REFERENCES mcp_tokens (id, user_id) ON DELETE CASCADE
);

CREATE INDEX oauth_tokens_por_conexao ON oauth_tokens (connection_id);

-- Conferência: SELECT count(*) FROM oauth_clients;  -- 0 num banco novo
