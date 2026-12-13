package auth

import (
	"context"
	"karopon/src/api"
	"karopon/src/constants"
	"karopon/src/database"
	"net/http"
	"strings"
	"time"

	"github.com/minnowo/log4zero"
)

var (
	ctxUserKey         = struct{ name string }{name: "user"}
	ctxTokenKey        = struct{ name string }{name: "token"}
	ctxScopesKey       = struct{ name string }{name: "scopes"}
	sessionCookie      = constants.SESSION_COOKIE
	sessionValidCookie = constants.SESSION_VALID_COOKIE
	tokenHeader        = "Authorization"
	bearerTokenPrefix  = "Bearer "
)

type TokenProvider interface {
	// CheckToken checks a login session token.
	CheckToken(ctx context.Context, tokenStr string) (*database.TblUser, bool)
	// CheckAccessToken checks a personal access token, see constants.ACCESS_TOKEN_PREFIX.
	CheckAccessToken(ctx context.Context, tokenStr string) (*database.TblUser, database.AccessScopes, bool)
}

var logger = log4zero.Get("auth-middleware")

// secure is off so a self-hosted server works over plain http.
// todo: make this a server setting?
const secure bool = false

func ExpireAuthToken(w http.ResponseWriter) {
	//nolint:gosec // G124: Secure is off on purpose, see the secure constant.
	http.SetCookie(w, &http.Cookie{
		Expires:  time.Unix(0, 0),
		Path:     "/",
		Name:     sessionCookie,
		Value:    "",
		MaxAge:   -1,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		HttpOnly: true,
	})
	//nolint:gosec // G124: Secure is off on purpose, see the secure constant.
	http.SetCookie(w, &http.Cookie{
		Expires:  time.Unix(0, 0),
		Path:     "/",
		Name:     sessionValidCookie,
		Value:    "",
		MaxAge:   -1,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		HttpOnly: true,
	})
}

func SetAuthToken(w http.ResponseWriter, token string, expires time.Time) {
	//nolint:gosec // G124: Secure is off on purpose, see the secure constant.
	http.SetCookie(w, &http.Cookie{
		Path:     "/",
		Name:     sessionCookie,
		Value:    token,
		Expires:  expires,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		HttpOnly: true,
	})
	//nolint:gosec // G124: Secure is off on purpose, see the secure constant.
	http.SetCookie(w, &http.Cookie{
		Path:     "/",
		Name:     sessionValidCookie,
		Value:    "peko!",
		Expires:  expires,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		HttpOnly: false,
	})
}

// ParseAuth parses the session cookie, or a token in the Authorization header, into a user from the
// userReg and adds it to the request. A personal access token also adds its scopes (see GetScopes).
func ParseAuth(tokenProvider TokenProvider) func(next http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			token := r.Header.Get(tokenHeader)

			if token == "" {

				authToken, err := r.Cookie(sessionCookie)
				_, err2 := r.Cookie(sessionValidCookie)

				if err != nil || err2 != nil {
					if err == nil || err2 == nil {
						ExpireAuthToken(w)
					}
				} else {
					token = authToken.Value
				}
			} else if strings.HasPrefix(token, bearerTokenPrefix) {
				token = token[len(bearerTokenPrefix):]
			}

			if strings.HasPrefix(token, constants.ACCESS_TOKEN_PREFIX) {
				r = withAccessToken(r, tokenProvider, token)
				token = ""
			}

			if token != "" {

				user, ok := tokenProvider.CheckToken(r.Context(), token)

				if ok {
					logger.Debug().
						Str("user", user.Name).
						Int("userID", user.ID).
						Str("path", r.URL.Path).
						Msg("Authentication successful")

					r = PutUser(r, user)
					r = putToken(r, token)
				} else {
					ExpireAuthToken(w)
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireAuth requires that the request has a valid user, otherwise it returns a 401.
func RequireAuth() func(next http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			if !IsAuthed(r) {
				api.WriteNoUserProblem(w)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// GetUser returns the user authenticated for this request or null.
func GetUser(r *http.Request) *database.TblUser {
	return ContextUser(r.Context())
}

// ContextUser is GetUser for a context taken from a request.
func ContextUser(ctx context.Context) *database.TblUser {

	u, ok := ctx.Value(ctxUserKey).(*database.TblUser)

	if ok {
		return u
	}

	return nil
}

// PutUser adds the user to this request.
func PutUser(r *http.Request, user *database.TblUser) *http.Request {

	ctx := context.WithValue(r.Context(), ctxUserKey, user)

	return r.WithContext(ctx)
}

// GetToken returns the raw session token string stored in the request context, or empty string if not present.
func GetToken(r *http.Request) string {

	t, _ := r.Context().Value(ctxTokenKey).(string)

	return t
}

func putToken(r *http.Request, token string) *http.Request {

	ctx := context.WithValue(r.Context(), ctxTokenKey, token)

	return r.WithContext(ctx)
}

// withAccessToken returns the request with the user and scopes of a personal access token, or
// unchanged when the token is not valid.
func withAccessToken(r *http.Request, tokenProvider TokenProvider, token string) *http.Request {

	user, scopes, ok := tokenProvider.CheckAccessToken(r.Context(), token)
	if !ok {
		return r
	}

	logger.Debug().Int("userID", user.ID).Str("path", r.URL.Path).Msg("Access token accepted")

	return PutAccessToken(r, user, scopes)
}

// PutAccessToken adds the user and scopes of a checked personal access token to the request, as
// ParseAuth does.
func PutAccessToken(r *http.Request, user *database.TblUser, scopes database.AccessScopes) *http.Request {
	return putScopes(PutUser(r, user), scopes)
}

// GetScopes returns the scopes of the personal access token the request was made with, and true;
// or false for a request made with a login session (which has every scope) or no login.
func GetScopes(r *http.Request) (database.AccessScopes, bool) {
	return ContextScopes(r.Context())
}

// ContextScopes is GetScopes for a context taken from a request.
func ContextScopes(ctx context.Context) (database.AccessScopes, bool) {

	s, ok := ctx.Value(ctxScopesKey).(database.AccessScopes)

	return s, ok
}

func putScopes(r *http.Request, scopes database.AccessScopes) *http.Request {

	ctx := context.WithValue(r.Context(), ctxScopesKey, scopes)

	return r.WithContext(ctx)
}

// IsAuthed returns if the request has a valid user.
func IsAuthed(r *http.Request) bool {

	ok := GetUser(r) != nil

	return ok
}
