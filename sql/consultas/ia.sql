-- Memória de treino para o RAG híbrido e cache da revisão semanal por IA.
-- Toda consulta filtra por user_id.

-- name: SalvarMemoriaTreino :exec
-- Texto novo zera o vetor: o indexador recalcula depois, e a busca nunca usa vetor de texto antigo.
INSERT INTO training_memories (user_id, source_key, kind, title, content, exercise_id, session_id, occurred_at, updated_at)
VALUES (@user_id, @source_key, @kind, @title, @content, sqlc.narg(exercise_id), sqlc.narg(session_id), @occurred_at, now())
ON CONFLICT (user_id, source_key) DO UPDATE
SET kind = EXCLUDED.kind,
    title = EXCLUDED.title,
    content = EXCLUDED.content,
    exercise_id = EXCLUDED.exercise_id,
    session_id = EXCLUDED.session_id,
    occurred_at = EXCLUDED.occurred_at,
    embedding = CASE
        WHEN training_memories.title = EXCLUDED.title AND training_memories.content = EXCLUDED.content
        THEN training_memories.embedding
    END,
    updated_at = now();

-- name: ApagarMemoriaTreino :exec
DELETE FROM training_memories
WHERE user_id = @user_id AND source_key = @source_key;

-- name: ApagarMemoriasDaSessaoExceto :exec
DELETE FROM training_memories
WHERE user_id = @user_id AND session_id = @session_id
  AND NOT (source_key = ANY (@manter::text[]));

-- name: NotasDosItensDaSessao :many
SELECT se.id, se.exercise_id, e.name AS exercicio, se.notes
FROM session_exercises se
JOIN exercises e ON e.id = se.exercise_id AND e.user_id = se.user_id
WHERE se.user_id = @user_id AND se.session_id = @session_id
  AND se.notes IS NOT NULL AND btrim(se.notes) <> ''
ORDER BY se.position;

-- name: BuscarMemoriasLexico :many
SELECT id, source_key, kind, title, content, exercise_id, occurred_at,
       ts_rank_cd(to_tsvector('portuguese', title || ' ' || content),
                  websearch_to_tsquery('portuguese', @busca))::float8 AS rank_lexico
FROM training_memories
WHERE user_id = @user_id
  AND to_tsvector('portuguese', title || ' ' || content) @@ websearch_to_tsquery('portuguese', @busca)
ORDER BY rank_lexico DESC, occurred_at DESC
LIMIT @limite;

-- name: ListarMemoriasDoUsuario :many
SELECT id, source_key, kind, title, content, exercise_id, occurred_at, embedding
FROM training_memories
WHERE user_id = @user_id
ORDER BY occurred_at DESC, id DESC
LIMIT @limite;

-- name: MemoriasSemVetor :many
SELECT id, title, content
FROM training_memories
WHERE user_id = @user_id AND embedding IS NULL
ORDER BY occurred_at DESC, id DESC
LIMIT @limite;

-- name: UsuariosComMemoriaSemVetor :many
SELECT DISTINCT user_id FROM training_memories WHERE embedding IS NULL;

-- name: DefinirVetorDaMemoria :exec
-- Só grava se o texto não mudou desde a leitura, para não ligar um vetor velho a um texto novo.
UPDATE training_memories
SET embedding = @embedding::real[]
WHERE id = @id AND user_id = @user_id AND title = @title AND content = @content;

-- O lembrete do treino ao vivo. Nota de treino importado fica de fora: ela explica como o
-- registro foi transcrito, não o que a pessoa quis lembrar. A busca e o histórico a mantêm.
-- name: MemoriasRecentesDoExercicio :many
SELECT tm.id, tm.source_key, tm.kind, tm.title, tm.content, tm.occurred_at
FROM training_memories tm
WHERE tm.user_id = @user_id AND tm.exercise_id = @exercise_id
  AND NOT EXISTS (SELECT 1 FROM workout_sessions ws
                  WHERE ws.id = tm.session_id AND ws.user_id = tm.user_id AND ws.imported)
ORDER BY tm.occurred_at DESC, tm.id DESC
LIMIT 3;

-- name: SessoesComNotasSemMemoria :many
SELECT ws.id, ws.user_id, ws.started_at, ws.notes
FROM workout_sessions ws
WHERE ws.finished_at IS NOT NULL
  AND ((ws.notes IS NOT NULL AND btrim(ws.notes) <> '')
       OR EXISTS (SELECT 1 FROM session_exercises se
                  WHERE se.session_id = ws.id AND se.user_id = ws.user_id
                    AND se.notes IS NOT NULL AND btrim(se.notes) <> ''))
  AND NOT EXISTS (
      SELECT 1 FROM training_memories tm
      WHERE tm.user_id = ws.user_id AND tm.session_id = ws.id
  )
ORDER BY ws.started_at;

-- name: ExerciciosComRegulagemSemMemoria :many
SELECT e.id, e.user_id, e.name, e.setup_notes
FROM exercises e
WHERE e.setup_notes IS NOT NULL AND btrim(e.setup_notes) <> ''
  AND NOT EXISTS (
      SELECT 1 FROM training_memories tm
      WHERE tm.user_id = e.user_id AND tm.source_key = 'regulagem:' || e.id
  );

-- name: BuscarAnaliseSemanalIA :one
SELECT provider, summary_json, created_at
FROM ai_weekly_reviews
WHERE user_id = @user_id AND week_start = @week_start;

-- name: SalvarAnaliseSemanalIA :exec
INSERT INTO ai_weekly_reviews (user_id, week_start, provider, summary_json, created_at)
VALUES (@user_id, @week_start, @provider, @summary_json, now())
ON CONFLICT (user_id, week_start) DO UPDATE
SET provider = EXCLUDED.provider,
    summary_json = EXCLUDED.summary_json,
    created_at = now();
