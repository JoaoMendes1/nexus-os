-- 009_descansos.sql
--
-- O que muda: dias de descanso marcados pelo usuário, com motivo opcional ("Natal",
-- "queimadura de sol").
-- Por quê: a agenda do mês (#21) separa "descanso" de "faltou" e não prevê treino em dia de
-- descanso. Guarda só o dia local (date), porque descanso é do dia inteiro, não de uma hora.
-- Ordem em relação ao deploy: antes (o código novo lê a tabela).
-- Se for revertido: a agenda volta a mostrar esses dias como "faltou" ou "previsto".

CREATE TABLE rest_days (
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    day        date        NOT NULL,
    reason     text        CHECK (reason IS NULL OR btrim(reason) <> ''),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, day)
);
