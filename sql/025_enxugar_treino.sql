-- 025_enxugar_treino.sql
--
-- O que muda: a decisão sobre um exercício que o app tirou do treino por excesso de séries do
-- músculo (session_exercises.trim_choice).
-- Por quê: exercício tirado não é falta (não volta como reposição nem deixa o treino incompleto),
-- e quem quis fazer mesmo assim não deve ser contrariado de novo na semana seguinte.
-- Ordem em relação ao deploy: antes (o código novo lê e grava a coluna).
-- Se for revertido: os tirados voltam a contar como pulados comuns; séries e motivos continuam.

-- NULL: o app não sugeriu nada. 'tirado': saiu do treino. 'mantido': sugerido, e a pessoa quis fazer.
ALTER TABLE session_exercises
    ADD COLUMN trim_choice text CHECK (trim_choice IN ('tirado', 'mantido'));

-- Conferência (rodar depois de aplicar):
-- SELECT count(*) FROM information_schema.columns
--  WHERE table_name = 'session_exercises' AND column_name = 'trim_choice';   -- 1
