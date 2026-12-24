-- Juntar dois cadastros do mesmo aparelho (internal/academia/juntar.go): tudo o que aponta para
-- o que sai passa a apontar para o que fica, e o que sai é apagado. Roda numa transação só.

-- FOR UPDATE: nenhuma série nova entra num exercício que está sendo apagado.
-- name: TravarExerciciosParaJuntar :many
SELECT id, name, muscle_group, secondary_muscles, equipment, load_unit, reps_unit,
       load_step_kg AS load_step_kg, per_side, video_url, setup_notes, instructions,
       photo_mime, merged_names
FROM exercises
WHERE user_id = @user_id AND id = ANY (@ids::bigint[])
ORDER BY id
FOR UPDATE;

-- Treinos de qualquer plano que têm os dois: juntar deixaria o exercício repetido no treino.
-- name: TreinosDoPlanoComOsDois :many
SELECT DISTINCT pw.name
FROM plan_exercises a
JOIN plan_exercises b ON b.plan_workout_id = a.plan_workout_id AND b.user_id = a.user_id
     AND b.exercise_id = @fica
JOIN plan_workouts pw ON pw.id = a.plan_workout_id AND pw.user_id = a.user_id
WHERE a.user_id = @user_id AND a.exercise_id = @sai
ORDER BY pw.name;

-- name: ContarTreinosDoExercicio :one
SELECT count(DISTINCT se.session_id)::int AS treinos, count(sl.id)::int AS series
FROM session_exercises se
LEFT JOIN set_logs sl ON sl.session_exercise_id = se.id AND sl.user_id = se.user_id
WHERE se.user_id = $1 AND se.exercise_id = $2;

-- name: PassarPlanoParaOutroExercicio :exec
UPDATE plan_exercises SET exercise_id = @fica WHERE user_id = @user_id AND exercise_id = @sai;

-- Se um era o substituto do outro, deixa de haver substituição: é o mesmo aparelho.
-- name: PassarSessoesParaOutroExercicio :exec
UPDATE session_exercises
SET exercise_id = CASE WHEN exercise_id = @sai THEN @fica ELSE exercise_id END,
    substituted_from_exercise_id = CASE
        WHEN exercise_id IN (@sai, @fica) AND substituted_from_exercise_id IN (@sai, @fica) THEN NULL
        WHEN substituted_from_exercise_id = @sai THEN @fica
        ELSE substituted_from_exercise_id
    END
WHERE user_id = @user_id AND (exercise_id = @sai OR substituted_from_exercise_id = @sai);

-- O título leva o nome do exercício; com ele muda o texto indexado, então o vetor é refeito.
-- name: PassarMemoriasParaOutroExercicio :exec
UPDATE training_memories
SET exercise_id = @fica, title = replace(title, @nome_sai::text, @nome_fica::text), embedding = NULL, updated_at = now()
WHERE user_id = @user_id AND exercise_id = @sai;

-- name: CompletarExercicioJuntado :exec
UPDATE exercises
SET muscle_group = sqlc.narg(muscle_group), secondary_muscles = @secondary_muscles,
    equipment = sqlc.narg(equipment), load_step_kg = sqlc.narg(load_step_kg),
    video_url = sqlc.narg(video_url), setup_notes = sqlc.narg(setup_notes),
    instructions = sqlc.narg(instructions), photo_mime = sqlc.narg(photo_mime),
    merged_names = @merged_names
WHERE id = @id AND user_id = @user_id;

-- name: ApagarExercicio :execrows
DELETE FROM exercises WHERE id = $1 AND user_id = $2;

-- O exercício que absorveu este nome, para a importação não recriar o cadastro repetido.
-- name: ExercicioQueAbsorveuNome :one
SELECT e.id FROM exercises e
WHERE e.user_id = @user_id AND @nome::text = ANY (e.merged_names)
  AND NOT EXISTS (SELECT 1 FROM exercises e2 WHERE e2.user_id = @user_id AND e2.name = @nome::text)
ORDER BY e.id
LIMIT 1;
