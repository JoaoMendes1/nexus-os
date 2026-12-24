-- Consultas da academia. Toda consulta filtra por user_id: o id do usuário vem da sessão,
-- e um registro de outro usuário simplesmente não aparece (o app responde 404).
-- Carga: o banco guarda numeric (exato); o Go lê e escreve float8, com no máximo 2 casas.

-- Catálogo

-- name: ListarExercicios :many
SELECT id, name, muscle_group, secondary_muscles, equipment, load_unit, reps_unit,
       load_step_kg AS load_step_kg, per_side, video_url, setup_notes, instructions,
       (photo_mime IS NOT NULL)::boolean AS has_photo, merged_names
FROM exercises
WHERE user_id = $1
ORDER BY lower(name);

-- name: CriarExercicio :one
INSERT INTO exercises (user_id, name, muscle_group, secondary_muscles, equipment, load_unit, reps_unit,
                       load_step_kg, per_side, video_url, setup_notes, instructions)
VALUES (@user_id, @name, sqlc.narg(muscle_group), @secondary_muscles, sqlc.narg(equipment), @load_unit, @reps_unit,
        sqlc.narg(load_step_kg), @per_side, sqlc.narg(video_url), sqlc.narg(setup_notes), sqlc.narg(instructions))
RETURNING id;

-- name: AtualizarExercicio :execrows
UPDATE exercises
SET name = @name,
    muscle_group = sqlc.narg(muscle_group),
    secondary_muscles = @secondary_muscles,
    equipment = sqlc.narg(equipment),
    load_unit = @load_unit,
    reps_unit = @reps_unit,
    load_step_kg = sqlc.narg(load_step_kg),
    per_side = @per_side,
    video_url = sqlc.narg(video_url),
    setup_notes = sqlc.narg(setup_notes),
    instructions = sqlc.narg(instructions)
WHERE id = @id AND user_id = @user_id;

-- name: DefinirFotoDoExercicio :execrows
UPDATE exercises
SET photo_mime = sqlc.narg(photo_mime)
WHERE id = @id AND user_id = @user_id;

-- name: FotoDoExercicio :one
SELECT photo_mime
FROM exercises
WHERE id = $1 AND user_id = $2;

-- name: ExercicioExiste :one
SELECT EXISTS (SELECT 1 FROM exercises WHERE id = $1 AND user_id = $2);

-- Plano

-- name: ListarTreinosDoPlanoAtivo :many
SELECT pw.id, pw.name, pw.sequence, wp.name AS plan_name
FROM plan_workouts pw
JOIN workout_plans wp ON wp.id = pw.plan_id AND wp.user_id = pw.user_id
WHERE pw.user_id = $1 AND wp.active
ORDER BY pw.sequence;

-- name: TreinoDoPlanoExiste :one
SELECT EXISTS (SELECT 1 FROM plan_workouts WHERE id = $1 AND user_id = $2);

-- Sessão

-- name: CriarSessaoDeTreino :one
INSERT INTO workout_sessions (user_id, plan_workout_id, variation, started_at)
VALUES (@user_id, sqlc.narg(plan_workout_id), sqlc.narg(variation), now())
RETURNING id;

-- name: AdicionarExercicioNaSessao :one
INSERT INTO session_exercises (user_id, session_id, exercise_id, position, makeup_sets, target_sets, hold_load,
                               skip_reason, trim_choice)
VALUES (@user_id, @session_id, @exercise_id,
        (SELECT COALESCE(max(position), 0) + 1 FROM session_exercises
          WHERE session_id = @session_id AND user_id = @user_id),
        sqlc.narg(makeup_sets), sqlc.narg(target_sets), @hold_load,
        sqlc.narg(skip_reason), sqlc.narg(trim_choice))
RETURNING id;

-- name: BuscarSessaoAberta :one
SELECT ws.id, ws.started_at, pw.name AS plan_workout_name, ws.variation
FROM workout_sessions ws
LEFT JOIN plan_workouts pw ON pw.id = ws.plan_workout_id AND pw.user_id = ws.user_id
WHERE ws.user_id = $1 AND ws.finished_at IS NULL;

-- name: SessaoEstaAberta :one
SELECT EXISTS (SELECT 1 FROM workout_sessions
                WHERE id = $1 AND user_id = $2 AND finished_at IS NULL);

-- O alvo vem do plano, pelo exercício original e não pela posição: a versão curta e o corte por
-- pausa tiram exercícios e mudam as posições. Exercício reposto (makeup_sets) busca a faixa e a
-- carga em outro treino do plano ativo, como os de um treino da semana adaptada (variation). Um adicionado na hora, fora do plano, não tem alvo; um
-- trocado por substituto mantém séries e reps do original.
-- name: ListarExerciciosDaSessao :many
SELECT se.id, se.position, se.exercise_id, se.substituted_from_exercise_id, se.skip_reason, se.notes, se.makeup_sets,
       se.target_sets AS own_target_sets, se.hold_load, se.trim_choice,
       e.name, e.muscle_group, e.secondary_muscles, e.equipment, e.load_unit, e.reps_unit,
       e.load_step_kg AS load_step_kg, e.per_side, e.video_url, e.setup_notes, e.instructions,
       (e.photo_mime IS NOT NULL)::boolean AS has_photo,
       orig.name AS substituted_from_name,
       pe.sets AS target_sets, pe.reps_min AS target_reps_min, pe.reps_max AS target_reps_max,
       pe.target_load_kg AS target_load_kg, pe.rest_seconds AS target_rest_seconds,
       pe.notes AS target_notes, pe.suggest_progression AS target_suggest_progression
FROM session_exercises se
JOIN workout_sessions ws ON ws.id = se.session_id AND ws.user_id = se.user_id
JOIN exercises e ON e.id = se.exercise_id AND e.user_id = se.user_id
LEFT JOIN exercises orig ON orig.id = se.substituted_from_exercise_id AND orig.user_id = se.user_id
LEFT JOIN plan_exercises pe ON pe.user_id = se.user_id AND pe.id = (
    SELECT p.id FROM plan_exercises p
    JOIN plan_workouts pw ON pw.id = p.plan_workout_id AND pw.user_id = p.user_id
    JOIN workout_plans wp ON wp.id = pw.plan_id AND wp.user_id = pw.user_id
    WHERE p.user_id = se.user_id
      AND p.exercise_id = COALESCE(se.substituted_from_exercise_id, se.exercise_id)
      AND CASE WHEN se.makeup_sets IS NULL AND ws.variation IS NULL THEN p.plan_workout_id = ws.plan_workout_id ELSE wp.active END
    ORDER BY (ws.variation IS NULL AND p.position = se.position) DESC, pw.sequence, p.position, p.id
    LIMIT 1)
WHERE se.session_id = $1 AND se.user_id = $2
ORDER BY se.position;

-- name: ListarSeriesDaSessao :many
SELECT sl.id, sl.session_exercise_id, sl.set_number, sl.load_kg AS load_kg, sl.reps, sl.rir, sl.warmup
FROM set_logs sl
JOIN session_exercises se ON se.id = sl.session_exercise_id AND se.user_id = sl.user_id
WHERE se.session_id = $1 AND sl.user_id = $2
ORDER BY se.position, sl.set_number;

-- "Última vez": para cada exercício da sessão, as séries dele no treino concluído mais
-- recente (importado ou não) em que ele teve alguma série.
-- name: UltimaVezDosExerciciosDaSessao :many
SELECT atual.exercise_id, ant.started_at, ant.imported, se2.notes AS notas_exercicio, sl.set_number,
       sl.load_kg AS load_kg, sl.reps, sl.rir, sl.warmup
FROM (SELECT DISTINCT se.exercise_id FROM session_exercises se
       WHERE se.session_id = @session_id AND se.user_id = @user_id) atual
CROSS JOIN LATERAL (
    SELECT ws.id, ws.started_at, ws.imported
    FROM workout_sessions ws
    JOIN session_exercises se ON se.session_id = ws.id AND se.user_id = ws.user_id
    WHERE ws.user_id = @user_id AND ws.id <> @session_id AND ws.finished_at IS NOT NULL
      AND se.exercise_id = atual.exercise_id
      AND EXISTS (SELECT 1 FROM set_logs s WHERE s.session_exercise_id = se.id)
    ORDER BY ws.started_at DESC
    LIMIT 1
) ant
JOIN session_exercises se2 ON se2.session_id = ant.id AND se2.user_id = @user_id
     AND se2.exercise_id = atual.exercise_id
JOIN set_logs sl ON sl.session_exercise_id = se2.id AND sl.user_id = @user_id
ORDER BY atual.exercise_id, se2.position, sl.set_number;

-- Todo exercício com peso já registrado, com as séries do treino concluído mais recente em que
-- isso aconteceu. Serve de referência para um exercício parecido que ainda não tem histórico.
-- name: UltimaVezComCarga :many
SELECT e.id AS exercise_id, e.name, e.muscle_group, e.equipment, e.load_unit, e.reps_unit, e.per_side,
       ant.started_at, ant.imported, se2.notes AS notas_exercicio, sl.set_number,
       sl.load_kg AS load_kg, sl.reps, sl.rir, sl.warmup
FROM exercises e
CROSS JOIN LATERAL (
    SELECT ws.id, ws.started_at, ws.imported
    FROM workout_sessions ws
    JOIN session_exercises se ON se.session_id = ws.id AND se.user_id = ws.user_id
    WHERE ws.user_id = @user_id AND ws.finished_at IS NOT NULL
      AND se.exercise_id = e.id
      AND EXISTS (SELECT 1 FROM set_logs s
                   WHERE s.session_exercise_id = se.id AND s.load_kg IS NOT NULL AND NOT s.warmup)
    ORDER BY ws.started_at DESC
    LIMIT 1
) ant
JOIN session_exercises se2 ON se2.session_id = ant.id AND se2.user_id = @user_id AND se2.exercise_id = e.id
JOIN set_logs sl ON sl.session_exercise_id = se2.id AND sl.user_id = @user_id
WHERE e.user_id = @user_id AND e.load_unit = 'kg'
ORDER BY e.id, se2.position, sl.set_number;

-- name: BuscarExercicioDaSessao :one
SELECT se.session_id, se.exercise_id,
       (SELECT count(*) FROM set_logs sl WHERE sl.session_exercise_id = se.id) AS total_series
FROM session_exercises se
JOIN workout_sessions ws ON ws.id = se.session_id AND ws.user_id = se.user_id
WHERE se.id = $1 AND se.user_id = $2 AND ws.finished_at IS NULL;

-- Trocar de volta para o exercício original apaga a marca de substituição.
-- name: TrocarExercicioDaSessao :exec
UPDATE session_exercises
SET substituted_from_exercise_id = CASE
        WHEN COALESCE(substituted_from_exercise_id, exercise_id) = @exercise_id THEN NULL
        ELSE COALESCE(substituted_from_exercise_id, exercise_id)
    END,
    exercise_id = @exercise_id
WHERE id = @id AND user_id = @user_id;

-- Pular e desfazer (motivo NULL). Só em treino aberto. Desfazer um corte do app é querer fazer.
-- name: DefinirMotivoDePular :execrows
UPDATE session_exercises se SET skip_reason = sqlc.narg(motivo),
       trim_choice = CASE WHEN se.trim_choice = 'tirado' THEN 'mantido' ELSE se.trim_choice END
FROM workout_sessions ws
WHERE se.id = @id AND se.user_id = @user_id AND se.session_id = @session_id
  AND ws.id = se.session_id AND ws.user_id = se.user_id AND ws.finished_at IS NULL;

-- Aceitar ou recusar a sugestão de tirar um exercício por excesso. Só em treino aberto.
-- name: DecidirEnxugo :execrows
UPDATE session_exercises se SET trim_choice = @decisao::text, skip_reason = sqlc.narg(motivo)
FROM workout_sessions ws
WHERE se.id = @id AND se.user_id = @user_id AND se.session_id = @session_id
  AND ws.id = se.session_id AND ws.user_id = se.user_id AND ws.finished_at IS NULL;

-- A última decisão sobre cada exercício que o app sugeriu tirar, nos treinos concluídos.
-- name: DecisoesDeEnxugo :many
SELECT DISTINCT ON (se.exercise_id) se.exercise_id, se.trim_choice::text AS decisao
FROM session_exercises se
JOIN workout_sessions ws ON ws.id = se.session_id AND ws.user_id = se.user_id
WHERE se.user_id = @user_id AND se.trim_choice IS NOT NULL AND ws.finished_at IS NOT NULL AND ws.started_at >= @de
ORDER BY se.exercise_id, ws.started_at DESC, se.id DESC;

-- Observação do exercício (NULL apaga). Só em treino aberto.
-- name: DefinirObservacaoDoExercicio :execrows
UPDATE session_exercises se SET notes = sqlc.narg(observacao)
FROM workout_sessions ws
WHERE se.id = @id AND se.user_id = @user_id AND se.session_id = @session_id
  AND ws.id = se.session_id AND ws.user_id = se.user_id AND ws.finished_at IS NULL;

-- name: LimparMotivoDePular :exec
UPDATE session_exercises
SET skip_reason = NULL, trim_choice = CASE WHEN trim_choice = 'tirado' THEN 'mantido' ELSE trim_choice END
WHERE id = $1 AND user_id = $2 AND skip_reason IS NOT NULL;

-- name: RegistrarSerie :one
INSERT INTO set_logs (user_id, session_exercise_id, set_number, load_kg, reps, rir, warmup)
VALUES (@user_id, @session_exercise_id,
        (SELECT COALESCE(max(set_number), 0) + 1 FROM set_logs
          WHERE session_exercise_id = @session_exercise_id AND user_id = @user_id),
        sqlc.narg(load_kg), sqlc.narg(reps), sqlc.narg(rir), @warmup)
RETURNING id;

-- Só série de treino em andamento; is_last diz se é a última do exercício.
-- name: BuscarSerieAberta :one
SELECT sl.id, sl.session_exercise_id, sl.warmup,
       NOT EXISTS (SELECT 1 FROM set_logs o
                    WHERE o.session_exercise_id = sl.session_exercise_id
                      AND o.set_number > sl.set_number) AS is_last
FROM set_logs sl
JOIN session_exercises se ON se.id = sl.session_exercise_id AND se.user_id = sl.user_id
JOIN workout_sessions ws ON ws.id = se.session_id AND ws.user_id = se.user_id
WHERE sl.id = $1 AND sl.user_id = $2 AND ws.finished_at IS NULL;

-- name: CorrigirSerie :exec
UPDATE set_logs
SET load_kg = sqlc.narg(load_kg), reps = sqlc.narg(reps), rir = sqlc.narg(rir), warmup = @warmup
WHERE id = @id AND user_id = @user_id;

-- name: ApagarSerie :exec
DELETE FROM set_logs WHERE id = $1 AND user_id = $2;

-- Devolve o início: o dia do treino é o dia em que começou, mesmo se acabar depois da meia-noite.
-- name: ConcluirSessaoDeTreino :one
UPDATE workout_sessions SET finished_at = now(), notes = sqlc.narg(notes)
WHERE id = @id AND user_id = @user_id AND finished_at IS NULL
RETURNING started_at;

-- Descartar só vale para treino aberto e sem nenhuma série: nunca apaga registro feito.
-- name: DescartarSessaoDeTreino :execrows
DELETE FROM workout_sessions ws
WHERE ws.id = $1 AND ws.user_id = $2 AND ws.finished_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM set_logs sl
                   JOIN session_exercises se ON se.id = sl.session_exercise_id
                   WHERE se.session_id = ws.id);

-- Séries anteriores (de treinos concluídos, importados ou não) dos exercícios deste treino:
-- base para dizer se houve recorde pessoal e se o exercício melhorou desde a última vez.
-- "Anterior" é pela data do treino, não pela ordem de registro: um treino lançado depois
-- (ou importado) só se compara com o que veio antes dele.
-- name: SeriesAnterioresDosExerciciosDaSessao :many
SELECT se.exercise_id, sl.load_kg, sl.reps, sl.warmup, ws.id AS session_id, ws.started_at
FROM set_logs sl
JOIN session_exercises se ON se.id = sl.session_exercise_id AND se.user_id = sl.user_id
JOIN workout_sessions ws ON ws.id = se.session_id AND ws.user_id = se.user_id
WHERE sl.user_id = @user_id AND ws.id <> @session_id AND ws.finished_at IS NOT NULL
  AND (ws.started_at, ws.id) < (SELECT w2.started_at, w2.id FROM workout_sessions w2
                                 WHERE w2.id = @session_id AND w2.user_id = @user_id)
  AND se.exercise_id IN (SELECT s2.exercise_id FROM session_exercises s2
                          WHERE s2.session_id = @session_id AND s2.user_id = @user_id);

-- name: BuscarSessaoParaConcluir :one
SELECT started_at FROM workout_sessions WHERE id = $1 AND user_id = $2 AND finished_at IS NULL;

-- Treino registrado depois de feito (#15): já nasce concluído, na hora informada.
-- name: CriarSessaoConcluida :one
INSERT INTO workout_sessions (user_id, plan_workout_id, variation, started_at, finished_at, notes)
VALUES (@user_id, sqlc.narg(plan_workout_id), sqlc.narg(variation), @quando, @quando, sqlc.narg(notes))
RETURNING id;

-- Fatos para a gamificação (docs/GAMIFICACAO.md): o treino do plano a que a sessão pertence
-- e quantas séries cada exercício dele pede.
-- name: TreinoDoPlanoDaSessao :one
SELECT plan_workout_id FROM workout_sessions WHERE id = $1 AND user_id = $2;

-- name: SeriesPrevistasDoTreinoDoPlano :many
SELECT exercise_id, sets FROM plan_exercises
WHERE plan_workout_id = $1 AND user_id = $2;

-- O que um treino da semana adaptada pedia de cada exercício.
-- name: SeriesPedidasNoTreinoAdaptado :many
SELECT se.exercise_id, se.target_sets::int AS sets FROM session_exercises se
JOIN workout_sessions ws ON ws.id = se.session_id AND ws.user_id = se.user_id
WHERE ws.id = $1 AND ws.user_id = $2 AND ws.variation IS NOT NULL AND se.target_sets IS NOT NULL;

-- Treinos concluídos que ainda não passaram pelo motor de XP (ex.: importados antes de o
-- histórico render XP), do mais antigo ao mais novo: a ordem decide recordes e "um por dia".
-- name: SessoesSemXP :many
SELECT ws.id, ws.finished_at FROM workout_sessions ws
WHERE ws.user_id = $1 AND ws.finished_at IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM events e
                   WHERE e.user_id = ws.user_id AND e.type = 'workout.session_finished'
                     AND e.source_key = 'sessao:' || ws.id)
ORDER BY ws.started_at, ws.id;

-- name: UsuariosComSessaoSemXP :many
SELECT DISTINCT ws.user_id FROM workout_sessions ws
WHERE ws.finished_at IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM events e
                   WHERE e.user_id = ws.user_id AND e.type = 'workout.session_finished'
                     AND e.source_key = 'sessao:' || ws.id);

-- Editar treino já registrado. Só treino concluído: o aberto se corrige na tela do
-- treino ao vivo. FOR UPDATE segura o treino até o fim da transação da edição.
-- name: BuscarTreinoConcluido :one
SELECT ws.id, ws.started_at, ws.finished_at, ws.plan_workout_id, pw.name AS treino, ws.variation, ws.imported, ws.notes
FROM workout_sessions ws
LEFT JOIN plan_workouts pw ON pw.id = ws.plan_workout_id AND pw.user_id = ws.user_id
WHERE ws.id = $1 AND ws.user_id = $2 AND ws.finished_at IS NOT NULL
FOR UPDATE OF ws;

-- name: ItensDoTreinoConcluido :many
SELECT se.id, se.exercise_id, se.notes, se.skip_reason,
       (SELECT count(*) FROM set_logs sl WHERE sl.session_exercise_id = se.id) AS total_series,
       e.name, e.muscle_group, e.secondary_muscles, e.equipment, e.load_unit, e.reps_unit,
       e.load_step_kg AS load_step_kg, e.per_side, e.video_url, e.setup_notes, e.instructions,
       (e.photo_mime IS NOT NULL)::boolean AS has_photo
FROM session_exercises se
JOIN exercises e ON e.id = se.exercise_id AND e.user_id = se.user_id
WHERE se.session_id = $1 AND se.user_id = $2
ORDER BY se.position;

-- Afasta as posições antes de reordenar: UNIQUE (session_id, position) não é adiável, e
-- trocar 1 com 2 direto bateria na regra. O que ficar afastado no fim saiu do treino.
-- name: AfastarPosicoesDaSessao :exec
UPDATE session_exercises SET position = position + 100000
WHERE session_id = $1 AND user_id = $2;

-- name: PosicionarItemDaSessao :exec
UPDATE session_exercises SET position = @position
WHERE id = @id AND user_id = @user_id;

-- name: InserirExercicioNaPosicao :one
INSERT INTO session_exercises (user_id, session_id, exercise_id, position)
VALUES (@user_id, @session_id, @exercise_id, @position)
RETURNING id;

-- name: ApagarItensAfastados :exec
DELETE FROM session_exercises
WHERE session_id = $1 AND user_id = $2 AND position > 100000;

-- name: ApagarSeriesDaSessao :exec
DELETE FROM set_logs sl
USING session_exercises se
WHERE se.id = sl.session_exercise_id AND se.user_id = sl.user_id
  AND se.session_id = $1 AND sl.user_id = $2;

-- name: AtualizarTreinoConcluido :exec
UPDATE workout_sessions
SET plan_workout_id = sqlc.narg(plan_workout_id),
    variation = CASE WHEN sqlc.narg(plan_workout_id)::bigint IS NULL THEN variation END, notes = sqlc.narg(notes),
    started_at = @started_at, finished_at = @finished_at
WHERE id = @id AND user_id = @user_id AND finished_at IS NOT NULL;

-- Quantas repetições ainda sobravam numa série de um treino já concluído.
-- name: AnotarSobra :execrows
UPDATE set_logs sl SET rir = @rir
FROM session_exercises se
JOIN workout_sessions ws ON ws.id = se.session_id AND ws.user_id = se.user_id
WHERE sl.id = @id AND sl.user_id = @user_id
  AND se.id = sl.session_exercise_id AND se.user_id = sl.user_id
  AND se.session_id = @session_id AND se.exercise_id = @exercise_id
  AND ws.finished_at IS NOT NULL AND NOT sl.warmup;
