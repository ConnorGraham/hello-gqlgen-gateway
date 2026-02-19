package client

import (
	"context"
	"fmt"
)

// HelloClient wraps the GraphQL client with typed methods for hello-gqlgen service
type HelloClient struct {
	client *GraphQLClient
}

// NewHelloClient creates a new typed client for hello-gqlgen service
func NewHelloClient(url string) *HelloClient {
	return &HelloClient{
		client: NewGraphQLClient(url),
	}
}

// User represents a user from the hello-gqlgen service
type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// GetHello calls the hello query
func (c *HelloClient) GetHello(ctx context.Context, name *string) (string, error) {
	query := `query GetHello($name: String) { hello(name: $name) }`

	variables := make(map[string]interface{})
	if name != nil {
		variables["name"] = *name
	}

	var result struct {
		Hello string `json:"hello"`
	}

	if err := c.client.Execute(ctx, query, variables, &result); err != nil {
		return "", fmt.Errorf("failed to get hello: %w", err)
	}

	return result.Hello, nil
}

// GetUser calls the user query
func (c *HelloClient) GetUser(ctx context.Context, id string) (*User, error) {
	query := `query GetUser($id: ID!) {
		user(id: $id) {
			id
			name
			email
		}
	}`

	variables := map[string]interface{}{
		"id": id,
	}

	var result struct {
		User *User `json:"user"`
	}

	if err := c.client.Execute(ctx, query, variables, &result); err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if result.User == nil {
		return nil, fmt.Errorf("user not found")
	}

	return result.User, nil
}

// GetUsers calls the users query
func (c *HelloClient) GetUsers(ctx context.Context) ([]*User, error) {
	query := `query GetUsers {
		users {
			id
			name
			email
		}
	}`

	var result struct {
		Users []*User `json:"users"`
	}

	if err := c.client.Execute(ctx, query, nil, &result); err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}

	return result.Users, nil
}

// CreateUser calls the createUser mutation
func (c *HelloClient) CreateUser(ctx context.Context, name, email string) (*User, error) {
	query := `mutation CreateUser($input: NewUser!) {
		createUser(input: $input) {
			id
			name
			email
		}
	}`

	variables := map[string]interface{}{
		"input": map[string]interface{}{
			"name":  name,
			"email": email,
		},
	}

	var result struct {
		CreateUser *User `json:"createUser"`
	}

	if err := c.client.Execute(ctx, query, variables, &result); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return result.CreateUser, nil
}

// HealthCheck checks if the hello-gqlgen service is healthy
func (c *HelloClient) HealthCheck(ctx context.Context) error {
	return c.client.HealthCheck(ctx)
}
