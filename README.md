# Go Projects

A collection of Go projects:

- [TasksAPI](./TasksAPI) - A RESTful API for creating, updating, listing, and deleting tasks. It is built with Go and Echo v5, with Google UUIDs for task IDs and in-memory storage.
- [BookmarksAPI](./BookmarksAPI) - A REST API for managing bookmark titles and URLs with create, read, update, and delete operations. It uses Go and the Gin web framework with in-memory storage.
- [TaskManagerCLI](./TaskManagerCLI) - An interactive command-line app for adding, prioritizing, completing, and removing tasks. It uses standard Go libraries to save and reload tasks as JSON in `tasks.txt`.

## Getting started

- Install [Go](https://go.dev/dl/).
- Browse to a project directory for project-specific instructions.
- Run a project with `go run .` from the project directory.
- Run tests with `go test ./...` from the project directory or repository root.
