---
name: backlog
description: Show the features of the milestone in progress, the ones that come next and the ones already done, with their size, status and dependencies. Use when the person asks for the backlog, the next features, or what the milestone holds.
---

# Show the backlog

Show the person the features of a milestone, so they see what comes next
and what is done. A feature is a spec (ADR-0002); its size is a ship
(`knowledge/conventions/sizes.md`).

## Find the milestone

1. The milestone in progress has `status: in-progress` in its file under
   `specs/milestones/` and in `specs/roadmap.md`. If the person names a
   milestone, show that one instead.
2. Read its table of specs, in the order they are built, which isn't the
   order of their numbers: each spec's name, value delivered, dependencies,
   size and status.
3. For the spec in progress, read the table of steps of its `tasks.md`, to
   say how far it is.
4. For a done spec, find its release: the first tag, in the order of
   `git tag --sort=creatordate`, at which its `spec.md` says
   `status: done`, read with `git show <tag>:specs/<spec>/spec.md`. Don't
   use the last commit that touched its folder: a later edit, such as a
   size or a link, comes after the release and is in no tag. Show none if
   no tag has it done yet.
5. For a spec not done, find its planned release, when the milestone plans
   one: its `target:` in the frontmatter, and its section *Release points*,
   such as an alpha after each spec, numbered in the order of the table
   after the last tag. Show none when the milestone plans none.

## Build the list

- **Next,** first: the spec in progress, then the specs to write, in the
  order of the table. Give each its size, what it depends on, its planned
  release followed by `(planned)`, and the value it delivers, in a few
  words.
- **Done,** after: the specs done, in the order of the table, with their
  size and release.
- **Totals,** at the end: the number of specs done over all, and the points
  of the ships, done over all, taking the middle of each ship's range
  (dinghy 4, sloop 12, cog 20, frigate 32).

## Show it

- Put the list **in a plain code block**, so a terminal that shows
  Markdown raw still shows it as written. Don't use strikethrough or
  Markdown task lists.
- Mark each line `✔` when done, `▶` when in progress and `☐` when to write
  or planned.
- Keep each line under about 72 characters, wrapping the rest under the
  text of the line.
- Start with the milestone's name and goal, in one line.

For example:

```text
M2 — Real applications: a real application, as in production

Next
▶ 0007  Startup failures (cog), step 1 of 6, needs 0002, 0004
        v0.2.0-alpha.2 (planned)
        why a component doesn't start, without reading its pods
☐ 0005  Stateful components (frigate), needs 0003, 0004
        v0.2.0-alpha.3 (planned)
        a component that stores data
☐ 0006  Task components (cog), needs 0003, 0004
        v0.2.0-alpha.4 (planned)
        a task run once, and whether it succeeded

Done
✔ 0004  Component settings (cog), v0.2.0-alpha.1

1 of 4 specs done, 20 of 92 points
```

After the list, say in one line what comes next. If the work was waiting
on a question, go back to it.
