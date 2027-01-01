---
paths:
  - 'resources/js/components/**'
  - 'resources/js/layouts/**'
  - 'resources/js/composables/useAppLayout.ts'
---

# Components and layouts

## Centralize flash rendering
Keep one `UApp` in `AppRoot.vue` for toasts, tooltips, and programmatic overlays. Render server-driven toasts there and place `FlashAlerts.vue` in layouts that show inline notices. See [the flash contract](flash.md).

## Reuse layouts and navigation
Layouts own application chrome. Share navigation and account menu items through `useAppLayout`; header and sidebar variants use the same destinations. Log out with `POST`. Mobile menus must be keyboard accessible, close after navigation, and restore focus sensibly.
