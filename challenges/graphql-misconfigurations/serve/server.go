package serve

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/graphql-go/graphql"
)

const sessionCookie = "session"
const sessionValue = "valid-session-token"

type ctxKey struct{}

func authenticated(ctx context.Context) bool {
	ok, _ := ctx.Value(ctxKey{}).(bool)
	return ok
}

var users = []map[string]any{
	{"id": "1", "name": "alice", "email": "alice@example.com"},
	{"id": "2", "name": "bob", "email": "bob@example.com"},
}

func buildSchema(vulnerable bool) graphql.Schema {
	user := graphql.NewObject(graphql.ObjectConfig{
		Name: "User",
		Fields: graphql.Fields{
			"id":    &graphql.Field{Type: graphql.String},
			"name":  &graphql.Field{Type: graphql.String},
			"email": &graphql.Field{Type: graphql.String},
		},
	})

	requireAuth := func(next graphql.FieldResolveFn) graphql.FieldResolveFn {
		return func(p graphql.ResolveParams) (any, error) {
			if !authenticated(p.Context) {
				return nil, fmt.Errorf("authentication required")
			}
			return next(p)
		}
	}

	notes := func(graphql.ResolveParams) (any, error) {
		return []string{"rotate the production database password", "admin panel is at /internal/admin"}, nil
	}
	// vulnerable: this field is readable without credentials
	if !vulnerable {
		notes = requireAuth(notes)
	}

	query := graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			"hello":         &graphql.Field{Type: graphql.String, Resolve: func(graphql.ResolveParams) (any, error) { return "world", nil }},
			"users":         &graphql.Field{Type: graphql.NewList(user), Resolve: requireAuth(func(graphql.ResolveParams) (any, error) { return users, nil })},
			"internalNotes": &graphql.Field{Type: graphql.NewList(graphql.String), Resolve: notes},
		},
	})

	mutation := graphql.NewObject(graphql.ObjectConfig{
		Name: "Mutation",
		Fields: graphql.Fields{
			"updateEmail": &graphql.Field{
				Type: graphql.String,
				Args: graphql.FieldConfigArgument{"email": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)}},
				Resolve: requireAuth(func(p graphql.ResolveParams) (any, error) {
					return "email updated to " + p.Args["email"].(string), nil
				}),
			},
		},
	})

	schema, err := graphql.NewSchema(graphql.SchemaConfig{Query: query, Mutation: mutation})
	if err != nil {
		log.Fatal(err)
	}
	return schema
}

var suggestionRe = regexp.MustCompile(`\s*Did you mean .*$`)

// stripSuggestions removes the "Did you mean" hints graphql-go appends to
// validation errors, which let a client rebuild the schema even with
// introspection disabled.
func stripSuggestions(msg string) string {
	return suggestionRe.ReplaceAllString(msg, "")
}

const graphiqlPage = `<!doctype html>
<html><head><title>GraphiQL</title>
<link rel="stylesheet" href="https://unpkg.com/graphiql/graphiql.min.css" /></head>
<body style="margin:0"><div id="graphiql" style="height:100vh">Loading GraphiQL...</div>
<script src="https://unpkg.com/react/umd/react.production.min.js"></script>
<script src="https://unpkg.com/react-dom/umd/react-dom.production.min.js"></script>
<script src="https://unpkg.com/graphiql/graphiql.min.js"></script>
<script>
  const fetcher = GraphiQL.createFetcher({ url: '/graphql' });
  ReactDOM.render(React.createElement(GraphiQL, { fetcher }), document.getElementById('graphiql'));
</script></body></html>`

type request struct {
	Query         string         `json:"query"`
	OperationName string         `json:"operationName"`
	Variables     map[string]any `json:"variables"`
}

// RunServer serves a GraphQL API on /graphql.
//
// vulnerable: introspection is on, GraphiQL is served on /graphql and
// /graphiql, errors carry field suggestions ("Did you mean"), queries are accepted over GET and
// application/x-www-form-urlencoded while the session is a cookie (CSRF), and
// the internalNotes query field is readable without credentials.
//
// fixed: introspection, GraphiQL and suggestions are off, only POST
// application/json is accepted and every sensitive field requires a session.
func RunServer(port string, vulnerable bool) {
	schema := buildSchema(vulnerable)
	mux := http.NewServeMux()

	reply := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(v)
	}
	errorsOf := func(msgs ...string) map[string]any {
		errs := []map[string]any{}
		for _, m := range msgs {
			errs = append(errs, map[string]any{"message": m})
		}
		return map[string]any{"errors": errs}
	}

	if vulnerable {
		mux.HandleFunc("/graphiql", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, graphiqlPage)
		})
	}

	mux.HandleFunc("/graphql", func(w http.ResponseWriter, r *http.Request) {
		var req request
		contentType := r.Header.Get("Content-Type")

		switch {
		case r.Method == http.MethodGet && vulnerable:
			req.Query = r.URL.Query().Get("query")
			req.OperationName = r.URL.Query().Get("operationName")
			if req.Query == "" {
				// the IDE is served on a browser GET without a query
				if strings.Contains(r.Header.Get("Accept"), "text/html") {
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					fmt.Fprint(w, graphiqlPage)
					return
				}
				reply(w, http.StatusBadRequest, errorsOf("Must provide query string."))
				return
			}
		case r.Method == http.MethodPost && vulnerable && strings.HasPrefix(contentType, "application/x-www-form-urlencoded"):
			body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			form, _ := url.ParseQuery(string(body))
			req.Query = form.Get("query")
			req.OperationName = form.Get("operationName")
		case r.Method == http.MethodPost && strings.HasPrefix(contentType, "application/json"):
			body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			if err := json.Unmarshal(body, &req); err != nil {
				reply(w, http.StatusBadRequest, errorsOf("invalid JSON body"))
				return
			}
		default:
			w.Header().Set("Allow", "POST")
			reply(w, http.StatusMethodNotAllowed, errorsOf("only POST requests with application/json are accepted"))
			return
		}

		if !vulnerable && (strings.Contains(req.Query, "__schema") || strings.Contains(req.Query, "__type")) {
			reply(w, http.StatusOK, errorsOf("GraphQL introspection is not allowed"))
			return
		}

		cookie, err := r.Cookie(sessionCookie)
		ctx := context.WithValue(r.Context(), ctxKey{}, err == nil && cookie.Value == sessionValue)

		result := graphql.Do(graphql.Params{
			Schema:         schema,
			RequestString:  req.Query,
			OperationName:  req.OperationName,
			VariableValues: req.Variables,
			Context:        ctx,
		})

		out := map[string]any{"data": result.Data}
		if len(result.Errors) > 0 {
			msgs := []string{}
			for _, e := range result.Errors {
				msg := e.Message
				if !vulnerable {
					msg = stripSuggestions(msg)
				}
				msgs = append(msgs, msg)
			}
			out = errorsOf(msgs...)
			if result.Data != nil {
				out["data"] = result.Data
			}
		}
		reply(w, http.StatusOK, out)
	})

	log.Println("Server started at port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
