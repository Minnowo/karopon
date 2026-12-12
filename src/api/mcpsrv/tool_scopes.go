package mcpsrv

import (
	"context"
	"karopon/src/api/auth"
	"karopon/src/database"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// toolScope is what a token needs to see and call a tool, declared where the tool is added. The
// API checks scopes again when the tool calls it; this only keeps tools a token cannot use out
// of the AI's list.
type toolScope struct {
	area  database.AccessArea
	write bool
	any   bool
}

func readTool(area database.AccessArea) toolScope  { return toolScope{area: area} }
func writeTool(area database.AccessArea) toolScope { return toolScope{area: area, write: true} }
func anyTool() toolScope                           { return toolScope{any: true} }

// add adds a tool that tokens with the given scope may see and call.
func (s *Server) add(m *server.MCPServer, need toolScope, tool mcp.Tool, handler server.ToolHandlerFunc) {
	s.toolScopes[tool.Name] = need
	m.AddTool(tool, handler)
}

// filterTools keeps the tools the request's token may use.
func (s *Server) filterTools(ctx context.Context, tools []mcp.Tool) []mcp.Tool {

	scopes, _ := auth.ContextScopes(ctx)
	out := make([]mcp.Tool, 0, len(tools))

	for _, t := range tools {
		need, ok := s.toolScopes[t.Name]
		if ok && (need.any || scopes.Allows(need.area, need.write)) {
			out = append(out, t)
		}
	}

	return out
}
