package v1

import (
	"encoding/json"
	"karopon/src/api"
	"karopon/src/api/auth"
	"karopon/src/database"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/rs/zerolog/log"
)

// maxAccessTokenNameLen caps the name of a personal access token, in characters.
const maxAccessTokenNameLen = 100

// getUserAccessTokens lists the user's personal access tokens, without their hashes.
func (a *APIV1) getUserAccessTokens(w http.ResponseWriter, r *http.Request) {

	user := auth.GetUser(r)

	if user == nil {
		api.WriteNoUserProblem(w)
		return
	}

	var tokens []database.TblUserAccessToken

	if err := a.Db.LoadUserAccessTokens(r.Context(), user.ID, &tokens); err != nil {

		log.Error().Err(err).Int("userID", user.ID).Msg("failed to load access tokens")
		api.WriteStatusProblem(
			w,
			http.StatusInternalServerError,
			api.CodeAccessTokensLoadFailed,
			"Your access tokens could not be loaded. Reload the page to try again.",
		)

		return
	}

	api.WriteJSONArr(w, tokens)
}

// addUserAccessToken makes a personal access token. The response holds the token, written out,
// once; only its hash is kept.
func (a *APIV1) addUserAccessToken(w http.ResponseWriter, r *http.Request) {

	user := auth.GetUser(r)

	if user == nil {
		api.WriteNoUserProblem(w)
		return
	}

	var req struct {
		Name    string              `json:"name"`
		Scopes  string              `json:"scopes"`
		Expires database.TimeMillis `json:"expires"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteUnreadableProblem(w)
		return
	}

	name := strings.TrimSpace(req.Name)
	scopes, scopesErr := database.ParseAccessScopes(req.Scopes)
	expires := req.Expires.Time()

	var errs []api.FieldProblem

	switch {
	case name == "":
		errs = append(errs, api.FieldProblem{
			Pointer: "#/name", Code: api.CodeAccessTokenNameRequired, Detail: "Enter a name for the token.",
		})
	case utf8.RuneCountInString(name) > maxAccessTokenNameLen:
		errs = append(errs, api.FieldProblem{
			Pointer: "#/name", Code: api.CodeAccessTokenNameTooLong,
			Params: api.Params{"max": maxAccessTokenNameLen}, Detail: "The name is too long.",
		})
	}

	switch {
	case scopesErr != nil:
		errs = append(errs, api.FieldProblem{
			Pointer: "#/scopes", Code: api.CodeAccessTokenScopesInvalid, Detail: "The scopes could not be read.",
		})
	case len(scopes) == 0:
		errs = append(errs, api.FieldProblem{
			Pointer: "#/scopes",
			Code:    api.CodeAccessTokenScopesEmpty,
			Detail:  "Give the token access to at least one area.",
		})
	}

	if !expires.IsZero() && expires.Before(time.Now()) {
		errs = append(errs, api.FieldProblem{
			Pointer: "#/expires", Code: api.CodeAccessTokenExpiresPast, Detail: "The expiry date has already passed.",
		})
	}

	if len(errs) > 0 {
		api.WriteValidationProblem(w, errs)
		return
	}

	secret, row, err := a.UserReg.NewAccessToken(r.Context(), user.ID, name, scopes, expires)
	if err != nil {
		api.WriteStatusProblem(
			w,
			http.StatusInternalServerError,
			api.CodeAccessTokenSaveFailed,
			"The token could not be made. Try again.",
		)

		return
	}

	api.WriteJSONObj(w, struct {
		Token  database.TblUserAccessToken `json:"token"`
		Secret string                      `json:"secret"`
	}{row, secret})
}

// deleteUserAccessToken revokes one of the user's personal access tokens.
func (a *APIV1) deleteUserAccessToken(w http.ResponseWriter, r *http.Request) {

	user := auth.GetUser(r)

	if user == nil {
		api.WriteNoUserProblem(w)
		return
	}

	var req struct {
		ID int `json:"id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteUnreadableProblem(w)
		return
	}

	if err := a.Db.DeleteUserAccessToken(r.Context(), user.ID, req.ID); err != nil {

		log.Error().Err(err).Int("userID", user.ID).Msg("failed to delete access token")
		api.WriteStatusProblem(
			w,
			http.StatusInternalServerError,
			api.CodeAccessTokenDeleteFailed,
			"The token could not be deleted. Try again.",
		)

		return
	}

	w.WriteHeader(http.StatusOK)
}
