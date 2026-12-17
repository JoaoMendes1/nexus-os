-- 010_cardio.sql
--
-- O que muda: atividades de cardio (bicicleta, corrida, caminhada...) com tipo, duração e
-- dia, registradas pelo app ou pelo Claude ("domingo fiz 1h de bicicleta").
-- Por quê: dia de cardio sem musculação aparecia como "faltou" na agenda. Cardio não é treino
-- do plano (não tem séries nem grupos musculares), então tem tabela própria em vez de virar
-- uma workout_session sem séries. Guarda o dia local (date), como rest_days.
-- Ordem em relação ao deploy: antes (o código novo lê a tabela).
-- Se for revertido: os dias só com cardio voltam a aparecer como "faltou".

CREATE TABLE cardio_sessions (
    id         bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    day        date        NOT NULL,
    kind       text        NOT NULL CHECK (kind IN ('bicicleta', 'corrida', 'caminhada', 'natacao', 'eliptico', 'remo', 'outro')),
    minutes    integer     NOT NULL CHECK (minutes BETWEEN 1 AND 1440),
    notes      text        CHECK (notes IS NULL OR btrim(notes) <> ''),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX cardio_sessions_user_day ON cardio_sessions (user_id, day);
