-- 007_prioridades.sql
--
-- O que muda: o plano guarda os grupos musculares prioritários (ex.: Pernas, Antebraço).
-- Por quê: a recomendação do treino do dia pesa as prioridades do plano (#14,
-- docs/DECISIONS.md). Fica no plano porque prioridade muda quando o plano muda.
-- Ordem em relação ao deploy: antes (o código novo lê a coluna).
-- Se for revertido: a recomendação deixa de considerar prioridades.

ALTER TABLE workout_plans
    ADD COLUMN priority_groups text[] NOT NULL DEFAULT '{}';
