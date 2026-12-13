---
paths:
  - 'resources/js/pages/**/*.vue'
---

# Pages

## The file path is the component name
A page's path under `resources/js/pages/` is its Inertia component name, with exact casing. `inertia.Render("Dashboard")` resolves `pages/Dashboard.vue`, `inertia.RenderPage` with `Component() string { return "auth/Login" }` resolves `pages/auth/Login.vue`, and `settings/appearance/Edit` resolves `pages/settings/appearance/Edit.vue`.

Use resource/action names (`Index`, `Show`, `Edit`) for resource screens and conventional standalone names for the fixed starter pages: `Welcome`, `Dashboard`, `Error`, `auth/Login`, `auth/Register`, `auth/ForgotPassword`, and `auth/ResetPassword`. Do not add casing variants or duplicate pages for a single component name.

## Type only real page props
Pages rendered with `inertia.RenderPage` declare `defineProps<...>()` using the presenter type generated into `@/types/generated`. Pages rendered with `inertia.Render` have no local props and must not declare empty or speculative `defineProps`.

Read shared props such as `auth.user`, `name`, and `currentRouteName` through `usePage()`, relying on the `@inertiajs/core` augmentation in `resources/js/types/global.d.ts`. Do not redeclare shared props or add a generic solely for them. Props arrive as JSON values: IDs are strings when they can exceed JavaScript's safe range, and no model methods exist on the client.

## Choose a layout, do not rebuild one
When the planned layouts are implemented in `resources/js/layouts/`, attach the appropriate one: `PublicLayout` for public pages, `AuthLayout` for guest forms, `AppShell` for the dashboard, and `SettingsLayout` for settings screens. Pages do not import header, sidebar, footer, or toast markup directly.

Keep the initial render deterministic: no `window`, `localStorage`, `matchMedia`, `Date`, or random values during setup. Initialize browser-only state in `onMounted`.

## Feedback belongs in the shared renderers
Do not render a one-time server message inside a page. Once implemented, alerts and toasts come from the centralized flash components; invalid input uses the form's field errors. The planned `Error` page update renders the server's `{status, message}` prop with `UError` and a home or dashboard action while preserving the status.
