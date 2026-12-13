---
paths:
  - 'resources/js/components/**'
  - 'resources/js/layouts/**'
---

# Components and layouts

## Keep one application root
`resources/js/components/AppRoot.vue` wraps the Inertia page in a single `UApp`, which owns toasts, tooltips, and programmatic overlays. When implementing flash feedback, mount the planned `FlashToasts.vue` under `UApp` in `AppRoot.vue` and render the planned `FlashAlerts.vue` in the relevant layout. Do not mount a second `UApp`, create a page-local toast renderer, or subscribe to flash events outside the central consumers.

The planned `FlashToasts.vue` handles the initial page payload and later flash events, deduplicates by envelope ID, dismisses toasts, and unsubscribes when unmounted. The planned `FlashAlerts.vue` renders inline alerts from `page.flash` and dismisses by ID. Page-level success callbacks may reset local UI state but must not duplicate a server mutation toast.

## Share layout shells
When implemented, layouts in `resources/js/layouts/` own the chrome:

- `PublicLayout` for the landing and other public pages.
- `AuthLayout` for centered guest forms.
- `AppShell` for authenticated pages, with a header and sidebar variant.
- `SettingsLayout` for settings pages.

Build one navigation model and one account menu and consume them from the planned `AppHeader.vue` and `AppSidebar.vue`; do not maintain parallel link lists. Internal navigation uses Inertia's `<Link>`; external documentation links use ordinary anchors; logout is always a `POST`.

Header mode is the deterministic SSR and first-render default. Persist the chosen shell and the sidebar size/collapse state locally and restore them after mount so server markup stays stable. The standalone Nuxt UI cookie adapter is a stub; use browser storage with mount-deferred initialization.

Mobile menus must be keyboard accessible, close after navigation, and return focus sensibly. A sidebar palette lists the existing navigation links rather than introducing another destination list.
