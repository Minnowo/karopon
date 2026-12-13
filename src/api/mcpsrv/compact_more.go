package mcpsrv

import (
	"karopon/src/database"
	"math"
	"strings"
	"time"
)

// round1 rounds to one decimal place, which is all a nutrition total needs.
func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

// foodLogView is one food event: what was eaten and its totals in grams. Blood glucose and
// insulin are given when recorded.
type foodLogView struct {
	ID           int      `json:"id"`
	Date         string   `json:"date"`
	Event        string   `json:"event"`
	Foods        []string `json:"foods"`
	Protein      float64  `json:"protein_g"`
	Carb         float64  `json:"carb_g"`
	Fibre        float64  `json:"fibre_g"`
	Fat          float64  `json:"fat_g"`
	NetCarbs     float64  `json:"net_carbs_g"`
	BloodGlucose float64  `json:"blood_glucose,omitempty"`
	Insulin      float64  `json:"insulin_taken,omitempty"`
}

func compactFoodLog(l database.UserEventFoodLog, tz *time.Location) foodLogView {

	out := foodLogView{
		ID:           l.Eventlog.ID,
		Date:         l.Eventlog.UserTime.Time().In(tz).Format(dateLayout),
		Event:        l.Eventlog.Event,
		Foods:        make([]string, 0, len(l.Foodlogs)),
		Protein:      round1(l.TotalProtein),
		Carb:         round1(l.TotalCarb),
		Fibre:        round1(l.TotalFibre),
		Fat:          round1(l.TotalFat),
		NetCarbs:     round1(l.Eventlog.NetCarbs),
		BloodGlucose: l.Eventlog.BloodGlucose,
		Insulin:      l.Eventlog.ActualInsulinTaken,
	}

	for _, f := range l.Foodlogs {
		out.Foods = append(out.Foods, strings.TrimSpace(f.Name+" "+num(f.Portion)+" "+f.Unit))
	}

	return out
}

// foodDayView is one day's totals, calories from 4 kcal per gram of protein and carb and 9 per
// gram of fat.
type foodDayView struct {
	Date     string  `json:"date"`
	Meals    int     `json:"meals"`
	Protein  float64 `json:"protein_g"`
	Carb     float64 `json:"carb_g"`
	Fibre    float64 `json:"fibre_g"`
	Fat      float64 `json:"fat_g"`
	NetCarbs float64 `json:"net_carbs_g"`
	Calories float64 `json:"kcal"`
}

// foodDays totals food logs by day, in the order the days first appear.
func foodDays(logs []foodLogView) []foodDayView {

	out := []foodDayView{}
	index := map[string]int{}

	for _, l := range logs {
		day := l.Date[:len("2006-01-02")]
		i, ok := index[day]
		if !ok {
			i = len(out)
			index[day] = i
			out = append(out, foodDayView{Date: day})
		}
		d := &out[i]
		d.Meals++
		d.Protein += l.Protein
		d.Carb += l.Carb
		d.Fibre += l.Fibre
		d.Fat += l.Fat
		d.NetCarbs += l.NetCarbs
	}

	for i := range out {
		d := &out[i]
		d.Protein, d.Carb, d.Fibre = round1(d.Protein), round1(d.Carb), round1(d.Fibre)
		d.Fat, d.NetCarbs = round1(d.Fat), round1(d.NetCarbs)
		d.Calories = math.Round(4*d.Protein + 4*d.Carb + 9*d.Fat)
	}

	return out
}

// bodyLogView is one body log: each measurement as "name: value unit".
type bodyLogView struct {
	ID     int      `json:"id"`
	Date   string   `json:"date"`
	Values []string `json:"values"`
}

func compactBodyLog(l database.UserBodyLog, metrics map[int]database.TblUserBodyMetric, tz *time.Location) bodyLogView {

	out := bodyLogView{
		ID:     l.BodyLog.ID,
		Date:   l.BodyLog.UserTime.Time().In(tz).Format(dateLayout),
		Values: make([]string, 0, len(l.Metrics)),
	}

	for _, m := range l.Metrics {
		metric := metrics[m.BodyMetricID]
		out.Values = append(out.Values, strings.TrimSpace(metric.Name+": "+num(m.Value)+" "+metric.Unit))
	}

	return out
}

// timespanView is one tracked stretch of time. Running is set while it has not been stopped.
type timespanView struct {
	ID      int      `json:"id"`
	Start   string   `json:"start"`
	Minutes int      `json:"minutes,omitempty"`
	Running bool     `json:"running,omitempty"`
	Tags    []string `json:"tags"`
	Note    string   `json:"note,omitempty"`
}

func compactTimespan(l database.TaggedTimespan, tz *time.Location) timespanView {

	ts := l.Timespan
	out := timespanView{
		ID:    ts.ID,
		Start: ts.StartTime.Time().In(tz).Format(dateLayout),
		Tags:  make([]string, 0, len(l.Tags)),
	}

	if stop := ts.StopTime.Time(); stop.IsZero() || stop.Unix() <= 0 {
		out.Running = true
	} else {
		out.Minutes = int(stop.Sub(ts.StartTime.Time()) / time.Minute)
	}

	if ts.Note != nil {
		out.Note = *ts.Note
	}

	for _, tag := range l.Tags {
		out.Tags = append(out.Tags, tag.Namespace+":"+tag.Name)
	}

	return out
}

// internalKeys are fields of API answers an AI has no use for.
var internalKeys = map[string]bool{"user_id": true, "created": true}

// isTimeKey reports whether a field holds a time in milliseconds, by the API's naming.
func isTimeKey(key string) bool {
	return strings.HasSuffix(key, "_time") || strings.HasSuffix(key, "_at") || strings.HasSuffix(key, "_date")
}

// filterGeneric trims a decoded API answer for tools without a compact shape of their own: it
// drops internal fields and empty values (null, "", 0, empty lists and objects; false is kept),
// and writes millisecond times as dates in tz.
func filterGeneric(v any, tz *time.Location) any {

	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, val := range x {
			if internalKeys[k] {
				continue
			}
			if ms, ok := val.(float64); ok && isTimeKey(k) && ms > 0 {
				out[k] = time.UnixMilli(int64(ms)).In(tz).Format(dateLayout)

				continue
			}
			if f := filterGeneric(val, tz); !isEmpty(f) {
				out[k] = f
			}
		}

		return out
	case []any:
		out := make([]any, 0, len(x))
		for _, val := range x {
			out = append(out, filterGeneric(val, tz))
		}

		return out
	case string:
		// Some fields keep a list in one string, joined by the unit separator the UI decodes.
		return strings.ReplaceAll(x, "\x1f", ", ")
	default:
		return v
	}
}

func isEmpty(v any) bool {

	switch x := v.(type) {
	case nil:
		return true
	case string:
		return x == ""
	case float64:
		return x == 0
	case []any:
		return len(x) == 0
	case map[string]any:
		return len(x) == 0
	default:
		return false
	}
}

// foodView is a saved food with grams of each macro per 100 g or ml, or per 1 of another unit.
type foodView struct {
	ID      int     `json:"id"`
	Name    string  `json:"name"`
	Note    string  `json:"note,omitempty"`
	Per     string  `json:"per"`
	Protein float64 `json:"protein_g"`
	Carb    float64 `json:"carb_g"`
	Fibre   float64 `json:"fibre_g,omitempty"`
	Fat     float64 `json:"fat_g"`
}

// compactFood shapes a saved food. Foods are stored for one unit of their portion, which for
// grams and millilitres gives numbers too small to read, so those are given per 100.
func compactFood(f database.TblUserFood) foodView {

	scale := 1.0
	if u := strings.ToLower(f.Unit); u == "g" || u == "ml" {
		scale = 100
	}
	if f.Portion > 0 {
		scale /= f.Portion
	}

	return foodView{
		ID:      f.ID,
		Name:    f.Name,
		Note:    f.Note,
		Per:     strings.TrimSpace(num(scale*f.Portion) + " " + f.Unit),
		Protein: round1(f.Protein * scale),
		Carb:    round1(f.Carb * scale),
		Fibre:   round1(f.Fibre * scale),
		Fat:     round1(f.Fat * scale),
	}
}
