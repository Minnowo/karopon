package mcpsrv

import (
	"context"
	"karopon/src/api/auth"
	"karopon/src/database"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// toolScope is what a token needs to see and call a tool, declared where the tool is added: the
// permissions of every API route the tool calls. The API checks them again when the tool calls it;
// this only keeps tools a token cannot use out of the AI's list.
type toolScope struct {
	perms []database.Permission
	any   bool
}

func needs(perms ...database.Permission) toolScope { return toolScope{perms: perms} }
func anyTool() toolScope                           { return toolScope{any: true} }

// allows reports whether a token with the given scopes may use the tool.
func (t toolScope) allows(scopes database.AccessScopes) bool {

	if t.any {
		return true
	}

	for _, p := range t.perms {
		if !scopes.Allows(p) {
			return false
		}
	}

	return len(t.perms) > 0
}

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
		if ok && need.allows(scopes) {
			out = append(out, t)
		}
	}

	return out
}
