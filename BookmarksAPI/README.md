# Bookmarks API

A REST API for managing bookmarks built with [Gin](https://gin-gonic.com/).

Bookmarks are stored in memory, so changes are lost when the server stops.

## Requirements

- [Go](https://go.dev/dl/)

## Run

From this directory:

```sh
go run .
```

The API listens on `http://localhost:8080`.

To use another port, set `PORT`:

```sh
PORT=9090 go run .
```

On PowerShell:

```powershell
$env:PORT = "9090"
go run .
```

## API

| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/` | Welcome message |
| `GET` | `/bookmarks` | List all bookmarks |
| `GET` | `/bookmarks/:id` | Get a bookmark by ID |
| `POST` | `/bookmarks` | Create a bookmark |
| `PUT` | `/bookmarks/:id` | Replace a bookmark |
| `DELETE` | `/bookmarks/:id` | Delete a bookmark |

Create or update a bookmark with JSON:

```json
{
  "title": "Go",
  "url": "https://go.dev"
}
```

Example:

```sh
curl -X POST http://localhost:8080/bookmarks \
  -H "Content-Type: application/json" \
  -d "{\"title\":\"Go\",\"url\":\"https://go.dev\"}"
```
