---
paths:
  - 'resources/js/app.ts'
  - 'resources/js/ssr.ts'
  - 'resources/views/app.html'
  - 'resources/css/**'
  - 'vite.config.ts'
  - 'tsconfig.json'
  - 'package.json'
  - 'package-lock.json'
---

# Frontend integration

Keep the Laravel and Inertia Vite plugins, then `vue()` before `ui({ router: 'inertia', autoImport: false })`. Use explicit imports and keep generated component declarations reproducible on a clean checkout. Import Tailwind and Nuxt UI in `resources/css/app.css`; Nuxt UI supplies the Tailwind Vite integration. Use `@theme` and semantic colors.

Both entries resolve the same Vue pages and render through `AppRoot.vue`. Hydrate an SSR mount with `createSSRApp`; otherwise use `createApp`. Keep Vue and Unhead state fresh per SSR request and preserve the rendered head for Nuxt UI colors.

Keep the Go template's `{{.Head}}` and `{{.Body}}`, mount and asset lookup, and early dark-mode initialization using `vueuse-color-scheme` with a system fallback. Keep the first server and client renders consistent.

Use the [frontend checks](js.md#preserve-inertia-ssr-compatibility) when changing this setup.
