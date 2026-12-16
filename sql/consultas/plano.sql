-- Edição do plano. Mudar o plano nunca altera o registro: as sessões guardam os próprios
-- exercícios e séries. Só o alvo mostrado num treino aberto acompanha a mudança.

-- name: ListarPlanos :many
SELECT id, name, active, priority_groups FROM workout_plans WHERE user_id = $1 ORDER BY active DESC, created_at;

-- name: ListarTreinosDoPlano :many
SELECT id, name, sequence FROM plan_workouts WHERE plan_id = $1 AND user_id = $2 ORDER BY sequence;

-- name: ListarExerciciosDoPlano :many
SELECT pe.id, pe.plan_workout_id, pe.position, pe.sets, pe.reps_min, pe.reps_max,
       pe.target_load_kg AS target_load_kg, pe.rest_seconds, pe.suggest_progression, pe.notes,
       e.id AS exercise_id, e.name, e.muscle_group, e.load_unit, e.reps_unit, e.load_step_kg AS load_step_kg, e.per_side
FROM plan_exercises pe
JOIN plan_workouts pw ON pw.id = pe.plan_workout_id AND pw.user_id = pe.user_id
JOIN exercises e ON e.id = pe.exercise_id AND e.user_id = pe.user_id
WHERE pw.plan_id = $1 AND pe.user_id = $2
ORDER BY pw.sequence, pe.position;

-- name: PlanoDoUsuario :one
SELECT id FROM workout_plans WHERE id = $1 AND user_id = $2;

-- name: TreinoDoPlanoDoUsuario :one
SELECT plan_id FROM plan_workouts WHERE id = $1 AND user_id = $2;

-- name: BuscarExercicioDoPlano :one
SELECT pe.plan_workout_id, pe.position, pw.plan_id
FROM plan_exercises pe
JOIN plan_workouts pw ON pw.id = pe.plan_workout_id AND pw.user_id = pe.user_id
WHERE pe.id = $1 AND pe.user_id = $2;

-- name: AtualizarExercicioDoPlano :exec
UPDATE plan_exercises
SET sets = @sets, reps_min = @reps_min, reps_max = @reps_max,
    target_load_kg = sqlc.narg(target_load_kg), rest_seconds = sqlc.narg(rest_seconds),
    suggest_progression = @suggest_progression, notes = sqlc.narg(notes)
WHERE id = @id AND user_id = @user_id;

-- name: ProximaPosicaoNoTreino :one
SELECT (COALESCE(max(position), 0) + 1)::int FROM plan_exercises WHERE plan_workout_id = $1 AND user_id = $2;

-- name: ApagarExercicioDoPlano :exec
DELETE FROM plan_exercises WHERE id = $1 AND user_id = $2;

-- As posições são únicas por treino e a checagem é linha a linha, então mover um bloco
-- passa por uma faixa temporária alta, longe das posições em uso.

-- name: AfastarPosicoesDepoisDe :exec
UPDATE plan_exercises SET position = position + 100000
WHERE plan_workout_id = $1 AND user_id = $2 AND position > $3;

-- name: TrazerPosicoesAfastadas :exec
UPDATE plan_exercises SET position = position - 100000 - 1
WHERE plan_workout_id = $1 AND user_id = $2 AND position > 100000;

-- name: ExercicioNaPosicao :one
SELECT id FROM plan_exercises WHERE plan_workout_id = $1 AND user_id = $2 AND position = $3;

-- name: MudarPosicao :exec
UPDATE plan_exercises SET position = @position WHERE id = @id AND user_id = @user_id;
