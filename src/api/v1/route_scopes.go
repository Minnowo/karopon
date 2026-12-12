// What each API route needs from a personal access token. Routes declare it where they are
// registered (see router.go) by wrapping their handler with read, write, anyToken or account.
// requireScope reads it back from the matched route, so the route and its scope cannot drift
// apart. A route registered without a wrapper refuses access tokens, and
// TestEveryRouteDeclaresItsScope fails until it gets one.

package v1

import (
	"karopon/src/api"
	"karopon/src/api/auth"
	"karopon/src/database"
	"net/http"

	"github.com/gorilla/mux"
)

// scopedHandler is a route's handler together with what an access token needs to use it.
type scopedHandler struct {
	handler http.HandlerFunc
	area    database.AccessArea
	write   bool
	// anyToken lets every access token use the route, whatever its scopes.
	anyToken bool
	// account keeps the route to login sessions: no access token may use it.
	account bool
}

func (s *scopedHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler(w, r)
}

// allows reports whether a token with the given scopes may use the route.
func (s *scopedHandler) allows(scopes database.AccessScopes) bool {

	switch {
	case s.account:
		return false
	case s.anyToken:
		return true
	default:
		return scopes.Allows(s.area, s.write)
	}
}

// read wraps a route that only reads the area.
func read(area database.AccessArea, h http.HandlerFunc) *scopedHandler {
	return &scopedHandler{handler: h, area: area}
}

// write wraps a route that changes the area.
func write(area database.AccessArea, h http.HandlerFunc) *scopedHandler {
	return &scopedHandler{handler: h, area: area, write: true}
}

// anyToken wraps a route every access token may use, such as the user's own settings (units,
// language, time zone) or the server time.
func anyToken(h http.HandlerFunc) *scopedHandler {
	return &scopedHandler{handler: h, anyToken: true}
}

// account wraps a route that changes the account itself, so only a login session may use it: a
// leaked access token cannot change the password, see sessions or make more tokens.
func account(h http.HandlerFunc) *scopedHandler {
	return &scopedHandler{handler: h, account: true}
}

// requireScope refuses a request made with an access token unless the matched route's scope
// allows it. Requests made with a login session pass.
func requireScope(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		scopes, isToken := auth.GetScopes(r)
		if !isToken {
			next.ServeHTTP(w, r)

			return
		}

		var scoped *scopedHandler
		if route := mux.CurrentRoute(r); route != nil {
			scoped, _ = route.GetHandler().(*scopedHandler)
		}

		if scoped == nil || !scoped.allows(scopes) {
			api.WriteStatusProblem(w, http.StatusForbidden, api.CodeTokenScope,
				"This access token is not allowed to do this. Give it more scopes, or use a login.")

			return
		}

		next.ServeHTTP(w, r)
	})
}
