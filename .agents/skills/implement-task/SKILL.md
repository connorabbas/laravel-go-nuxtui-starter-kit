---
name: implement-task
description: "Plan and implement one issue card, hotfix, or inbound request on a single focused branch. Use when the user hands over an issue card, ticket, bug report, or feature request to build (\"implement this card\", \"work this ticket\", \"let's build this\", \"start on this issue\"). Scopes the work to one branch/MR, agrees the branching strategy (single, stage, or stacked) with the user first, then writes the least code that satisfies the card."
---

# Implement Task

Take an issue card or inbound request and turn it into working code on one focused branch. The unit of work is **one issue card closed per branch/MR**. That keeps the change scoped, reviewable in one sitting, and small enough that the author can explain every line of it in the MR.

## Hard rules

- **The user owns the scope.** Suggest, recommend, flag - but never widen the task on your own. Anything you notice that is out of scope becomes a note or a follow-up card, not code on this branch.
- **Least code that satisfies the card.** No speculative abstraction, no "while I was in there" refactors, no extra config knobs, no defensive layers nobody asked for.
- **Plan before code.** Step 1 is always plan mode and an agreed definition of done.
- **Never invent a branching strategy silently.** Stage and stacked strategies change how the user manages GitLab cards, so they are a decision, not an implementation detail.

## 1. Get into plan mode

If the session is not already in plan mode, stop and ask the user to switch to it before doing anything else. Planning this task is the point; jumping to edits defeats it.

## 2. Read the request as given

The issue card, ticket text, chat message, or bug report the user passes in is the source of truth for scope. Read it literally. Note what it actually asks for, and note separately anything it merely implies.

## 3. Ground it in this codebase

Before proposing anything:

- Find the code the task touches. Name real files, routes, models, jobs, components - never guess at names.
- Read `.ai/rules/index.md`, then **every rule file whose globs cover the paths in scope** (only those - do not read the whole directory). Also `grep -rin '<keyword>' .ai/rules` for the concepts involved.
- Check for a skill that covers the domain and activate it (`laravel-best-practices`, `inertia-vue-development`, `scout-development`, `tailwindcss-development`, `laravel-permission-development`, `configuring-horizon`, `pulse-development`, `nuxt-ui`, and so on). Do this while planning, not after getting stuck.
- Use `search-docs` for the installed versions of the packages involved, and confirm versions with `composer show --direct` / `package.json` rather than assuming.
- Check the project root for a plan doc or epic this card belongs to, and reference it rather than restating it.

## 4. Ask when the card is thin

If the card lacks the context or a technical reference needed to know what "done" looks like, **ask the user** - do not fill the gap with your own design. Ask when:

- the acceptance criteria are ambiguous enough that two readings produce different code,
- there is no example, reference implementation, or existing pattern to follow for something new,
- the card implies schema, index, or contract changes whose rollout order matters,
- the card looks like it is really two or more cards.

Ask a small number of concrete questions with a recommended answer attached. Where the card is merely underspecified but a sensible default exists, state the assumption in the plan and move on.

## 5. Define success for this one branch

Write down, and get agreement on, what closes **this** card:

- the observable behavior that makes it done,
- what is explicitly out of scope and deferred,
- the tests that will prove it,
- any migration, seeder, env var, or index change the deploy needs.

If the card as written is too big for one reviewable MR, say so and propose the split. Splitting is the user's call.

## 6. Agree the branching strategy

Pick one and confirm it with the user before creating anything.

### Single branch (default)

One card, one branch off `master`, one MR. Use this unless the work genuinely does not fit. Every `patch/` and `hotfix/` branch is this.

### Stage branch

For a large feature several developers co-develop. `stage/<feature>` branches off `master` first; each developer's branch branches off the stage branch and merges back into it periodically. The final `stage/... -> master` MR closes all the relevant cards and gets a full review of everything already merged in.

Individual MRs into the stage branch do not close cards themselves - see the `mr-write-up` skill's rule for stage branches.

### Stacked branches

For work that depends on code still in another open MR. The child branch is cut directly from the parent branch, so it can build on the parent's unmerged code. That is all stacking means here:

- Check out the parent, update it, and create the child from it:

  ```shell
  git checkout feature/<parent>
  git pull
  git checkout -b feature/<child>
  git push -u origin feature/<child>
  ```

- Never create the child from a remote ref (`git checkout -b <child> origin/<parent>` or `git switch -c <child> origin/<parent>`). That sets the parent as the child's upstream, so a plain `git push` puts the child's commits on the parent's open MR, where they merge without review. If git ever reports "set up to track" anything other than the child's own name, stop and run `git branch --unset-upstream` before committing or pushing.
- The child never merges into the parent, and its MR never targets the parent. Every MR targets `master`.
- Merges go top down. The parent's MR merges to `master` first. Then bring the child up to date with `master` and take it out of draft for review. Repeat down the stack.
- Keep the child's MR as a draft while the parent is open, because its diff against `master` includes the parent's changes until the parent merges.

When proposing stacked branches, **check that the user has set up the matching card relationships in GitLab** (blocked by / blocks on the dependent issues). If not, ask them to add them before work starts, so the board reflects the real order.

## 7. Name the branch

Exactly one of these prefixes, plus a short kebab-case suffix that names the change:

- `stage/` - the shared integration branch for a multi-developer feature
- `feature/` - new functionality
- `patch/` - a fix, correction, or small adjustment to existing behavior
- `chore/` - a small change for routine maintenance or package updates
- `hotfix/` - something broken in production that needs to ship now

`feature/trending-searches`, `patch/blocked-term-cache`, `hotfix/checkout-tender-null`, `stage/digital-coupons`. Do not create the branch until the plan is approved.

A `hotfix/` branch still gets a plan, but a short one: reproduce the failure, name the smallest change that stops it, and confirm it introduces no security hole. Anything the fix reveals but does not need goes on a follow-up card, not the hotfix. Steps 5 and 6 collapse to a couple of sentences - it is always a single branch off `master`.

## 8. Implement

Once the user approves the plan:

- Follow the patterns already established in the affected directories and their `.ai/rules` files. Match structure, naming, and idiom from sibling files.
- Do not introduce a new pattern or style unless it genuinely improves legibility, quality, or long-term maintainability - and say so out loud when you do. Established industry and framework best practice wins over local precedent, but neither justifies over-engineering.
- Use `php artisan make:` for new files, `--no-interaction`, and existing Artisan commands over ad-hoc scripts.
- Keep new comments out unless the logic is genuinely non-obvious. Type-level PHPDoc is expected and is not a comment.
- Do not touch dependencies, add base directories, or write documentation files without asking.
- If the change touches database or Meilisearch schema, keep it expand-and-contract: additive now, backfill and switch reads next, drop the old shape in a later release.

Stop and check in if implementing reveals that the card was wrong, or that finishing it requires work outside the agreed scope.

## 9. Verify

- Write or update tests for the change, then run only the affected files: `php artisan test --compact --filter=<name>` or against the specific file. Do not run the full suite for isolated new functionality.
- `vendor/bin/pint --dirty --format agent` if any PHP changed.
- `npm run type-check` if any TypeScript or Vue changed.
- Report what passed and what did not, with the real output. Never claim green on a run you did not do.

## 10. Hand off

When the code is done, point the user at the next steps rather than doing them unasked: `stage-commits` to plan the commits (the user commits himself), `mr-write-up` for the MR description, `mr-review` for a pre-merge check, and `issue-card` for anything deliberately deferred out of this branch.

## Tone

Written for a professional engineer. Concise, specific, no filler. Regular dashes, never em dashes.
