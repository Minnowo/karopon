// Checks shared by the tag actions. A tag is a category and a name, such as work:desk.

package timetrack

import (
	"fmt"
	"karopon/src/api"
	"unicode/utf8"
)

// maxTagPartLength caps a tag's category and name, in characters.
const maxTagPartLength = 128

// TagIn names a tag by its two parts.
type TagIn struct {
	Namespace string `json:"namespace" jsonschema:"The tag's category, e.g. work."`
	Name      string `json:"name"      jsonschema:"The tag's name, e.g. desk."`
}

// checkTagParts returns one field problem per part of a tag that cannot be saved. namespace and
// name must already be trimmed; nsPointer and namePointer are where the two parts are in the
// request, such as "#/namespace".
func checkTagParts(namespace string, name string, nsPointer string, namePointer string) []api.FieldProblem {

	var errs []api.FieldProblem
	tooLong := fmt.Sprintf("Use at most %d characters.", maxTagPartLength)

	switch {
	case namespace == "":
		errs = append(errs, api.FieldProblem{
			Pointer: nsPointer, Code: api.CodeTagNamespaceRequired, Detail: "Enter a category, such as work.",
		})
	case utf8.RuneCountInString(namespace) > maxTagPartLength:
		errs = append(errs, api.FieldProblem{
			Pointer: nsPointer,
			Code:    api.CodeTagPartTooLong,
			Params:  api.Params{"max": maxTagPartLength},
			Detail:  tooLong,
		})
	}

	switch {
	case name == "":
		errs = append(errs, api.FieldProblem{
			Pointer: namePointer, Code: api.CodeTagNameRequired, Detail: "Enter a name, such as desk.",
		})
	case utf8.RuneCountInString(name) > maxTagPartLength:
		errs = append(errs, api.FieldProblem{
			Pointer: namePointer,
			Code:    api.CodeTagPartTooLong,
			Params:  api.Params{"max": maxTagPartLength},
			Detail:  tooLong,
		})
	}

	return errs
}
