-- 005_xp.sql
--
-- O que muda: eventos dos módulos e o extrato de XP.
-- Por quê: motor único de gamificação (docs/GAMIFICACAO.md). O módulo grava o evento; o
-- motor decide o XP. O nível não é guardado: sai da soma do extrato.
-- Ordem em relação ao deploy: antes (o código novo grava nestas tabelas).
-- Se for revertido: o XP e o histórico de eventos se perdem. Os treinos ficam.

CREATE TABLE events (
    id          bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    -- Ex.: workout.session_finished
    type        text        NOT NULL CHECK (type ~ '^[a-z]+\.[a-z_]+$'),
    -- Identifica o fato que gerou o evento (ex.: session:42): o mesmo fato nunca vira dois
    -- eventos, nem dois créditos de XP.
    source_key  text        NOT NULL,
    payload     jsonb       NOT NULL DEFAULT '{}',
    occurred_at timestamptz NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, type, source_key),
    UNIQUE (id, user_id)
);

CREATE TABLE xp_ledger (
    id         bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    uuid        NOT NULL,
    event_id   bigint      NOT NULL,
    attribute  text        NOT NULL CHECK (attribute IN ('forca', 'disciplina', 'riqueza', 'mente', 'aventura')),
    amount     integer     NOT NULL CHECK (amount > 0),
    -- Regra que deu o XP (ex.: treino_concluido), para o extrato explicar cada ponto.
    reason     text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (event_id, user_id) REFERENCES events (id, user_id) ON DELETE CASCADE
);

CREATE INDEX xp_ledger_por_usuario ON xp_ledger (user_id, created_at DESC);

-- Conferência: SELECT count(*) FROM events; SELECT count(*) FROM xp_ledger;  -- 0 e 0
