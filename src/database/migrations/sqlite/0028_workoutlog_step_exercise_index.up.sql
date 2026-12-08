-- An exercise's page loads every logged step of that exercise.
CREATE INDEX IF NOT EXISTS idx_workoutlogstep_exercise
ON PON_USER_WORKOUTLOG_STEP (EXERCISE_ID);
