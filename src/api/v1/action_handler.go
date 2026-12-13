// Serves actions (package action) as API routes: one handler for every action, so each route only
// names its path and its action.

package v1

import (
	"errors"
	"io"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/api/auth"
	"karopon/src/database"
	"net/http"

	"github.com/rs/zerolog/log"
)

// maxActionBody caps the request body of an action, in bytes. The largest inputs, workout and plan
// structures, are capped at 256 KiB each.
const maxActionBody = 1 << 20

// serve makes the route handler of a raw action. Access tokens need the action's permission.
func (a *APIV1) serve(act *action.Action) *scopedHandler {

	h := func(w http.ResponseWriter, r *http.Request) {

		user := auth.GetUser(r)

		if user == nil {
			api.WriteNoUserProblem(w)
			return
		}

		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxActionBody))
		if err != nil {
			api.WriteUnreadableProblem(w)
			return
		}

		in, err := act.ReadHTTP(r, body)
		if err == nil {
			var out any
			out, err = act.Run(r.Context(), action.Call{Db: a.Db, User: user}, in)
			if err == nil {
				writeActionResult(w, out)
				return
			}
		}

		var ae *action.Error
		if errors.As(err, &ae) {
			api.WriteProblem(w, ae.Problem)
			return
		}

		log.Error().Err(err).Str("action", act.Name).Str("user", user.Name).Msg("action failed")
		api.WriteStatusProblem(w, http.StatusInternalServerError, api.CodeInternal,
			"Something went wrong on the server. Try again.")
	}

	scoped := need(database.Permission(act.Name), h)
	scoped.act = act

	return scoped
}

// writeActionResult answers with an action's output: nothing for action.None, else its JSON.
func writeActionResult(w http.ResponseWriter, out any) {

	if _, none := out.(action.None); none {
		w.WriteHeader(http.StatusOK)
		return
	}

	api.WriteJSONObj(w, out)
}
