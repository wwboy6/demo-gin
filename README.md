# demo-gin

Simple demo Go API using Gin with an in-memory user store.

Run locally (PowerShell):

```powershell
cd c:\Users\USER\Documents\coding\go\demo-gin
go mod tidy
go run main.go
```

Endpoints:

- `GET /health` — basic health check
- `GET /users` — list users
- `POST /users` — create user (JSON: `{ "name": "Alice", "email": "a@example.com" }`)
- `GET /users/:id` — get user by numeric id

Examples (PowerShell/curl):

```powershell
# Health
curl http://localhost:8080/health

# Create user
curl -X POST http://localhost:8080/users -H "Content-Type: application/json" -d '{"name":"Alice","email":"alice@example.com"}'

# List users
curl http://localhost:8080/users

# Get user by id
curl http://localhost:8080/users/1
```
