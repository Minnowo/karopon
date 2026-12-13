package mcpsrv

import (
	"encoding/json"
	"karopon/src/database"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var at = time.Date(2026, 12, 11, 17, 30, 0, 0, time.UTC)

func TestCompactFoodLog(t *testing.T) {

	l := database.UserEventFoodLog{
		Eventlog: database.TblUserEventLog{
			ID: 3, Event: "lunch", UserTime: database.TimeMillis(at), NetCarbs: 40.25,
			BloodGlucose: 6.1, ActualInsulinTaken: 4,
		},
		Foodlogs: []database.TblUserFoodLog{
			{Name: "rice", Portion: 150, Unit: "g"},
			{Name: "egg - medium", Portion: 2, Unit: "egg"},
		},
		TotalProtein: 20.04, TotalCarb: 45.5, TotalFibre: 5.25, TotalFat: 12,
	}

	assert.Equal(t, foodLogView{
		ID: 3, Date: "2026-12-11 17:30", Event: "lunch",
		Foods:   []string{"rice 150 g", "egg - medium 2 egg"},
		Protein: 20, Carb: 45.5, Fibre: 5.3, Fat: 12, NetCarbs: 40.3,
		BloodGlucose: 6.1, Insulin: 4,
	}, compactFoodLog(l, time.UTC))
}

func TestFoodDays(t *testing.T) {

	day := func(d time.Time, carb float64) foodLogView {
		return foodLogView{Date: d.Format(dateLayout), Carb: carb, Protein: 10, Fat: 1, NetCarbs: carb}
	}
	logs := []foodLogView{day(at, 30), day(at.Add(-time.Hour), 20), day(at.AddDate(0, 0, -1), 5)}

	assert.Equal(t, []foodDayView{
		{Date: "2026-12-11", Meals: 2, Protein: 20, Carb: 50, Fat: 2, NetCarbs: 50, Calories: 298},
		{Date: "2026-12-10", Meals: 1, Protein: 10, Carb: 5, Fat: 1, NetCarbs: 5, Calories: 69},
	}, foodDays(logs))
}

func TestCompactBodyLog(t *testing.T) {

	metrics := map[int]database.TblUserBodyMetric{1: {Name: "weight", Unit: "kg"}, 2: {Name: "waist", Unit: "cm"}}
	l := database.UserBodyLog{
		BodyLog: database.TblUserBodyLog{ID: 8, UserTime: database.TimeMillis(at)},
		Metrics: []database.TblUserBodyLogMetric{{BodyMetricID: 1, Value: 80.5}, {BodyMetricID: 2, Value: 90}},
	}

	assert.Equal(t, bodyLogView{ID: 8, Date: "2026-12-11 17:30", Values: []string{"weight: 80.5 kg", "waist: 90 cm"}},
		compactBodyLog(l, metrics, time.UTC))
}

func TestCompactTimespan(t *testing.T) {

	note := "chapter 3"
	l := database.TaggedTimespan{
		Timespan: database.TblUserTimespan{
			ID:        4,
			StartTime: database.TimeMillis(at),
			StopTime:  database.TimeMillis(at.Add(95 * time.Minute)),
			Note:      &note,
		},
		Tags: []database.TblUserTag{{Namespace: "jp", Name: "reading"}},
	}

	assert.Equal(
		t,
		timespanView{ID: 4, Start: "2026-12-11 17:30", Minutes: 95, Tags: []string{"jp:reading"}, Note: "chapter 3"},
		compactTimespan(l, time.UTC),
	)

	l.Timespan.StopTime = database.TimeMillis(time.Time{})
	assert.True(t, compactTimespan(l, time.UTC).Running)
}

func TestGenericFilter(t *testing.T) {

	raw := `[{"id":1,"user_id":9,"created":1797113795000,"name":"walk","note":"","duration":30,"enabled":false,
		"last_activity_at":1797113795000,"tag":{"namespace":"exercise","name":"walk"},"cron":null,"list":[]}]`

	var in any
	require.NoError(t, json.Unmarshal([]byte(raw), &in))

	out, err := json.Marshal(filterGeneric(in, time.UTC))
	require.NoError(t, err)
	assert.JSONEq(t, `[{"id":1,"name":"walk","duration":30,"enabled":false,
		"last_activity_at":"2026-12-12 22:16","tag":{"namespace":"exercise","name":"walk"}}]`, string(out))
}

func TestCompactFood(t *testing.T) {

	assert.Equal(
		t,
		foodView{ID: 101, Name: "apple", Per: "100 g", Protein: 0.3, Carb: 13.8, Fibre: 2.4, Fat: 0.2},
		compactFood(
			database.TblUserFood{
				ID:      101,
				Name:    "apple",
				Unit:    "g",
				Portion: 1,
				Protein: 0.0026,
				Carb:    0.1381,
				Fibre:   0.024,
				Fat:     0.0017000000000000001,
			},
		),
	)
	assert.Equal(
		t,
		foodView{ID: 3, Name: "egg", Note: "large", Per: "1 egg", Protein: 5.5, Carb: 0.5, Fat: 4.5},
		compactFood(
			database.TblUserFood{
				ID: 3, Name: "egg", Note: "large", Unit: "egg", Portion: 1, Protein: 5.5, Carb: 0.5, Fat: 4.5,
			},
		),
	)
}

func TestGenericFilterSeparators(t *testing.T) {
	assert.Equal(
		t,
		map[string]any{"metric": "jp:anki, jp:reading"},
		filterGeneric(map[string]any{"metric": "jp:anki\x1fjp:reading"}, time.UTC),
	)
}
