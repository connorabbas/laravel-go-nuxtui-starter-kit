---
paths:
  - 'bootstrap/**'
  - 'handlers/**'
  - 'resources/views/**'
  - 'resources/js/app.ts'
  - 'resources/js/ssr.ts'
  - 'resources/js/layouts/**'
  - 'resources/js/types/global.d.ts'
---

# Inertia

## Wire the middleware once
In `bootstrap/app.go`, keep session authentication before `inertia.Middleware` and set `ErrorPage: "Error"`. The `Share` function returns lean props used by the shells:

- `name` from configuration.
- `auth.user` mapped from `models.CurrentUser(r)` to the `presenters` summary, or `null` for guests.
- `currentRouteName` from `r.Route().Name`, as a nullable string.

Update `resources/js/types/global.d.ts` whenever a shared prop or the flash shape changes. Do not duplicate shared props on individual pages, mirror arbitrary query parameters, or send more of the user than the UI needs.

`Share` runs before every handler, so redirect after signing in or out rather than rendering another page in the same request. Enable `EncryptHistory` only for signed-in responses on secure origins (HTTPS or localhost), and call `inertia.ClearHistory(r)` after logout; Web Crypto is unavailable on a plain HTTP custom hostname.

## Render and title pages
`inertia.Render` is for pages that use only shared props; `inertia.RenderPage` is for pages with typed local props from `presenters/`. Component names resolve to `resources/js/pages/<name>.vue` with exact casing.

Set page titles and metadata on the server with `head.Merge`; `serverHead: true` means no client-side title callback and no `AppHead.vue`. Resolve client and server pages from the same `resources/js/pages` directory.

## Flash one typed envelope
When implementing centralized feedback, flash one envelope under `inertia.Flash(r, "message", ...)`. The example uses the planned `presenters.NewFlashID()` helper, which must be implemented before use:

```go
inertia.Flash(r, "message", presenters.Flash{
    ID:           presenters.NewFlashID(),
    Presentation: presenters.FlashToast,
    Tone:         presenters.ToneSuccess,
    Message:      "Password updated.",
})
```

Tones are `success`, `info`, `warning`, and `error`; `presentation` is `toast` or `alert`. Use an inline alert for guest auth notices and reset results, a toast for a successful authenticated change, and field errors for invalid input. Never duplicate a server toast from a page-level success callback.

Password, password-confirmation, and current-password fields never enter old-input flash or Vue history state. The framework excludes them from validation redirects; keep them out of any explicit `WithInput` or client state as well.

Go flash survives the redirect and is consumed when the page renders. Inertia 3.11 emits both initial and visit flash events and clears flash from stored history. Keep one browser toast consumer under `UApp` that reads the initial page state, subscribes to flash events, deduplicates by the envelope ID, and unsubscribes on unmount. Inline alerts read `page.flash`, dismiss by ID, and do not create global toasts.

## Errors and expired forms
The `Error` page receives `error` as `{status, message}` and must preserve the original status. Keep the Inertia fallback route, ordinary API JSON errors, and debug 5xx pages unchanged.

When implementing the error experience, set `Errors: web.Errors{Render: renderError}` in `bootstrap/app.go` and handle expired forms narrowly. This example also uses the planned `presenters.NewFlashID()` helper:

```go
if errors.Is(err, middleware.ErrCSRFTokenMismatch) && r.Header.Get("X-Inertia") != "" {
    inertia.Flash(r, "message", presenters.Flash{
        ID:           presenters.NewFlashID(),
        Presentation: presenters.FlashAlert,
        Tone:         presenters.ToneWarning,
        Message:      "The page expired. Please try again.",
    })

    return web.Back().WithStatus(http.StatusSeeOther)
}
```

Match the exact CSRF error on Inertia web requests only, return `303`, and flash through `inertia.Flash` (it needs the session, not Inertia middleware state) so the notice survives a subsequent auth redirect. Do not convert other `403` responses.

## Server-side rendering
SSR is opt-in with `INERTIA_SSR=true`. Development Vite serves the renderer at `/__inertia_ssr`; production builds with `npm run build:ssr`, ships `public/build` and `bootstrap/ssr`, and runs `npm run ssr` beside Go and the queue worker. The renderer defaults to `127.0.0.1:13714`; set `INERTIA_SSR_URL` when it runs elsewhere.

`resources/js/app.ts` initializes the client application:

- Hydrate `createSSRApp` over the `data-server-rendered` mount.
- Use `createApp` for a normal client mount.

`resources/js/ssr.ts` creates a fresh Vue app and Unhead instance per request, and appends `renderSSRHead` output to the Inertia response for Nuxt UI's color variables. Both entries render `components/AppRoot.vue` around the Inertia component and install the Inertia and Nuxt UI Vue plugins. Keep the Go HTML root, `{{.Head}}`/`{{.Body}}`, the mount ID, and the page asset lookup in `resources/views/app.html`. Set the early `dark` class there from the Nuxt UI/VueUse `vueuse-color-scheme` storage key with a system-preference fallback, and isolate the Inertia mount container.

Server and first client renders must match: start browser-dependent state with a deterministic value and initialize it after mount.
