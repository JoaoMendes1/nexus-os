-- 022_reposicao.sql
--
-- O que muda: quantas séries um exercício reposto pede no treino (session_exercises.makeup_sets).
-- Por quê: o que faltou num treino volta em outro da mesma semana, com menos séries que no plano.
-- Esse exercício não faz parte do treino do plano em que entrou, então a meta não sai de lá.
-- Ordem em relação ao deploy: antes (o código novo lê e grava a coluna).
-- Se for revertido: o exercício reposto continua no treino com as séries feitas, só sem meta.

-- NULL: exercício normal do treino.
ALTER TABLE session_exercises
    ADD COLUMN makeup_sets smallint CHECK (makeup_sets BETWEEN 1 AND 20);

-- Conferência (rodar depois de aplicar):
-- SELECT count(*) FROM information_schema.columns
--  WHERE table_name = 'session_exercises' AND column_name = 'makeup_sets';   -- 1
