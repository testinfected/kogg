---
type: Process
title: Step sizes
description: "Each step of tasks.md has a size, XS, S, M, L or XL, given when the steps are written and corrected when a step proves otherwise; an XL step is split into sized sub-steps before it starts."
tags: [conventions, planning, steps]
generated: { by: agent/mcp, at: "2026-12-28T01:39:50Z" }
status: stable
---

Each step of a `tasks.md` has a size, in the column `Size` of its table of
steps, so a person sees at a glance how the work is spread, and which steps
need splitting.

## The scale

| Size | What it means | Typical change | Anchors among done steps |
| --- | --- | --- | --- |
| XS | A small change on a known path, a few tests, no new acceptance step | under about 100 lines | 0003 step 2, stop exposing a component whose ports are removed; closing specs 0001 to 0003 |
| S | One behaviour through known layers, with at most one new acceptance step or schema rule | about 100 to 200 lines | 0004 step 1, run a command; 0002 step 3, the details of components |
| M | Several rules or causes, or a new piece of the harness or the controller | about 200 to 500 lines | 0004 step 2, values from Secrets and ConfigMaps; 0003 step 4, report a removal that fails |
| L | A new kind of resource, watch or permission, or a concept that goes through every layer, with unknowns | about 500 to 1000 lines | 0002 step 4, the latest change while it rolls out; 0004 step 5, CPU and memory |
| XL | More than that | over 1000 lines | 0001 step 1, the first walking skeleton, done in three commits |

Lines count what a person writes and reviews, without generated files.
They are a guide: the scope and the unknowns decide the size.

## Rules

- **Sizes are given with the steps,** in step 0, from the plan and the
  anchors above.
- **An XL step is split into sub-steps** before it starts, at the latest
  when the person chooses how to do it. Each sub-step gets a size, and none
  is XL. A sub-step is a vertical slice too, and may be its own commit
  ([ADR-0002](../decisions/0002-spec-driven-development-workflow.md)).
- **A size that proves wrong is corrected** in the commit of the step, which
  says so when asking for review: that is how the scale stays calibrated.
- **Step 0 and the closing step are sized too,** like any other.

The steps of specs 0001 to 0004 were sized afterwards, from their commits.
