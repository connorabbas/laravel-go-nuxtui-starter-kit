---
paths:
  - 'routes/**'
---

# Routes

Give frontend routes in `routes/web.go` stable, resource-oriented names. Preserve the Inertia fallback and keep API and infrastructure routes separate.

Keep the names Laravel looks up for auth: `login`, `dashboard` (with `home` as fallback), `password.confirm`, `password.reset` with `{token}`, `two-factor.challenge`, `verification.notice`, and `verification.verify` with `{id}/{hash}`.

Keep the starter's `verification.send` name for resends and preserve the existing route guards and throttles. Settings and logout remain reachable before email verification.

After changing a frontend route name, path, method, or parameters, run `go run . frontend:generate` and commit the generated changes.
