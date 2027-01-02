# Laravel for Go + Nuxt UI starter kit

[![Laravel for Go](https://img.shields.io/badge/Laravel%20for%20Go-v0.7-FF2D20?logo=laravel&logoColor=white)](https://laravel.com/go/docs)
[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Inertia](https://img.shields.io/badge/Inertia-v3-3068F6?logo=inertia&logoColor=white)](https://inertiajs.com)
[![Vue](https://img.shields.io/badge/Vue-3-42B883?logo=vue.js&logoColor=white)](https://vuejs.org)
[![TypeScript](https://img.shields.io/badge/TypeScript-6-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org)
[![Nuxt UI](https://img.shields.io/badge/Made%20with-Nuxt%20UI-00DC82?logo=nuxt&labelColor=020420)](https://ui.nuxt.com)

A [Laravel for Go](https://laravel.com/go/docs) authentication starter kit with an Inertia v3 frontend built using Vue 3, TypeScript, and [Nuxt UI](https://ui.nuxt.com).

> [!WARNING]
> **Beta preview:** This starter kit is in development keeping up with Laravel for Go, which is still in beta. Framework APIs and starter conventions may change before 1.0.

## AI agent setup

### Skills

Skills are installed locally and ignored by Git. Give your coding agent this prompt:

```text
Copy the complete .agents/skills/ directories from https://github.com/laravel/go
into this project's .agents/skills/. Use the release matching go.laravel.com in
go.mod and preserve unrelated local skills.

Then edit .agents/skills/inertia-frontend/SKILL.md. Keep the Laravel for Go docs
references and adapt the React guidance and examples to Vue 3 and TypeScript.
Follow .ai/rules/ and the existing pages: use @inertiajs/vue3, <script setup lang="ts">,
.vue pages, app.ts and ssr.ts, generated types from Go presenters, typed named
routes, and standalone Nuxt UI.

Install the official Nuxt UI skill in this project with npx skills add nuxt/ui.
See https://ui.nuxt.com/docs/getting-started/ai/skills.
```

### Nuxt UI MCP

The Nuxt UI MCP server lets your agent look up component APIs, usage examples, and icons. This branch includes the `nuxt-ui` server in [`opencode.json`](opencode.json) for OpenCode and [`.mcp.json`](.mcp.json) for other MCP clients.

For other clients, add `https://ui.nuxt.com/mcp` as a remote HTTP server named `nuxt-ui`. See the [Nuxt UI MCP guide](https://ui.nuxt.com/docs/getting-started/ai/mcp#configuration) for client-specific setup.

## Starter enhancements

### SMTP mailer

Set `MAIL_MAILER=smtp` and `MAIL_HOST` to use your SMTP relay with the existing Laravel mail API. With `MAIL_SCHEME=smtp` or no scheme, `MAIL_ENCRYPTION` defaults to requiring STARTTLS on port 587, even without credentials. For implicit TLS on port 465, set `MAIL_SCHEME=smtps` or `MAIL_ENCRYPTION=tls`. Set `MAIL_PORT` to override the port. For authenticated relays, set both `MAIL_USERNAME` and `MAIL_PASSWORD`; the relay must support `AUTH PLAIN` over TLS.

For the development Compose stack, explicitly allow plaintext for Mailpit:

```dotenv
MAIL_MAILER=smtp
MAIL_SCHEME=smtp
MAIL_HOST=mailpit
MAIL_PORT=1025
MAIL_ENCRYPTION=none
MAIL_USERNAME=null
MAIL_PASSWORD=null
```

Open `http://mailpit.<COMPOSE_PROJECT_NAME>.localhost` (or `http://mailpit.<APP_DOMAIN>` if you set a custom domain). Register a test account to see its verification email in the inbox. To switch providers, change `MAIL_MAILER` (for example, back to `log`) and restart the app and queue worker. Already queued mail keeps the mailer it was queued with.

### Typed Inertia props and routes

`go run . frontend:generate` uses [Guts](https://github.com/coder/guts) to generate TypeScript types from Go presenters, giving you end-to-end type safety between Go and TypeScript. The same command generates a [typed URL helper](resources/js/utils/route.ts) from named web routes. Handlers use `inertia.RenderPage`, so the same JSON tags define both the runtime page props and their TypeScript types.

After changing a presenter or a named web route, regenerate and commit both outputs. The `--check` flag detects stale output without writing files.

```sh
go run . frontend:generate
go run . frontend:generate --check
```

### Automatic error toasts

Return errors from handlers as usual:

```go
if err != nil {
    return web.Fail(err)
}
```

With `APP_DEBUG=false`, [`AppRoot.vue`](resources/js/components/AppRoot.vue) shows a generic toast for unexpected `5xx` responses from Inertia mutations without leaving the page. Network failures get a separate toast, and validation errors stay on their fields.

### One-time alerts and toasts

Flash a typed message before redirecting:

```go
inertia.Flash(r, "message", presenters.Flash{
    ID:           str.UUID(),
    Presentation: presenters.FlashToast,
    Tone:         presenters.ToneSuccess,
    Message:      "Your password has been updated.",
})
return web.RedirectRoute("settings.password.edit")
```

Use `presenters.FlashToast` for a global toast or `presenters.FlashAlert` for an inline message in layouts that use [`FlashAlerts.vue`](resources/js/components/FlashAlerts.vue).

## Docker development

[`docker-compose.dev.yml`](docker-compose.dev.yml) provides an app container and PostgreSQL, with separate Traefik hosts for Go and Vite. It expects Traefik to be running on the external `traefik_proxy` network ([example Traefik setup](https://github.com/connorabbas/traefik-docker-compose/blob/master/docker-compose.dev.yml)).

Create `.env` from [`.env.example`](.env.example) and set these values for the default Compose configuration:

```dotenv
APP_URL=http://laravel-go.localhost
VITE_DEV_SERVER_URL=http://vite.laravel-go.localhost
DATABASE_URL=postgres://laravel:laravel@postgres:5432/laravel?sslmode=disable
```

`COMPOSE_PROJECT_NAME` sets the stack and Traefik names. By default, the app is at `<project>.localhost` and Vite is at `vite.<project>.localhost`. Update `APP_URL` and `VITE_DEV_SERVER_URL` if you change the project name or override the hosts with `APP_DOMAIN` or `VITE_DOMAIN`.

```sh
docker compose -f docker-compose.dev.yml up -d --build
docker compose -f docker-compose.dev.yml exec app bash
```

Inside the container, run `go run . key:generate` if `APP_KEY` is empty, then `go run . migrate`, `npm ci`, and `npm run dev`. Open `APP_URL`. The dev command starts Go, Vite, and the queue worker; with the default log mailer, verification and reset links appear in the worker output.
