-- 023_corpo_do_dia.sql
--
-- O que muda: esporte com esforço percebido (e mais tipos), esporte marcado ou de toda semana,
-- como a pessoa acordou (sono e disposição), o tipo de cada pausa por dor ou lesão com a volta
-- aos poucos, e a meta própria de um exercício da sessão (treino leve).
-- Por quê: o treino do dia passa a olhar tudo o que cansa o corpo, não só a musculação.
-- Ordem em relação ao deploy: antes (o código novo lê as colunas e tabelas).
-- Se for revertido: some o esforço das atividades, os esportes marcados e o registro de sono; as
-- pausas voltam a ser só grupo e data. Atividade de tipo novo precisa virar 'outro' antes.

ALTER TABLE cardio_sessions DROP CONSTRAINT cardio_sessions_kind_check;
ALTER TABLE cardio_sessions ADD CONSTRAINT cardio_sessions_kind_check CHECK (kind IN (
    'bicicleta', 'corrida', 'corrida_praia', 'caminhada', 'natacao', 'eliptico', 'remo',
    'futebol', 'futevolei', 'volei', 'volei_praia', 'basquete', 'tenis', 'beach_tennis', 'luta', 'outro'));
-- NULL: não informado. A conta do cansaço usa "médio", mas o registro não finge que foi dito.
ALTER TABLE cardio_sessions
    ADD COLUMN effort text CHECK (effort IN ('leve', 'medio', 'forte'));

-- Esporte que ainda vai acontecer: num dia (day) ou toda semana (weekday, 1 = segunda, 7 = domingo).
CREATE TABLE planned_activities (
    id          bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    day         date,
    weekday     smallint    CHECK (weekday BETWEEN 1 AND 7),
    kind        text        NOT NULL CHECK (btrim(kind) <> ''),
    minutes     integer     NOT NULL CHECK (minutes BETWEEN 1 AND 1440),
    effort      text        CHECK (effort IN ('leve', 'medio', 'forte')),
    -- Último dia em que a pessoa disse que não jogou: esse dia não é perguntado de novo.
    declined_on date,
    created_at  timestamptz NOT NULL DEFAULT now(),
    CHECK ((day IS NULL) <> (weekday IS NULL))
);
CREATE INDEX planned_activities_user_id_idx ON planned_activities (user_id);

CREATE TABLE daily_checkins (
    user_id uuid     NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    day     date     NOT NULL,
    sleep   smallint NOT NULL CHECK (sleep BETWEEN 1 AND 3),  -- 1 ruim, 2 normal, 3 bom
    energy  smallint NOT NULL CHECK (energy BETWEEN 1 AND 3), -- 1 baixa, 2 normal, 3 alta
    PRIMARY KEY (user_id, day)
);

-- muscle_group também aceita uma região (Joelho, Lombar...), que o Go traduz em exercícios.
ALTER TABLE muscle_pauses
    ADD COLUMN kind text NOT NULL DEFAULT 'dor' CHECK (kind IN ('dor', 'dor_muscular', 'lesao_leve', 'lesao')),
    -- Sinal de alerta informado: o app não marca data de volta sozinho.
    ADD COLUMN alert boolean NOT NULL DEFAULT false,
    -- Último dia da volta aos poucos, depois da pausa; NULL quando volta direto ao normal.
    ADD COLUMN easy_until date CHECK (easy_until >= until);

-- NULL: vale a meta do plano. hold_load: hoje a carga não sobe.
ALTER TABLE session_exercises
    ADD COLUMN target_sets smallint CHECK (target_sets BETWEEN 1 AND 20),
    ADD COLUMN hold_load boolean NOT NULL DEFAULT false;

-- Conferência (rodar depois de aplicar):
-- INSERT INTO planned_activities (user_id, kind, minutes) SELECT id, 'futebol', 60 FROM users; -- deve falhar
-- SELECT count(*) FROM information_schema.tables
--  WHERE table_name IN ('planned_activities', 'daily_checkins');   -- 2
