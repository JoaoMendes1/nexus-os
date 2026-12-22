-- 020_medidas_corpo.sql
--
-- O que muda: medidas do corpo por dia (peso, altura e contornos em cm: braço, cintura...).
-- Por quê: a tela Corpo mostra um boneco 3D com as medidas do usuário e como elas mudaram.
-- Uma linha por medida, e não uma coluna por medida: ninguém mede tudo todo dia, e uma medida
-- nova (punho, tornozelo) entra só mudando a lista do CHECK. Altura fica aqui também, para o
-- app ter um jeito só de guardar e corrigir.
-- O número 020 deixa 014 a 019 livres para outro trabalho em paralelo; o migrate aceita lacuna.
-- Ordem em relação ao deploy: antes (o código novo lê a tabela).
-- Se for revertido: as medidas registradas se perdem; nada mais depende delas.

CREATE TABLE body_measurements (
    user_id    uuid         NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    day        date         NOT NULL,
    kind       text         NOT NULL CHECK (kind IN (
        'peso', 'altura', 'pescoco', 'ombros', 'peito', 'cintura', 'abdomen', 'quadril',
        'braco_d', 'braco_e', 'antebraco_d', 'antebraco_e', 'coxa_d', 'coxa_e', 'panturrilha_d', 'panturrilha_e'
    )),
    -- kg no peso, cm no resto.
    value      numeric(5,2) NOT NULL CHECK (value > 0),
    updated_at timestamptz  NOT NULL DEFAULT now(),
    -- Uma medida de cada tipo por dia: medir de novo no mesmo dia corrige a anterior.
    PRIMARY KEY (user_id, day, kind)
);

-- Conferência: a tabela existe e recusa tipo desconhecido (o INSERT precisa falhar no CHECK).
-- SELECT count(*) FROM body_measurements;
-- BEGIN; INSERT INTO body_measurements (user_id, day, kind, value) SELECT id, current_date, 'orelha', 10 FROM users LIMIT 1; ROLLBACK;
