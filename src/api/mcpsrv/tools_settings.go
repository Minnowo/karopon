package mcpsrv

import (
	"context"
	"karopon/src/api/auth"
	"karopon/src/database"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// settingsView is what an AI needs to read the user's data right: units, time zone, today, and
// what this token may do.
type settingsView struct {
	Name         string `json:"name"`
	WeightUnit   string `json:"weight_unit"`
	DistanceUnit string `json:"distance_unit"`
	TimeZone     string `json:"time_zone"`
	Today        string `json:"today"`
	Access       string `json:"access"`
}

func (s *Server) addSettingsTools(m *server.MCPServer) {

	s.add(m, anyTool(), mcp.NewTool(
		"get_settings",
		mcp.WithDescription(
			"The user's name, units, time zone, today's date and what this connection may read or change. Call it first.",
		),
		mcp.WithReadOnlyHintAnnotation(true),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

		var user database.TblUser
		if err := s.callAPI(ctx, "GET", "/api/user", nil, &user); err != nil {
			return result(nil, err)
		}

		tz := timeZone(ctx)
		scopes, _ := auth.ContextScopes(ctx)

		return result(settingsView{
			Name:         user.Name,
			WeightUnit:   string(user.WeightUnit),
			DistanceUnit: string(user.DistanceUnit),
			TimeZone:     tz.String(),
			Today:        time.Now().In(tz).Format("2006-01-02 (Monday)"),
			Access:       scopes.String(),
		}, nil)
	})
}
