<p align="center"><a href="https://laravel.com" target="_blank"><img src="https://raw.githubusercontent.com/laravel/art/master/logo-lockup/5%20SVG/2%20CMYK/1%20Full%20Color/laravel-logolockup-cmyk-red.svg" width="400" alt="Laravel Logo"></a></p>

# Laravel for Go + Nuxt UI starter kit

[![Laravel for Go](https://img.shields.io/badge/Laravel%20for%20Go-v0.4-FF2D20?logo=laravel&logoColor=white)](https://laravel.com/go/docs)
[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Inertia](https://img.shields.io/badge/Inertia-v3-3068F6?logo=inertia&logoColor=white)](https://inertiajs.com)
[![Vue](https://img.shields.io/badge/Vue-3-42B883?logo=vue.js&logoColor=white)](https://vuejs.org)
[![TypeScript](https://img.shields.io/badge/TypeScript-6-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org)
[![Nuxt UI](https://img.shields.io/badge/Made%20with-Nuxt%20UI-00DC82?logo=nuxt&labelColor=020420)](https://ui.nuxt.com)

A [Laravel for Go](https://laravel.com/go/docs) app with Inertia, Vue, and standalone Nuxt UI. It includes session authentication, a verified-email dashboard, account recovery, and Profile, Password, and Appearance settings.

> [!WARNING]
> **Beta preview:** This starter kit is in development keeping up with Laravel for Go, which is still in beta. Framework APIs and starter conventions may change before 1.0.

## AI agent skills

Agent skills are local to each developer and are not committed to this repository. Before starting development with an AI coding agent, ask it:

> Install the official Laravel for Go skills from [laravel/go](https://github.com/laravel/go), using the release tag that matches the `go.laravel.com` version in `go.mod`. Copy the full `.agents/skills/` directories, including scripts and references, into this project's `.agents/skills/` without removing any existing skills. Then install the official [Nuxt UI skill](https://ui.nuxt.com/docs/getting-started/ai/skills) project-locally with `npx skills add nuxt/ui`. Use the relevant skills and the installed framework documentation before making changes.

The Nuxt UI installer may prompt you to select an agent. You can install other skills separately to suit your workflow; your local skills and `skills-lock.json` remain ignored by Git.

## Run locally

You need Go 1.27, Node.js 24.11 or newer in the 24.x line (recommended; `package.json` lists all supported versions), npm, and a reachable PostgreSQL server. Create an empty database that your application role owns. From the checkout:

```sh
cp .env.example .env
```

Set `DATABASE_URL` in `.env` to your local database and credentials. Keep `APP_URL=http://localhost:8000` for the default port, and leave `VITE_DEV_SERVER_URL` empty for standalone development.

```sh
go run . key:generate
go run . migrate
npm ci
npm run dev
```

Open <http://localhost:8000>. `npm run dev` starts Go, Vite, and the queue worker together. Generate `APP_KEY` once per environment and keep it stable across restarts.

With the default `MAIL_MAILER=log` and `LOG_LEVEL=info`, the queue worker prints a `mail logged` entry containing the recipient, subject, and link in the `text` field. No provider credentials or real mailbox are needed:

1. Register, then open the verification URL from the worker's `queue` output in the same browser. The dashboard is available after verification. If the link expires, use **Resend verification email** on the verification page or in Profile.
2. Change your email in **Settings → Profile**. Use the new verification link to regain dashboard access.
3. Sign out, choose **Forgot password?** on the login page, and submit the saved email address. Open the reset URL from the queue output, set a new password, and sign in again.
4. In **Settings → Profile**, **Delete account** permanently removes the account after you confirm your current password.

### Docker Compose with Traefik

The optional `docker-compose.dev.yml` expects a running Traefik instance on the external `traefik_proxy` Docker network. Set `APP_URL` to the browser-facing Go origin (default `http://laravel-go.localhost`), `VITE_DEV_SERVER_URL` to the Vite origin (default `http://vite.laravel-go.localhost`), and `DATABASE_URL` to `postgres://laravel:laravel@postgres:5432/laravel?sslmode=disable` if you use the default Compose database credentials. Keep the URL hostnames aligned with `APP_DOMAIN` and `VITE_DOMAIN`. The browser must reach both origins, and Go must also reach the Vite origin for development SSR.

```sh
docker compose -f docker-compose.dev.yml up -d --build
docker compose -f docker-compose.dev.yml exec app bash
```

Run the key generation, migration, npm install, and dev commands above inside the container, then open the configured `APP_URL`.

## Starter enhancements

### Typed Inertia props and routes

`go run . frontend:generate` uses [Guts](https://github.com/coder/guts) to turn Go structs in [`presenters/`](presenters/) into [`generated.d.ts`](resources/js/types/generated.d.ts). Handlers use `inertia.RenderPage` so the same JSON tags also define the runtime page props. The command generates [`route.ts`](resources/js/utils/route.ts) from the registered named web routes. In the [Profile page](resources/js/pages/settings/profile/Edit.vue), `defineProps<ProfilePage>()` types the props, and `<Form :action="route('profile.update')" method="patch">` uses a typed URL with an explicit HTTP method.

Regenerate and commit both outputs after changing a presenter or a named web route. Use `frontend:generate --check` to detect stale outputs without writing them.

### Automatic error toasts

Return errors normally with `web.Fail(err)`. With `APP_DEBUG=false`, an unexpected `5xx` from an Inertia web mutation shows a generic toast without leaving the page. Network failures show a separate connection toast, and validation errors stay on their fields. [`AppRoot.vue`](resources/js/components/AppRoot.vue) handles the toasts centrally.

### One-time alerts and toasts

Flash a typed message to the session before redirecting:

```go
inertia.Flash(r, "message", presenters.Flash{
    ID:           str.UUID(),
    Presentation: presenters.FlashToast,
    Tone:         presenters.ToneSuccess,
    Message:      "Your password has been updated.",
})
return web.RedirectRoute("settings.password.edit")
```

Use `presenters.FlashToast` for a global toast or `presenters.FlashAlert` for an inline alert in layouts that include [`FlashAlerts.vue`](resources/js/components/FlashAlerts.vue). The next Inertia page consumes the message automatically.

## Checks

Use a PostgreSQL test identity with `CREATEDB` and a `DATABASE_URL` that names a database on that server. The Go suite creates isolated test databases. Use a local or dedicated CI database server.

```sh
go test ./...
go run . frontend:generate --check
npm ci
npm run build
npm run types:check
npm run check
npx --no-install vp test run
npm run build:ssr
```

The client build generates Nuxt UI component declarations needed by the type and lint checks. The Go suite also verifies the two checked-in frontend contracts.

Appearance settings store color mode in the browser. The authenticated layout uses a header by default. To use the included sidebar instead, change the layout import in `resources/js/layouts/app/Index.vue` from `Header.vue` to `Sidebar.vue`.

## Production SSR and mail

- Set `APP_ENV=production`, `APP_DEBUG=false`, a stable `APP_KEY`, and `APP_URL` to the public, browser-reachable HTTPS origin. Behind a reverse proxy, forward the original host and scheme and configure `TRUSTED_PROXIES` for the proxy's addresses so the application can validate signed URLs.
- Share the key, `APP_URL`, database, cache, queue, and mail configuration between the Go server and worker. Run migrations before starting the release, and keep `go run . queue:work` (or the compiled application's `queue:work` command) running alongside the server.
- Enable `INERTIA_SSR=true` to opt in. In development, Vite serves `/__inertia_ssr`. For production, run `npm run build:ssr`, deploy `public/build` and `bootstrap/ssr` with the application, and run `npm run ssr` beside Go and the worker. The renderer defaults to `http://127.0.0.1:13714`; set `INERTIA_SSR_URL` if it runs elsewhere. Exclude `public/hot` from production artifacts and restart Go after building new production assets. With SSR disabled or the renderer unavailable, the browser renders the page from the same Inertia payload.
- For real delivery, set `MAIL_MAILER=resend` with `RESEND_API_KEY`, or use `MAIL_MAILER=ses` with AWS credentials and region. Set `MAIL_FROM_ADDRESS` to a verified sender, then send a verification and a password reset to a test inbox and follow both received links. Keep the log mailer local and redact verification URLs and password-reset paths or tokens from production request logs and traces.

In a staging environment, check the document response with SSR enabled: the page's visible markup should be inside `#app[data-server-rendered]`, and the document should have one `<title>`. Check public pages, the verification notice, Profile, and the verified dashboard. Then stop the renderer and reload; the initial mount should be empty, and navigation and forms should work once the client bundle loads.

## Code of Conduct

In order to ensure that the Laravel community is welcoming to all, please review and abide by the [Code of Conduct](https://laravel.com/docs/contributions#code-of-conduct).

## Security Vulnerabilities

If you discover a security vulnerability within Laravel, please send an e-mail to Taylor Otwell via [taylor@laravel.com](mailto:taylor@laravel.com). All security vulnerabilities will be promptly addressed.

## License

Laravel for Go is open-sourced software licensed under the [MIT license](https://opensource.org/licenses/MIT).
