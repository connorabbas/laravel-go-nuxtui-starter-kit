---
paths:
  - 'handlers/**'
---

# Handlers

Use lowercase resource packages with standard actions: `Index`, `Create`, `Store`, `Show`, `Edit`, `Update`, and `Destroy`. Use focused sub-resources for other operations. Small unexported helpers are fine for local HTTP concerns.

Read bodies with `r.Validate[T]()` or use `r.Bind[T]()` when only typed decoding is needed. Use action-specific structs with JSON tags and `Rules()` with `validation.For`. Use `transform:"lowercase"` where needed, such as for email before uniqueness checks or authentication. Read queries with `r.Query[T]()` or use `r.QueryInto(&filters)` to preserve defaults for omitted fields.

Load route models with `model.FromRoute` and signed-in users with `models.CurrentUser`. Check record-level abilities with `auth.Authorize`. For checks tied to validated input, a request struct's `Authorize(r *web.Request) error` runs before its validation rules.

Use `inertia.RenderPage` for typed local props and `inertia.Render` for shared-only pages. Set server metadata with `head.Merge`. Return `web.JSON` for API responses and redirect after successful Inertia mutations. Use `inertia.Location` for external redirects from Inertia visits.

Use `web.Fail(err)` for returned errors, including validation failures, `web.Invalid(field, message)` for field errors found after validation, and `web.Abort(status)` for a status-only failure. For user feedback, follow the [typed flash contract](flash.md).
