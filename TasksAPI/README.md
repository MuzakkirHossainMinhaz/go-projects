# TasksAPI

A RESTful task API built with Go and Echo. Tasks are stored in memory and are reset whenever the server restarts.

## Requirements

- Go 1.27 or newer

## Run

From this directory:

```powershell
go run .
```

The server listens on `http://localhost:8080`.

## Test

```powershell
go test ./...
```

## API

| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/` | API welcome message |
| `GET` | `/ping` | Health check |
| `POST` | `/tasks` | Create a task |
| `GET` | `/tasks` | List all tasks |
| `GET` | `/tasks/:id` | Get a task |
| `PUT` | `/tasks/:id` | Update a task |
| `PUT` | `/tasks/:id/status` | Toggle a task's completed status |
| `DELETE` | `/tasks/:id` | Delete a task |

## Examples

Create a task:

```powershell
Invoke-RestMethod -Method Post -Uri "http://localhost:8080/tasks" `
  -ContentType "application/json" `
  -Body '{"title":"Write documentation","done":false}'
```

List tasks:

```powershell
Invoke-RestMethod -Method Get -Uri "http://localhost:8080/tasks"
```
