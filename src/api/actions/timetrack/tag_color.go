// Answers shared by the tag color actions.

package timetrack

import (
	"karopon/src/api"
	"karopon/src/api/action"
	"net/http"
	"regexp"
)

var (
	reColorHex    = regexp.MustCompile(`^#([0-9A-Fa-f]{3}|[0-9A-Fa-f]{6})$`)
	reColorCSSVar = regexp.MustCompile(`^--[a-zA-Z][a-zA-Z0-9-]*$`)
)

// tagColorUnreadable answers a color request the page could not have sent.
func tagColorUnreadable() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodeTagColorRequestUnreadable,
		"The request could not be read. Reload the page and try again.",
	)
}
