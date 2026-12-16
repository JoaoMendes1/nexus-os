-- 001_academia.sql
--
-- O que muda: cria os usuários e as tabelas do módulo academia (catálogo de exercícios,
-- plano de treino e registro do que foi feito).
-- Por quê: é o schema do MVP, descrito no docs/ARQUITETURA.md.
-- Ordem em relação ao deploy: antes (o código novo depende destas tabelas). O cmd/migrate
-- aplica sozinho, antes de o app subir.
-- Se for revertido: todo dado de treino se perde. Não há volta sem backup.
--
-- Decisões que valem para o arquivo todo:
-- - Toda tabela de dado de usuário tem user_id, mesmo as filhas. A chave estrangeira das
--   filhas usa o par (id, user_id) do pai: o banco recusa ligar um registro a um pai de
--   outro usuário, mesmo que o código erre.
-- - NULL quer dizer "não informado". O registro guarda só o que foi dito; nunca se completa
--   com zero.
-- - Carga em kg, no total, com duas casas (polia com pino de 2,3 kg, halter de 5,7 kg).

CREATE TABLE users (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Catálogo

CREATE TABLE exercises (
    id           bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id      uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name         text        NOT NULL CHECK (btrim(name) <> ''),
    muscle_group text,
    equipment    text,
    -- kg: a carga é anotada em kg. peso_corporal: barra fixa, prancha (progride por reps ou tempo).
    load_unit    text        NOT NULL DEFAULT 'kg' CHECK (load_unit IN ('kg', 'peso_corporal')),
    -- reps: repetições. segundos: exercícios por tempo, como a prancha.
    reps_unit    text        NOT NULL DEFAULT 'reps' CHECK (reps_unit IN ('reps', 'segundos')),
    -- Menor salto de carga do aparelho (pino da polia, anilha). Usado na sugestão de carga.
    load_step_kg numeric(6,2) CHECK (load_step_kg > 0),
    -- Aparelho com carga por lado (leg press, supino com anilhas). load_kg continua o total.
    per_side     boolean     NOT NULL DEFAULT false,
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, name),
    UNIQUE (id, user_id)
);

-- Plano: o que se pretende fazer. Mudar o plano nunca altera o registro.

CREATE TABLE workout_plans (
    id         bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name       text        NOT NULL CHECK (btrim(name) <> ''),
    active     boolean     NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, user_id)
);

-- Um plano ativo por usuário: o "próximo treino" sai dele.
CREATE UNIQUE INDEX workout_plans_um_ativo ON workout_plans (user_id) WHERE active;

CREATE TABLE plan_workouts (
    id       bigint  GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id  uuid    NOT NULL,
    plan_id  bigint  NOT NULL,
    name     text    NOT NULL CHECK (btrim(name) <> ''),
    -- Posição na sequência (Push A = 1, Pull A = 2...). O próximo treino segue a sequência,
    -- não o dia da semana.
    sequence integer NOT NULL CHECK (sequence > 0),
    FOREIGN KEY (plan_id, user_id) REFERENCES workout_plans (id, user_id) ON DELETE CASCADE,
    UNIQUE (plan_id, sequence),
    UNIQUE (id, user_id)
);

CREATE TABLE plan_exercises (
    id                  bigint        GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id             uuid          NOT NULL,
    plan_workout_id     bigint        NOT NULL,
    exercise_id         bigint        NOT NULL,
    position            integer       NOT NULL CHECK (position > 0),
    sets                integer       NOT NULL CHECK (sets > 0),
    reps_min            integer       NOT NULL CHECK (reps_min > 0),
    reps_max            integer       NOT NULL,
    target_load_kg      numeric(6,2)  CHECK (target_load_kg >= 0),
    -- Progressão dupla ligada por exercício; desligada quando o foco é execução.
    suggest_progression boolean       NOT NULL DEFAULT true,
    notes               text,
    FOREIGN KEY (plan_workout_id, user_id) REFERENCES plan_workouts (id, user_id) ON DELETE CASCADE,
    FOREIGN KEY (exercise_id, user_id) REFERENCES exercises (id, user_id),
    CHECK (reps_max >= reps_min),
    UNIQUE (plan_workout_id, position)
);

-- Registro: o que foi feito, série por série. set_logs é a fonte da verdade.

CREATE TABLE workout_sessions (
    id              bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id         uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    -- NULL quando o treino não veio de um plano, ou quando o treino do plano foi apagado.
    plan_workout_id bigint,
    started_at      timestamptz NOT NULL,
    finished_at     timestamptz,
    -- Sessão vinda da importação do histórico: entra como dado, mas não rende XP.
    imported        boolean     NOT NULL DEFAULT false,
    notes           text,
    FOREIGN KEY (plan_workout_id, user_id) REFERENCES plan_workouts (id, user_id)
        ON DELETE SET NULL (plan_workout_id),
    CHECK (finished_at IS NULL OR finished_at >= started_at),
    UNIQUE (id, user_id)
);

CREATE INDEX workout_sessions_por_usuario ON workout_sessions (user_id, started_at DESC);

CREATE TABLE session_exercises (
    id                          bigint  GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id                     uuid    NOT NULL,
    session_id                  bigint  NOT NULL,
    exercise_id                 bigint  NOT NULL,
    position                    integer NOT NULL CHECK (position > 0),
    -- Preenchido quando o exercício do plano foi trocado por um substituto.
    substituted_from_exercise_id bigint,
    notes                       text,
    FOREIGN KEY (session_id, user_id) REFERENCES workout_sessions (id, user_id) ON DELETE CASCADE,
    FOREIGN KEY (exercise_id, user_id) REFERENCES exercises (id, user_id),
    FOREIGN KEY (substituted_from_exercise_id, user_id) REFERENCES exercises (id, user_id),
    UNIQUE (session_id, position),
    UNIQUE (id, user_id)
);

-- Serve o "última vez": as séries do mesmo exercício no treino anterior.
CREATE INDEX session_exercises_por_exercicio ON session_exercises (user_id, exercise_id);

CREATE TABLE set_logs (
    id                  bigint       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id             uuid         NOT NULL,
    session_exercise_id bigint       NOT NULL,
    set_number          integer      NOT NULL CHECK (set_number > 0),
    -- Carga total em kg; NULL quando não informada.
    load_kg             numeric(6,2) CHECK (load_kg >= 0),
    -- Repetições, ou segundos se o exercício for por tempo; NULL quando não informadas.
    reps                integer      CHECK (reps >= 0),
    -- Repetições em reserva, só quando o usuário informar.
    rir                 integer      CHECK (rir >= 0),
    created_at          timestamptz  NOT NULL DEFAULT now(),
    FOREIGN KEY (session_exercise_id, user_id) REFERENCES session_exercises (id, user_id) ON DELETE CASCADE,
    UNIQUE (session_exercise_id, set_number)
);

-- Conferência (rodar depois de aplicar):
-- SELECT table_name FROM information_schema.tables
--  WHERE table_schema = 'public' AND table_name IN ('users', 'exercises', 'workout_plans',
--        'plan_workouts', 'plan_exercises', 'workout_sessions', 'session_exercises', 'set_logs')
--  ORDER BY 1;   -- 8 linhas
-- Vínculo entre usuários recusado (deve dar erro de chave estrangeira):
-- INSERT INTO plan_workouts (user_id, plan_id, name, sequence)
--   VALUES ('<outro usuário>', <plano de um usuário>, 'X', 1);
