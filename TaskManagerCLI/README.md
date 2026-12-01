# Task Manager CLI

A simple command-line app for creating and managing tasks. Tasks are saved in `tasks.txt` in the current working directory and are reloaded the next time the app starts. The file contains JSON-formatted data; keep it with the project to retain your tasks.

## Features

- Add, list, complete, and remove tasks.
- Set a priority from 1 to 5; pending tasks with priority 3 or higher are flagged as urgent.
- Save task changes between runs.
- Validate input and report invalid or unreadable task data.

## Priority levels

| Value | Meaning |
| --- | --- |
| 1 | Low |
| 2 | Normal |
| 3 | High |
| 4 | Very high |
| 5 | Critical |

## Run

Requires [Go](https://go.dev/dl/). From this directory:

```sh
go run .
```

Run the tests with:

```sh
go test ./...
```
