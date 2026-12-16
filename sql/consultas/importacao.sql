-- Importação de catálogo, plano e histórico (POST /api/academia/importacao). Roda numa
-- transação só; importar o mesmo arquivo de novo não duplica nada.

-- name: SalvarExercicioImportado :one
INSERT INTO exercises (user_id, name, muscle_group, equipment, load_unit, reps_unit, load_step_kg, per_side)
VALUES (@user_id, @name, sqlc.narg(muscle_group), sqlc.narg(equipment), @load_unit, @reps_unit,
        sqlc.narg(load_step_kg), @per_side)
ON CONFLICT (user_id, name) DO UPDATE
SET muscle_group = EXCLUDED.muscle_group, equipment = EXCLUDED.equipment,
    load_unit = EXCLUDED.load_unit, reps_unit = EXCLUDED.reps_unit,
    load_step_kg = EXCLUDED.load_step_kg, per_side = EXCLUDED.per_side
RETURNING id;

-- name: BuscarExercicioPorNome :one
SELECT id FROM exercises WHERE user_id = $1 AND name = $2;

-- name: BuscarPlanoPorNome :one
SELECT id FROM workout_plans WHERE user_id = $1 AND name = $2;

-- name: CriarPlano :one
INSERT INTO workout_plans (user_id, name) VALUES ($1, $2) RETURNING id;

-- O plano importado vira o ativo: o índice único exige desligar o anterior antes.
-- name: DesativarPlanos :exec
UPDATE workout_plans SET active = false WHERE user_id = $1 AND active;

-- name: AtivarPlano :exec
UPDATE workout_plans SET active = true WHERE id = $1 AND user_id = $2;

-- name: SalvarTreinoDoPlano :one
INSERT INTO plan_workouts (user_id, plan_id, name, sequence)
VALUES (@user_id, @plan_id, @name, @sequence)
ON CONFLICT (plan_id, sequence) DO UPDATE SET name = EXCLUDED.name
RETURNING id;

-- Treino que saiu do plano: as sessões feitas com ele ficam, só perdem o vínculo.
-- name: ApagarTreinosDoPlanoDepoisDe :exec
DELETE FROM plan_workouts WHERE plan_id = $1 AND user_id = $2 AND sequence > $3;

-- name: ApagarExerciciosDoTreinoDoPlano :exec
DELETE FROM plan_exercises WHERE plan_workout_id = $1 AND user_id = $2;

-- name: CriarExercicioDoPlano :exec
INSERT INTO plan_exercises (user_id, plan_workout_id, exercise_id, position, sets, reps_min, reps_max,
                            target_load_kg, rest_seconds, suggest_progression, notes)
VALUES (@user_id, @plan_workout_id, @exercise_id, @position, @sets, @reps_min, @reps_max,
        sqlc.narg(target_load_kg), sqlc.narg(rest_seconds), @suggest_progression, sqlc.narg(notes));

-- name: SessaoImportadaExiste :one
SELECT EXISTS (SELECT 1 FROM workout_sessions
                WHERE user_id = $1 AND started_at = $2 AND imported);

-- Sessão do passado: entra concluída e marcada como importada (não rende XP).
-- name: CriarSessaoImportada :one
INSERT INTO workout_sessions (user_id, plan_workout_id, started_at, finished_at, imported, notes)
VALUES (@user_id, sqlc.narg(plan_workout_id), @started_at, @started_at, true, sqlc.narg(notes))
RETURNING id;

-- name: CriarExercicioDaSessaoImportado :one
INSERT INTO session_exercises (user_id, session_id, exercise_id, position, notes)
VALUES (@user_id, @session_id, @exercise_id, @position, sqlc.narg(notes))
RETURNING id;

-- name: CriarSerieImportada :exec
INSERT INTO set_logs (user_id, session_exercise_id, set_number, load_kg, reps, rir)
VALUES (@user_id, @session_exercise_id, @set_number, sqlc.narg(load_kg), sqlc.narg(reps), sqlc.narg(rir));
