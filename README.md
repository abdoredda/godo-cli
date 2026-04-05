# Godo CLI

A simple command-line interface for managing tasks, built with Go.

## Features
- Add new tasks
- List all tasks
- Toggle task completion status
- Delete tasks
- Persistent storage in `tasks.json`

## Installation
Ensure you have [Go](https://go.dev/doc/install) installed, then clone the repository and build the project:
```bash
go build -o godo
```

## Usage
The application supports the following commands:

### Add a Task
```bash
./godo add "My task title"
```

### List Tasks
```bash
./godo list
```

### Toggle Task Status
Toggles the `Done` status of a task by its ID.
```bash
./godo toggle [ID]
```

### Delete a Task
```bash
./godo delete [ID]
```

## Data Storage
Tasks are stored in a `tasks.json` file in the same directory as the executable.
