---
paths:
  - 'internal/frontendcontracts/**'
  - 'commands/frontend_generate.go'
  - 'resources/js/types/generated.d.ts'
  - 'resources/js/utils/route.ts'
  - 'tests/unit/frontendcontracts/**'
  - 'tests/feature/frontend_generate_test.go'
  - 'tests/feature/frontend_types_test.go'
  - 'tests/frontend/route.test.ts'
---

# Frontend contract generator

`go run . frontend:generate` reads live routes and uses Guts for the `presenters` package. It writes `resources/js/types/generated.d.ts` and `resources/js/utils/route.ts` deterministically. Never hand-edit either output. `--check` reports missing or stale outputs without writing.

Generate named non-JSON routes registered with Inertia middleware. Ignore unnamed and unrelated routes; fail on duplicate names or unsupported eligible signatures such as domains, explicit model bindings, and wildcard segments.

Edit `internal/frontendcontracts/route.ts.stub` for helper changes. Keep URLs relative, require named path parameters, and support trailing optional segments without gaps. Encode each segment separately, reject empty required values and dot segments, and preserve repeated query values. Keep registered method metadata intact; callers choose the submission method. Signed and mailed URLs remain server-generated.

Test renderers directly; the command can use the existing application without starting another one.
