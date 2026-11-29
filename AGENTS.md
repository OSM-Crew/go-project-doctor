# AGENTS.md

## 1. Project Overview

- This is a Go project.
- Follow idiomatic Go conventions and standard library practices.
- Prefer simple, maintainable and efficient implementations.
- Avoid unnecessary abstractions and dependencies.
- Keep the project focused on solving its core problem.

## 2. General Development Principles

Follow these principles:

- **KISS:** Keep implementations simple.
- **DRY:** Avoid unnecessary code duplication.
- **YAGNI:** Do not implement features without a real requirement.
- **SOLID:** Apply relevant design principles without overengineering.
- Prefer composition over inheritance.
- Prefer explicit behavior over hidden side effects.
- Use the Go standard library whenever practical.
- Avoid premature optimization.

## 3. Go Coding Standards

- Follow `gofmt` for formatting.
- Follow standard Go naming conventions.
- Use meaningful package, function and variable names.
- Keep functions small and focused.
- Handle errors explicitly.
- Never ignore errors without a documented reason.
- Wrap errors with useful context using `%w` where appropriate.
- Avoid unnecessary global variables.
- Avoid `init()` unless genuinely necessary.
- Use context.Context for cancellation and timeouts where appropriate.
- Avoid unnecessary goroutines and shared mutable state.
- Document exported packages, types and functions.
- Keep APIs consistent and predictable.

## 4. Project Architecture

- Keep package responsibilities clear.
- Avoid circular dependencies.
- Keep public APIs minimal.
- Separate internal implementation from public interfaces when useful.
- Use the `internal/` directory for implementation details that should not be imported externally.
- Avoid creating packages for code that does not need independent responsibility.
- Do not introduce interfaces unless they provide a real abstraction or improve testability.

Suggested structure:

```text
project/
├── cmd/                 # CLI entry points (if applicable)
├── internal/            # Private implementation
├── pkg/                 # Reusable public packages (if needed)
├── examples/            # Usage examples
├── testdata/            # Test fixtures
├── go.mod
├── go.sum
├── README.md
├── LICENSE
└── AGENTS.md
```

Do not create every directory by default. Use only what the project requires.

## 5. Error Handling

- Return errors instead of terminating the process inside reusable packages.
- Use descriptive error messages.
- Wrap errors with context.
- Use sentinel errors or custom error types only when callers need to inspect them.
- Avoid panic for normal application failures.
- Keep error messages useful to both developers and users.

## 6. Testing Standards

- Write unit tests for new functionality.
- Use Go's standard `testing` package.
- Prefer table-driven tests when testing multiple input scenarios.
- Cover successful and failure cases.
- Test edge cases and invalid inputs.
- Use temporary directories and `t.TempDir()` for filesystem tests.
- Avoid tests that depend on external services unless explicitly required.
- Keep tests deterministic.
- Add regression tests for fixed bugs.

Run:

```bash
go test ./...
go test -race ./...
go vet ./...
gofmt -w .
```

## 7. Dependencies

- Prefer the Go standard library.
- Add third-party dependencies only when they provide clear value.
- Check maintenance activity, license and compatibility before adding dependencies.
- Avoid adding dependencies for trivial functionality.
- Keep `go.mod` and `go.sum` clean.
- Explain why a new dependency is necessary.

## 8. Performance and Security

- Avoid unnecessary allocations and expensive operations.
- Use benchmarks before optimizing performance-critical code.
- Validate external inputs.
- Do not log passwords, tokens, API keys or sensitive information.
- Handle filesystem paths safely.
- Avoid exposing internal implementation details through errors.
- Use timeouts for network operations.
- Protect shared state when using concurrency.

## 9. Documentation

Update documentation whenever public behavior changes.

Maintain:

- README with installation and usage instructions.
- API documentation for exported functionality.
- Examples demonstrating common use cases.
- Changelog for meaningful releases.
- Clear error and configuration documentation.

Documentation examples should compile and reflect the actual public API.

## 10. Agent Workflow

Before implementing a feature:

1. Understand the existing project structure.
2. Read relevant source code and tests.
3. Identify the actual problem being solved.
4. Check whether existing functionality already addresses it.
5. Propose the smallest reasonable implementation.

During implementation:

1. Follow existing project conventions.
2. Make focused changes.
3. Avoid unrelated refactoring.
4. Add or update tests.
5. Update documentation where necessary.

After implementation:

1. Run formatting.
2. Run unit tests.
3. Run `go vet`.
4. Review the final diff.
5. Report any tests that could not be executed.

## 11. Git and Code Quality

- Use clear and descriptive commit messages.
- Use `contactshaikhwasim` as the Git author and committer identity for every commit.
- Avoid committing generated binaries and temporary files.
- Never commit secrets or credentials.
- Keep changes focused on a single logical task.
- Do not modify unrelated files.
- Do not claim tests passed unless they were actually executed.

## 12. Important Agent Rules

- Do not invent requirements.
- Do not introduce unnecessary frameworks or dependencies.
- Do not rewrite working code without a valid reason.
- Do not silently change public APIs.
- Maintain backward compatibility unless explicitly instructed otherwise.
- Ask for clarification when a requirement materially affects architecture or public API design.
- Explain important technical trade-offs.
- Prioritize correctness, simplicity and maintainability over code volume.

## 13. Definition of Done

A feature or bug fix is complete when:

- The requested behavior is implemented.
- Relevant tests are added or updated.
- Existing tests pass.
- Code is formatted.
- `go vet ./...` passes.
- Documentation is updated where needed.
- No unrelated changes are introduced.
- Limitations and known issues are reported.