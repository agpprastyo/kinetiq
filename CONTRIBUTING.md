# Contributing to Kinetiq

Thank you for your interest in contributing to Kinetiq! This document provides guidelines and instructions for contributing.

## Development Setup

### Prerequisites

- [Go](https://go.dev/dl/) 1.24+
- [Bun](https://bun.sh) 1.2+
- [PostgreSQL](https://www.postgresql.org/) 16+
- [Redis](https://redis.io/) 7+
- [Docker](https://www.docker.com/) (optional, for containerized development)

### Getting Started

1. Clone the repository:
   ```bash
   git clone https://github.com/agpprastyo/kinetiq.git
   cd kinetiq
   ```

2. Install dependencies:
   ```bash
   bun install
   cd apps/api && go mod download
   ```

3. Set up environment:
   ```bash
   cp .env.example .env
   # Edit .env with your local configuration
   ```

4. Run database migrations:
   ```bash
   # Apply migrations
   make migrate
   ```

5. Start the development servers:
   ```bash
   # Terminal 1: API
   cd apps/api && go run ./cmd/api

   # Terminal 2: Worker
   cd apps/api && go run ./cmd/worker

   # Terminal 3: Web
   cd apps/web && bun run dev
   ```

## Code Standards

- **Go**: Follow standard Go conventions. Run `gofmt` before committing.
- **TypeScript/Svelte**: Use `bun run check` for type checking.
- **Tests**: Write tests for new features. Run `bun test` and `go test ./...`.

## Pull Request Process

1. Fork the repository and create a feature branch.
2. Make your changes with clear, descriptive commits.
3. Ensure all tests pass locally.
4. Submit a pull request with a clear description of your changes.
5. Address any review feedback.

## Reporting Issues

Use the GitHub issue templates to report bugs or request features.
