package auth

import (
	"context"
	"karopon/src/database"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

type fakeUserReg struct {
	tokenToUsers map[string]*database.TblUser
	accessTokens map[string]database.AccessScopes
}

func (r *fakeUserReg) CheckAccessToken(
	ctx context.Context,
	tokenStr string,
) (*database.TblUser, database.AccessScopes, bool) {

	scopes, ok := r.accessTokens[tokenStr]
	if !ok {
		return nil, database.AccessScopes{}, false
	}

	return &database.TblUser{ID: 9, Name: "token-user"}, scopes, true
}

func (r *fakeUserReg) CheckToken(ctx context.Context, tokenStr string) (*database.TblUser, bool) {

	usr, ok := r.tokenToUsers[tokenStr]

	return usr, ok
}

func expectContext(t *testing.T, expectUser *database.TblUser, yes bool) func(w http.ResponseWriter, r *http.Request) {

	return func(w http.ResponseWriter, r *http.Request) {

		user := GetUser(r)

		if yes {
			assert.True(t, user != nil, "expected user in context")
			assert.Equal(t, expectUser.Name, user.Name, "expected username to match")
		} else {
			assert.True(t, user == nil, "expected no user in context")
		}
	}
}

func newRouter(t *testing.T, session *database.TblUser, tokenProvider TokenProvider) *mux.Router {

	r := mux.NewRouter()
	r.PathPrefix("/no-auth").HandlerFunc(expectContext(t, session, false))

	noAuth := r.NewRoute().Subrouter()
	noAuth.Use(ParseAuth(tokenProvider))
	noAuth.PathPrefix("/no-require-auth1").HandlerFunc(expectContext(t, session, false))
	noAuth.PathPrefix("/no-require-auth2").HandlerFunc(expectContext(t, session, true))

	yesAuth := r.NewRoute().Subrouter()
	yesAuth.Use(ParseAuth(tokenProvider), RequireAuth())
	yesAuth.PathPrefix("/yes-require-auth").HandlerFunc(expectContext(t, session, true))

	return r
}

func TestAuthMiddleware(t *testing.T) {

	username := "test"
	password := "test"
	authToken := "this_is_auth_token" //nolint:gosec

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	assert.Nil(t, err)

	session := &database.TblUser{
		Name:     username,
		Password: passwordHash,
		Created:  database.TimeMillis(time.Now()),
	}

	reg := &fakeUserReg{
		tokenToUsers: make(map[string]*database.TblUser),
	}
	reg.tokenToUsers[authToken] = session

	t.Run("test no auth route", func(t *testing.T) {

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/no-auth", nil)

		r := newRouter(t, session, reg)
		r.ServeHTTP(rr, req)

		assert := assert.New(t)
		assert.Equal(http.StatusOK, rr.Result().StatusCode, "expected 200 ok")
	})

	t.Run("test no-require-auth1", func(t *testing.T) {

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/no-require-auth1", nil)

		r := newRouter(t, session, reg)
		r.ServeHTTP(rr, req)

		assert := assert.New(t)
		assert.Equal(http.StatusOK, rr.Result().StatusCode, "expected 200 ok")
	})

	t.Run("test no-require-auth2", func(t *testing.T) {

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/no-require-auth2", nil)
		//nolint:gosec // G124: a request cookie in a test; Secure/HttpOnly/SameSite only apply to Set-Cookie.
		req.AddCookie(&http.Cookie{
			Name:  sessionCookie,
			Value: authToken,
		})
		//nolint:gosec // G124: a request cookie in a test; Secure/HttpOnly/SameSite only apply to Set-Cookie.
		req.AddCookie(&http.Cookie{
			Name:  sessionValidCookie,
			Value: authToken,
		})

		r := newRouter(t, session, reg)
		r.ServeHTTP(rr, req)

		assert := assert.New(t)
		assert.Equal(http.StatusOK, rr.Result().StatusCode, "expected 200 ok")
	})

	t.Run("test yes-require-auth failed login", func(t *testing.T) {

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/yes-require-auth", nil)

		r := newRouter(t, session, reg)
		r.ServeHTTP(rr, req)

		assert := assert.New(t)
		assert.Equal(http.StatusUnauthorized, rr.Result().StatusCode, "expected 401")
	})

	t.Run("test yes-require-auth good login", func(t *testing.T) {

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/yes-require-auth", nil)
		//nolint:gosec // G124: a request cookie in a test; Secure/HttpOnly/SameSite only apply to Set-Cookie.
		req.AddCookie(&http.Cookie{
			Name:  sessionCookie,
			Value: authToken,
		})
		//nolint:gosec // G124: a request cookie in a test; Secure/HttpOnly/SameSite only apply to Set-Cookie.
		req.AddCookie(&http.Cookie{
			Name:  sessionValidCookie,
			Value: authToken,
		})

		r := newRouter(t, session, reg)
		r.ServeHTTP(rr, req)

		assert := assert.New(t)
		assert.Equal(http.StatusOK, rr.Result().StatusCode, "expected unauthorized")
	})

}

// Session cookies must carry SameSite=Lax so cross-site POSTs cannot ride on a login.
func TestAuthCookiesSameSiteLax(t *testing.T) {

	rr := httptest.NewRecorder()
	SetAuthToken(rr, "token", time.Now().Add(time.Hour))
	ExpireAuthToken(rr)

	cookies := rr.Result().Cookies()
	assert.Len(t, cookies, 4)

	for _, c := range cookies {
		assert.Equal(t, http.SameSiteLaxMode, c.SameSite, "cookie %s", c.Name)
	}
}

func TestGetToken(t *testing.T) {

	const validToken = "this_is_auth_token" //nolint:gosec

	reg := &fakeUserReg{tokenToUsers: make(map[string]*database.TblUser)}
	reg.tokenToUsers[validToken] = &database.TblUser{Name: "test"}

	captureToken := func(wantToken string) func(w http.ResponseWriter, r *http.Request) {
		return func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, wantToken, GetToken(r))
		}
	}

	handler := func(wantToken string) http.Handler {
		return ParseAuth(reg)(http.HandlerFunc(captureToken(wantToken)))
	}

	t.Run("no auth returns empty token", func(t *testing.T) {

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/", nil)

		handler("").ServeHTTP(rr, req)
	})

	t.Run("valid cookie sets token in context", func(t *testing.T) {

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/", nil)
		//nolint:gosec // G124: a request cookie in a test; Secure/HttpOnly/SameSite only apply to Set-Cookie.
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: validToken})
		//nolint:gosec // G124: a request cookie in a test; Secure/HttpOnly/SameSite only apply to Set-Cookie.
		req.AddCookie(&http.Cookie{Name: sessionValidCookie, Value: "peko!"})

		handler(validToken).ServeHTTP(rr, req)
	})

	t.Run("valid bearer header sets token in context", func(t *testing.T) {

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)

		handler(validToken).ServeHTTP(rr, req)
	})

	t.Run("invalid token returns empty token", func(t *testing.T) {

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/", nil)
		//nolint:gosec // G124: a request cookie in a test; Secure/HttpOnly/SameSite only apply to Set-Cookie.
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "bad_token"})
		//nolint:gosec // G124: a request cookie in a test; Secure/HttpOnly/SameSite only apply to Set-Cookie.
		req.AddCookie(&http.Cookie{Name: sessionValidCookie, Value: "peko!"})

		handler("").ServeHTTP(rr, req)
	})

	t.Run("invalid bearer token returns empty token", func(t *testing.T) {

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer bad_token")

		handler("").ServeHTTP(rr, req)
	})
}

func TestParseAuthAccessToken(t *testing.T) {

	scopes := database.AccessScopes{
		Areas: map[database.AccessArea]database.AccessLevel{database.AreaFood: database.AccessRead},
	}
	reg := &fakeUserReg{
		tokenToUsers: map[string]*database.TblUser{"session-token": {ID: 1, Name: "session-user"}},
		accessTokens: map[string]database.AccessScopes{"kp_good": scopes},
	}

	type seen struct {
		user   string
		scopes database.AccessScopes
		token  bool
	}

	run := func(header string) seen {
		var got seen
		h := ParseAuth(reg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if u := GetUser(r); u != nil {
				got.user = u.Name
			}
			got.scopes, got.token = GetScopes(r)
		}))
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		h.ServeHTTP(httptest.NewRecorder(), req)

		return got
	}

	assert.Equal(t, seen{user: "token-user", scopes: scopes, token: true}, run("Bearer kp_good"))
	assert.Equal(t, seen{}, run("Bearer kp_bad"))
	assert.Equal(t, seen{user: "session-user"}, run("Bearer session-token"))
	assert.Equal(t, seen{}, run(""))
}
