// Serves actions (package action) as MCP tools: one tool per action, with the action's name,
// description and input schema, so every action the API offers is a tool without writing one.

package mcpsrv

import (
	"context"
	"encoding/json"
	"errors"
	"karopon/src/api/action"
	"karopon/src/api/auth"
	"karopon/src/database"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/rs/zerolog/log"
)

// addActionTools adds a tool for each action, shown to tokens that have its permissions.
func (s *Server) addActionTools(m *server.MCPServer, acts []*action.Action) {

	for _, act := range acts {
		tool := mcp.NewToolWithRawSchema(act.Name, act.Description, act.Schema)
		tool.Annotations = actionHints(act)
		s.add(m, needs(act.Perms...), tool, s.actionTool(act))
	}
}

// actionTool runs an action for the token's user. The token must have every permission the
// action needs. The MCP library already refuses tools the filter hides; checking here as well
// keeps an action closed if that ever changes, since actions do not pass the API's route checks.
func (s *Server) actionTool(act *action.Action) server.ToolHandlerFunc {

	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

		user := auth.ContextUser(ctx)
		scopes, _ := auth.ContextScopes(ctx)

		if user == nil || !needs(act.Perms...).allows(scopes) {
			return mcp.NewToolResultError("This access token is not allowed to do this. " +
				"Give it more permissions on the sessions page."), nil
		}

		args, err := json.Marshal(req.GetArguments())
		if err != nil {
			return nil, err
		}

		in, err := act.DecodeJSON(args)
		if err == nil {
			var out any
			out, err = act.Run(ctx, action.Call{Db: s.db, User: user}, in)
			if err == nil {
				return actionResult(out)
			}
		}

		var ae *action.Error
		if errors.As(err, &ae) {
			return mcp.NewToolResultError(ae.Error()), nil
		}

		log.Error().Err(err).Str("action", act.Name).Str("user", user.Name).Msg("action failed")

		return mcp.NewToolResultError("Something went wrong on the server. Try again."), nil
	}
}

// actionResult is an action's output as a tool result: "Done." for action.None, else its JSON.
func actionResult(out any) (*mcp.CallToolResult, error) {

	if _, none := out.(action.None); none {
		return mcp.NewToolResultText("Done."), nil
	}

	b, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}

	return mcp.NewToolResultText(string(b)), nil
}

// actionHints tells an MCP client whether a tool only reads, and whether it may destroy something:
// an action that changes data may, unless it only creates.
func actionHints(act *action.Action) mcp.ToolAnnotation {

	readOnly := true
	for _, p := range act.Perms {
		if info, ok := database.LookupPermission(p); !ok || info.Write {
			readOnly = false
		}
	}

	destructive := !readOnly && !strings.HasPrefix(act.Name, "create_")

	return mcp.ToolAnnotation{ReadOnlyHint: &readOnly, DestructiveHint: &destructive}
}
