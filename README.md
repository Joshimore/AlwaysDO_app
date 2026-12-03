# AlwaysDO

A lightweight and cozy TODO manager for your terminal, built with Go and Cobra.

## Features

- Add, edit and delete tasks
- Mark tasks as completed
- Organize tasks by category
- Filter and sort tasks
- Local JSON storage

## Installation

Requires Go (see `go.mod` for the required version).

```bash
git clone https://github.com/Joshimore/AlwaysDO_app.git
cd AlwaysDO_app
go build -o alwaysdo .
```

## Usage

```bash
./alwaysdo add "Buy 27 eggs"
./alwaysdo add "Learn Go" -c study
./alwaysdo list
./alwaysdo list -c study
./alwaysdo list -s pending
./alwaysdo list --sort created
./alwaysdo done 1
./alwaysdo edit 1 "New title"
./alwaysdo delete 1
```
More information:

```bash
./alwaysdo --help
```

## Storage

Tasks are stored in `tasks.json` in the current working directory.
Run AlwaysDO from the same directory to access your saved tasks.

## Version

1.0.0

---

Your tasks. Your terminal. AlwaysDO.
