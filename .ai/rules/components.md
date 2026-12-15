---
paths:
  - 'resources/js/components/**'
  - 'resources/js/layouts/**'
---

# Components and layouts

## Keep one application root
`resources/js/components/AppRoot.vue` wraps the Inertia page in a single `UApp`, which owns toasts, tooltips, and programmatic overlays. Keep toast handling in `AppRoot.vue` and render `FlashAlerts.vue` in the relevant layout. Do not mount a second `UApp`, create a page-local toast renderer, or subscribe to flash events outside the central consumers.

`AppRoot.vue` reads the initial page payload and later flash events, deduplicates toasts by envelope ID, and unsubscribes when unmounted. Nuxt UI handles toast dismissal. `FlashAlerts.vue` renders inline alerts from `page.flash` and dismisses them by ID. Page-level success callbacks may reset local UI state but must not duplicate a server mutation toast.

## Share layout shells
Layouts in `resources/js/layouts/` own the chrome and follow the PHP Nuxt UI starter's composition:

- `Default.vue` for the landing and other public pages.
- `Auth.vue` for centered guest forms.
- `app/Index.vue` for authenticated pages. It imports `app/Header.vue` directly. `app/Sidebar.vue` is an alternative developers can choose in source.
- `Settings.vue` wraps the authenticated layout and owns settings section navigation.

Share navigation and account menu items through `useAppLayout`. The authenticated header places Settings and Log out in the username dropdown; the sidebar places the same items in its footer dropdown. Internal navigation uses Inertia links; external documentation links use ordinary anchors; logout is always a `POST`.


Mobile menus must be keyboard accessible, close after navigation, and return focus sensibly. A sidebar palette lists the existing navigation links rather than introducing another destination list.
