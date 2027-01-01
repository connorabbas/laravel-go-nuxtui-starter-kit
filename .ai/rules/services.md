---
paths:
  - 'services/**'
  - 'actions/**'
---

# Services and actions

Keep stateless domain operations as plain functions in `actions/<domain>.go`. Use services for cohesive capabilities with configured dependencies or shared collaborators. Construct and wire them in `services.New`, registered with `laravel.BuildServices(services.New)`. Services are built once per application instance and shared across concurrent callers; keep them concurrency-safe and free of request-specific state.

Use `services.From(r)` in handlers and `services.From(ctx)` elsewhere. Take `context.Context` first and pass explicit typed inputs, including values from auth or session state. Keep request access, rendering, redirects, and flash outside actions and services.

Enforce business invariants and atomic state checks here. Preserve transaction boundaries and reuse shared predicates. Return typed results and Go errors, wrapping with `%w` when adding useful context. Callers translate failures for their environment.
