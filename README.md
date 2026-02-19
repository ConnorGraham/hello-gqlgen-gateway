# Hello gqlgen Gateway

A GraphQL gateway service that demonstrates service composition by consuming the [hello-gqlgen](../hello-gqlgen) service as a dependency. This project shows best practices for building microservices architectures with GraphQL in Go.

## Features

- **GraphQL Gateway** - Aggregates and extends upstream GraphQL services
- **Service Composition** - Proxies queries/mutations to hello-gqlgen
- **Data Enrichment** - Combines multiple upstream calls into enriched responses
- **Health Checks** - Monitors upstream service health
- **Type-Safe Client** - Custom GraphQL client with typed methods
- **Docker Networking** - Multi-service Docker Compose setup
- **Comprehensive Tests** - Unit tests for client and resolvers
- **Go 1.26** - Uses latest Go version

## Architecture

```
┌─────────────┐         ┌──────────────────┐         ┌─────────────┐
│   Client    │────────▶│  Gateway (8081)  │────────▶│hello-gqlgen │
│             │◀────────│                  │◀────────│   (8080)    │
└─────────────┘         └──────────────────┘         └─────────────┘
                         Proxies & Enriches              Data Source
```

### What This Gateway Does

1. **Proxies** - Forwards queries/mutations to hello-gqlgen service
2. **Enriches** - Combines multiple upstream calls (e.g., enrichedUser)
3. **Extends** - Adds new functionality (e.g., health checks)
4. **Abstracts** - Hides upstream service complexity from clients

## Quick Start

### Prerequisites

- Go 1.26 or later
- Docker & Docker Compose (for multi-service setup)
- hello-gqlgen service running (or use Docker Compose)

### Installation

```bash
git clone <repository-url>
cd hello-gqlgen-gateway
go mod download
```

### Running with Docker Compose (Recommended)

This starts both services with proper networking:

```bash
# From hello-gqlgen-gateway directory
make docker-compose-up

# Or manually
docker-compose up --build
```

Services:
- **Gateway**: http://localhost:8081/
- **Upstream**: http://localhost:8080/

### Running Locally

Terminal 1 - Start hello-gqlgen:
```bash
cd ../hello-gqlgen
make run
```

Terminal 2 - Start gateway:
```bash
cd ../hello-gqlgen-gateway
make run
```

Gateway will connect to http://localhost:8080/query by default.

### Custom Configuration

```bash
# Custom port
PORT=3000 go run ./cmd/server

# Custom upstream URL
UPSTREAM_URL=http://localhost:8080/query go run ./cmd/server
```

## API Examples

### Query: Hello (Proxied)

```graphql
query {
  hello(name: "Alice")
}
```

Response:
```json
{
  "data": {
    "hello": "Hello, Alice!"
  }
}
```

### Query: Users (Proxied)

```graphql
query {
  users {
    id
    name
    email
  }
}
```

### Query: Enriched User (New Feature)

This combines `user` and `hello` queries from upstream:

```graphql
query {
  enrichedUser(id: "1") {
    user {
      id
      name
      email
    }
    greeting
    source
  }
}
```

Response:
```json
{
  "data": {
    "enrichedUser": {
      "user": {
        "id": "1",
        "name": "Alice",
        "email": "alice@example.com"
      },
      "greeting": "Hello, Alice!",
      "source": "hello-gqlgen service"
    }
  }
}
```

### Query: Health Check (New Feature)

```graphql
query {
  health {
    status
    upstreamService
    upstreamHealthy
  }
}
```

Response:
```json
{
  "data": {
    "health": {
      "status": "ok",
      "upstreamService": "hello-gqlgen",
      "upstreamHealthy": true
    }
  }
}
```

### Mutation: Create User (Proxied)

```graphql
mutation {
  createUser(input: {
    name: "Charlie"
    email: "charlie@example.com"
  }) {
    id
    name
    email
  }
}
```

## Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go              # Gateway entry point
├── internal/
│   └── client/
│       ├── graphql_client.go    # Generic GraphQL client
│       ├── hello_client.go      # Typed client for hello-gqlgen
│       └── graphql_client_test.go # Client tests
├── graph/
│   ├── model/
│   │   └── models_gen.go        # Generated models
│   ├── generated.go             # Generated GraphQL code
│   ├── resolver.go              # Root resolver
│   ├── schema.graphqls          # Gateway schema
│   └── schema.resolvers.go      # Resolver implementations
├── Dockerfile                   # Multi-stage build
├── docker-compose.yml           # Multi-service setup
├── Makefile                     # Development tasks
└── README.md                    # This file
```

## Testing

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run specific package tests
go test -v ./internal/client/
```

## GraphQL Client

The gateway includes a reusable GraphQL client:

### Generic Client

```go
import "github.com/yumbrands/hello-gqlgen-gateway/internal/client"

client := client.NewGraphQLClient("http://localhost:8080/query")

query := `{ hello }`
var result struct {
    Hello string `json:"hello"`
}

err := client.Execute(context.Background(), query, nil, &result)
```

### Typed Client

```go
import "github.com/yumbrands/hello-gqlgen-gateway/internal/client"

helloClient := client.NewHelloClient("http://localhost:8080/query")

// Get greeting
greeting, err := helloClient.GetHello(ctx, &name)

// Get user
user, err := helloClient.GetUser(ctx, "1")

// Get all users
users, err := helloClient.GetUsers(ctx)

// Create user
user, err := helloClient.CreateUser(ctx, "Name", "email@example.com")

// Health check
err := helloClient.HealthCheck(ctx)
```

## Development

### Regenerate GraphQL Code

After modifying `graph/schema.graphqls`:

```bash
make generate
```

### Code Formatting

```bash
make fmt
```

### Linting

Requires [golangci-lint](https://golangci-lint.run/usage/install/):

```bash
make lint
```

## Docker Compose Services

The `docker-compose.yml` defines two services:

### hello-gqlgen (Upstream)
- Port: 8080
- Built from ../hello-gqlgen
- Health check enabled
- Network: gqlgen-network

### gateway (This Service)
- Port: 8081
- Depends on hello-gqlgen
- Connects via Docker network
- Environment: `UPSTREAM_URL=http://hello-gqlgen:8080/query`

## Configuration

Environment variables:

- `PORT` - Gateway port (default: `8081`)
- `UPSTREAM_URL` - hello-gqlgen service URL (default: `http://localhost:8080/query`)

## Gateway Patterns Demonstrated

### 1. **Query Proxying**

Simple pass-through to upstream service:

```go
func (r *queryResolver) Hello(ctx context.Context, name *string) (string, error) {
    return r.helloClient.GetHello(ctx, name)
}
```

### 2. **Data Enrichment**

Combining multiple upstream calls:

```go
func (r *queryResolver) EnrichedUser(ctx context.Context, id string) (*model.EnrichedUser, error) {
    user, _ := r.helloClient.GetUser(ctx, id)
    greeting, _ := r.helloClient.GetHello(ctx, &user.Name)

    return &model.EnrichedUser{
        User:     user,
        Greeting: greeting,
        Source:   "hello-gqlgen service",
    }, nil
}
```

### 3. **Health Monitoring**

Checking upstream service status:

```go
func (r *queryResolver) Health(ctx context.Context) (*model.HealthStatus, error) {
    upstreamHealthy := r.helloClient.HealthCheck(ctx) == nil

    return &model.HealthStatus{
        Status:          "ok",
        UpstreamService: "hello-gqlgen",
        UpstreamHealthy: upstreamHealthy,
    }, nil
}
```

## Error Handling

The gateway provides clear error messages when upstream calls fail:

```go
user, err := r.helloClient.GetUser(ctx, id)
if err != nil {
    return nil, fmt.Errorf("failed to get user from upstream service: %w", err)
}
```

## Building for Production

Build optimized binary:

```bash
make build
./bin/server
```

Or use Docker:

```bash
docker build -t hello-gqlgen-gateway:latest .
docker run -p 8081:8081 \
  -e UPSTREAM_URL=http://upstream:8080/query \
  hello-gqlgen-gateway:latest
```

## Best Practices Demonstrated

1. **Service Composition** - Gateway pattern for GraphQL microservices
2. **Type Safety** - Typed client methods prevent runtime errors
3. **Error Handling** - Proper error wrapping and context
4. **Docker Networking** - Service discovery via Docker networks
5. **Health Checks** - Monitoring upstream dependencies
6. **Testing** - Unit tests for client and integration patterns
7. **Configuration** - Environment-based configuration
8. **Documentation** - Clear API and architecture docs

## Use Cases

### When to Use a GraphQL Gateway

- **Microservices**: Aggregate multiple GraphQL services
- **Legacy Integration**: Wrap REST APIs with GraphQL
- **Data Enrichment**: Combine data from multiple sources
- **Rate Limiting**: Control access to downstream services
- **Authentication**: Centralized auth before routing
- **Caching**: Cache responses from expensive upstream queries
- **Monitoring**: Track and log all downstream requests

### When NOT to Use a Gateway

- **Single Service**: Direct client access is simpler
- **Low Latency Requirements**: Extra hop adds latency
- **Simple CRUD**: Gateway overhead not justified

## Extending the Gateway

### Add New Upstream Service

1. Create new client in `internal/client/`
2. Add to `Resolver` struct in `graph/resolver.go`
3. Update schema to include new operations
4. Implement resolvers to call new client

### Add Caching

```go
import "github.com/patrickmn/go-cache"

type Resolver struct {
    helloClient *client.HelloClient
    cache       *cache.Cache
}
```

### Add Authentication

```go
func (c *GraphQLClient) Execute(ctx context.Context, ...) error {
    httpReq.Header.Set("Authorization", "Bearer " + token)
    // ...
}
```

## Troubleshooting

**Issue**: Gateway can't connect to upstream
- Solution: Check `UPSTREAM_URL` environment variable
- Verify hello-gqlgen is running
- Check network connectivity

**Issue**: Docker Compose fails
- Solution: Ensure hello-gqlgen image exists: `cd ../hello-gqlgen && make docker-build`
- Check ports 8080 and 8081 are available

**Issue**: Timeout errors
- Solution: Increase client timeout in `graphql_client.go`

## Resources

- [GraphQL Gateway Pattern](https://www.apollographql.com/docs/federation/)
- [gqlgen Documentation](https://gqlgen.com/)
- [Microservices with GraphQL](https://graphql.org/learn/best-practices/#server-side-batching-caching)

## License

MIT
