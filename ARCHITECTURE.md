# PIT Architecture

This document explains the design decisions and architecture of PIT.

## Design Philosophy

PIT follows these core principles:

1. **Git-Inspired UX**: Commands feel familiar to developers
2. **Separation of Concerns**: Clear boundaries between layers
3. **Open Source Readability**: Code prioritizes clarity
4. **Extensibility**: Easy to add new features
5. **Local-First**: No remote dependencies

## Project Structure

```
pit/
├── cmd/                    # CLI layer (Cobra commands)
│   ├── root.go            # Root command and bootstrap
│   ├── project.go         # Project parent command
│   ├── project_create.go  # Create project command
│   ├── project_list.go    # List projects command
│   ├── checkout.go        # Switch project command
│   ├── current.go         # Show current project
│   ├── task.go            # Task parent command
│   ├── task_add.go        # Add task command
│   ├── task_list.go       # List tasks command
│   ├── task_done.go       # Complete task command
│   └── task_delete.go     # Delete task command
│
├── internal/              # Business logic (not exported)
│   ├── project/
│   │   ├── model.go       # Project data structure
│   │   ├── storage.go     # Project persistence
│   │   └── manager.go     # Project business logic
│   │
│   ├── task/
│   │   ├── model.go       # Task data structure
│   │   ├── storage.go     # Task persistence
│   │   └── manager.go     # Task business logic
│   │
│   └── workspace/
│       └── workspace.go   # Active project management
│
├── pkg/                   # Reusable utilities (exported)
│   └── fileutil/
│       └── fileutil.go    # File system helpers
│
├── main.go                # Entry point
├── go.mod                 # Dependencies
└── README.md              # Documentation
```

## Layer Responsibilities

### CMD Layer (CLI Interface)

**Purpose**: Handle user interaction and command parsing

**Responsibilities**:

- Define CLI commands using Cobra
- Parse and validate arguments
- Call manager functions
- Format output for users
- Handle errors gracefully

**Rules**:

- Zero business logic
- Only calls manager functions
- Handles presentation layer

**Example**:

```go
// cmd/project_create.go
var projectCreateCmd = &cobra.Command{
    Use:   "create <project-name>",
    Short: "Create a new project",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        projectName := args[0]

        // Call manager - no business logic here
        if err := project.CreateProject(projectName); err != nil {
            return err
        }

        fmt.Printf("✓ Created project '%s'\n", projectName)
        return nil
    },
}
```

### Internal Layer (Business Logic)

**Purpose**: Implement core functionality and rules

**Structure**:

- `model.go`: Data structures
- `storage.go`: Persistence operations
- `manager.go`: Business rules and validation

**Responsibilities**:

- Validate input
- Enforce business rules
- Coordinate between storage and models
- Return meaningful errors

**Example**:

```go
// internal/project/manager.go
func CreateProject(name string) error {
    // Validation
    name = strings.TrimSpace(name)
    if name == "" {
        return fmt.Errorf("project name cannot be empty")
    }

    // Business rule
    if ProjectExists(name) {
        return fmt.Errorf("project '%s' already exists", name)
    }

    // Delegate to storage
    project := NewProject(name)
    return SaveProject(project)
}
```

### PKG Layer (Utilities)

**Purpose**: Provide reusable, generic utilities

**Responsibilities**:

- Cross-platform path handling
- File system operations
- Generic helpers

**Rules**:

- No business logic
- Fully reusable
- Well-tested

## Command Execution Flow

```
User Input
    ↓
Cobra Command (cmd/)
    ↓
Argument Validation
    ↓
Manager Function (internal/*/manager.go)
    ↓
Business Logic & Validation
    ↓
Storage Function (internal/*/storage.go)
    ↓
File System (JSON files in ~/.pit/)
```

## Data Flow Example

**Creating a task**:

1. User runs: `pit task add "Setup database"`
2. `cmd/task_add.go` receives the command
3. Gets current project from `workspace.GetCurrentProject()`
4. Calls `task.AddTaskToProject(projectName, description)`
5. Manager validates description and project existence
6. Creates new `Task` model with `NewTask(description)`
7. Calls `storage.AddTask(projectName, task)`
8. Storage loads existing tasks, appends new task, saves JSON
9. Success message displayed to user

## Storage Design

### File Structure

```
~/.pit/
├── projects/
│   ├── backend.json
│   └── frontend.json
├── tasks/
│   ├── backend.json
│   └── frontend.json
└── current_project
```

### JSON Format

**Project** (`~/.pit/projects/backend.json`):

```json
{
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "name": "backend",
    "created_at": "2026-02-05T20:00:00Z"
}
```

**Tasks** (`~/.pit/tasks/backend.json`):

```json
{
    "tasks": [
        {
            "id": "x1y2z3a4-b5c6-7890-defg-hi9876543210",
            "description": "Setup database schema",
            "status": "completed",
            "created_at": "2026-02-05T20:01:00Z",
            "completed_at": "2026-02-05T20:15:00Z"
        },
        {
            "id": "m1n2o3p4-q5r6-7890-stuv-wx1234567890",
            "description": "Create API endpoints",
            "status": "pending",
            "created_at": "2026-02-05T20:02:00Z"
        }
    ]
}
```

## Error Handling

PIT uses Go's standard error handling:

1. **Wrap errors** with context using `fmt.Errorf`
2. **Return errors** up the stack
3. **Display errors** at the CLI layer
4. **Never panic** in normal operation

Example:

```go
if err := project.CreateProject(name); err != nil {
    return fmt.Errorf("failed to create project: %w", err)
}
```

## Extending PIT

### Adding a New Command

1. **Create command file**: `cmd/my_command.go`
2. **Define Cobra command**:
    ```go
    var myCmd = &cobra.Command{
        Use:   "mycommand",
        Short: "Description",
        RunE: func(cmd *cobra.Command, args []string) error {
            // Call manager
            return manager.DoSomething()
        },
    }
    ```
3. **Register in root**: Add to `cmd/root.go`
4. **Implement manager function** if needed

### Adding a New Feature

1. **Update model** if new data needed
2. **Add storage function** for persistence
3. **Create manager function** for business logic
4. **Add CLI command** to expose feature

## Design Decisions

### Why Cobra?

- Industry standard for Go CLIs
- Excellent command structure
- Built-in help and completion
- Active maintenance

### Why JSON?

- Human-readable
- Easy to debug
- No external dependencies
- Simple to parse

### Why `~/.pit/`?

- Standard location for CLI tools
- User-specific data
- Easy to backup/sync
- Cross-platform

### Why UUID for IDs?

- Globally unique
- No collision risk
- Future-proof for sync
- Short IDs for UX (first 8 chars)

## Testing Strategy

### Unit Tests

Each manager and storage function should have tests:

```go
// internal/project/manager_test.go
func TestCreateProject(t *testing.T) {
    // Test cases:
    // - Valid project creation
    // - Empty name validation
    // - Duplicate name prevention
}
```

### Integration Tests

Test complete workflows:

```bash
# Create project → Add task → Complete task
```

## Performance Considerations

- **Startup time**: < 100ms (no heavy initialization)
- **File operations**: Minimal reads/writes
- **Memory**: Load only what's needed
- **Scalability**: Efficient for 100s of projects/tasks

## Future Architecture Considerations

### Remote Sync

- Add `sync/` package
- Implement conflict resolution
- Maintain local-first approach

### Plugin System

- Define plugin interface
- Load plugins from `~/.pit/plugins/`
- Hook into command lifecycle

### TUI Interface

- Add `tui/` package using Bubble Tea
- Reuse existing managers
- Alternative to CLI commands

---

**Questions?** Open an issue on GitHub!
