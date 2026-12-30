# Contributing to `springenv`

Thank you for your interest in contributing! `springenv` aims to be a fast, zero-config, and dependable CLI for Spring Boot teams.

## Development Setup

- Go **1.24+**
- Git

## Common Commands

```bash
go test -race -cover ./...   # Run unit and integration tests
go vet ./...                 # Run static analysis
go build ./cmd/springenv     # Build the CLI binary
```

Or using `Makefile`:

```bash
make test
make lint
make demo
```

## Guidelines

1. **Stay static & fast.** `springenv` must never boot a Spring context, require compilation, or read real `.env` files.
2. **Keep dependencies minimal.** Prefer the Go standard library unless a dependency provides clear value (like `gopkg.in/yaml.v3`).
3. **Add tests for every parser fix.** Real-world Spring Boot edge cases (nested placeholders, SpEL, profiles, Kotlin strings, relaxed binding) should come with focused unit tests.
4. **Deterministic output.** Generated `.env.example` and Markdown output must never contain timestamps or OS-specific path separators (`\`).

## Pull Requests

1. Fork the repository and create a feature branch.
2. Make your changes with tests.
3. Run `go test -race ./...` and `go vet ./...`.
4. Update `examples/spring-boot-demo` output if your change affects formatting.
5. Open a pull request describing the motivation and changes.
