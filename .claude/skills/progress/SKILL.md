---
name: progress
description: Show where the spec in progress stands, as a checklist of its steps, the sub-steps of the current step and the tasks of the current sub-step, marked done, in progress or to do. Use when the person asks for progress, or where the work stands.
---

# Show progress

Show the person where the spec in progress stands, so they can keep track
of a step done one test at a time
(`knowledge/conventions/test-driven-steps.md`).

## Find the spec

1. The spec in progress has `status: in-progress` in its `spec.md`, and
   the same status in its milestone's table under `specs/milestones/`. If
   the person names a spec, show that one instead.
2. Read its `tasks.md`: the table of steps, with their sizes and statuses,
   and the section of the step in progress, with its sub-steps.
3. Find the commits of the done sub-steps with `git log --oneline`, and
   whether each is pushed with `git status` or `git log @{u}..`.

## Build the list

- **Every step** of the table, with its number, title and size.
- **The sub-steps of the step in progress,** with their size, and for a
  done one its short commit hash and whether it is pushed.
- **The tasks of the sub-step in progress,** or of the step when it has no
  sub-steps. Take them from the conversation: the acceptance test, each red
  and green, the refactorings, the pieces left to the person (say which
  are theirs), the envtest, the wiring, the checks on Kind, the docs, `just
  ci` and the commit. What is still to do comes from the step's *Changes*
  and *Done when* lists. In a new session with no such history, show the
  steps and sub-steps only, and say so.

## Show it

- Put the list **in a plain code block**, so a terminal that shows
  Markdown raw still shows it as written. Don't use strikethrough or
  Markdown task lists.
- Mark each line `✔` when done, `▶` when in progress and `☐` when to do,
  and indent sub-steps and tasks under their parent.
- Keep each line under about 72 characters, wrapping the rest under the
  text of the line.
- Start with the spec's number, title and ship size.

For example:

```text
Spec 0007, startup failures (a cog, 22 points)

✔ Step 0  Task breakdown (XS)
▶ Step 1  Walking skeleton: an image that can't be pulled (XL)
  ✔ 1.1  Inspect Deployments and Services (S), f1173a8, pushed
  ▶ 1.3  Report an image that can't be pulled (L)
    ✔ Unit tests: three image reasons; no cause when pods are fine
    ▶ stateless.Status takes the pods (red written, green next)
    ☐ Piece 2 (yours): cache only pods labelled kogg.io/component
☐ Step 2  A missing Secret, ConfigMap or key (S)
```

After the list, say in one or two lines what comes next, then go back to
the question the work was waiting on, if there was one.
