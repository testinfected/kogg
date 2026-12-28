---
type: Process
title: Sizes of features and steps
description: "A feature has a ship size, dinghy, sloop, cog, frigate or galleon, given when its spec is drafted and checked at step 0; a step has a letter size, XS to XL; a galleon is split into two specs and an XL step into sub-steps."
tags: [conventions, planning, steps, features]
generated: { by: agent/mcp, at: "2026-12-28T02:23:53Z" }
status: stable
---

Features and steps have sizes, so a person sees at a glance how big a
feature is, how its work is spread, and what needs splitting. The two use
different scales, so they can't be mixed up: a feature is a ship, a step a
letter, as in "an M step of a cog".

## Features: ship sizes

Each spec has a size, in the field `size` of its frontmatter and in the
column `Size` of its milestone's table of specs:

| Ship | What it means | Steps, roughly | Points | Anchors among done features |
| --- | --- | --- | --- | --- |
| Dinghy | A small addition to a feature that exists | 2 to 3 | under 8 | none yet |
| Sloop | Builds on what exists, with little that is new | 4 to 5 | 8 to 15 | 0003, application lifecycle (12) |
| Cog | The usual feature: several stories through every layer | 5 to 6 | 16 to 24 | 0004, component settings (19); 0002, application status (21) |
| Frigate | A new kind of resource or concept, with unknowns | 6 to 8 | 25 to 40 | 0001, application components (26) |
| Galleon | Too big for one spec | more than 8 | over 40 | none: it is split |

The points are the sizes of the feature's steps, summed with the weights
XS 1, S 2, M 3, L 5 and XL 8. They check the ship; readers see the ship.

- **The ship is given when the spec is drafted,** a rough judgement made by
  comparing the feature with the anchors.
- **It is checked at step 0** against the points of the steps. When they
  fall in another band, the ship changes, and the commit says so when
  asking for review.
- **A galleon is split into two specs** before its plan is written.

## Steps: letter sizes

Each step of a `tasks.md` has a size, in the column `Size` of its table of
steps.

| Size | What it means | Typical change | Anchors among done steps |
| --- | --- | --- | --- |
| XS | A small change on a known path, a few tests, no new acceptance step | under about 100 lines | 0003 step 2, stop exposing a component whose ports are removed; closing specs 0001 to 0003 |
| S | One behaviour through known layers, with at most one new acceptance step or schema rule | about 100 to 200 lines | 0004 step 1, run a command; 0002 step 3, the details of components |
| M | Several rules or causes, or a new piece of the harness or the controller | about 200 to 500 lines | 0004 step 2, values from Secrets and ConfigMaps; 0003 step 4, report a removal that fails |
| L | A new kind of resource, watch or permission, or a concept that goes through every layer, with unknowns | about 500 to 1000 lines | 0002 step 4, the latest change while it rolls out; 0004 step 5, CPU and memory |
| XL | More than that | over 1000 lines | 0001 step 1, the first walking skeleton, done in three commits |

Lines count what a person writes and reviews, without generated files.
They are a guide: the scope and the unknowns decide the size.

- **Sizes are given with the steps,** in step 0, from the plan and the
  anchors above.
- **An XL step is split into sub-steps** before it starts, at the latest
  when the person chooses how to do it. Each sub-step gets a size, and none
  is XL. A sub-step is a vertical slice too, and may be its own commit
  ([ADR-0002](../decisions/0002-spec-driven-development-workflow.md)).
- **A size that proves wrong is corrected** in the commit of the step, which
  says so when asking for review: that is how the scale stays calibrated.
- **Step 0 and the closing step are sized too,** like any other.

The steps and the ships of specs 0001 to 0004 were sized afterwards, from
their commits.
