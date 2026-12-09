<div align="center">

<img src="./public/flint_logo.png" alt="Flint Logo" width="240" />

**Strike a spark. Capture thoughts in plain Markdown.**

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![Go Reference](https://pkg.go.dev/badge/github.com/bhavesh256/flint.svg)](https://pkg.go.dev/github.com/bhavesh256/flint)
[![Charm](https://img.shields.io/badge/TUI-Bubble%20Tea-F59E0B?style=flat)](https://github.com/charmbracelet/bubbletea)
[![License](https://img.shields.io/badge/License-MIT-27272A?style=flat)](./LICENSE)

</div>

---

Flint is a keyboard-driven Markdown note manager built for the terminal using [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles), and [Lip Gloss](https://github.com/charmbracelet/lipgloss). Notes are stored locally as plain `.md` files in `~/.flint`, keeping your vault portable and readable by any editor.

## Screenshots

<div align="center">

### Home Screen
<img src="./public/home.png" alt="Flint Home Screen" width="820" />

<br />

### Vault Browser
<img src="./public/list.png" alt="Vault Note List" width="820" />

<br />

### Markdown Editor
<img src="./public/new_file.png" alt="Markdown Editor" width="820" />

</div>

## Features

| Feature | Description |
| :--- | :--- |
| **Plain Markdown Vault** | Automatically initializes and stores notes as `.md` files inside `~/.flint` |
| **Fuzzy Search & Filtering** | Press `/` in the vault view to filter notes by filename in real time |
| **Built-in TUI Editor** | Create, open, edit, and save notes without leaving your terminal |
| **Safe Discard & Delete** | Discard unsaved edits with `esc` or remove files from the vault with `del` |
| **Zero External Database** | Pure filesystem storage—easy to back up, sync with Git, or grep |

## Installation & Running

### Prerequisites
- Go `1.21` or higher
- `make` (optional, for Makefile commands)
- A terminal with TrueColor support (recommended for the amber and slate theme)

### 1. Using Make (Linux / macOS / WSL)

```bash
git clone https://github.com/bhavesh256/flint.git
cd flint
make run
```

Available Makefile targets:

| Command | Action |
| :--- | :--- |
| `make build` | Compiles the `flint` binary in the project root |
| `make run` | Builds and immediately launches Flint |
| `make clean` | Removes the compiled `flint` binary |

### 2. Using Go Directly (Cross-Platform)

```bash
git clone https://github.com/bhavesh256/flint.git
cd flint
go run ./cmd/flint
```

Or compile a standalone binary:

```bash
go build -o flint ./cmd/flint
./flint
```

### 3. Install Globally

```bash
go install github.com/bhavesh256/flint/cmd/flint@latest
```

## Keybindings

### Global & Home
| Key | Action |
| :--- | :--- |
| `ctrl+n` | Create a new note |
| `ctrl+l` | Open the vault note list |
| `q` | Quit Flint (from Home or Vault) |
| `ctrl+c` | Force quit immediately |

### Vault Browser
| Key | Action |
| :--- | :--- |
| `↑` / `k` | Move selection up |
| `↓` / `j` | Move selection down |
| `/` | Filter notes |
| `enter` | Open selected note |
| `del` / `ctrl+d` | Delete selected note |
| `esc` | Return to Home |

### Note Editor
| Key | Action |
| :--- | :--- |
| `ctrl+s` | Save changes and close note |
| `esc` | Discard unsaved changes and return to Home |

## Project Structure

```text
flint/
├── cmd/
│   └── flint/
│       └── main.go             # Application entry point
├── internal/
│   └── ui/
│       ├── messages.go         # Custom Bubble Tea message types
│       ├── model.go            # Application state and initialization
│       ├── styles.go           # Lip Gloss palette and component styles
│       ├── update.go           # Event loop, keybindings, and file I/O
│       └── view.go             # Terminal UI rendering
├── public/
│   ├── flint_logo.png          # Project logo
│   ├── home.png                # Home screen screenshot
│   ├── list.png                # Vault browser screenshot
│   └── new_file.png            # Markdown editor screenshot
├── .gitignore                  # Git ignore rules
├── go.mod                      # Go module definition
├── go.sum                      # Dependency checksums
├── makefile                    # Build, run, and clean automation
├── LICENSE                     # Project license
└── README.md                   # Documentation
```

## Storage

> **Note:** On first launch, Flint automatically creates `~/.flint` if it does not already exist. All notes created inside the app are saved there with a `.md` extension.

## License

This project is licensed under the terms found in the [LICENSE](./LICENSE) file.
