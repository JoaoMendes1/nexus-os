-- 014_treinador.sql
--
-- O que muda: o motivo de cada falta, os grupos musculares em pausa por dor, e os avisos no
-- celular (chaves do servidor, aparelhos cadastrados e o horário de cada usuário).
-- Por quê: o treinador do Início pergunta por que o usuário faltou e reage à resposta; a
-- pausa muda a recomendação do treino do dia; o aviso chega sem o app aberto.
-- Ordem em relação ao deploy: antes (o código novo lê as tabelas).
-- Se for revertido: some o motivo das faltas, as pausas deixam de valer e cada aparelho
-- precisa ligar os avisos de novo.

CREATE TABLE absence_reasons (
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    day        date        NOT NULL,
    reason     text        NOT NULL CHECK (reason IN ('descanso', 'sem_tempo', 'cansaco', 'dor', 'compromisso', 'sem_vontade')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, day)
);

CREATE TABLE muscle_pauses (
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    muscle_group text NOT NULL CHECK (btrim(muscle_group) <> ''),
    -- Último dia da pausa, incluído. Vencida, a linha fica e não tem efeito.
    until        date NOT NULL,
    PRIMARY KEY (user_id, muscle_group)
);

-- Par de chaves VAPID, que identifica este servidor nos serviços de push. Uma linha só,
-- gerada pelo próprio servidor na primeira subida: ninguém precisa criar segredo à mão.
-- Trocar as chaves invalida todos os aparelhos cadastrados.
CREATE TABLE push_keys (
    only_row    boolean PRIMARY KEY DEFAULT true CHECK (only_row),
    public_key  text NOT NULL,
    private_key text NOT NULL
);

CREATE TABLE push_devices (
    id         bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    endpoint   text        NOT NULL UNIQUE CHECK (endpoint ~ '^https://' AND length(endpoint) <= 1000),
    p256dh     text        NOT NULL CHECK (length(p256dh) <= 200),
    auth       text        NOT NULL CHECK (length(auth) <= 100),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX push_devices_user_id_idx ON push_devices (user_id);

CREATE TABLE push_settings (
    user_id   uuid     PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    -- Minutos desde a meia-noite, no fuso do app (18:00 = 1080).
    send_at   smallint NOT NULL DEFAULT 1080 CHECK (send_at BETWEEN 0 AND 1439),
    -- Dia local do último aviso enviado: garante no máximo um por dia, mesmo se o servidor
    -- reiniciar.
    last_sent date
);

-- Conferência:
-- SELECT table_name FROM information_schema.tables WHERE table_name IN
--   ('absence_reasons', 'muscle_pauses', 'push_keys', 'push_devices', 'push_settings');
-- INSERT INTO push_keys VALUES (false, 'x', 'x'); -- deve falhar pelo CHECK
