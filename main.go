package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/graphql-go/graphql"
	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
)

const graphiqlHTML = `<!DOCTYPE html>
<html>
<head>
  <title>gqldummy</title>
  <style>body{height:100vh;margin:0;overflow:hidden}</style>
  <link rel="stylesheet" href="https://unpkg.com/graphiql@3/graphiql.min.css" />
</head>
<body>
  <div id="graphiql" style="height:100vh"></div>
  <script crossorigin src="https://unpkg.com/react@18/umd/react.production.min.js"></script>
  <script crossorigin src="https://unpkg.com/react-dom@18/umd/react-dom.production.min.js"></script>
  <script crossorigin src="https://unpkg.com/graphiql@3/graphiql.min.js"></script>
  <script>
    const fetcher = GraphiQL.createFetcher({url: '/graphql'});
    ReactDOM.createRoot(document.getElementById('graphiql')).render(
      React.createElement(GraphiQL, {fetcher})
    );
  </script>
</body>
</html>`

const usageText = `gqldummy - GraphQL dummy data server powered by gofakeit

Usage:
  gqldummy <schema.graphql> [...]             Start server (shorthand)
  gqldummy serve [options] <schema.graphql>   Start server
  gqldummy directives                         Show available query directives
  gqldummy help                               Show this help

Options (serve):
  --port <PORT>        Port to listen on (default: 8080)
  --list-size <N>      Default number of items in list fields (default: 3)

Examples:
  gqldummy schema.graphql
  gqldummy serve --port 3000 --list-size 5 schema.graphql
  gqldummy serve schema/*.graphql
  gqldummy directives
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usageText)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "help", "--help", "-h":
		fmt.Print(usageText)
	case "directives":
		printDirectivesHelp()
	case "serve":
		runServe(os.Args[2:])
	default:
		runServe(os.Args[1:])
	}
}

func runServe(arguments []string) {
	serveFlags := flag.NewFlagSet("serve", flag.ExitOnError)
	port := serveFlags.Int("port", 8080, "port to listen on")
	listSize := serveFlags.Int("list-size", 3, "number of items in list fields")
	serveFlags.Usage = func() {
		fmt.Fprint(os.Stderr, usageText)
	}
	_ = serveFlags.Parse(arguments)

	schemaFiles := serveFlags.Args()
	if len(schemaFiles) == 0 {
		fmt.Fprintln(os.Stderr, "Error: at least one schema file is required")
		fmt.Fprint(os.Stderr, usageText)
		os.Exit(1)
	}

	sources := make([]*ast.Source, 0, len(schemaFiles))
	for _, filePath := range schemaFiles {
		data, err := os.ReadFile(filePath)
		if err != nil {
			log.Fatalf("failed to read %s: %v", filePath, err)
		}
		sources = append(sources, &ast.Source{Name: filePath, Input: string(data)})
	}

	parsedSchema, err := gqlparser.LoadSchema(sources...)
	if err != nil {
		log.Fatalf("failed to parse schema: %v", err)
	}

	builder := newSchemaBuilder(parsedSchema, *listSize)
	executableSchema, err := builder.build()
	if err != nil {
		log.Fatalf("failed to build executable schema: %v", err)
	}

	http.HandleFunc("/", func(responseWriter http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/" {
			http.NotFound(responseWriter, request)
			return
		}
		responseWriter.Header().Set("Content-Type", "text/html")
		fmt.Fprint(responseWriter, graphiqlHTML)
	})
	http.HandleFunc("/graphql", corsMiddleware(handleGraphQL(executableSchema)))

	listenAddr := fmt.Sprintf(":%d", *port)
	log.Printf("gqldummy server running at http://localhost%s/graphql", listenAddr)
	log.Printf("GraphiQL available at http://localhost%s/", listenAddr)
	log.Fatal(http.ListenAndServe(listenAddr, nil))
}

type graphQLRequest struct {
	Query         string                 `json:"query"`
	OperationName string                 `json:"operationName"`
	Variables     map[string]interface{} `json:"variables"`
}

func handleGraphQL(schema *graphql.Schema) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, request *http.Request) {
		var graphqlRequest graphQLRequest

		switch request.Method {
		case http.MethodPost:
			if err := json.NewDecoder(request.Body).Decode(&graphqlRequest); err != nil {
				http.Error(responseWriter, `{"errors":[{"message":"invalid request body"}]}`, http.StatusBadRequest)
				return
			}
		case http.MethodGet:
			graphqlRequest.Query = request.URL.Query().Get("query")
			graphqlRequest.OperationName = request.URL.Query().Get("operationName")
			if variablesJSON := request.URL.Query().Get("variables"); variablesJSON != "" {
				_ = json.Unmarshal([]byte(variablesJSON), &graphqlRequest.Variables)
			}
		default:
			http.Error(responseWriter, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		result := graphql.Do(graphql.Params{
			Schema:         *schema,
			RequestString:  graphqlRequest.Query,
			OperationName:  graphqlRequest.OperationName,
			VariableValues: graphqlRequest.Variables,
		})

		responseWriter.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(responseWriter).Encode(result)
	}
}

func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, request *http.Request) {
		responseWriter.Header().Set("Access-Control-Allow-Origin", "*")
		responseWriter.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		responseWriter.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if request.Method == http.MethodOptions {
			responseWriter.WriteHeader(http.StatusOK)
			return
		}
		next(responseWriter, request)
	}
}
