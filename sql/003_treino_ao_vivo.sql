-- 003_treino_ao_vivo.sql
--
-- O que muda: descanso planejado por exercício do plano e no máximo um treino em andamento
-- por usuário.
-- Por quê: sessão de treino ao vivo (docs/ARQUITETURA.md, "Treino ao vivo").
-- Ordem em relação ao deploy: antes (o código novo usa a coluna e conta com o índice).
-- Se for revertido: o timer volta ao descanso padrão e o banco deixa de impedir dois treinos
-- abertos ao mesmo tempo. Nenhum registro de treino se perde.

-- Descanso entre séries, em segundos. NULL: o app usa o padrão (90 s). O plano do piloto
-- usa 2 a 3 min nos compostos e 60 a 90 s nos isoladores.
ALTER TABLE plan_exercises ADD COLUMN rest_seconds integer
    CHECK (rest_seconds BETWEEN 10 AND 900);

-- Um treino em andamento por usuário: "o treino atual" nunca é ambíguo, e dois toques em
-- "Começar" não abrem duas sessões. Sessões importadas já chegam concluídas.
CREATE UNIQUE INDEX workout_sessions_uma_aberta ON workout_sessions (user_id)
    WHERE finished_at IS NULL;

-- Conferência (rodar depois de aplicar):
-- SELECT column_name FROM information_schema.columns
--  WHERE table_name = 'plan_exercises' AND column_name = 'rest_seconds';   -- 1 linha
-- SELECT indexname FROM pg_indexes WHERE indexname = 'workout_sessions_uma_aberta'; -- 1 linha
