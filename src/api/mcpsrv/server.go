// The MCP server: Model Context Protocol over HTTP at /mcp, so an AI app can read and change the
// user's data. Every request needs a personal access token, in the URL (?token=kp_...) or as a
// Bearer header. Action tools (tools_actions.go) run the same actions the API serves; the summary
// and logging tools call the API in process as the token's user. Either way the token's
// permissions and the API's validation apply as to any other client.

package mcpsrv

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/api/auth"
	"karopon/src/database"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	// Time zones from the MCP URL must load on hosts without a zoneinfo database.
	_ "time/tzdata"
)

// Path is where the MCP server is served.
const Path = "/mcp"

// TokenChecker checks personal access tokens; userreg.UserRegistry is one.
type TokenChecker interface {
	CheckAccessToken(ctx context.Context, tokenStr string) (*database.TblUser, database.AccessScopes, bool)
}

const instructions = `Karopon is a personal log of food, body measurements, workouts, time and goals.
Call get_settings first: it gives the user's units, time zone and today's date.
Dates in tool results and arguments are in that time zone, written YYYY-MM-DD or YYYY-MM-DD HH:MM.
Weights and distances are in the unit given next to them.`

// Server answers MCP requests at Path.
type Server struct {
	api    http.Handler
	db     database.DB
	tokens TokenChecker
	http   http.Handler
	// toolScopes holds what each tool needs from a token, by tool name (see add).
	toolScopes map[string]toolScope
}

// buildVersion is the version the MCP server reports: the module version of a release build, or
// "dev".
func buildVersion() string {

	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}

	return "dev"
}

// New makes the MCP server. apiHandler serves the API, normally the server's root router, which
// the summary tools call in process; acts are the actions served as tools, which run on db.
func New(apiHandler http.Handler, tokens TokenChecker, db database.DB, acts []*action.Action) *Server {

	s := &Server{api: apiHandler, db: db, tokens: tokens, toolScopes: map[string]toolScope{}}

	m := server.NewMCPServer("karopon", buildVersion(),
		server.WithToolCapabilities(false),
		server.WithInstructions(instructions),
		server.WithToolFilter(s.filterTools),
	)

	s.addSettingsTools(m)
	s.addWorkoutTools(m)
	s.addReadTools(m)
	s.addWriteTools(m)
	s.addActionTools(m, acts)

	s.http = server.NewStreamableHTTPServer(m,
		// Every request stands alone, and answers are plain JSON, so nothing is kept between
		// requests and the server's write timeout is never held open by a stream.
		server.WithStateLess(true),
		server.WithDisableStreaming(true),
		// The Host check guards local servers without auth against DNS rebinding. Every request
		// here needs an access token, and a reverse proxy on the same host would be refused.
		server.WithDisableLocalhostProtection(true),
	)

	return s
}

// Register serves the MCP server at Path on the router.
func (s *Server) Register(r *mux.Router) {
	r.Handle(Path, s)
}

type tzKey struct{}

// ServeHTTP checks the access token, then hands the request to the MCP transport. The token's
// user and scopes ride on the request context, which tool calls inherit.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	query := r.URL.Query()

	token := query.Get("token")
	if token == "" {
		token = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	}

	user, scopes, ok := s.tokens.CheckAccessToken(r.Context(), token)
	if !ok {
		api.WriteStatusProblem(w, http.StatusUnauthorized, api.CodeNotLoggedIn,
			"An access token is needed. Make one on the sessions page and use its MCP URL.")

		return
	}

	tz := time.UTC
	if name := query.Get("tz"); name != "" {
		if loc, err := time.LoadLocation(name); err == nil {
			tz = loc
		}
	}

	r = auth.PutAccessToken(r, user, scopes)
	r = r.WithContext(context.WithValue(r.Context(), tzKey{}, tz))

	s.http.ServeHTTP(w, r)
}

// timeZone returns the time zone of the MCP URL the call came in on, UTC when it had none.
func timeZone(ctx context.Context) *time.Location {

	if tz, ok := ctx.Value(tzKey{}).(*time.Location); ok {
		return tz
	}

	return time.UTC
}

// apiError is an API answer other than 200, with the problem's detail.
type apiError struct {
	status int
	detail string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("api answered %d: %s", e.status, e.detail)
}

// recorder keeps an API answer made in process.
type recorder struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (r *recorder) Header() http.Header         { return r.header }
func (r *recorder) Write(b []byte) (int, error) { return r.body.Write(b) }
func (r *recorder) WriteHeader(status int)      { r.status = status }

// callAPI calls the API in process as the user of ctx and decodes the JSON answer into out. body,
// when not nil, is sent as JSON. An answer other than 200 is an *apiError.
func (s *Server) callAPI(ctx context.Context, method, path string, body, out any) error {

	var reader io.Reader = http.NoBody

	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	rec := &recorder{header: http.Header{}, status: http.StatusOK}
	s.api.ServeHTTP(rec, req)

	if rec.status != http.StatusOK {
		var p api.Problem
		_ = json.Unmarshal(rec.body.Bytes(), &p)

		return &apiError{status: rec.status, detail: p.Detail}
	}

	if out == nil {
		return nil
	}

	return json.Unmarshal(rec.body.Bytes(), out)
}

// result turns a tool's answer into a tool result: data as compact JSON, or an error the AI can
// read and tell the user about, such as a scope the token lacks.
func result(data any, err error) (*mcp.CallToolResult, error) {

	if err != nil {
		var ae *apiError
		if errors.As(err, &ae) && ae.detail != "" {
			return mcp.NewToolResultError(ae.detail), nil
		}

		return mcp.NewToolResultError(err.Error()), nil
	}

	b, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	return mcp.NewToolResultText(string(b)), nil
}
