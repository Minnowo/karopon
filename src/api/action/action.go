// Actions: each thing the API can do, defined once with its input, output, permissions and the work
// itself, so the HTTP API and the MCP server are both made from the same definition and cannot
// drift apart.

package action

import (
	"bytes"
	"context"
	"encoding/json"
	"karopon/src/database"
	"net/http"
	"reflect"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/rs/zerolog/log"
)

// Action is one thing the API can do. Make one with New.
type Action struct {
	// Name is how clients call the action: verb_noun, e.g. create_exercise. It is also the
	// permission a token needs to use it.
	Name string
	// Description says what the action does, for an AI choosing a tool.
	Description string
	// Perms are the permissions a token needs to use the action: its own.
	Perms []database.Permission
	// Schema is the JSON schema of the input, made from the input type.
	Schema json.RawMessage

	newIn    func() any
	fromHTTP func(r *http.Request) (any, error)
	run      func(ctx context.Context, c Call, in any) (any, error)
}

// Spec is what New needs to know about an action besides its work.
type Spec struct {
	Name        string
	Description string
}

// Call is one use of an action: the user it is for and the database it works on.
type Call struct {
	Db   database.DB
	User *database.TblUser
}

// None is the output of an action that answers with nothing but success.
type None struct{}

// New makes an action from its spec and its work. In is the input, decoded from JSON, whose field
// tags give the MCP schema (json for names, jsonschema for descriptions); Out is the answer,
// encoded as JSON. run returns an *Error for anything the caller should see; other errors are
// answered as an internal failure.
func New[In, Out any](spec Spec, run func(ctx context.Context, c Call, in In) (Out, error)) *Action {

	a := &Action{
		Name:        spec.Name,
		Description: spec.Description,
		Perms:       []database.Permission{database.Permission(spec.Name)},
		Schema:      inputSchema[In](spec.Name),
		newIn:       func() any { return new(In) },
		run: func(ctx context.Context, c Call, in any) (any, error) {
			typed, ok := in.(*In)
			if !ok {
				return nil, Unreadable()
			}

			return run(ctx, c, *typed)
		},
	}

	return a
}

// NewWithHTTP is New for an action whose API route is a GET that takes its input from the path or
// the query: fromHTTP reads it, answering an *Error for input it cannot read. Over MCP the input
// is JSON as for any action.
func NewWithHTTP[In, Out any](
	spec Spec,
	fromHTTP func(r *http.Request) (In, error),
	run func(ctx context.Context, c Call, in In) (Out, error),
) *Action {

	a := New(spec, run)
	a.fromHTTP = func(r *http.Request) (any, error) {
		in, err := fromHTTP(r)
		if err != nil {
			return nil, err
		}

		return &in, nil
	}

	return a
}

// DecodeJSON reads the action's input from JSON. Empty input is the zero input, as an MCP call
// without arguments sends. A body that does not decode is an *Error.
func (a *Action) DecodeJSON(b []byte) (any, error) {

	in := a.newIn()

	if len(b) == 0 {
		return in, nil
	}

	// A Decoder, like the API's handlers always used, reads the first value and ignores what follows.
	if err := json.NewDecoder(bytes.NewReader(b)).Decode(in); err != nil {
		return nil, Unreadable()
	}

	return in, nil
}

// ReadHTTP reads the action's input from a request: a GET route's path and query (nothing, unless
// the action was made with NewWithHTTP), or the JSON body of any other method, where an empty body
// is unreadable.
func (a *Action) ReadHTTP(r *http.Request, body []byte) (any, error) {

	if r.Method == http.MethodGet {
		if a.fromHTTP == nil {
			return a.newIn(), nil
		}

		return a.fromHTTP(r)
	}

	if len(body) == 0 {
		return nil, Unreadable()
	}

	return a.DecodeJSON(body)
}

// Run does the action's work with input from DecodeJSON or ReadHTTP. c must hold the database and
// the user; the transport checks both, and the user's permissions, before calling it.
func (a *Action) Run(ctx context.Context, c Call, in any) (any, error) {
	return a.run(ctx, c, in)
}

// schemaTypes are the schemas of types whose JSON is not what their Go type suggests.
var schemaTypes = map[reflect.Type]*jsonschema.Schema{
	reflect.TypeFor[database.TimeMillis](): {Type: "integer", Description: "Unix time in milliseconds."},
	reflect.TypeFor[database.Timezone]():   {Type: "string", Description: "An IANA time zone, e.g. Europe/Paris."},
}

// inputSchema is the JSON schema of In: json tags name the fields, jsonschema tags describe them,
// and fields without omitempty are required. If In cannot be described it logs why and returns
// nil, which TestEveryActionIsDescribed also catches; name is the action's, for the log.
func inputSchema[In any](name string) json.RawMessage {

	schema, err := jsonschema.For[In](&jsonschema.ForOptions{TypeSchemas: schemaTypes})
	if err != nil {
		log.Error().Err(err).Str("action", name).Msg("action input has no JSON schema")
		return nil
	}

	b, err := json.Marshal(schema)
	if err != nil {
		log.Error().Err(err).Str("action", name).Msg("action input schema does not encode")
		return nil
	}

	return b
}
