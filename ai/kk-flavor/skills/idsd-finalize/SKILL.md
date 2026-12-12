---
name: idsd-finalize
description: Land an already qualified intent through a direct merge or a PR, and archive its records. Use for "finalize the intent" or an explicit final checkpoint. Waits for verified landing; the broader ship lifecycle belongs to idsd-ship.
argument-hint: "<NNN-slug>"
---

**Runs:** holds — landing

**Extends:** idsd-qualify — step 1, where no pass has stamped this tree or one had to be re-run
**Extends:** idsd-charter — step 1, to rewrite a promotion candidate as a charter constraint

The last stage of a ship: what its own records learned goes up into the project's, and the ship moves to `archive/`. You orchestrate under `~/.kk-flavor/standards/skill-protocol.md`, and step 3 is `~/.kk-flavor/standards/records.md` applied rather than restated — read it whole first.

**Every `.idsd/` path here hangs off the resolved idsd root** (`~/.kk-flavor/skills/idsd-qualify/SKILL.md` → **Report**).

**Finalizing is serial across the whole clone**, because it writes records every ship shares. Use `report.sh merge-slot` for record mutation and landing. Settle human decisions outside the slot; release it before a new question or a PR wait. Step 2 covers requalification while holding it.

**The tool enforces that on the project records, not on `git merge`.** A `report.sh record` write to a `project-*` record, `record merge` included, exits 4 while another worktree of this clone holds the slot, so the entries you merge upward cannot land beside another ship's. The merge itself is your own command and no slot reaches it — verify the target again before landing, as step 2 says.

## 1. Clear what can still refuse or ask

On resume, reconcile the recorded branch or PR with the target before rerunning preparation. Follow [pr.md](pr.md) for a pending PR. If a direct merge already landed, finish only the remaining archive work. Missing qualification evidence requires a fresh pass; a prepared archive alone never supplies it.

Read the caller's landing instruction: direct merge or open a PR and wait, with the target branch and authorized actions. Reuse the reactor's user-approved instruction without asking again. Resolve intent storage through `report.sh repo-mode`, which prints `committed` or `external`.

**The ICE's `## Follow-ups` are closed in `idsd-build`, before `idsd-qualify` stamps — not here.** **Resolving one here invalidates the stamp the gate below reads**, which then blocks on freshness and leaves the ship asking for an override on its own edit. One that surfaces only here is resolved and then sent back through `idsd-qualify`.

**Then `~/.kk-flavor/skills/idsd-qualify/scripts/report.sh gate <NNN-slug>`, and let a non-zero exit stop you.** It is the whole of what stands between this ship and a merge nothing qualified: it asks whether an untrimmed `idsd-qualify` stamped this tree, in this worktree, with the ICE at `status: approved` and no `- [ ]` open in either it or the report. **On first entry, no report means no pass ran: run `~/.kk-flavor/skills/idsd-qualify/SKILL.md`.** A freshness, stages or unapproved-intent block is the human's to override and you ask them here; an open `- [ ]` is nobody's.

**Re-run the build's gates**, resolved the way the build resolved them (`~/.kk-flavor/standards/building.md` → **Before the loop**) — no record carries the commands. The qualify pass and the follow-up work both edited this tree since the build ran them, and a fix that broke one is invisible until they run again.

**Prepare the record merge before taking the slot.** Apply step 3's rules to the ship and project records, resolve questions and cap decisions now, and retain the exact inputs with the settled operations in private scratch outside the reviewed repository. This pass answers `idsd-finalize` under `~/.kk-flavor/standards/model-policy.md`.

**Review promotion candidates before taking the slot.** Identify settled decisions that qualify as high-level project invariants, from both the ship and project logs. Use `~/.kk-flavor/skills/idsd-charter/SKILL.md` → **Phase 3 — Emit** to extract and rewrite the obligation for a nontechnical reader, preserving useful source details. Check its **Rules** before presenting the exact charter change, including any replaced or removed bullets. Obtain an explicit user approval or rejection for each proposed promotion before continuing; an unanswered proposal pauses finalize before taking the slot, even unattended. Rejection leaves the charter and source decision intact. Apply only the approved changes; remove a fully promoted source decision only after the accepted constraint is written. After any approved promotion, refresh the prepared record inputs and operations. Every accepted charter constraint change requires requalification of affected work before continuing, in committed and external modes alike; an unchanged git fingerprint does not preserve semantic qualification.

**Then check this intent's `links:`** by the rules `~/.kk-flavor/workers/idsd/audit.md` applies set-wide. A bad link stops you; fix or route it first. Whole-set consistency stays that worker's job.

**At the end of preparation, settle the landing action.** Apply `kk-edit` inline to the prepared commit message and, for the PR route, its title and body. Present the qualified diff, prepared record/archive changes, target branch and concrete commit, push and merge commands or PR draft. Without an authorized choice, ask the user whether to merge directly, open a PR and wait, or leave the prepared work. Obtain only missing authorization under `~/.kk-flavor/standards/git.md`; choosing a route waives no quality gate. A PR instruction authorizes opening and waiting, not merging it or sending review notifications. Carry any explicit gate override forward with its scope.

Before retiring the report, preserve the report, stage evidence and active intent records in private scratch outside the repository. Retain the qualified tree, target base, final diff and any PR URL in the task's resume record. The archive on a feature branch is prepared work; only the target branch proves landing.

## 2. Take the slot

`report.sh merge-slot take <NNN-slug>`. **Exit 4 means another ship holds it**, and the refusal names the holder's intent and worktree — wait for it. `--force` is for a holder you have established is gone, never for one you are impatient with: it breaks into a merge that may be half-written.

**Refresh the target and rerun `report.sh gate <NNN-slug>` before the record/archive mutation.** Integrate target changes and requalify affected work. Hold the slot through that pass and the authorized landing attempt; release it if the pass needs a human decision. The local slot cannot freeze remote merges: verify the target again before landing and honor required repository checks and reviews. A failed gate stops the attempt.

**Establishing that a holder is gone is not yours alone: ask your coordinator, or the human — whoever can see the live sessions.** Never infer it from the worktree's name or from a process list. **Release only a slot this run acquired.** A session that dies while holding it leaves one nobody else frees without checking the holder.

**Revalidate the record inputs after acquiring the slot**, before any record mutation. If they changed, release the slot and settle the new merge outside it. Revalidate on every acquisition; retain completed record operations so a retry never bumps, appends or merges them twice.

## 3. Merge the three records upward

`decisions`, `playbook` and `language`, each of the ship's own entries against the project's. Step 1 settles these rules; after step 2 revalidates their inputs, apply only those settled operations at step 4's mode-specific boundary. Write through `report.sh record`. Text you write to a `project-*` record yourself links relative to `.idsd/for-agents/`.

- **It restates one already there** → `record bump` the project's entry. **That bump is the point of the whole split**: two ships independently needing one thing becomes a count, which `~/.kk-flavor/standards/records.md` → **Promotion is the exit upward** reads as a rule nobody has written down yet.
- **It says something new** → `record --intent <NNN-slug> merge local-<record> "<text>"`, with text that appears in exactly one of the ship's entries. It appends the entry to the project record and rebases its relative links to that record's folder, which a retyped `record append` does not.
- **It contradicts one** — and that is never a write. Finalize has no authority to choose between a project truth and a ship's, so it goes to the human before taking the slot. The ship's entry stays unmerged until they settle it.
- **The project record is full** → `~/.kk-flavor/standards/records.md` → **Reaching the cap**, whose four moves you work in its order. Judge the cap here, because this is the one place the whole batch is visible. An `admit` retypes the entry, so a promotion candidate it lands takes `record classify project-decisions "<text>" candidate` after it.

**Language needs the distinction spelled out, because a term is not a command.** The same term in the same sense is a duplicate and bumps. The same term carrying a different meaning, or two terms for one thing, is a **contradiction** — the check the audit worker runs set-wide, firing here per ship and on two candidates rather than on the whole set.

**Charter promotions are settled in step 1 through `idsd-charter`.** `record merge` keeps each decision's candidate classification. Resolve a classification disagreement with the other record questions before taking the slot.

## 4. Archive at the landing boundary

In **committed** mode, apply step 3 and archive on the feature branch before its final commit, so the archive, project records and roadmap land with the implementation. In **external** mode, defer step 3 and archiving until the implementation's merge into the target is verified. Keep the active intent and report while it waits; include no `.idsd/` files in the commit or PR.

To archive, set `status: built`, then run `report.sh finalize <NNN-slug>`. It deletes the report and stage markers and moves the intent with its three records to `.idsd/archive/NNN-<slug>/`. **Commit from the index** — a `git commit` naming paths leaves the archived records behind. Regenerate `.idsd/roadmap.md` if present, using `idsd-intent`'s format. Review the resulting record/archive delta against step 1's settled operations before committing.

**Direct merge:** commit the prepared change set under the settled authorization, then merge the branch into the agreed target. Perform any authorized target push and verify the resulting target ref. A feature-branch commit alone is not completion. In external mode, apply step 3 and archive now, under the slot. Release the slot after verifying both landing and archiving.

**PR:** follow [pr.md](pr.md), the whole delta for opening, waiting and resuming this route.


## Close without delivery

Use this route only when the owner explicitly declines the named open intent. Check that the ICE is active, the target commit has no completed outcome for its number, and the proposed diff contains only this closure and its generated map. An intent approved for delivery does not grant consent to decline it.

When `report.sh workflow-mode` returns `terminal-v1`, record the owner's reason in the ICE, set its status to `declined`, then run `report.sh close-declined <NNN-slug>` in the intent's own checkout. This moves the ICE and stages its terminal state. Regenerate the map, check the exact staged diff and layout, and hand the closure to the reactor for its publication check. After landing, `report.sh landed-state <target-commit> <NNN-slug>` must return `declined`.

For legacy workflow, keep the project's authorized documentary decline route. The build finalizer would record delivery, so it does not serve this outcome.
