# TodoAPI

A REST API for JWT-authenticated todo management built with Go, Fiber, and MongoDB.

## Requirements

- Go 1.27 or newer
- MongoDB

## Setup

From this directory:

```powershell
Copy-Item .env.example .env
go run .
```

Update `.env` with a MongoDB connection and a strong `TOKENKEY`.

| Variable | Description | Default |
| --- | --- | --- |
| `PORT` | HTTP listen address | `:8080` |
| `MONGO_URI` | MongoDB connection URI | None |
| `DB_NAME` | MongoDB database name | None |
| `TOKENKEY` | JWT signing secret | None |
| `TOKENEXP` | JWT and cookie lifetime | `72h` |
| `COOKIE_SECURE` | Set the auth cookie as HTTPS-only | `false` |

The API listens at `http://localhost:8080` by default.

## API

Authentication uses an HTTP-only `token` cookie.

| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/` | Welcome message |
| `POST` | `/auth/register` | Register a user |
| `POST` | `/auth/login` | Log in and set the auth cookie |
| `POST` | `/auth/logout` | Clear the auth cookie |
| `POST` | `/todos/` | Create a todo |
| `GET` | `/todos/?limit=100` | List the user's todos |
| `PUT` | `/todos/:id` | Update a todo |
| `PUT` | `/todos/:id/status` | Toggle a todo's status |
| `DELETE` | `/todos/:id` | Delete a todo |

Todo routes require authentication.

## Project Structure

```text
TodoAPI/
├── server.go
└── src/
    ├── app.go
    ├── auth/
    ├── config/
    ├── controllers/
    ├── httpx/
    ├── middlewares/
    ├── models/
    └── routes/
```

The project follows an MVC-oriented structure:

- **Models** define persisted data types.
- **Controllers** handle request parsing and application operations.
- **Routes** map HTTP endpoints to controllers and middleware.
- Supporting packages keep configuration, JWT handling, HTTP responses, and database access separated.

## Code Principles

- **DRY:** Shared environment loading, response helpers, request binding, JWT behavior, and database access are centralized.
- **SOLID:** Responsibilities are separated through focused packages and dependency injection, such as the token service supplied to middleware and routes.
- **Validation:** Authentication and todo inputs are checked before database operations.
- **Authorization:** Todo operations are scoped to the authenticated user.

## Test

```powershell
go test ./...
go vet ./...
```
