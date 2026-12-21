# StudentsAPI

A REST API for student records built with Go's `net/http` package and SQLite. It supports creating, listing, retrieving, partially updating, and deleting students.

## Requirements

- Go 1.27.4 or newer
- CGO enabled, with a C compiler such as GCC available on `PATH` (`go-sqlite3` requires CGO)

## Run

From this directory:

```powershell
go run ./cmd/students-api
```

By default, the API listens on `http://localhost:8080` and stores data in `storage/storage.db`. The storage directory is created if it does not exist.

The default configuration file is `config/local.yaml`. Select another file with `-config` or set `CONFIG_PATH`:

```powershell
go run ./cmd/students-api -config config/local.yaml
```

Configuration values can also be overridden with `HTTP_HOST`, `HTTP_PORT`, `STORAGE_PATH`, and `ENV`.

## API

| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/` | Welcome message |
| `POST` | `/api/students` | Create a student |
| `GET` | `/api/students` | List all students |
| `GET` | `/api/students/{id}` | Get a student by ID |
| `PATCH` | `/api/students/{id}` | Partially update a student |
| `DELETE` | `/api/students/{id}` | Delete a student |

Create a student with a JSON body. `name` and `email` are required; `email` must be valid. `age` is optional and, if provided, must be between 0 and 120.

```json
{
  "name": "Ada Lovelace",
  "email": "ada@example.com",
  "age": 20
}
```

For `PATCH`, include only the fields to change. Omitted fields keep their current values:

```json
{
  "age": 21
}
```

Successful responses use a JSON envelope with `status`, `message`, and (when applicable) `data`. Invalid requests return `400`; missing students return `404`; duplicate email addresses return `409`.

## Examples

Create a student and list students from PowerShell:

```powershell
$student = @{
  name = "Ada Lovelace"
  email = "ada@example.com"
  age = 20
} | ConvertTo-Json

Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/students" `
  -ContentType "application/json" -Body $student

Invoke-RestMethod -Method Get -Uri "http://localhost:8080/api/students"
```

Partially update a student:

```powershell
$changes = @{ age = 21 } | ConvertTo-Json

Invoke-RestMethod -Method Patch -Uri "http://localhost:8080/api/students/1" `
  -ContentType "application/json" -Body $changes
```

## Test

```powershell
go test ./...
```
