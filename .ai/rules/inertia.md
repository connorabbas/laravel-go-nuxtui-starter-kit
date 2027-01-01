---
paths:
  - 'bootstrap/app.go'
  - 'handlers/auth/sessions/**'
  - 'resources/js/app.ts'
  - 'resources/js/ssr.ts'
  - 'resources/js/types/global.d.ts'
---

# Inertia

Keep session authentication before `inertia.Middleware` and wire `ErrorPage: "Error"` and the centralized error hooks in `bootstrap/app.go`.

Keep global shared props limited to shell data: configured `name`, `auth.user` as a `UserSummary` (string ID and name) or `null`, and nullable `currentRouteName`. Keep `InertiaConfig.sharedPageProps` in `global.d.ts` aligned. Middleware `Share` runs before the handler, so redirect after sign-in or sign-out. Use `inertia.Share` in group middleware or a handler for scoped props. Use `inertia.Lazy` when a shared value is expensive or must reflect changes made by the handler.

Preserve the signed-in and secure-origin checks in `encryptSignedInHistory`. Call `inertia.ClearHistory(r)` after logout. Keep `serverHead: true` in both entries so server metadata remains authoritative.
