package mcpsrv

import (
	"context"
	"karopon/src/database"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// Date range arguments, shared by every tool that lists entries by date.
var (
	fromArg = mcp.WithString("from", mcp.Description("First day, YYYY-MM-DD. Defaults to 30 days before to."))
	toArg   = mcp.WithString("to", mcp.Description("Last day, YYYY-MM-DD. Defaults to today."))
)

// addReadTools adds the read tools for food, body, time and goals.
func (s *Server) addReadTools(m *server.MCPServer) {

	s.add(m, needs(database.PermListEventFoodLogs), mcp.NewTool("summarize_food_logs",
		mcp.WithDescription("What the user ate, newest first: each meal's foods and portions, and grams of protein, "+
			"carb, fibre, fat and net carbs, plus blood glucose and insulin when recorded. Also totals by day with kcal."),
		fromArg, toArg,
		mcp.WithBoolean("totals_only", mcp.Description("Give only the totals by day, not each meal.")),
		mcp.WithReadOnlyHintAnnotation(true),
	), s.listFoodLogs)

	s.add(m, needs(database.PermListFoods), mcp.NewTool(
		"summarize_foods",
		mcp.WithDescription(
			"The user's saved foods with grams of protein, carb, fibre and fat per 100 g or ml, or per 1 of another unit.",
		),
		mcp.WithReadOnlyHintAnnotation(true),
	), s.listFoods)

	s.add(m, needs(database.PermListBodyMetrics, database.PermListBodyLogs), mcp.NewTool("summarize_body_logs",
		mcp.WithDescription("Body measurements the user logged, newest first, such as weight."),
		fromArg, toArg,
		mcp.WithReadOnlyHintAnnotation(true),
	), s.listBodyLogs)

	s.add(m, needs(database.PermListTaggedTimespans), mcp.NewTool(
		"summarize_timespans",
		mcp.WithDescription(
			"Time the user tracked, newest first: start, minutes (or running) and tags as namespace:name.",
		),
		fromArg,
		toArg,
		mcp.WithReadOnlyHintAnnotation(true),
	), s.listTimespans)

	s.add(m, needs(database.PermListActivities), mcp.NewTool(
		"summarize_activities",
		mcp.WithDescription(
			"The user's activities: named things to time, each with a tag and a planned duration in minutes.",
		),
		mcp.WithReadOnlyHintAnnotation(true),
	), s.generic("/api/activities"))

	s.add(m, needs(database.PermListReminders), mcp.NewTool("summarize_reminders",
		mcp.WithDescription("The user's reminders: when they fire and which activities they are for."),
		mcp.WithReadOnlyHintAnnotation(true),
	), s.generic("/api/reminders"))

	s.add(m, needs(database.PermListGoals), mcp.NewTool("summarize_goals",
		mcp.WithDescription("The user's goals: what each measures, its target and over what time."),
		mcp.WithReadOnlyHintAnnotation(true),
	), s.generic("/api/goals"))
}

// generic is a tool that gives an API answer through filterGeneric.
func (s *Server) generic(path string) server.ToolHandlerFunc {

	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

		var data any
		if err := s.callAPI(ctx, "GET", path, nil, &data); err != nil {
			return result(nil, err)
		}

		return result(filterGeneric(data, timeZone(ctx)), nil)
	}
}

type foodLogsView struct {
	Days []foodDayView `json:"days"`
	Logs []foodLogView `json:"meals,omitempty"`
}

func (s *Server) listFoodLogs(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

	tz := timeZone(ctx)

	from, to, err := dateRange(req, tz)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	logs, err := pageBack(ctx, s, "/api/eventfoodlogs", from, to,
		func(l database.UserEventFoodLog) time.Time { return l.Eventlog.UserTime.Time() })
	if err != nil {
		return result(nil, err)
	}

	meals := make([]foodLogView, 0, len(logs))
	for _, l := range logs {
		meals = append(meals, compactFoodLog(l, tz))
	}

	out := foodLogsView{Days: foodDays(meals)}
	if !req.GetBool("totals_only", false) {
		out.Logs = meals
	}

	return result(out, nil)
}

func (s *Server) listBodyLogs(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

	tz := timeZone(ctx)

	from, to, err := dateRange(req, tz)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	var metricList []database.TblUserBodyMetric
	if err := s.callAPI(ctx, "GET", "/api/bodymetrics", nil, &metricList); err != nil {
		return result(nil, err)
	}
	metrics := make(map[int]database.TblUserBodyMetric, len(metricList))
	for _, m := range metricList {
		metrics[m.ID] = m
	}

	// Body logs come all at once, newest first.
	var logs []database.UserBodyLog
	if err := s.callAPI(ctx, "GET", "/api/bodylog", nil, &logs); err != nil {
		return result(nil, err)
	}

	out := []bodyLogView{}
	for _, l := range logs {
		if t := l.BodyLog.UserTime.Time(); !t.Before(from) && !t.After(to) {
			out = append(out, compactBodyLog(l, metrics, tz))
		}
	}

	return result(out, nil)
}

func (s *Server) listTimespans(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

	tz := timeZone(ctx)

	from, to, err := dateRange(req, tz)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	spans, err := pageBack(ctx, s, "/api/timespans/tagged", from, to,
		func(l database.TaggedTimespan) time.Time { return l.Timespan.StartTime.Time() })
	if err != nil {
		return result(nil, err)
	}

	out := make([]timespanView, 0, len(spans))
	for _, l := range spans {
		out = append(out, compactTimespan(l, tz))
	}

	return result(out, nil)
}

func (s *Server) listFoods(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

	var foods []database.TblUserFood
	if err := s.callAPI(ctx, "GET", "/api/foods", nil, &foods); err != nil {
		return result(nil, err)
	}

	out := make([]foodView, 0, len(foods))
	for _, f := range foods {
		out = append(out, compactFood(f))
	}

	return result(out, nil)
}
