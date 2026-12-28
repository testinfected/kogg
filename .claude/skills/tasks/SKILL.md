---
name: tasks
description: Show the tasks of the sub-step in progress, or of the step when it has no sub-steps, marked done, in progress or to do. Use when the person asks for the tasks, what is left of the step, or what comes next in it.
---

# Show the tasks of the current step

Show the person the tasks of the sub-step in progress, or of the step in
progress when it has no sub-steps, so they see what is done and what is
left. It is the last level of the `progress` skill, shown alone.

## Find the tasks

1. The spec in progress has `status: in-progress` in its `spec.md`. In
   its `tasks.md`, find the step in progress, and its sub-step in progress
   if it has sub-steps.
2. **Done tasks** come from the conversation: the acceptance test, each
   red and green, the refactorings, the pieces left to the person, the
   envtest, the wiring, the checks on Kind and the docs.
3. **Tasks left** come from the step's *Changes* and *Done when* lists,
   less what is done, in the order the work goes: tests and pure code,
   then the controller, the manager and the permissions, then the
   acceptance tests on Kind, the checks by hand, the docs, `just ci` and
   the commit.
4. Say which pieces are the person's, when they code parts of the step
   (`knowledge/conventions/test-driven-steps.md`).
5. In a new session with no such history, list the tasks left from
   `tasks.md` only, and say that the done ones can't be known.

## Show it

- Put the list **in a plain code block**, so a terminal that shows
  Markdown raw still shows it as written. Don't use strikethrough or
  Markdown task lists.
- Start with the sub-step's number, title and size.
- Mark each task `✔` when done, `▶` when in progress and `☐` when to do.
  Group done tasks on a few lines once there are many, and keep the task
  in progress and those left one per line.
- Keep each line under about 72 characters, wrapping the rest under the
  text of the line.

For example:

```text
▶ 1.3  Report an image that can't be pulled (L)
  ✔ Acceptance: 0007's image scenario switched on, fails as expected
  ✔ Inspect: a Deployment's message ends with the cause of its pods
  ✔ stateless.Status takes the pods
  ▶ Envtest: a pod whose status changes changes the message
  ☐ Piece 3 (yours): map a pod to its Application, for the watch
  ☐ Docs follow (plan, tasks, 0002); just ci; commit
```

After the list, say in one line what comes next. If the work was waiting
on a question, go back to it.
