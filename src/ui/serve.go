// Serves the web UI embedded from ui/dist. The UI is built once per language into dist/<lang>/;
// each page load gets the bundle for the user's language setting, else the browser's
// Accept-Language, else the default language.

package ui

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io"
	"io/fs"
	"karopon/src/api/auth"
	"karopon/src/constants"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

//go:embed dist
var assets embed.FS

// bundle is one language's build of the UI.
type bundle struct {
	lang    string
	jsPath  string
	cssPath string
	index   []byte
}

// bundles holds the languages that have a build in dist, in constants.UI_LANGUAGES order. The
// first is the default.
var bundles []*bundle

func init() {

	for _, lang := range constants.UI_LANGUAGES {

		b := &bundle{
			lang:    lang,
			jsPath:  "dist/" + lang + "/static/main.js",
			cssPath: "dist/" + lang + "/static/main.css",
		}

		if _, err := fs.Stat(assets, b.jsPath); err != nil {
			log.Warn().Str("lang", lang).Msg("no UI build for this language; it falls back to the default")
			continue
		}

		b.index = buildIndex(b)
		bundles = append(bundles, b)
	}

	if len(bundles) == 0 || bundles[0].lang != constants.UI_LANGUAGES[0] {
		log.Panic().Str("lang", constants.UI_LANGUAGES[0]).Msg("the default language UI build is missing")
	}
}

// Register serves the UI on the root path. tokens resolves the session cookie, so the index
// page can be served in the logged-in user's language. Register it after every other route.
func Register(r *mux.Router, tokens auth.TokenProvider) {

	for _, b := range bundles {
		r.Handle("/"+b.lang+"/static/main.js", serveFile(b.jsPath, "text/javascript"))
		r.Handle("/"+b.lang+"/static/main.css", serveFile(b.cssPath, "text/css"))
	}

	// Icons and the manifest are the same in every build.
	def := "dist/" + bundles[0].lang
	r.Handle("/manifest.json", serveFile(def+"/manifest.json", "application/manifest+json"))
	r.Handle("/icons/icon-192.png", serveFile(def+"/icons/icon-192.png", "image/png"))
	r.Handle("/icons/icon-512.png", serveFile(def+"/icons/icon-512.png", "image/png"))
	r.Handle("/icons/apple-touch-icon.png", serveFile(def+"/icons/apple-touch-icon.png", "image/png"))
	r.Handle("/icons/favicon.png", serveFile(def+"/icons/favicon.png", "image/png"))

	index := auth.ParseAuth(tokens)(http.HandlerFunc(serveIndex))
	r.Handle("/", index)
	r.Handle("/index.html", index)
	r.Handle("/home", index)
}

func serveIndex(w http.ResponseWriter, r *http.Request) {

	b := pickBundle(r)

	w.Header().Set("Content-Type", "text/html")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Vary", "Accept-Language, Authorization, Cookie")

	if _, err := w.Write(b.index); err != nil {
		log.Debug().Err(err).Msg("failed to write indexHTML")
	}
}

// pickBundle returns the build for the logged-in user's language setting, else for the
// Accept-Language header, else the default.
func pickBundle(r *http.Request) *bundle {

	if user := auth.GetUser(r); user != nil && user.Language != "" {
		for _, b := range bundles {
			if b.lang == user.Language {
				return b
			}
		}
	}

	langs := make([]string, 0, len(bundles))
	for _, b := range bundles {
		langs = append(langs, b.lang)
	}

	lang := matchAcceptLanguage(r.Header.Get("Accept-Language"), langs)

	for _, b := range bundles {
		if b.lang == lang {
			return b
		}
	}

	return bundles[0]
}

// buildIndex returns the index page for b. The script and stylesheet URLs carry a hash of the
// file, so a new build is never served from the browser's year-long cache.
func buildIndex(b *bundle) []byte {

	var builder strings.Builder

	builder.WriteString(`<!doctype html><html lang="`)
	builder.WriteString(b.lang)
	builder.WriteString(`"><head>
        <meta charset="UTF-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1.0" />
        <meta name="color-scheme" content="dark" />
        <meta name="theme-color" content="#1b1b1b" />
        <title>Karopon</title>
        <link rel="manifest" href="/manifest.json" />
        <link rel="icon" type="image/png" href="/icons/favicon.png" />
        <link rel="apple-touch-icon" href="/icons/apple-touch-icon.png" />`)

	builder.WriteString(`<link rel="stylesheet" crossorigin href="/` + b.lang + `/static/main.css?v=`)
	builder.WriteString(fileHash(b.cssPath))
	builder.WriteString(`" />`)

	builder.WriteString(`<script type="module" crossorigin src="/` + b.lang + `/static/main.js?v=`)
	builder.WriteString(fileHash(b.jsPath))
	builder.WriteString(`"></script>`)

	builder.WriteString(`</head> <body id="app"> </body> </html>`)

	return []byte(builder.String())
}

// fileHash returns the first 8 hex digits of the SHA-256 of an embedded file.
func fileHash(path string) string {

	f, err := assets.Open(path)
	if err != nil {
		log.Panic().Err(err).Msgf("Error opening file: %s", path)
	}

	h := sha256.New()

	if _, err = io.Copy(h, f); err != nil {
		log.Panic().Err(err).Msgf("Error copying from file: %s", path)
	}

	if err := f.Close(); err != nil {
		log.Panic().Err(err).Msgf("Could not close file: %s", path)
	}

	return hex.EncodeToString(h.Sum(nil))[0:8]
}

func serveFile(name, contentType string) http.HandlerFunc {
	file, err := assets.Open(name)
	if err != nil {
		log.Panic().Err(err).Msgf("could not find %s", name)
	}
	defer file.Close()
	content, err := io.ReadAll(file)
	if err != nil {
		log.Panic().Err(err).Msgf("could not read %s", name)
	}

	return func(writer http.ResponseWriter, reg *http.Request) {
		writer.Header().Set("Content-Type", contentType)
		writer.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		_, _ = writer.Write(content)
	}
}
