# NoteCLI

NoteCLI is an interactive terminal application for creating and managing Markdown notes. It provides a home screen, a searchable note list, a Markdown editor, and a rendered preview while adapting its colors to the terminal's light or dark background.

## Requirements

- Go 1.27.4 or a compatible newer Go toolchain
- A terminal that supports the ANSI features used by Bubble Tea

The application uses `charm.land/bubbletea/v2`, `charm.land/bubbles/v2`, `charm.land/glamour/v2`, and `charm.land/lipgloss/v2`.

## Build and run

From this directory:

```sh
go run .
```

Or build an executable and run it:

```sh
go build -o NoteCLI .
./NoteCLI
```

The repository workspace also includes the make targets:

```sh
make build
make run
```

## Note storage

Notes are stored as individual Markdown files in the user-level vault:

- macOS and Linux: `~/.notecli`
- Windows: `%USERPROFILE%\.notecli`

The vault is created automatically when the application starts. Note names are sanitized before use; NoteCLI removes a supplied `.md` suffix, replaces unsupported filename characters with `-`, and appends `.md` when creating the file. Only regular files directly inside the vault are listed by the application.

## Using the application

From the home screen:

| Key | Action |
| --- | --- |
| `Ctrl+N` | Create a new note |
| `Ctrl+L` | Browse all notes |
| `?` | Show keyboard shortcuts |
| `Ctrl+Q` | Quit |

When creating a note, enter a title and press `Enter`. `Esc` cancels creation. After the note is created, it opens directly in the editor.

In the editor:

| Key | Action |
| --- | --- |
| `Ctrl+S` | Save the note |
| `Tab` | Switch between editing and Markdown preview |
| `Esc` | Return to the note list; prompt before discarding unsaved changes |
| `Ctrl+Q` | Quit |

If the note has unsaved changes, `Esc` shows a confirmation prompt. Use `Ctrl+S` to save, `Ctrl+D` to discard and close, or `Esc` to keep editing.

In the note list:

| Key | Action |
| --- | --- |
| `Enter` | Open the selected note |
| `/` | Filter the list |
| `d` or `Delete` | Delete the selected note after confirmation |
| `Ctrl+L` | Refresh the list |
| `Esc` | Return to the home screen or clear an active filter |
| `?` | Show keyboard shortcuts |
| `Ctrl+Q` | Quit |

Deletion is permanent and removes the underlying Markdown file. Confirm the operation carefully when prompted.

## Testing

Run the package tests with:

```sh
go test ./...
```

The workspace-level `go.work` file already includes this module, so `go run`, `go build`, and `go test` can be run from this directory without changing the workspace configuration.
