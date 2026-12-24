-- 024_semana_adaptada.sql
--
-- O que muda: quantos treinos a pessoa quer fazer numa semana específica (adapted_weeks) e o nome
-- do treino montado para essa semana (workout_sessions.variation).
-- Por quê: numa semana de 3 ou 4 treinos, um plano de 6 deixava músculos de fora. O app monta
-- treinos com os exercícios do próprio plano, e o plano continua como está.
-- Ordem em relação ao deploy: antes (o código novo lê a tabela e a coluna).
-- Se for revertido: some a escolha da semana, e o treino montado aparece como treino livre.

CREATE TABLE adapted_weeks (
    user_id uuid     NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    week    date     NOT NULL CHECK (EXTRACT(ISODOW FROM week) = 1), -- a segunda-feira
    days    smallint NOT NULL CHECK (days BETWEEN 1 AND 7),
    PRIMARY KEY (user_id, week)
);

-- NULL: treino do plano ou treino livre.
ALTER TABLE workout_sessions
    ADD COLUMN variation text CHECK (btrim(variation) <> ''),
    ADD CONSTRAINT workout_sessions_plano_ou_variacao CHECK (plan_workout_id IS NULL OR variation IS NULL);

-- Conferência (rodar depois de aplicar):
-- INSERT INTO adapted_weeks (user_id, week, days) SELECT id, '2026-12-22', 3 FROM users; -- deve falhar (terça)
