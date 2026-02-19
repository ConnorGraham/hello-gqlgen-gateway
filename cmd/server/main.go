package main

import (
	"log"
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/yumbrands/hello-gqlgen-gateway/graph"
)

const (
	defaultPort        = "8081"
	defaultUpstreamURL = "http://localhost:8080/query"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	upstreamURL := os.Getenv("UPSTREAM_URL")
	if upstreamURL == "" {
		upstreamURL = defaultUpstreamURL
	}

	resolver := graph.NewResolver(upstreamURL)
	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: resolver}))

	http.Handle("/", playground.Handler("GraphQL Gateway Playground", "/query"))
	http.Handle("/query", srv)

	log.Printf("Gateway connecting to upstream: %s", upstreamURL)
	log.Printf("Connect to http://localhost:%s/ for GraphQL playground", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
