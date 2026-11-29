-- Workouts and exercises no longer have tags, and saving a workout run no
-- longer makes timespans. Drop the tag links and the run-to-timespan links.
-- Timespans that earlier runs made are kept as ordinary timespans.
DROP TABLE IF EXISTS PON_USER_EXERCISE_TAG;
DROP TABLE IF EXISTS PON_USER_WORKOUT_TAG;
DROP TABLE IF EXISTS PON_USER_WORKOUTLOG_TIMESPAN;
