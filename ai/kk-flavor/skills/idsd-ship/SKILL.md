---
name: idsd-ship
description: "Coordinate an ICE intent through build, qualification and authorized landing. Use for \"ship it\", \"merge this\", or \"continue the ship\". For one checkpoint use idsd-build, idsd-qualify or idsd-finalize; several intents at once belong to idsd-reactor."
argument-hint: "<arg> | done [<intent>] | qualify | continue [<intent>] | promote | discard [<intent>]"
---

**Runs:** holds — converses

**Extends:** idsd-build — the Build step, in its pipeline mode
**Extends:** idsd-intent — the Build step, to author an intent no file matches
**Extends:** idsd-qualify — the Qualify step, over the build's changes
**Extends:** idsd-finalize — `done` on a clean gate, and `continue` resuming a pending landing

**Check session ownership before renaming, opening a report or changing the tree.** If this is a reactor session, follow `~/.kk-flavor/skills/idsd-reactor/SKILL.md` → **Session role** and prepare or resume the owning task instead of entering this lifecycle here.

The session that owns this intent coordinates its lifecycle under `~/.kk-flavor/standards/skill-protocol.md`. Load each of those contracts when its step is reached, and no earlier. **This session is therefore priced at the dearest of them, not at its own coordination** (`~/.kk-flavor/standards/model-policy.md` → **Cost is a design constraint**) — that is what `**Runs:** holds — converses` above declares. Load lifecycle/report guidance when its operation is needed, not every sub-skill at startup. Reuse unchanged contracts and settled gap answers. A genuine new gap still reaches the human.

Once the intent is resolved, rename this session to `[<repo abbrev>] IDSD ship <NNN>` through the client's session-title control. Use the intent's number and the naming rule in `~/.kk-flavor/skills/kk-handoff/handoff-prompt.md`. If renaming is unavailable, give the human the intended title.

## Subcommands

| Command | What it does |
|---|---|
| `idsd-ship <arg>` | Build + qualify + gate message; continue to `done` when already authorized. `<arg>` is an existing intent slug, or a **ticket / new-feature ref**. |
| `idsd-ship done [<intent>]` | Land through a direct merge or PR, gated on review freshness and the stage record. **Names the intent whenever more than one ship is open** — `report.sh gate` refuses to guess between them. |
| `idsd-ship qualify` | `idsd-qualify` over the working tree; trim only on an explicit caller request for turnaround. No build or merge. |
| `idsd-ship continue` | Run the next step for wherever the change set stands. |
| `idsd-ship promote` | Move an external `.idsd/` into the repo, so it travels in the history. |
| `idsd-ship discard <intent>` | Tear down a ship's records, and the external `.idsd/` when nothing else is left. |

With no `<arg>` and no subcommand, list the not-yet-built intents and ask which. Where more than one has every `depends-on` already shipped, offer `idsd-reactor` instead.

## Report & .idsd lifecycle

The report contract — the **committed vs external** repo modes included — plus `~/.kk-flavor/skills/idsd-qualify/scripts/report.sh` belong to `~/.kk-flavor/skills/idsd-qualify/SKILL.md` → **Report**. Every `.idsd/` path here hangs off the resolved idsd root, which `report.sh root` prints. Read it before you conclude a repo has no intent set. Ship adds **promote** and its counterpart **discard**.

**Both run on an explicit human request and nowhere else.** Neither is a step in a lifecycle, so no phase below reaches one. **An external `.idsd/` is never offered for deletion** — it is where that project is kept, not scratch a ship cleans up after itself.

**Discard** — `report.sh discard <intent>` removes that ship's intent, records, report and stage markers, and takes the whole `.idsd/` only when nothing else remains in it. It refuses in committed mode, where `.idsd/` is the repo's own, and it refuses with no intent named, listing the open ones.

**Promote** — `report.sh promote` moves `.idsd/` into the tree and stages it. The human commits. A standalone qualify with no intents has nothing to promote — say so rather than promoting an empty `.idsd/`. Promotion makes the repo committed, so add the project-instruction pointer at `.idsd/` per `~/.kk-flavor/skills/idsd-build/SKILL.md` → **Phase 2 — Assemble Context (progressive)**.

## Build, then qualify

1. **`report.sh check-ignore`, then open the report the moment you hold the `NNN-<slug>`.** `report.sh init "<intent>"` on the first pass over this change set, per `~/.kk-flavor/skills/idsd-qualify/SKILL.md` → **Running a pass**. The slug names the report *file*, so one opened under a ticket ref keeps that name whatever its frontmatter later says. Either way it precedes Build, so Build's decisions have a home the moment they surface.
   - **The report belongs in the worktree Build works in.** If `idsd-build` places itself in a new one, run `check-ignore`/`init` from there, or place Build in this one. A report at the original root fingerprints a tree holding none of the build's changes.
2. **Build** — **author the intent first if it's missing.** If no intent file matches `<arg>` — not in `.idsd/intents/` or the archive — run `~/.kk-flavor/skills/idsd-intent/SKILL.md` to author one. Seed it from the ticket when `<arg>` is a ticket ref and a connector is available, else from `<arg>` as the feature description. **That `NNN-<slug>` is step 1's trigger — open the report now.** Then run `~/.kk-flavor/skills/idsd-build/SKILL.md` for that intent in its **Pipeline mode**. It owns human decisions and dispatches only bounded workers whose isolation earns its cost. Before recording anything in the report, confirm idsd-build routed its follow-ups and proposals as its own rules require. An unrouted follow-up is a build defect, not something the report absorbs.
   - Record as **Decide** items, each pointing to the durable home idsd-build already wrote: deferrals to confirm, constraints that need human judgment, and any choice Build settled that the human may still overturn — a **fork** whose default is what Build did. **What Build's conformance gate hands back is one of these** — it fixed and re-ran what was undelivered, so what reaches you is work beyond the ask, and contradictions. An ambiguity resolved with no open decision is not recorded.
3. **Qualify** — invoke `idsd-qualify` over the build's changes, as the pass the merge waits on. Blocking findings still reach the human live, in this thread.
4. **Present the gate message** — without prior landing authorization, this is where `ship <arg>` ends. It is the closing status line of `~/.kk-flavor/skills/idsd-qualify/SKILL.md` → **After the pass**, plus the two things only ship owns: every open `- [ ]` for the human to clear, and the next act — review the diff and the report, then run `idsd-ship done`. With an authorized instruction to finish the lifecycle, carry its landing process and target into `done` immediately. Otherwise wait for the user. `done` owns landing.

## `continue` — resume from current state

First reconcile any pending landing through `idsd-finalize`, using the task's resume evidence and the branch or PR state. A branch-local archive or a missing report does not prove landing. While landing is pending, return its waiting state; after it completes, finish `done`'s audit step. Otherwise read where the change set stands with `report.sh state <intent>` (never hand-parse the report); it prints one token. With several ships open, take the intent from `<arg>`; `report.sh list` names them with their states:

| Token | `continue` does |
|---|---|
| `no-report` | Nothing in progress for that intent. With an `<intent>` arg, start `ship <intent>`; otherwise list the not-yet-built intents and recommend one. |
| `resume` | Run the full `ship <intent>` flow for the report's intent — build idempotently resumes to green, then the qualify stamps. An intent short of `status: approved` routes here too: build's Phase 1 is what closes it. |
| `re-qualify` | Run `qualify` as the pass the merge waits on; carry-forward keeps the open items. |
| `decide` | Present the gate message; its open items are what the human clears before `done`. |
| `finalize` | The stamp is a **trimmed** pass, which no merge accepts — re-run `qualify` untrimmed, as the pass the merge waits on. Not a route to `done`. |
| `ready` | Present the gate message — nothing is open, so the diff and the report are the whole of it. |
| `done` | Say the intent is built and archived; recommend the next unbuilt one. |
| `declined` | Say the intent was closed without delivery. Do not start a build for it. |

`continue` only dispatches; it never relaxes a gate. A non-zero exit prints no token — say the state could not be read and stop, rather than guessing one. The one exception is the several-reports refusal, which names them: ask which.

## `done` — land

Resume a pending landing through `idsd-finalize` before requiring a report; committed-mode PR preparation may already have retired it. When that resume completes, proceed to step 3. On first entry, read the intent from the report's frontmatter; refuse a missing report or one from standalone qualify.

1. **Gate.** Run `report.sh gate <intent>`; the human clears an open `- [ ]` first, by resolving it or routing it out of the report — a backlog, an `idsd-charter` or project-instruction proposal. **Routing it into the ICE `## Follow-ups` clears nothing**: the gate reads both, so the item stays open, and the edit lands after the stamp and adds a freshness block on top of it. Beyond the gate: the review is stale if the target branch advanced past this branch's base since `reviewed-tree` was stamped. Integrate the target and re-run `qualify` as the pass the merge waits on (which re-stamps) before landing.
2. On a clean gate — or an overridable block the human waived, with no open `- [ ]` — invoke `~/.kk-flavor/skills/idsd-finalize/SKILL.md`, carrying the landing process, target, authorization and any scoped gate override. It owns the final choice when none was supplied, the mode-specific archive timing and verified landing. A waiting PR leaves `done` unfinished; resume it before the audit offer or a reactor completion message. Its `report.sh finalize` retires the report.
3. **Offer an audit** — in either repo mode, when `~/.kk-flavor/skills/idsd-ship/scripts/cadence.sh audit due` says one is due; its usage line carries the exit codes. On exit 2 offer anyway and say the cadence could not be read. Dispatch `~/.kk-flavor/workers/idsd/audit.md` on a yes. Then `cadence.sh audit asked` once the answer is settled — on no immediately, on yes only after that worker returns.
