---
paths:
  - 'bootstrap/app.go'
  - 'bootstrap/errors.go'
  - 'presenters/error.go'
  - 'resources/js/components/AppRoot.vue'
  - 'resources/js/pages/Error.vue'
  - 'tests/feature/errors_test.go'
---

# Errors

Keep error hooks in `bootstrap/app.go` and `bootstrap/errors.go`. Use `Render` to handle an error before default rendering and `Respond` to adjust the rendered response. Return `nil` to leave framework handling in place.

Web navigation errors render `Error.vue` with `UError` and the generated `{ error: { status, message } }` contract. Preserve the original status and normal API and debug behavior.

Non-debug 5xx responses to session-backed Inertia `POST`, `PUT`, `PATCH`, or `DELETE` visits that do not expect JSON return `{ errorToast: string }` with the original status. `AppRoot.vue` handles that payload through `httpException` and transport failures through `networkError`.

Only session-backed, non-JSON Inertia requests with `middleware.ErrCSRFTokenMismatch` get a warning flash and `303` redirect. Validate the return URL against the request origin, falling back to login; leave unrelated `403` responses alone.

Laravel excludes `password`, `password_confirmation`, and `current_password` from old input. Preserve the `DontFlash` exclusions for `token` and `code`, and add other sensitive input fields there as needed.
