---
paths:
  - 'handlers/**'
  - 'actions/**'
  - 'services/**'
  - 'models/**'
  - 'jobs/**'
  - 'listeners/**'
  - 'commands/**'
---

# Application

Use typed inputs and results between layers. Keep `*web.Request` at the HTTP boundary: pass `r` directly to functions that accept `context.Context`. Jobs, listeners, and commands pass their own context. Preserve the caller's cancellation and pass domain inputs explicitly. Use maps at framework boundaries such as `inertia.Props`, validation rules, and configuration, or where keys are genuinely dynamic.

Handlers may query and persist models directly for simple operations. Extract reusable or complex domain work into actions and shared capabilities with configured dependencies into services. Keep model-specific abilities, enums, and small methods alongside the model. Exclude secrets and internal fields from JSON.

Build clients and read environment configuration during setup. Avoid mutable package state, speculative interfaces, and generic wrappers. Use `date.Now(ctx)` for testable application time.
