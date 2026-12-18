---
paths:
  - 'handlers/**'
  - 'actions/**'
  - 'services/**'
  - 'models/**'
---

# Application

## Keep typed boundaries between layers
Handlers read request input into structs with `r.Validate[...]` or `r.Query[...]`, and actions and services take explicit typed arguments. Handlers map typed presenters to `inertia.Props` at the response boundary. Do not hand loosely shaped maps, `*web.Request`, or decoded JSON below the handler. `inertia.Props`, validation rule maps, and configuration maps are framework boundaries and may stay as maps.

## Let handlers read and write models directly
Resource handlers may query and persist models directly when the operation is a single read or write: `model.FromRoute`, `model.Query`, `model.Create`, `model.Save`, `model.Delete`. Extract a plain function in `actions/` when a multi-step domain operation is reused or makes the handler hard to read, and put shared collaborators in `services/`.

Keep a model's abilities, model-specific enums, and small domain methods in its file under `models/`. Mark secrets and internal fields with `json:"-"`; anything that reaches `inertia.Props` is public to the browser.

## Keep dependencies explicit
Handlers receive `*web.Request`; everything below the transport edge receives `context.Context` and the values it needs as arguments. Do not reach for package-level mutable state, lazily initialized clients, or environment variables inside handlers, actions, or models. Read configuration and build clients in `services.New` or `bootstrap/app.go` and pass them in.

Prefer concrete types and direct control flow over repositories, managers, or interfaces with a single implementation. Name predicates with `Is`, `Has`, `Can`, or `Should`, and read the current time with `date.Now(ctx)` so tests can travel.
