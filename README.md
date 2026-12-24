# Go Projects

A collection of Go projects:

- [BookmarksAPI](./BookmarksAPI) - A REST API for managing bookmark titles and URLs with create, read, update, and delete operations. It uses Go and the Gin web framework with in-memory storage.
- [NoteCLI](./NoteCLI) - An interactive terminal application for creating and managing Markdown notes. It provides note creation, editing, filtering, previewing, and deletion, with notes stored as Markdown files in a user-level vault.
- [StudentsAPI](./StudentsAPI) - A Go REST API for student records built with Go's `net/http` package, with SQLite persistence, request validation, and create, read, partial-update, and delete operations.
- [TaskManagerCLI](./TaskManagerCLI) - An interactive command-line app for adding, prioritizing, completing, and removing tasks. It uses standard Go libraries to save and reload tasks as JSON in `tasks.txt`.
- [TasksAPI](./TasksAPI) - A RESTful API for creating, updating, listing, and deleting tasks. It is built with Go and Echo v5, with Google UUIDs for task IDs and in-memory storage.
- [TodoAPI](./TodoAPI) - A JWT-authenticated REST API for user-specific todo management. It uses Go, Fiber, and MongoDB and follows an MVC-oriented structure with centralized configuration and shared HTTP/JWT utilities.

## Getting started

- Install [Go](https://go.dev/dl/).
- Browse to a project directory and follow its README for project-specific requirements and run instructions.
- Run tests with `go test ./...` from the relevant project directory.

## Workspace

This repository uses a Go workspace defined by `go.work`. Projects can be run independently from their own directories. StudentsAPI uses `go-sqlite3` and requires CGO with a C compiler available. MongoDB-backed projects require their database variables to be configured before startup.
