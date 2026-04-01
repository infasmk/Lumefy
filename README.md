# Lumefy

Lumefy is a command-line tool to customize the Spotify desktop client.

## Features

- Change colors across the user interface
- Inject custom CSS
- Inject extensions to add or modify client behavior
- Inject custom apps
- Apply and manage theme assets

## Installation

### Windows (PowerShell)

```powershell
iwr -useb https://raw.githubusercontent.com/infasmk/Lumefy/main/install.ps1 | iex
```

### macOS / Linux

```bash
curl -fsSL https://raw.githubusercontent.com/infasmk/Lumefy/main/install.sh | sh
```

## Basic Usage

```bash
lumefy --help
```

## Development

- Build on Windows: `go build -o lumefy.exe`
- Build on macOS/Linux: `go build -o lumefy`

## Repository

- Main repository: https://github.com/infasmk/Lumefy
- Issues: https://github.com/infasmk/Lumefy/issues
