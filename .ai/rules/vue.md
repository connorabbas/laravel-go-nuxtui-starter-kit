---
paths:
  - 'resources/js/**/*.vue'
---

# Vue

## Use standalone Nuxt UI components
Use `<script setup lang="ts">`, `@inertiajs/vue3`, and standalone Nuxt UI APIs. Before changing UI, activate the `nuxt-ui` skill if available and consult the Nuxt UI MCP Vue docs or the official docs in Vue mode.

Prefer catalog components and semantic theme colors such as `text-muted` and `bg-elevated`. Use custom composition, branding components, or semantic HTML when the catalog does not cover the need.

## Use Inertia for navigation and forms
Use Inertia links for internal navigation and ordinary anchors for external links and assets. Prefer Inertia's `useForm()` over `<Form>` for Nuxt UI mutations. Use `<form @submit.prevent="submit">` and call the form helper from the submit handler.

Keep validation on the server and display field errors with `UFormField`. Preserve processing, loading, disabled, and keyboard behavior. Reuse existing password controls when available, set appropriate autocomplete, provide an accessible visibility toggle, and clear secrets without storing them in remembered form state. Show loading skeletons for deferred props.

## Place actions consistently
- Cards and page forms: left-align body actions (`flex flex-wrap items-center gap-3`), primary first, then `color="neutral" variant="soft"` secondary or cancel actions. Reserve full-width primary submits (`UButton block`) for dedicated authentication forms.
- Navigation-only secondary actions: use `variant="link"` and `justify-between` to place the link at the far right after the primary.
- Only modals and slideovers put actions in `#footer`, right-aligned with `flex-wrap justify-end gap-3`. Put neutral soft secondary actions before the solid primary in DOM order. Use `color="error"` for destructive primary actions.
- Keep field controls, table actions, navigation, and pagination in context. Associate external submit buttons with their form using `type="submit"` and `form="<form-id>"`.

Use these Vue conventions when upstream Laravel Go Inertia examples use React. Reuse `resources/js/components/PasswordInput.vue` for password fields.
