# CLAUDE.md - hello-gqlgen-gateway

This is a GraphQL gateway service that demonstrates microservices composition by consuming the hello-gqlgen service. This file provides context for Claude Code when working with this project.

## Project Overview

**Purpose**: Demonstrate GraphQL gateway pattern and service composition in Go

**Key Technologies**:
- Go 1.26
- gqlgen (GraphQL server)
- Custom GraphQL client
- Docker networking

## Architecture

### Service Dependency

```
Gateway (8081) ──HTTP──▶ hello-gqlgen (8080)
```

The gateway:
1. **Proxies** queries/mutations to upstream hello-gqlgen
2. **Enriches** data by combining multiple upstream calls
3. **Extends** functionality with health checks
4. **Abstracts** upstream complexity

### Key Components

**internal/client/**
- `graphql_client.go` - Generic HTTP-based GraphQL client
- `hello_client.go` - Typed wrapper for hello-gqlgen operations
- `graphql_client_test.go` - Client unit tests

**graph/**
- `schema.graphqls` - Gateway schema (extends upstream)
- `resolver.go` - Root resolver with hello-gqlgen client
- `schema.resolvers.go` - Resolver implementations (proxy + enrich)

**cmd/server/**
- `main.go` - Gateway server entry point

## Schema Design

### Proxied Operations

These pass through to hello-gqlgen:

- `Query.hello`
- `Query.user`
- `Query.users`
- `Mutation.createUser`

### New Operations

Gateway-specific features:

- `Query.enrichedUser` - Combines user + greeting from upstream
- `Query.health` - Reports upstream service health

## Development Workflow

### Modifying Gateway Schema

1. Edit `graph/schema.graphqls`
2. Run `make generate`
3. Implement resolvers in `graph/schema.resolvers.go`
4. Add/update client methods in `internal/client/` if needed
5. Add tests

### Modifying Upstream Client

1. Edit `internal/client/hello_client.go`
2. Add typed methods for new upstream operations
3. Update resolvers to use new methods
4. Add tests in `graphql_client_test.go`

### Running Both Services

**Option 1: Docker Compose (Recommended)**
```bash
make docker-compose-up
```

**Option 2: Locally**
```bash
# Terminal 1
cd ../hello-gqlgen && make run

# Terminal 2
cd ../hello-gqlgen-gateway && make run
```

### Testing

```bash
# Test client
go test ./internal/client/

# Test all
make test
```

## Important Notes

### For Claude Code

**Service Dependency**: This service REQUIRES hello-gqlgen to be running. Always start hello-gqlgen first or use Docker Compose.

**Schema Changes**: When upstream (hello-gqlgen) schema changes:
1. Update client types in `internal/client/hello_client.go`
2. Update gateway schema if exposing new fields
3. Update resolver implementations

**NEVER run the server** without upstream service running (tests are OK).

**Docker Compose**: The docker-compose.yml includes BOTH services. It builds hello-gqlgen from ../hello-gqlgen directory.

### Configuration

Environment variables:
- `PORT` - Gateway port (default: 8081)
- `UPSTREAM_URL` - hello-gqlgen URL (default: http://localhost:8080/query)

In Docker Compose, upstream URL is `http://hello-gqlgen:8080/query` (service name).

### GraphQL Client

The client in `internal/client/` is reusable for any GraphQL service:

```go
// Generic client
client := client.NewGraphQLClient(url)
err := client.Execute(ctx, query, variables, &result)

// Typed client for hello-gqlgen
helloClient := client.NewHelloClient(url)
user, err := helloClient.GetUser(ctx, id)
```

## Common Tasks

### Adding a New Proxied Query

1. Add to gateway schema:
   ```graphql
   type Query {
     newQuery: String!
   }
   ```

2. Add to hello client:
   ```go
   func (c *HelloClient) GetNewQuery(ctx context.Context) (string, error) {
       query := `{ newQuery }`
       // ...
   }
   ```

3. Implement resolver:
   ```go
   func (r *queryResolver) NewQuery(ctx context.Context) (string, error) {
       return r.helloClient.GetNewQuery(ctx)
   }
   ```

### Adding Data Enrichment

Combine multiple upstream calls:

```go
func (r *queryResolver) EnrichedData(ctx context.Context, id string) (*model.Enriched, error) {
    // Call 1
    data1, err := r.helloClient.GetData1(ctx, id)

    // Call 2
    data2, err := r.helloClient.GetData2(ctx, id)

    // Combine
    return &model.Enriched{
        Data1: data1,
        Data2: data2,
    }, nil
}
```

### Adding Error Handling

Always wrap upstream errors with context:

```go
user, err := r.helloClient.GetUser(ctx, id)
if err != nil {
    return nil, fmt.Errorf("failed to get user from upstream service: %w", err)
}
```

## Gateway Patterns

### 1. Simple Proxy

```go
func (r *queryResolver) Hello(ctx context.Context, name *string) (string, error) {
    return r.helloClient.GetHello(ctx, name)
}
```

### 2. Data Aggregation

```go
func (r *queryResolver) EnrichedUser(ctx context.Context, id string) (*model.EnrichedUser, error) {
    user, _ := r.helloClient.GetUser(ctx, id)
    greeting, _ := r.helloClient.GetHello(ctx, &user.Name)

    return &model.EnrichedUser{
        User:     user,
        Greeting: greeting,
    }, nil
}
```

### 3. Health Monitoring

```go
func (r *queryResolver) Health(ctx context.Context) (*model.HealthStatus, error) {
    healthy := r.helloClient.HealthCheck(ctx) == nil

    return &model.HealthStatus{
        UpstreamHealthy: healthy,
    }, nil
}
```

## Testing Strategy

- **Client tests** - Mock HTTP server, test client logic
- **Resolver tests** - Mock client, test resolver logic
- **Integration tests** - Test against real upstream (optional)

## Docker Networking

Services communicate via Docker network:

```yaml
networks:
  gqlgen-network:
    driver: bridge
```

Gateway uses service name as hostname:
- `UPSTREAM_URL=http://hello-gqlgen:8080/query`

## Troubleshooting

**Issue**: Cannot connect to upstream
- Check `UPSTREAM_URL` environment variable
- Verify hello-gqlgen is running
- Check Docker network if using compose

**Issue**: Schema generation fails
- Run `make generate` after schema changes
- Ensure gqlgen is installed

**Issue**: Tests fail
- Ensure no real HTTP calls in unit tests
- Use httptest.NewServer for mock servers

## Best Practices

1. **Always proxy with error context** - Wrap upstream errors
2. **Use typed client methods** - Don't manually build queries in resolvers
3. **Add health checks** - Monitor upstream dependencies
4. **Handle upstream failures gracefully** - Return partial data or errors
5. **Use Docker Compose for development** - Easier multi-service setup
6. **Test client independently** - Mock HTTP responses

## Extension Ideas

- Add caching layer (Redis)
- Add request batching/deduplication
- Add rate limiting
- Add authentication middleware
- Add observability (metrics, tracing)
- Add multiple upstream services
- Add GraphQL federation

## Resources

- [GraphQL Gateway Pattern](https://www.apollographql.com/docs/federation/)
- [Microservices Architecture](https://martinfowler.com/articles/microservices.html)
- [gqlgen Documentation](https://gqlgen.com/)
