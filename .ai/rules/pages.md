---
paths:
  - 'resources/js/pages/**/*.vue'
---

# Pages

## Match resource pages to actions
Organize new resource pages by resource directory and action, such as `users/Index.vue` or `settings/profile/Edit.vue`. Give nested and singleton resources their own directories. The path relative to `resources/js/pages/` must match the server-rendered component name, including casing. Standalone and auth pages may use descriptive names. Redirects and JSON responses need no page.

## Type only page-specific props
Read shared props through the augmented `usePage()` without redeclaring them or adding a generic. Use `defineProps` only for local props, with generated presenter types from `@/types/generated`.

## Reuse layouts and shared feedback
Compose an existing public, auth, app, or settings layout. Page callbacks may reset local state but must not duplicate server-driven toasts. Client-only actions such as clipboard copy may show local feedback.
