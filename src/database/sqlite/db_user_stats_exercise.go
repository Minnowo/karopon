// Exercise stats for SQLite: reads the matching steps and buckets them in Go, as SQLite has no
// time zone aware truncation.

package sqlite

import (
	"context"
	"karopon/src/database"
	"sort"
	"time"

	"github.com/vinovest/sqlx"
)

func (db *SqliteDatabase) LoadUserExerciseTimeData(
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

	sql := `
		SELECT
			s.EXERCISE_ID  AS EXERCISE_ID,
			l.START_TIME   AS START_TIME,
			` + valueSQL + ` AS VALUE

		FROM PON_USER_WORKOUTLOG_STEP s

		JOIN PON_USER_WORKOUTLOG l
		ON l.ID = s.WORKOUTLOG_ID

		WHERE
			s.EXERCISE_ID IN (?)
			AND s.KIND IN (?)
			AND s.ACTUAL_SECONDS > 0
			AND s.USER_ID = ?
			AND l.USER_ID = ?
			AND l.START_TIME >= ?
			AND l.START_TIME <= ?
	`

	query, args, err := sqlx.In(sql, exerciseIDs, kinds, userID, userID, startTime.UTC(), endTime.UTC())

	if err != nil {
		return err
	}

	query = db.Rebind(query)

	var rows []struct {
		ExerciseID int                 `db:"exercise_id"`
		StartTime  database.TimeMillis `db:"start_time"`
		Value      float64             `db:"value"`
	}

	if err := db.SelectContext(ctx, &rows, query, args...); err != nil {
		return err
	}

	type bucketKey struct {
		exerciseID int
		bucket     time.Time
	}

	type acc struct {
		n   int
		sum float64
		min float64
		max float64
	}

	accs := make(map[bucketKey]*acc)

	for _, r := range rows {

		k := bucketKey{
			exerciseID: r.ExerciseID,
			bucket:     truncateToBucket(r.StartTime.Time(), groupby, timezone.Loc(), dayOffset),
		}

		a, ok := accs[k]
		if !ok {
			a = &acc{min: r.Value, max: r.Value}
			accs[k] = a
		}

		a.n++
		a.sum += r.Value
		if r.Value < a.min {
			a.min = r.Value
		}
		if r.Value > a.max {
			a.max = r.Value
		}
	}

	points := make([]database.ExercisePoint, 0, len(accs))

	for k, a := range accs {

		var value float64

		switch aggregation {
		case database.AggregationSum:
			value = a.sum
		case database.AggregationAvg:
			value = a.sum / float64(a.n)
		case database.AggregationMin:
			value = a.min
		case database.AggregationMax:
			value = a.max
		}

		points = append(points, database.ExercisePoint{
			ExerciseID: k.exerciseID,
			Bucket:     database.TimeMillis(k.bucket),
			Value:      value,
		})
	}

	// Ordered by bucket, then exercise, so the result doesn't depend on map order.
	sort.Slice(points, func(i, j int) bool {
		if !points[i].Bucket.Time().Equal(points[j].Bucket.Time()) {
			return points[i].Bucket.Time().Before(points[j].Bucket.Time())
		}

		return points[i].ExerciseID < points[j].ExerciseID
	})

	*out = points

	return nil
}
