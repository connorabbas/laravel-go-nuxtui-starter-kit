---
paths:
  - 'presenters/**'
---

# Presenters

Group frontend-facing structs by domain within the existing `presenters` package; the generator reads that package. Map models to explicit summaries with camelCase JSON tags and expose only consumed fields. Use decimal strings for IDs that can exceed JavaScript's safe integer range and RFC 3339 strings for timestamps.

Use a pointer without `omitempty` for required nullable fields; use omission tags only when absence is intentional. Prefer item-level structs for collections and add wrappers only for meaningful metadata. Typed page presenters implement `Component() string` with the exact Vue page path.

Run `go run . frontend:generate` after changing frontend contracts and commit the generated changes. Do not duplicate presenter shapes in TypeScript.
