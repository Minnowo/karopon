// Exercise stats for Postgres: buckets and aggregates the matching steps in SQL.

package postgres

import (
	"context"
	"karopon/src/database"
	"time"

	"github.com/vinovest/sqlx"
)

func (db *PGDatabase) LoadUserExerciseTimeData(
	ctx context.Context,
	userID int,
	startTime time.Time,
	endTime time.Time,
	exerciseIDs []int,
	measure database.ExerciseMeasure,
	weightUnit database.WorkoutUnit,
	aggregation database.AggregationFunc,
	groupby database.GroupBy,
	timezone database.Timezone,
	dayOffset time.Duration,
	out *[]database.ExercisePoint,
) error {

	valueSQL, kinds, err := database.ExerciseMeasureSQL(measure, weightUnit)

	if err != nil {
		return err
	}

	if !aggregation.IsValid() {
		return database.ErrInvalidAggregation
	}

	if len(exerciseIDs) == 0 {
		*out = []database.ExercisePoint{}

		return nil
	}

	tzName := timezone.Name
	if tzName == "" {
		tzName = "UTC"
	}

	aggFunc := aggregateToPG(aggregation)
	dayOffsetSeconds := int(dayOffset.Seconds())

	// START_TIME is stored as a naive UTC timestamp; see LoadUserTimeData for why it is
	// reinterpreted via "AT TIME ZONE 'UTC'" and shifted by dayOffsetSeconds before truncating.
	sql := `
		SELECT
			s.EXERCISE_ID AS EXERCISE_ID,
			date_trunc(
				?,
				(l.START_TIME AT TIME ZONE 'UTC') - (? * INTERVAL '1 second'),
				?
			) + (? * INTERVAL '1 second') AS BUCKET,
			` + aggFunc + `(` + valueSQL + `)::DOUBLE PRECISION AS VALUE

		FROM PON.USER_WORKOUTLOG_STEP s

		JOIN PON.USER_WORKOUTLOG l
		ON l.ID = s.WORKOUTLOG_ID

		WHERE
			s.EXERCISE_ID IN (?)
			AND s.KIND IN (?)
			AND s.ACTUAL_SECONDS > 0
			AND s.USER_ID = ?
			AND l.USER_ID = ?
			AND l.START_TIME >= ?
			AND l.START_TIME <= ?

		GROUP BY s.EXERCISE_ID, BUCKET
		ORDER BY BUCKET ASC, s.EXERCISE_ID ASC
	`

	query, args, err := sqlx.In(sql,
		groupbyToPG(groupby), dayOffsetSeconds, tzName, dayOffsetSeconds,
		exerciseIDs, kinds, userID, userID, startTime.UTC(), endTime.UTC(),
	)

	if err != nil {
		return err
	}

	query = db.Rebind(query)

	points := []database.ExercisePoint{}

	if err := db.SelectContext(ctx, &points, query, args...); err != nil {
		return err
	}

	*out = points

	return nil
}
