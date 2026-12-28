---
name: roadmap
description: Show the milestones of Kogg, the ones that come next and the ones already done, with their goal, status and how far each is. Use when the person asks for the roadmap, the milestones, or what comes after the milestone in progress.
---

# Show the roadmap

Show the person the milestones of Kogg, so they see what comes next and
what is done. A milestone groups several specs (ADR-0002).

## Find the milestones

1. Read the table of `specs/roadmap.md`, in delivery order: each
   milestone's name, goal, status and target, and the notes under the
   table on their order.
2. For a milestone that has a file under `specs/milestones/`, read its
   table of specs, to count its specs done over all and the spec in
   progress. A milestone still `to write` has no specs yet.
3. For a done milestone, find its release: the release of its last spec,
   found as the `backlog` skill does, the first tag at which that spec's
   `spec.md` says `status: done`. Don't read the milestone's own status at
   each tag: a milestone is closed after its release, so its file says
   `done` only from the next tag on.
4. For a milestone not done, find its planned releases, when it plans
   some: its target in the roadmap and in its file's `target:`, and its
   section *Release points*, such as an alpha after each spec. A milestone
   still `to write` has none, unless the roadmap gives it a target.

## Build the list

- **Next,** first: the milestone in progress, then those planned or to
  write, in delivery order. Give each its goal in a few words, its planned
  releases followed by `(planned)`, the first and last when there are
  several, and for the one in progress its specs done over all and the
  spec in progress.
- **Done,** after: the milestones done, with their number of specs and
  release.
- **Why the order,** when the roadmap explains it, in one line under the
  milestone it concerns.

## Show it

- Put the list **in a plain code block**, so a terminal that shows
  Markdown raw still shows it as written. Don't use strikethrough or
  Markdown task lists.
- Mark each line `✔` when done, `▶` when in progress and `☐` when planned
  or to write.
- Keep each line under about 72 characters, wrapping the rest under the
  text of the line.

For example:

```text
Roadmap of Kogg

Next
▶ M2  Real applications, 1 of 4 specs done, 0007 in progress
      v0.2.0-alpha.2 to v0.2.0-alpha.4 (planned)
      services as in production, stored data, one-off tasks
☐ M3  Component definitions, to write
      component types written in CUE by a platform developer
☐ M4  Existing software, to write
      manifests and Helm charts in an Application; after M3, which
      it finishes

Done
✔ M1  First application, 3 specs, v0.1.0-alpha.1
```

After the list, say in one line what comes next. If the work was waiting
on a question, go back to it.
