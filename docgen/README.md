# Docgen

CLI tool that generates code documentation using Claude CLI and indexes to Qdrant.

## ⚠️ Security Warning

This tool runs Claude CLI with `--permission-mode bypassPermissions`, which grants **full read/write access** to the filesystem. Claude is instructed to only write to the specified output directory, but this is not enforced at the system level.

**Recommendations:**
- Run in a container or VM for untrusted codebases
- Review the output directory after generation
- Do not run on systems with sensitive data outside the target directory

## Build

```bash
go build -o docgen .
```

## Usage

### Generate Documentation

```bash
# Local directory
./docgen generate --dir /path/to/repo --output ./docs

# Git repository
./docgen generate --repo https://github.com/user/repo --output ./docs

# Exclude patterns (test files, build dirs, etc.)
./docgen generate --dir /path/to/repo --exclude test,build,scripts --output ./docs
```

#### Generate Options

| Flag | Description | Default |
|------|-------------|---------|
| `--dir` | Local directory path to analyze | - |
| `--repo` | Git repository URL to clone | - |
| `--output` | Output directory for docs | `./docs` |
| `--exclude` | Patterns to exclude (comma-separated) | - |

### Index to Qdrant

```bash
./docgen index --docs ./docs --collection code_docs
```

#### Options

| Flag | Description | Default |
|------|-------------|---------|
| `--docs` | Documentation directory | `./docs` |
| `--qdrant-host` | Qdrant host | `localhost` |
| `--qdrant-port` | Qdrant gRPC port | `6334` |
| `--collection` | Collection name | `code_docs` |

## Environment Variables

| Variable | Description |
|----------|-------------|
| `ANTHROPIC_API_KEY` | Claude CLI authentication |
| `OPENAI_API_KEY` | Embedding generation |

## Generated Document Structure

```markdown
# path/to/file.go

## Overview
File summary

## Components

### FunctionName (L10-L25)
- **Location**: `path/to/file.go:10-25`
- **Purpose**: Function description
- **Parameters**: Parameter descriptions
- **Returns**: Return value description
- **Key Values**: Important constants/defaults
- **Logic Flow**: Step-by-step logic
- **Dependencies**: Dependencies
```
