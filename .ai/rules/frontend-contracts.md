---
paths:
  - 'presenters/**'
  - 'internal/frontendcontracts/**'
  - 'commands/frontend_generate.go'
  - 'resources/js/types/**'
  - 'resources/js/utils/route.ts'
---

# Frontend contracts and generation

## Presenters define the frontend contract
Keep frontend-facing Go structs in `presenters/`. They are the source of truth for page props and the generated TypeScript types.

- Use `inertia.RenderPage` for typed local props so the JSON tags define both the runtime payload and TypeScript declarations. Keep component names in the presenter's `Component` method, or in the handler's `inertia.Render` call for pages with only shared props.
- Use camelCase JSON names and encode only the fields the page needs.
- Always-present nullable values use a pointer without `omitempty` so the page receives `null`. Use `omitempty` only when omission is intentional, and remember it also drops `false` and `0`.
- Send IDs that may exceed JavaScript's safe integer range as decimal strings. Keep timestamps as RFC 3339 strings when a page needs them.
- Map models to summaries instead of rendering them directly when the shape is a stable contract. Shared auth props expose `user` as `*UserSummary` (`json:"user"`), which contains only string `id` and `name`. Guests receive a null `user`; credentials, tokens, and unused private fields never leave the server.
- Do not add pagination wrappers or speculative fields until a page consumes them.

## Generate the TypeScript outputs
`go run . frontend:generate` (or `laravel frontend:generate`) writes:

- `resources/js/types/generated.d.ts`
- `resources/js/utils/route.ts`

The command is a Laravel console command registered in `commands.All`. It reads the live registered routes through the route reader exposed by `services.New`, writes deterministically, and implements `Name`, `Description`, `Flags`, and `Run` like the framework's console commands. In `internal/frontendcontracts`, `presenter_types.go` renders TypeScript declarations, `routes.go` combines live route metadata with the embedded `route.ts.stub` helper, and `generate.go` coordinates writing or checking both outputs. The renderers can be tested without a console; do not spawn a subprocess or boot a second application.

`go run . frontend:generate --check` reports either stale file, exits nonzero, and never writes. `go test ./...` checks the checked-in outputs. `npm run dev` and `npm run dev:server` regenerate on startup and on watched Go changes and `route.ts.stub` changes via Air, before reloading the server. Commit both outputs and never edit them by hand.

Generation covers named application web and Inertia routes only. Exclude unnamed routes, framework-only routes, API routes, wildcard catchalls, route domains, and model-bound signatures that cannot be expressed as strings. A named frontend route that cannot be represented is an error, not a silently skipped route.

## Route helper semantics
`resources/js/utils/route.ts` is fully generated and contains both the route helper and table. Edit `internal/frontendcontracts/route.ts.stub` to change the helper, then regenerate; do not edit the generated module. `route()` returns a relative URL. Each entry includes its registered HTTP methods, including the framework's implicit `HEAD` for `GET`. An empty method list means the route matches any method. The caller chooses the method for form submissions.

- Enforce required `{param}` and optional trailing `{param?}` parameters in the generated types, with no gaps.
- Encode each path segment separately and reject empty required values and dot segments.
- Accept query values separately from path parameters and serialize them with `URLSearchParams`, including repeated values.
- Exclude absolute URLs, signed URLs, mailed URLs, model arguments, and domains; those URLs stay server-generated.
- TypeScript must reject unknown route names and missing required parameters.

## Type the frontend contract
Augment `InertiaConfig.sharedPageProps` and the flash envelope in `resources/js/types/global.d.ts`, and import generated page types into each page's `defineProps`. `global.d.ts` is for framework augmentation only; hand-written domain types belong in `resources/js/types/<domain>.d.ts` or beside the page when local. Never duplicate a presenter shape by hand.
