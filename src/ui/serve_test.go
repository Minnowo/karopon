// Tests that the index page is served in the user's language, else the browser's, else English.
// They need the en and ja builds in dist (make generate, or the stubs CI creates).

package ui

import (
	"context"
	"karopon/src/database"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"karopon/src/constants"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// langTokens accepts the token "t" as a user whose language setting is lang.
type langTokens struct {
	lang string
}

func (p langTokens) CheckToken(ctx context.Context, token string) (*database.TblUser, bool) {
	if token != "t" {
		return nil, false
	}

	return &database.TblUser{ID: 1, Name: "alice", Language: p.lang}, true
}

func (p langTokens) CheckAccessToken(
	ctx context.Context,
	token string,
) (*database.TblUser, database.AccessScopes, bool) {
	return nil, database.AccessScopes{}, false
}

func TestIndexLanguage(t *testing.T) {

	cases := []struct {
		name           string
		userLang       string
		loggedIn       bool
		acceptLanguage string
		want           string
	}{
		{"default", "", false, "", "en"},
		{"browser", "", false, "ja-JP,ja;q=0.9,en;q=0.8", "ja"},
		{"unsupported browser language", "", false, "fr-FR", "en"},
		{"user follows browser", "", true, "ja", "ja"},
		{"user setting wins", "en", true, "ja", "en"},
		{"user setting", "ja", true, "en-US", "ja"},
		{"unknown user setting", "xx", true, "ja", "ja"},
	}

	for _, c := range cases {
		r := mux.NewRouter()
		Register(r, langTokens{lang: c.userLang})

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if c.acceptLanguage != "" {
			req.Header.Set("Accept-Language", c.acceptLanguage)
		}
		if c.loggedIn {
			req.Header.Set("Authorization", "Bearer t")
		}
		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)

		require.Equal(t, http.StatusOK, rr.Code, c.name)
		body := rr.Body.String()
		assert.Contains(t, body, `<html lang="`+c.want+`">`, c.name)
		assert.Contains(t, body, `src="/`+c.want+`/static/main.js?v=`, c.name)
		assert.Contains(t, body, `href="/`+c.want+`/static/main.css?v=`, c.name)
		assert.Contains(t, rr.Header().Get("Vary"), "Accept-Language", c.name)
	}
}

func TestLanguageBundlesAreServed(t *testing.T) {

	r := mux.NewRouter()
	Register(r, langTokens{})

	for _, path := range []string{"/en/static/main.js", "/ja/static/main.js", "/ja/static/main.css", "/manifest.json"} {
		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
		assert.Equal(t, http.StatusOK, rr.Code, path)
	}
}

// The language list lives in three places: constants.UI_LANGUAGES, the UI build script and the
// settings page's list. A language missing from one would be unbuildable, unserved or unpickable.
func TestUILanguagesMatchTheUIBuild(t *testing.T) {

	pkg, err := os.ReadFile("package.json")
	require.NoError(t, err)
	settings, err := os.ReadFile("src/i18n/languages.ts")
	require.NoError(t, err)

	assert.Equal(t, len(constants.UI_LANGUAGES), strings.Count(string(pkg), "KAROPON_LANG="), "package.json builds")

	for _, lang := range constants.UI_LANGUAGES {
		_, err := os.Stat("src/i18n/" + lang + ".ts")
		require.NoError(t, err, lang)
		assert.Contains(t, string(pkg), "KAROPON_LANG="+lang+" vite build", lang)
		assert.Contains(t, string(settings), "'"+lang+"'", lang)
	}
}
