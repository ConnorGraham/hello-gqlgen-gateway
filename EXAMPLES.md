# Gateway Examples

This document shows how to use the gateway service and demonstrates the differences between calling the gateway vs calling hello-gqlgen directly.

## Running Both Services

### Option 1: Docker Compose (Easiest)

```bash
cd /path/to/hello-gqlgen-gateway
docker-compose up --build
```

This starts:
- **hello-gqlgen**: http://localhost:8080/
- **gateway**: http://localhost:8081/

### Option 2: Local Development

Terminal 1:
```bash
cd /path/to/hello-gqlgen
make run
```

Terminal 2:
```bash
cd /path/to/hello-gqlgen-gateway
make run
```

## Example Queries

### Proxied Queries (Same Result)

These work identically through gateway or direct:

**Gateway (port 8081):**
```bash
curl -X POST http://localhost:8081/query \
  -H "Content-Type: application/json" \
  -d '{"query": "{ hello(name: \"Alice\") }"}'
```

**Direct (port 8080):**
```bash
curl -X POST http://localhost:8080/query \
  -H "Content-Type: application/json" \
  -d '{"query": "{ hello(name: \"Alice\") }"}'
```

Both return:
```json
{
  "data": {
    "hello": "Hello, Alice!"
  }
}
```

### Get All Users

**Via Gateway:**
```bash
curl -X POST http://localhost:8081/query \
  -H "Content-Type: application/json" \
  -d '{
    "query": "{ users { id name email } }"
  }'
```

**Via Direct:**
```bash
curl -X POST http://localhost:8080/query \
  -H "Content-Type: application/json" \
  -d '{
    "query": "{ users { id name email } }"
  }'
```

### Enriched User (Gateway Only)

This is a new feature that only exists in the gateway:

```bash
curl -X POST http://localhost:8081/query \
  -H "Content-Type: application/json" \
  -d '{
    "query": "{ enrichedUser(id: \"1\") { user { id name email } greeting source } }"
  }'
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

**Note**: This query combines TWO upstream calls:
1. `user(id: "1")` to get user data
2. `hello(name: "Alice")` to get personalized greeting

### Health Check (Gateway Only)

```bash
curl -X POST http://localhost:8081/query \
  -H "Content-Type: application/json" \
  -d '{
    "query": "{ health { status upstreamService upstreamHealthy } }"
  }'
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

## GraphQL Playground Examples

### Via Gateway (http://localhost:8081/)

```graphql
# Simple proxied query
query {
  hello(name: "World")
}

# Get all users (proxied)
query {
  users {
    id
    name
    email
  }
}

# Enriched user (gateway feature)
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

# Health check (gateway feature)
query {
  health {
    status
    upstreamService
    upstreamHealthy
  }
}

# Create user mutation (proxied)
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

### Via Direct Service (http://localhost:8080/)

```graphql
# Available queries
query {
  hello(name: "World")

  users {
    id
    name
    email
  }

  user(id: "1") {
    id
    name
    email
  }
}

# Available mutations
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

**Note**: `enrichedUser` and `health` are NOT available in hello-gqlgen.

## Testing Gateway Behavior

### Test Upstream Failure

1. Stop hello-gqlgen service
2. Try query through gateway:

```bash
curl -X POST http://localhost:8081/query \
  -H "Content-Type: application/json" \
  -d '{"query": "{ hello }"}'
```

Response (error):
```json
{
  "errors": [
    {
      "message": "failed to get hello from upstream service: ...",
      "path": ["hello"]
    }
  ],
  "data": null
}
```

3. Check health:

```bash
curl -X POST http://localhost:8081/query \
  -H "Content-Type: application/json" \
  -d '{"query": "{ health { upstreamHealthy } }"}'
```

Response:
```json
{
  "data": {
    "health": {
      "upstreamHealthy": false
    }
  }
}
```

## Comparison: Gateway vs Direct

| Feature | Gateway (8081) | Direct (8080) |
|---------|----------------|---------------|
| hello | ✅ Proxied | ✅ Native |
| user | ✅ Proxied | ✅ Native |
| users | ✅ Proxied | ✅ Native |
| createUser | ✅ Proxied | ✅ Native |
| enrichedUser | ✅ Gateway-only | ❌ Not available |
| health | ✅ Gateway-only | ❌ Not available |
| Latency | ~1-2ms overhead | Direct |
| Error handling | Wrapped errors | Direct errors |

## When to Use Gateway

### Use Gateway When:
- ✅ You need data from multiple services combined
- ✅ You want to abstract upstream complexity
- ✅ You need centralized auth/monitoring
- ✅ You want to add cross-cutting concerns (logging, metrics)

### Use Direct When:
- ✅ You only need data from one service
- ✅ Latency is critical
- ✅ You want simpler architecture
- ✅ You're debugging upstream service

## Advanced Examples

### Using GraphQL Variables

```bash
curl -X POST http://localhost:8081/query \
  -H "Content-Type: application/json" \
  -d '{
    "query": "query GetEnrichedUser($id: ID!) { enrichedUser(id: $id) { user { name } greeting } }",
    "variables": {
      "id": "1"
    }
  }'
```

### Combining Multiple Queries

```bash
curl -X POST http://localhost:8081/query \
  -H "Content-Type: application/json" \
  -d '{
    "query": "{ health { upstreamHealthy } users { id name } enrichedUser(id: \"1\") { greeting } }"
  }'
```

### Error Handling Example

```graphql
query {
  # This will fail if user doesn't exist
  user(id: "999") {
    id
    name
  }

  # But this will still work
  health {
    status
  }
}
```

Response (partial success):
```json
{
  "errors": [
    {
      "message": "failed to get user from upstream service: user not found",
      "path": ["user"]
    }
  ],
  "data": {
    "user": null,
    "health": {
      "status": "ok"
    }
  }
}
```

## Performance Testing

### Test Gateway Overhead

```bash
# Direct service
time curl -X POST http://localhost:8080/query \
  -H "Content-Type: application/json" \
  -d '{"query": "{ users { id } }"}'

# Via gateway
time curl -X POST http://localhost:8081/query \
  -H "Content-Type: application/json" \
  -d '{"query": "{ users { id } }"}'
```

Typical overhead: ~1-2ms for simple queries.

### Load Testing with k6

```javascript
import http from 'k6/http';

export default function () {
  const url = 'http://localhost:8081/query';
  const payload = JSON.stringify({
    query: '{ health { upstreamHealthy } }',
  });

  const params = {
    headers: { 'Content-Type': 'application/json' },
  };

  http.post(url, payload, params);
}
```

Run: `k6 run --vus 10 --duration 30s script.js`

## Docker Compose Testing

### Start Services
```bash
docker-compose up -d
```

### Check Logs
```bash
# Gateway logs
docker-compose logs -f gateway

# Upstream logs
docker-compose logs -f hello-gqlgen
```

### Test Connectivity
```bash
# From gateway container to upstream
docker-compose exec gateway wget -O- http://hello-gqlgen:8080/
```

### Stop Services
```bash
docker-compose down
```

## Troubleshooting Examples

### Gateway Can't Connect

Check upstream URL:
```bash
docker-compose exec gateway env | grep UPSTREAM_URL
```

Test upstream directly:
```bash
curl http://localhost:8080/
```

### Schema Mismatch

If gateway and upstream schemas don't match, you'll see errors like:
```json
{
  "errors": [
    {
      "message": "field not found in upstream response"
    }
  ]
}
```

Solution: Update client in `internal/client/hello_client.go` to match upstream schema.
