package graph

import (
	"github.com/yumbrands/hello-gqlgen-gateway/internal/client"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

// Resolver is the root resolver that holds dependencies
type Resolver struct {
	helloClient *client.HelloClient
}

// NewResolver creates a new resolver with the hello-gqlgen client
func NewResolver(upstreamURL string) *Resolver {
	return &Resolver{
		helloClient: client.NewHelloClient(upstreamURL),
	}
}
