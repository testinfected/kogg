---
type: Process
title: "A step of tasks.md, one test at a time"
description: "How to implement a step of tasks.md: the agent asks at the start of each step whether to do the whole step then one review, one test at a time, or one test at a time with parts for the person to code, with a stop after the acceptance test and after each red test, green edits top-down, and refactorings proposed then made as a separate step."
tags: [conventions, workflow, specs, tasks, tests]
generated: { by: agent/mcp, at: "2026-12-27T20:42:22Z" }
status: draft
---

## When it applies

In the implementation phase of a spec
([ADR-0002](../decisions/0002-spec-driven-development-workflow.md)), the
agent asks the person, at the start of each step of `tasks.md`, how to do
the step:

- **a) The whole step, then one review.** The default, and the answer when
  the person gives none. Good for mechanical steps: CI, wiring, renames,
  configuration.
- **b) One test at a time.** The person reviews and steers after each test.
  Good for domain logic, where an early correction saves rework. It costs
  more turns and more of the person's time.
- **c) One test at a time, with parts for the person to code.** The same as
  b, except that the agent leaves some pieces to the person
  ([below](#parts-for-the-person-to-code)). Good for knowing the code from
  the inside. The agent can also ask at the start of a sub-step.

The answer applies to that step only. The person can change the mode during
the step. Either way, the step ends in one commit and one review.

## One test at a time

1. **Acceptance test.** Enable the step's scenarios in its fixture (remove
   their `@wip` tag), run `just acceptance`, and show how they fail, with
   the failed assertion as Godog prints it. Wire what they need, such as
   new step definitions or a new table in the acceptance harness, and run
   them again. Stop.
2. **Red.** Write one unit or envtest test, run it, and show its failed
   assertion as the test runner prints it, with a line on what it means. A
   summary alone hides what the test checks. Stop, so the person can read
   the test.
3. **Green.** Make the test pass. Make the production edits top-down, in
   the order the test calls the code: first the function the test calls,
   then the functions it calls. Run the tests.
4. **Refactor.** Tell the person the refactorings you see, with their
   trade-offs. Make the ones the person accepts as a separate step, then run
   `just lint` and `just test`. When the step adds a helper, look for code
   that predates it and does the same by hand, and propose moving it to the
   helper too, in a `refactor` commit of its own: in the acceptance tests,
   `expectEnvironment` kept its own way of reading the container for two
   weeks after `container()` and `harness.Expectations` existed.
5. **Repeat from 2** until the acceptance test passes. Then the step goes on
   as usual: its "Done when" list, the
   [definition of done](definition-of-done.md), the bundle, the commit.

## Parts for the person to code

- **What to leave:** a piece of 2 to 10 lines where a choice matters, such as
  an assertion, a rule or a mapping, in a test or in the production code. The
  agent writes what surrounds it, so the person has only that piece to write.
- **How to ask:** the agent puts one `TODO(human)` where the code goes, in
  code that compiles, then says what the piece must do, which choices are
  open and what in the code can help. One piece at a time. Stop.
- **Afterwards:** the agent reads what the person wrote, runs the tests, and
  says what it sees. It proposes changes, and doesn't rewrite the piece
  unless asked.
- **The person can hand a piece back** at any time. No `TODO(human)` is left
  in a commit.

## Rules

- **Every change to the code is a diff the person can read** in the agent's
  UI. Change files with the agent's edit tool, in small edits. Don't write
  existing files with a script, `sed` or a full rewrite. Serena still finds
  symbols and references; its edits don't show as diffs.
- **At each stop, explain in a few lines** what the diff does, why, and what
  is left.
- **One unit test at a time.** Don't write the next test before the person
  has seen the current one.
- **Don't mix a refactoring into the green edits.** Tell the person about
  it, then make it in the refactoring step.
