# Conventions

* [Maintaining the knowledge bundle](knowledge-bundle.md) - How to read and change the knowledge bundle: edit through okf so the log and indexes stay in sync, keep links inside the bundle, wrap prose, keep open questions current, and run just lint before committing.
* [Commits and pushing](commits.md) - Commit messages follow Conventional Commits, checked by Vale; each spec phase and each task step is one reviewed commit; nothing is pushed without being asked.
* [Repository layout and tools](repository.md) - What each top-level folder of the repository holds, and the tools used to work in it: mise for tool versions, just for tasks, okf, Serena, rumdl and Vale.
* [Definition of done](definition-of-done.md) - What every step of a spec's tasks.md must meet before it is done: a common list for every step, plus additions for the API, the controller and end-to-end tests.
* [A step of tasks.md, one test at a time](test-driven-steps.md) - How to implement a step of tasks.md: the agent asks at the start of each step whether to do the whole step then one review, one test at a time, or one test at a time with parts for the person to code, with a stop after the acceptance test and after each red test, green edits top-down, and refactorings proposed then made as a separate step.
* [Step sizes](step-sizes.md) - Each step of tasks.md has a size, XS, S, M, L or XL, given when the steps are written and corrected when a step proves otherwise; an XL step is split into sized sub-steps before it starts.
