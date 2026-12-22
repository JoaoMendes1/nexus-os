-- 021_pular_e_juntar_exercicio.sql
--
-- O que muda: motivo de um exercício pulado no treino (session_exercises.skip_reason) e os
-- nomes que um exercício absorveu ao ser juntado com um cadastro repetido (exercises.merged_names).
-- Por quê: sem o motivo, exercício não feito vira um buraco sem explicação no histórico; e o
-- mesmo aparelho cadastrado com dois nomes divide o histórico e a sugestão de carga.
-- O número pula de 013 para 021 porque 014 e 020 já são de outras branches; o migrate aplica
-- o que falta, em qualquer ordem de chegada.
-- Ordem em relação ao deploy: antes (o código novo lê e grava estas colunas).
-- Se for revertido: os motivos e os nomes antigos se perdem; séries e notas continuam.

-- NULL: não foi pulado. Um exercício com séries também pode ter motivo: parou no meio.
ALTER TABLE session_exercises
    ADD COLUMN skip_reason text CHECK (btrim(skip_reason) <> '' AND length(skip_reason) <= 200);

ALTER TABLE exercises
    ADD COLUMN merged_names text[] NOT NULL DEFAULT '{}';

-- Conferência (rodar depois de aplicar):
-- SELECT table_name, column_name FROM information_schema.columns
--  WHERE column_name IN ('skip_reason', 'merged_names');   -- 2 linhas
