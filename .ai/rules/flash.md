---
paths:
  - 'bootstrap/errors.go'
  - 'handlers/twofactor/**'
  - 'handlers/recoverycodedisclosures/**'
  - 'handlers/recoverycodes/**'
  - 'presenters/flash.go'
  - 'resources/js/components/AppRoot.vue'
  - 'resources/js/components/FlashAlerts.vue'
  - 'resources/js/pages/settings/TwoFactor.vue'
  - 'resources/js/utils/flash.ts'
---

# Flash

Use `inertia.Flash(r, "message", presenters.Flash{...})` before redirecting. Set `ID` with `str.UUID()`, `Presentation` to `FlashToast` for authenticated mutation success or `FlashAlert` for inline notices, and `Tone` to `success`, `info`, `warning`, or `error` via the presenter constants. Invalid input uses field errors.

`AppRoot.vue` consumes initial and visit flash, deduplicates toasts by ID, and unsubscribes on unmount. `FlashAlerts.vue` reads `page.flash.message` and dismisses alerts by ID. Keep these consumers centralized.

Keep `twoFactorSetup` and `twoFactorRecoveryCodes` as dedicated transient flash payloads. Never persist passwords, setup secrets, or recovery codes in shared props, old input, or browser history.
