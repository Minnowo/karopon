package postgres

import (
	"context"
	"karopon/src/database"

	"github.com/vinovest/sqlx"
)

func (db *PGDatabase) AddUserExercise(ctx context.Context, ex *database.TblUserExercise) (int, error) {

	var exerciseID int

	err := db.WithTx(ctx, func(tx *sqlx.Tx) error {

		query := `
			INSERT INTO PON.USER_EXERCISE (USER_ID, NAME, NOTE)
			VALUES (:user_id, :name, :note)
			RETURNING ID
		`

		id, err := db.NamedInsertReturningIDTx(tx, query, ex)

		exerciseID = id

		return err
	})

	return exerciseID, err
}

func (db *PGDatabase) UpdateUserExercise(ctx context.Context, ex *database.TblUserExercise) error {

	return db.WithTx(ctx, func(tx *sqlx.Tx) error {

		query := `SELECT COUNT(ID) FROM PON.USER_EXERCISE WHERE USER_ID = $1 AND ID = $2`

		if ok, err := db.CountOneTx(tx, query, ex.UserID, ex.ID); err != nil {
			return err
		} else if !ok {
			return database.ErrUserDoesNotHaveThisID
		}

		query = `
			UPDATE PON.USER_EXERCISE
			SET NAME = :name, NOTE = :note
			WHERE USER_ID = :user_id AND ID = :id
		`

		_, err := tx.NamedExec(query, ex)

		return err
	})
}

func (db *PGDatabase) DeleteUserExercise(ctx context.Context, userID int, exerciseID int) error {

	query := `DELETE FROM PON.USER_EXERCISE WHERE USER_ID = $1 AND ID = $2`

	_, err := db.ExecContext(ctx, query, userID, exerciseID)

	return err
}

func (db *PGDatabase) LoadUserExercises(ctx context.Context, userID int, out *[]database.TblUserExercise) error {

	query := `
		SELECT ID, USER_ID, NAME, NOTE
		FROM PON.USER_EXERCISE
		WHERE USER_ID = $1
		ORDER BY NAME ASC
	`

	rows := []database.TblUserExercise{}

	if err := db.SelectContext(ctx, &rows, query, userID); err != nil {
		return err
	}

	*out = rows

	return nil
}

func (db *PGDatabase) AddUserWorkout(ctx context.Context, w *database.TblUserWorkout) (int, error) {

	var workoutID int

	err := db.WithTx(ctx, func(tx *sqlx.Tx) error {

		query := `
			INSERT INTO PON.USER_WORKOUT (USER_ID, NAME, NOTE, STRUCTURE)
			VALUES (:user_id, :name, :note, :structure)
			RETURNING ID
		`

		id, err := db.NamedInsertReturningIDTx(tx, query, w)

		workoutID = id

		return err
	})

	return workoutID, err
}

func (db *PGDatabase) UpdateUserWorkout(ctx context.Context, w *database.TblUserWorkout) error {

	return db.WithTx(ctx, func(tx *sqlx.Tx) error {

		query := `SELECT COUNT(ID) FROM PON.USER_WORKOUT WHERE USER_ID = $1 AND ID = $2`

		if ok, err := db.CountOneTx(tx, query, w.UserID, w.ID); err != nil {
			return err
		} else if !ok {
			return database.ErrUserDoesNotHaveThisID
		}

		query = `
			UPDATE PON.USER_WORKOUT
			SET NAME = :name, NOTE = :note, STRUCTURE = :structure
			WHERE USER_ID = :user_id AND ID = :id
		`

		_, err := tx.NamedExec(query, w)

		return err
	})
}

func (db *PGDatabase) DeleteUserWorkout(ctx context.Context, userID int, workoutID int) error {

	query := `DELETE FROM PON.USER_WORKOUT WHERE USER_ID = $1 AND ID = $2`

	_, err := db.ExecContext(ctx, query, userID, workoutID)

	return err
}

func (db *PGDatabase) LoadUserWorkouts(ctx context.Context, userID int, out *[]database.TblUserWorkout) error {

	query := `
		SELECT ID, USER_ID, NAME, NOTE, STRUCTURE
		FROM PON.USER_WORKOUT
		WHERE USER_ID = $1
		ORDER BY NAME ASC
	`

	rows := []database.TblUserWorkout{}

	if err := db.SelectContext(ctx, &rows, query, userID); err != nil {
		return err
	}

	*out = rows

	return nil
}

func (db *PGDatabase) AddUserWorkoutLog(ctx context.Context, log *database.NewWorkoutLog) (int, error) {

	var workoutlogID int

	err := db.WithTx(ctx, func(tx *sqlx.Tx) error {

		wl := log.WorkoutLog
		userID := wl.UserID

		// A workout deleted mid-run, or not the user's, is saved as null so the run isn't lost.
		if wl.WorkoutID != nil {

			query := `SELECT COUNT(ID) FROM PON.USER_WORKOUT WHERE USER_ID = $1 AND ID = $2`

			if ok, err := db.CountOneTx(tx, query, userID, *wl.WorkoutID); err != nil {
				return err
			} else if !ok {
				wl.WorkoutID = nil
			}
		}

		if err := db.advancePlanTx(tx, &wl); err != nil {
			return err
		}

		query := `
			INSERT INTO PON.USER_WORKOUTLOG (
				USER_ID, WORKOUT_ID, NAME, START_TIME, STOP_TIME, PAUSED_MS, COMPLETED, NOTE,
				PLAN_ID, PLAN_WEEK, PLAN_SLOT
			) VALUES (
				:user_id, :workout_id, :name, :start_time, :stop_time, :paused_ms, :completed, :note,
				:plan_id, :plan_week, :plan_slot
			) RETURNING ID
		`

		id, err := db.NamedInsertReturningIDTx(tx, query, &wl)

		if err != nil {
			return err
		}

		workoutlogID = id

		for _, s := range log.Steps {
			if err := db.addWorkoutLogStepTx(tx, userID, id, s); err != nil {
				return err
			}
		}

		return nil
	})

	return workoutlogID, err
}

// addWorkoutLogStepTx inserts one step of a workout log.
func (db *PGDatabase) addWorkoutLogStepTx(tx *sqlx.Tx, userID, workoutlogID int, s database.NewWorkoutLogStep) error {

	step := s.Step
	step.UserID = userID
	step.WorkoutLogID = workoutlogID

	// An exercise deleted mid-run, or not the user's, is saved as null so the run isn't lost.
	if step.ExerciseID != nil {

		query := `SELECT COUNT(ID) FROM PON.USER_EXERCISE WHERE USER_ID = $1 AND ID = $2`

		if ok, err := db.CountOneTx(tx, query, userID, *step.ExerciseID); err != nil {
			return err
		} else if !ok {
			step.ExerciseID = nil
		}
	}

	step.ActualSeconds = database.SegmentsSeconds(s.Segments)

	query := `
		INSERT INTO PON.USER_WORKOUTLOG_STEP (
			USER_ID, WORKOUTLOG_ID, EXERCISE_ID, NAME, KIND, SET_NUMBER, ROUND, STEP,
			TARGET_SECONDS, TARGET_REPS, TARGET_WEIGHT, TARGET_DISTANCE,
			ACTUAL_REPS, ACTUAL_WEIGHT, ACTUAL_DISTANCE, UNIT, ACTUAL_SECONDS
		) VALUES (
			:user_id, :workoutlog_id, :exercise_id, :name, :kind, :set_number, :round, :step,
			:target_seconds, :target_reps, :target_weight, :target_distance,
			:actual_reps, :actual_weight, :actual_distance, :unit, :actual_seconds
		)
	`

	if _, err := tx.NamedExec(query, &step); err != nil {
		return err
	}

	return nil
}

func (db *PGDatabase) LoadUserWorkoutLogsN(
	ctx context.Context,
	userID int,
	n int,
	offset int,
	out *[]database.WorkoutLogWithSteps,
) error {

	// LIMIT NULL is no limit, a negative LIMIT is an error.
	var limit any = n

	if n < 0 {
		limit = nil
	}

	return db.WithTxRead(ctx, func(tx *sqlx.Tx) error {

		var logs []database.TblUserWorkoutLog

		query := `
			SELECT ID, USER_ID, WORKOUT_ID, CREATED, NAME, START_TIME, STOP_TIME, PAUSED_MS, COMPLETED, NOTE,
				PLAN_ID, PLAN_WEEK, PLAN_SLOT
			FROM PON.USER_WORKOUTLOG
			WHERE USER_ID = $1
			ORDER BY START_TIME DESC, ID DESC
			LIMIT $2 OFFSET $3
		`

		if err := tx.Select(&logs, query, userID, limit, offset); err != nil {
			return err
		}

		var steps []database.TblUserWorkoutStepLog

		query = `
			SELECT
				ID, USER_ID, WORKOUTLOG_ID, EXERCISE_ID, NAME, KIND, SET_NUMBER, ROUND, STEP,
				TARGET_SECONDS, TARGET_REPS, TARGET_WEIGHT, TARGET_DISTANCE,
				ACTUAL_REPS, ACTUAL_WEIGHT, ACTUAL_DISTANCE, UNIT, ACTUAL_SECONDS
			FROM PON.USER_WORKOUTLOG_STEP
			WHERE USER_ID = $1 AND WORKOUTLOG_ID IN (
				SELECT ID FROM PON.USER_WORKOUTLOG WHERE USER_ID = $1
				ORDER BY START_TIME DESC, ID DESC LIMIT $2 OFFSET $3
			)
			ORDER BY ID ASC
		`

		if err := tx.Select(&steps, query, userID, limit, offset); err != nil {
			return err
		}

		*out = database.GroupWorkoutLogSteps(logs, steps)

		return nil
	})
}

func (db *PGDatabase) LoadUserWorkoutLog(
	ctx context.Context,
	userID int,
	workoutlogID int,
	out *database.WorkoutLogWithSteps,
) error {

	return db.WithTxRead(ctx, func(tx *sqlx.Tx) error {

		var logs []database.TblUserWorkoutLog

		query := `
			SELECT ID, USER_ID, WORKOUT_ID, CREATED, NAME, START_TIME, STOP_TIME, PAUSED_MS, COMPLETED, NOTE,
				PLAN_ID, PLAN_WEEK, PLAN_SLOT
			FROM PON.USER_WORKOUTLOG
			WHERE USER_ID = $1 AND ID = $2
		`

		if err := tx.Select(&logs, query, userID, workoutlogID); err != nil {
			return err
		}

		if len(logs) == 0 {
			return database.ErrUserDoesNotHaveThisID
		}

		var steps []database.TblUserWorkoutStepLog

		query = `
			SELECT
				ID, USER_ID, WORKOUTLOG_ID, EXERCISE_ID, NAME, KIND, SET_NUMBER, ROUND, STEP,
				TARGET_SECONDS, TARGET_REPS, TARGET_WEIGHT, TARGET_DISTANCE,
				ACTUAL_REPS, ACTUAL_WEIGHT, ACTUAL_DISTANCE, UNIT, ACTUAL_SECONDS
			FROM PON.USER_WORKOUTLOG_STEP
			WHERE USER_ID = $1 AND WORKOUTLOG_ID = $2
			ORDER BY ID ASC
		`

		if err := tx.Select(&steps, query, userID, workoutlogID); err != nil {
			return err
		}

		*out = database.GroupWorkoutLogSteps(logs, steps)[0]

		return nil
	})
}

func (db *PGDatabase) UpdateUserWorkoutLog(ctx context.Context, log *database.WorkoutLogWithSteps) error {

	return db.WithTx(ctx, func(tx *sqlx.Tx) error {

		wl := log.WorkoutLog

		query := `SELECT COUNT(ID) FROM PON.USER_WORKOUTLOG WHERE USER_ID = $1 AND ID = $2`

		if ok, err := db.CountOneTx(tx, query, wl.UserID, wl.ID); err != nil {
			return err
		} else if !ok {
			return database.ErrUserDoesNotHaveThisID
		}

		query = `UPDATE PON.USER_WORKOUTLOG SET NOTE = $1 WHERE USER_ID = $2 AND ID = $3`

		if _, err := tx.Exec(query, wl.Note, wl.UserID, wl.ID); err != nil {
			return err
		}

		query = `
			UPDATE PON.USER_WORKOUTLOG_STEP
			SET ACTUAL_REPS = $1, ACTUAL_WEIGHT = $2, ACTUAL_DISTANCE = $3
			WHERE WORKOUTLOG_ID = $4 AND ID = $5
		`

		for _, st := range log.Steps {

			if _, err := tx.Exec(query, st.ActualReps, st.ActualWeight, st.ActualDistance, wl.ID, st.ID); err != nil {
				return err
			}
		}

		return nil
	})
}

func (db *PGDatabase) DeleteUserWorkoutLog(ctx context.Context, userID int, workoutlogID int) error {

	query := `DELETE FROM PON.USER_WORKOUTLOG WHERE USER_ID = $1 AND ID = $2`

	_, err := db.ExecContext(ctx, query, userID, workoutlogID)

	return err
}

func (db *PGDatabase) LoadUserExerciseHistory(
	ctx context.Context,
	userID int,
	exerciseID int,
	n int,
	out *[]database.WorkoutLogWithSteps,
) error {

	// LIMIT NULL is no limit, a negative LIMIT is an error.
	var limit any = n

	if n < 0 {
		limit = nil
	}

	return db.WithTxRead(ctx, func(tx *sqlx.Tx) error {

		var logs []database.TblUserWorkoutLog

		// The user's newest n logs with a done step of the exercise.
		query := `
			SELECT l.ID, l.USER_ID, l.WORKOUT_ID, l.CREATED, l.NAME, l.START_TIME, l.STOP_TIME, l.PAUSED_MS,
				l.COMPLETED, l.NOTE, l.PLAN_ID, l.PLAN_WEEK, l.PLAN_SLOT
			FROM PON.USER_WORKOUTLOG l
			WHERE l.USER_ID = $1 AND EXISTS (
				SELECT 1 FROM PON.USER_WORKOUTLOG_STEP s
				WHERE s.WORKOUTLOG_ID = l.ID AND s.EXERCISE_ID = $2 AND s.ACTUAL_SECONDS > 0
			)
			ORDER BY l.START_TIME DESC, l.ID DESC
			LIMIT $3
		`

		if err := tx.Select(&logs, query, userID, exerciseID, limit); err != nil {
			return err
		}

		if len(logs) == 0 {
			*out = []database.WorkoutLogWithSteps{}
			return nil
		}

		query = `
			SELECT
				ID, USER_ID, WORKOUTLOG_ID, EXERCISE_ID, NAME, KIND, SET_NUMBER, ROUND, STEP,
				TARGET_SECONDS, TARGET_REPS, TARGET_WEIGHT, TARGET_DISTANCE,
				ACTUAL_REPS, ACTUAL_WEIGHT, ACTUAL_DISTANCE, UNIT, ACTUAL_SECONDS
			FROM PON.USER_WORKOUTLOG_STEP
			WHERE USER_ID = ? AND EXERCISE_ID = ? AND ACTUAL_SECONDS > 0
		`
		args := []any{userID, exerciseID}

		// With a limit, only the steps of the loaded logs; without one every log is loaded.
		if n >= 0 {
			ids := make([]int, len(logs))
			for i, l := range logs {
				ids[i] = l.ID
			}
			query += ` AND WORKOUTLOG_ID IN (?)`
			args = append(args, ids)
		}

		query, args, err := sqlx.In(query+` ORDER BY ID ASC`, args...)

		if err != nil {
			return err
		}

		var steps []database.TblUserWorkoutStepLog

		if err := tx.Select(&steps, tx.Rebind(query), args...); err != nil {
			return err
		}

		*out = database.GroupWorkoutLogSteps(logs, steps)

		return nil
	})
}
