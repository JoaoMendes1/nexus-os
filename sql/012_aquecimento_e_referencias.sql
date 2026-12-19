-- 012_aquecimento_e_referencias.sql
--
-- O que muda: marcação de série de aquecimento em set_logs e campos de referência visual e
-- técnica em exercises (músculos secundários, link de vídeo, regulagem do aparelho,
-- instruções curtas e tipo da foto própria salva em disco).
-- Por quê: séries de aquecimento precisam ficar registradas sem distorcer a progressão dupla
-- nem o volume semanal (#51); exercícios passam a ter referência em 3 camadas (#17).
-- Ordem em relação ao deploy: antes (o código novo lê e grava estas colunas).
-- Se for revertido: a marca de aquecimento e os metadados de referência se perdem.

ALTER TABLE set_logs
    ADD COLUMN warmup boolean NOT NULL DEFAULT false;

ALTER TABLE exercises
    ADD COLUMN secondary_muscles text[] NOT NULL DEFAULT '{}',
    ADD COLUMN video_url         text   CHECK (video_url IS NULL OR (video_url ~ '^https://' AND length(video_url) <= 500)),
    ADD COLUMN setup_notes       text   CHECK (setup_notes IS NULL OR length(setup_notes) <= 500),
    ADD COLUMN instructions      text   CHECK (instructions IS NULL OR length(instructions) <= 2000),
    ADD COLUMN photo_mime        text   CHECK (photo_mime IS NULL OR photo_mime IN ('image/webp', 'image/jpeg', 'image/png'));

-- Conferência:
-- SELECT column_name FROM information_schema.columns
--  WHERE table_name = 'set_logs' AND column_name = 'warmup';
-- SELECT column_name FROM information_schema.columns
--  WHERE table_name = 'exercises' AND column_name IN ('secondary_muscles', 'video_url', 'setup_notes', 'instructions', 'photo_mime');
