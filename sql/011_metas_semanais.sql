-- 011_metas_semanais.sql
--
-- O que muda: a meta de dias de treino por semana, com histórico.
-- Por quê: a liga semanal (docs/GAMIFICACAO.md) sobe ou desce pela meta de cada semana. Mudar
-- a meta hoje não pode reescrever as semanas passadas, então cada meta vale a partir da
-- segunda-feira em que foi definida, até a próxima mudança. Sem linha, vale a meta padrão
-- de internal/xp/regras.json.
-- Ordem em relação ao deploy: antes (o código novo lê a tabela).
-- Se for revertido: volta a valer só a meta padrão.

CREATE TABLE weekly_goals (
    user_id    uuid     NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    -- Segunda-feira (no fuso do usuário) da primeira semana em que a meta vale.
    valid_from date     NOT NULL CHECK (extract(isodow FROM valid_from) = 1),
    days       smallint NOT NULL CHECK (days BETWEEN 1 AND 7),
    PRIMARY KEY (user_id, valid_from)
);
