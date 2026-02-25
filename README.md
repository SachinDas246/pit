# PIT - Terminal Project Manager

A Git-like terminal project and task management tool built with Go.

## Overview

PIT is a terminal-based project management CLI tool inspired by Git's command design and workflow. It allows you to manage multiple projects, switch between them, and manage tasks within each project using simple, intuitive commands.

## Features

- **Project Management**: Create, list, delete, and switch between projects
- **Customizable Status System**: Define project-specific workflow statuses
- **Task Management**: Add, list, update status, and delete tasks
- **Git-like UX**: Familiar command structure for developers
- **Offline First**: All data stored locally in `~/.pit/`
- **Fast & Lightweight**: Instant startup, minimal dependencies
- **Cross-platform**: Works on Windows, Linux, and macOS

## Installation

You can download prebuilt binaries from the GitHub Releases page, or build from source.

### Build from Source

Make sure you have Go installed:

go version

(Go 1.18 or newer recommended)

### Production Build Commands

All builds will be output to the dist folder.

#### Windows (64-bit)

Run in Windows CMD:

```bash
if not exist dist mkdir dist
go build -ldflags="-s -w" -trimpath -o dist\pit.exe
```

Output:

```bash
dist\pit.exe
```

#### Linux (64-bit)

Run in Windows CMD:

```bash
if not exist dist mkdir dist
set GOOS=linux
set GOARCH=amd64
go build -ldflags="-s -w" -trimpath -o dist\pit-linux-amd64
```

Output:

```bash
dist\pit-linux-amd64
```

#### macOS Intel (amd64)

Run in Windows CMD:

```bash
if not exist dist mkdir dist
set GOOS=darwin
set GOARCH=amd64
go build -ldflags="-s -w" -trimpath -o dist\pit-darwin-amd64
```

Output:

```bash
dist\pit-darwin-amd64
```

#### macOS Apple Silicon (M1/M2/M3/M4)

Run in Windows CMD:

```bash
if not exist dist mkdir dist
set GOOS=darwin
set GOARCH=arm64
go build -ldflags="-s -w" -trimpath -o dist\pit-darwin-arm64
```

Output:

```bash
dist\pit-darwin-arm64
```

#### Build All Platforms (Windows CMD)

```bash
if not exist dist mkdir dist

set GOOS=windows
set GOARCH=amd64
go build -ldflags="-s -w" -trimpath -o dist\pit.exe

set GOOS=linux
set GOARCH=amd64
go build -ldflags="-s -w" -trimpath -o dist\pit-linux-amd64

set GOOS=darwin
set GOARCH=amd64
go build -ldflags="-s -w" -trimpath -o dist\pit-darwin-amd64

set GOOS=darwin
set GOARCH=arm64
go build -ldflags="-s -w" -trimpath -o dist\pit-darwin-arm64
```

#### Development Build

For quick local builds:

```bash
go build -o pit
```

#### Run

Windows:

```bash
pit.exe
```

Linux/macOS:

```bash
./pit
```

#### Project Structure

````bash
pit/
├ main.go
├ go.mod
├ dist/
└ README.md
Production Build Flags Explained
-ldflags="-s -w"

Removes debug information to reduce binary size.

-trimpath

Removes local file paths from the binary for clean production builds.

### From Source

```bash
git clone https://github.com/SachinDas246/pit.git
cd pit
go build -o pit
````

Move the binary to your PATH:

```bash
# Linux/macOS
sudo mv pit /usr/local/bin/

# Windows
# Move pit.exe to a directory in your PATH
```

## Quick Start

```bash
# Create a new project
pit project create backend

# Switch to the project
pit checkout backend

# Add some tasks
pit task add "Setup database schema"
pit task add "Create API endpoints"
pit task add "Write unit tests"

# List tasks
pit task list

# Set task status (by name or index)
pit task set <task-id> <status-name-or-index>

# View current project
pit current

# List all projects
pit project list
```

## Commands

### Project Commands

| Command                     | Description                  |
| --------------------------- | ---------------------------- |
| `pit project create <name>` | Create a new project         |
| `pit project list`          | List all projects with stats |
| `pit project delete <name>` | Delete a project             |
| `pit checkout <name>`       | Switch to a project          |
| `pit current`               | Show current project         |

### Task Commands

| Command                      | Description     |
| ---------------------------- | --------------- |
| `pit task add <description>` | Add a new task  |
| `pit task list`              | List all tasks  |
| `pit task set <id> <status>` | Set task status |
| `pit task delete <id>`       | Delete a task   |

### Status Commands

| Command                                  | Description                      |
| ---------------------------------------- | -------------------------------- |
| `pit status list`                        | List all statuses                |
| `pit status insert <name> <pos>`         | Insert status at position        |
| `pit status delete <name-or-index>`      | Delete a status                  |
| `pit status set-default <name-or-index>` | Set default status for new tasks |

## Example Workflow

```bash
# Create projects for different areas
pit project create backend
pit project create frontend
pit project create devops

# Work on backend
pit checkout backend
pit task add "Design database schema"
pit task add "Implement user authentication"
pit task add "Create REST API"

# Check your tasks
pit task list

# Set task status (use short ID from list)
pit task set a1b2c3d4 done

# Switch to frontend
pit checkout frontend
pit task add "Build login page"
pit task add "Create dashboard"

# See what you're working on
pit current
```

## Data Storage

PIT stores all data locally in `~/.pit/`:

```
~/.pit/
├── projects/          # Project metadata
│   ├── backend.json
│   └── frontend.json
├── tasks/             # Tasks for each project
│   ├── backend.json
│   └── frontend.json
├── statuses/          # Custom statuses per project
│   ├── backend.json
│   └── frontend.json
└── current_project    # Active project
```

## Architecture

PIT follows clean architecture principles:

- **cmd/**: CLI interface (Cobra commands)
- **internal/**: Business logic (managers and storage)
- **pkg/**: Reusable utilities

See [ARCHITECTURE.md](ARCHITECTURE.md) for detailed design documentation.

## Contributing

Contributions are welcome! The codebase is designed to be:

- Simple and readable
- Easy to extend
- Well-documented
- Beginner-friendly

### Adding a New Command

1. Create a new file in `cmd/` (e.g., `cmd/my_command.go`)
2. Define the Cobra command
3. Call the appropriate manager function from `internal/`
4. Register the command in `cmd/root.go`

## License

MIT License - feel free to use this project however you'd like!

## Support

If you encounter any issues or have suggestions, please open an issue on GitHub.

---

**Built with ❤️ using Go and Cobra**
