# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Greenlight is a Go-based REST API project following a standard Go project structure. The application is a movie database API built with the standard library and minimal dependencies.

## Commands

### Running the Application
```bash
# Run the API server (default port 4000)
go run ./cmd/api

# Run with custom port and environment
go run ./cmd/api -port=3000 -env=production
```

### Development
```bash
# Build the application
go build -o ./bin/api ./cmd/api

# Run tests
go test ./...

# Run tests for a specific package
go test ./cmd/api

# Format code
go fmt ./...

# Vet code
go vet ./...
```

### Dependencies
```bash
# Download dependencies
go mod download

# Tidy dependencies
go mod tidy
```

## Architecture

### Project Structure

- `cmd/api/` - Main application entry point and HTTP handlers
  - `main.go` - Application bootstrap, configuration, and server setup
  - `routes.go` - Route definitions using httprouter
  - `healthcheck.go` - Health check endpoint handler
  - `movies.go` - Movie-related endpoint handlers
  - `helpers.go` - Shared helper functions (JSON encoding, parameter parsing)
- `internal/` - Internal packages (can only be imported within this project)
- `migrations/` - Database migration files
- `bin/` - Compiled binaries
- `remote/` - Remote deployment scripts/configs
- `notes/` - Development notes and documentation

### Core Application Pattern

The application uses a central `application` struct that holds shared dependencies:
- `config` - Runtime configuration (port, environment)
- `logger` - Structured logger (slog)

All HTTP handlers are methods on the `application` struct, providing access to shared dependencies.

### Routing

Uses `julienschmidt/httprouter` for routing. Routes are defined in `routes.go` and follow RESTful conventions with versioned API paths (`/v1/...`).

### JSON Handling

- JSON responses use `application/json` content type WITHOUT charset parameter (per RFC 8259)
- Helper function `writeJSON()` in `helpers.go` standardizes JSON response writing
- All JSON responses end with a newline character

### Configuration

Application accepts command-line flags:
- `-port` - Server port (default: 4000)
- `-env` - Environment name (default: "development")

### HTTP Server Configuration

The server is configured with:
- IdleTimeout: 1 minute
- ReadTimeout: 5 seconds
- WriteTimeout: 10 seconds
- Error logging via slog

## Current API Endpoints

- `GET /v1/healthcheck` - Returns API status, environment, and version
- `POST /v1/movies` - Create a new movie (stub implementation)
- `GET /v1/movies/:id` - Get movie by ID (stub implementation)
