---
paths:
  - 'services/**'
  - 'actions/**'
---

# Services and actions

## Keep services focused on cohesive responsibilities
Each service owns a focused business use case, a related lifecycle, or a cohesive query concern, not every operation for a resource. Build services in `services.New(env, app)` and retrieve them with `services.From(ctx)`. Read environment configuration and construct clients in `New`, then expose narrow methods.

Services must not read the request, session, or current user; call redirect, flash, or Inertia helpers; or return HTTP or validation errors. Take `context.Context` first, accept explicit typed inputs, and return Go errors wrapped with `fmt.Errorf("...: %w", err)`. Keep business invariants and atomic state checks in the service and let the caller translate failures.

Avoid generic base services, repositories, and managers without a concrete need. When a package would only pass calls through, use the model or a function in `actions/` instead.

## Put reusable domain operations in actions
Group plain functions by domain in `actions/<domain>.go`. Take `context.Context` first, accept explicit arguments, and return an error or a typed result. Actions are for multi-step domain work reused by handlers, jobs, or commands; they do not accept `*web.Request` and never redirect, flash, or render.

## Let the caller translate
Handlers validate and authorize input, call a model operation, action, or service, then translate the result into a response: `web.Fail`, `web.Invalid`, a typed flash envelope, and a redirect. Jobs and commands call the same functions without HTTP behavior.

Test services and actions directly with a context and explicit inputs; do not drive them through an HTTP request when their contract does not involve HTTP.
