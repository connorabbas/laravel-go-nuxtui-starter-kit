---
paths:
  - 'handlers/**'
  - 'routes/**'
---

# Handlers

## Use resource-oriented handler packages
Create one package per resource under `handlers/`, named for the resource in lowercase. Group session and registration handlers under `handlers/auth/` as separate `sessions` and `registrations` packages. Export only the standard actions: `Index`, `Create`, `Store`, `Show`, `Edit`, `Update`, and `Destroy`.

When an operation does not fit those verbs, add a focused sub-resource package (`passwordresets`, `appearance`) instead of a custom verb on an existing package. A small unexported helper is fine when it clarifies one exchange and is not reused; reusable multi-step logic belongs in `actions/` or `services/`.

## Read typed input
- Read the body with `r.Validate[Request]()`, using a separate request struct per action and `json` tags on every decoded field.
- Declare rules with `Rules()` and `validation.For`, pairing each `rule.Field` with its destination field.
- Read the query string with `r.Query[Filters]()` or `r.QueryInto(&filters)`; handlers do not read untyped query maps.
- Read route models with `model.FromRoute[models.User](r, "user")` and the signed-in user with `models.CurrentUser(r)`.
- Normalize values such as email before validating uniqueness or attempting authentication, and return `web.Fail(err)` for validation failures so Inertia redirects back with field errors.

## Authorize every protected action
Apply route-wide guards with middleware: `auth.Authenticate{}` for signed-in routes and `auth.RedirectIfAuthenticated{}` for guest-only routes. Check record-level policies with `auth.Authorize(r, policies.UpdatePost(&post))`, or give the request struct an `Authorize` method when every action that validates it shares the ability. Never rely on a hidden button or a client-side check as authorization.

## Return framework responses
- Render with `inertia.Render("path/to/Page", ...)`, naming the Vue page directly in the handler. Map local presenter fields to `inertia.Props`; omit the map for pages that only use shared props. See `.ai/rules/inertia.md`.
- Return `web.JSON` for API routes and `web.Redirect`, `web.RedirectRoute`, or `web.Back` after mutations.
- Return `web.Fail(err)` for errors, `web.Invalid(field, message)` for a problem found after validation, and `web.Abort(status)` when only a status is needed.
- Always redirect after a successful `POST`, `PUT`, `PATCH`, or `DELETE`; never render a page directly after mutating state.
- Flash user feedback through the typed envelope described in `.ai/rules/inertia.md`; do not invent page props for one-time messages.

## Keep the route contract named
Register routes in `routes/web.go` and name every frontend route. Apply the guest or authenticated middleware as appropriate. The auth routes use the `auth.` name prefix and root-level URLs. Guests redirect to `auth.login.create` (`GET /login`) through the application error renderer. The other prefixed routes are `auth.login.store`, `auth.logout`, `auth.register.create`, `auth.register.store`, `auth.password.request`, `auth.password.email`, and `auth.password.update`. Other starter route names are `home`, `dashboard`, `settings`, `appearance.edit`, `settings.password.edit`, and `settings.password.update`.

The emailed reset link uses Laravel's required route name `password.reset` and must keep its `{token}` parameter. Keep the Inertia fallback and the separate `/up`, `/api/version`, broadcasting, and filesystem routes intact. After adding or renaming a route or changing its parameters, run `go run . frontend:generate` and commit both generated frontend files (see `.ai/rules/frontend-contracts.md`).

Email verification uses `verification.notice` (`GET /email/verify`), `verification.send` (`POST /email/verification-notification`), and `verification.verify` (`GET /email/verify/{id}/{hash}`). All three require authentication. Add `auth.RequireVerifiedEmail{}` after `auth.Authenticate{}` on `dashboard` only; settings and logout must remain accessible before verification.
