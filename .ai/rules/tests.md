---
paths:
  - 'tests/**'
---

# Tests

Use `tests.New(t)` and framework fakes for application-backed tests in `tests/feature`. Exercise HTTP behavior through the test client; call jobs, listeners, and commands directly when testing their own behavior. Keep logic that needs no application instance in `tests/unit`. Test application behavior rather than re-testing the framework.

Keep generator tests deterministic. Run `go test ./...` and `go run . frontend:generate --check` when verifying contract changes. For frontend behavior use `LARAVEL_BYPASS_ENV_CHECK=1 npx --no-install vp test run`, as in CI. Build and type checks do not replace behavioral tests.
