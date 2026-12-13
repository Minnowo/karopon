package v1

import (
	"encoding/json"
	"errors"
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

	name, scopes, errs := checkAccessTokenFields(req.Name, req.Scopes, req.Expires)

	if len(errs) > 0 {
		api.WriteValidationProblem(w, errs)
		return
	}

	secret, row, err := a.UserReg.NewAccessToken(r.Context(), user.ID, name, scopes, req.Expires.Time())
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

// updateUserAccessToken changes the name, scopes and expiry of one of the user's tokens. The token
// itself stays the same, so apps using it keep working with the new scopes from their next request.
func (a *APIV1) updateUserAccessToken(w http.ResponseWriter, r *http.Request) {

	user := auth.GetUser(r)

	if user == nil {
		api.WriteNoUserProblem(w)
		return
	}

	var req struct {
		ID      int                 `json:"id"`
		Name    string              `json:"name"`
		Scopes  string              `json:"scopes"`
		Expires database.TimeMillis `json:"expires"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteUnreadableProblem(w)
		return
	}

	var tokens []database.TblUserAccessToken

	if err := a.Db.LoadUserAccessTokens(r.Context(), user.ID, &tokens); err != nil {

		log.Error().Err(err).Int("userID", user.ID).Msg("failed to load access tokens")
		api.WriteStatusProblem(
			w,
			http.StatusInternalServerError,
			api.CodeAccessTokenUpdateFailed,
			"The token could not be saved. Try again.",
		)

		return
	}

	// An expiry left as it was is kept even when it has passed, so an expired token can still be
	// renamed or given other scopes; it stays expired until it gets a later date or none.
	expiresKept := false
	found := false

	for _, tok := range tokens {
		if tok.ID == req.ID {
			found = true
			expiresKept = tok.Expires.Time().Equal(req.Expires.Time())
		}
	}

	if !found {
		writeAccessTokenNotFound(w)
		return
	}

	checkExpires := req.Expires
	if expiresKept {
		checkExpires = database.TimeMillis{}
	}

	name, scopes, errs := checkAccessTokenFields(req.Name, req.Scopes, checkExpires)

	if len(errs) > 0 {
		api.WriteValidationProblem(w, errs)
		return
	}

	row := database.TblUserAccessToken{
		ID: req.ID, UserID: user.ID, Name: name, Scopes: scopes.String(), Expires: req.Expires,
	}

	err := a.Db.UpdateUserAccessToken(r.Context(), &row)

	if errors.Is(err, database.ErrUserDoesNotHaveThisID) {
		writeAccessTokenNotFound(w)
		return
	}

	if err != nil {

		log.Error().Err(err).Int("userID", user.ID).Msg("failed to update access token")
		api.WriteStatusProblem(
			w,
			http.StatusInternalServerError,
			api.CodeAccessTokenUpdateFailed,
			"The token could not be saved. Try again.",
		)

		return
	}

	w.WriteHeader(http.StatusOK)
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

// checkAccessTokenFields checks the fields a user sets on a token, for making one or changing it.
// It returns the trimmed name and the parsed scopes, or the problems found.
func checkAccessTokenFields(
	rawName string,
	rawScopes string,
	expires database.TimeMillis,
) (string, database.AccessScopes, []api.FieldProblem) {

	name := strings.TrimSpace(rawName)
	scopes, scopesErr := database.ParseAccessScopes(rawScopes)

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
	case scopes.IsEmpty():
		errs = append(errs, api.FieldProblem{
			Pointer: "#/scopes",
			Code:    api.CodeAccessTokenScopesEmpty,
			Detail:  "Give the token at least one thing it may do.",
		})
	}

	if !expires.Time().IsZero() && expires.Time().Before(time.Now()) {
		errs = append(errs, api.FieldProblem{
			Pointer: "#/expires", Code: api.CodeAccessTokenExpiresPast, Detail: "The expiry date has already passed.",
		})
	}

	return name, scopes, errs
}

// writeAccessTokenNotFound answers a token id that is not one of the user's tokens.
func writeAccessTokenNotFound(w http.ResponseWriter) {
	api.WriteStatusProblem(
		w,
		http.StatusNotFound,
		api.CodeAccessTokenNotFound,
		"This token could not be found. Reload the page and try again.",
	)
}
