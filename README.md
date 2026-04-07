# Go CLI File Tool — Refactoring Exercise

## Problem Statement

You have inherited a monolithic CLI tool for file management. The entire application lives in a single `main.go` file (~500 lines) with a giant switch statement routing to inline command implementations.

Your task is to **refactor this codebase** into an idiomatic Go CLI application using the Command pattern, without changing the external behavior.

## Current Structure

```
main.go   — everything: argument parsing, all commands, error handling
```

## Target Structure

After refactoring, your project should look like:

```
main.go                    — argument parsing + command dispatch only
commands/
  command.go               — Command interface definition
  list.go                  — list command
  search.go                — search command
  rename.go                — rename command
  move.go                  — move command
  stats.go                 — stats command
  cleanup.go               — cleanup command
errors/
  errors.go                — custom error types with proper wrapping
```

## Requirements

1. **Define a `Command` interface** in `commands/command.go`:
   ```go
   type Command interface {
       Name() string
       Description() string
       Run(args []string) error
   }
   ```

2. **Each command** gets its own file implementing the interface
3. **Consistent error handling** using `fmt.Errorf` with `%w` for wrapping
4. **Custom error types** in `errors/errors.go` for different failure modes
5. All existing tests must continue to pass
6. Each command's `Run` method should be under 60 lines

## Commands

| Command   | Args                  | Description                           |
|-----------|-----------------------|---------------------------------------|
| `list`    | `<dir> [--ext=.go]`  | List files, optionally filter by ext  |
| `search`  | `<dir> <pattern>`    | Search file names matching pattern    |
| `rename`  | `<path> <new-name>`  | Rename a file                         |
| `move`    | `<src> <dest-dir>`   | Move a file to another directory      |
| `stats`   | `<dir>`              | Show file count, total size, types    |
| `cleanup` | `<dir> [--dry-run]`  | Remove empty dirs and temp files      |

## Running

```bash
go build -o filetool .
./filetool list ./testdata
./filetool search ./testdata "*.go"
./filetool stats ./testdata
```

## Running Tests

```bash
go test -v ./...
```
