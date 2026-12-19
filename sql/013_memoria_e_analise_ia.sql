-- 013_memoria_e_analise_ia.sql
--
-- O que muda: memória indexada das notas de treino/regulagem para RAG híbrido (busca lexical
-- em português + vetor denso real[]) e cache da revisão semanal assistida por IA.
-- Por quê: cruzar observações de dor, execução e ajustes sem depender de extensão externa
-- ausente em postgres:18-alpine, e evitar gasto repetido de cota gratuita na revisão semanal (#53).
-- Ordem em relação ao deploy: antes (o pacote internal/ia usa estas tabelas).
-- Se for revertido: o índice de memória e o cache de revisões semanais se perdem (as notas
-- originais continuam em workout_sessions, session_exercises e exercises).

CREATE TABLE training_memories (
    id          bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    -- Identifica a origem (ex.: sessao:42, item_sessao:18, regulagem:7) para atualizar sem duplicar.
    source_key  text        NOT NULL,
    kind        text        NOT NULL CHECK (kind IN ('sessao', 'exercicio', 'regulagem')),
    title       text        NOT NULL CHECK (btrim(title) <> ''),
    content     text        NOT NULL CHECK (btrim(content) <> ''),
    exercise_id bigint,
    -- Treino de origem das notas de sessão e de exercício; NULL para regulagem do aparelho.
    session_id  bigint,
    occurred_at timestamptz NOT NULL DEFAULT now(),
    -- Vetor denso opcional (ex.: gemini-embedding-001 em 768 dimensões). Fica NULL quando
    -- nenhuma chave de embeddings está configurada, degradando para busca lexical.
    embedding   real[],
    updated_at  timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (exercise_id, user_id) REFERENCES exercises (id, user_id)
        ON DELETE SET NULL (exercise_id),
    FOREIGN KEY (session_id, user_id) REFERENCES workout_sessions (id, user_id)
        ON DELETE CASCADE,
    UNIQUE (user_id, source_key)
);

CREATE INDEX training_memories_por_usuario ON training_memories (user_id, occurred_at DESC);
CREATE INDEX training_memories_por_exercicio ON training_memories (user_id, exercise_id, occurred_at DESC)
    WHERE exercise_id IS NOT NULL;
CREATE INDEX training_memories_busca_pt ON training_memories
    USING GIN (to_tsvector('portuguese', title || ' ' || content));

CREATE TABLE ai_weekly_reviews (
    user_id      uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    week_start   date        NOT NULL CHECK (extract(isodow FROM week_start) = 1),
    provider     text        NOT NULL,
    summary_json jsonb       NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, week_start)
);

-- Conferência:
-- SELECT to_regclass('training_memories'), to_regclass('ai_weekly_reviews');
