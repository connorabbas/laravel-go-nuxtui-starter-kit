---
paths:
  - 'handlers/**'
  - 'routes/**'
---

# Handlers

## Use resource-oriented handler packages
Create one package per resource under `handlers/`, named for the resource in lowercase (`sessions`, `registrations`, `passwordresets`, `accountpassword`). Export only the standard actions: `Index`, `Create`, `Store`, `Show`, `Edit`, `Update`, and `Destroy`.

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
- Render Inertia pages with `inertia.RenderPage` when the page has typed local props, or `inertia.Render` when it only uses shared props.
- Return `web.JSON` for API routes and `web.Redirect`, `web.RedirectRoute`, or `web.Back` after mutations.
- Return `web.Fail(err)` for errors, `web.Invalid(field, message)` for a problem found after validation, and `web.Abort(status)` when only a status is needed.
- Always redirect after a successful `POST`, `PUT`, `PATCH`, or `DELETE`; never render a page directly after mutating state.
- Flash user feedback through the typed envelope described in `.ai/rules/inertia.md`; do not invent page props for one-time messages.

## Keep the route contract named
Register routes in `routes/web.go`, name every frontend route, and group guest and authenticated routes with their middleware. Route names are part of the frontend contract: `home`, `dashboard`, `login`, `login.store`, `logout`, `register`, `register.store`, `password.request`, `password.email`, `password.reset`, `password.update`, `settings`, `appearance.edit`, `settings.password.edit`, and `settings.password.update`.

`password.reset` must keep its `{token}` parameter. Keep the Inertia fallback and the separate `/up`, `/api/version`, broadcasting, and filesystem routes intact. After adding or renaming a route or changing its parameters, run `go run . frontend:generate` and commit both generated frontend files (see `.ai/rules/frontend-contracts.md`).
