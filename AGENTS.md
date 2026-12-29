# Instructions for agents

This repository holds Kogg, an Open Application Model (OAM) runtime for
Kubernetes, similar to KubeVela. It is a clean-slate implementation: not 100%
compatible with KubeVela, it keeps the good parts with a much cleaner
implementation and a modernized feature set (ADR-0003). Milestone
M1 is done, and released as `v0.1.0-alpha.1`. M2 is under way
(`specs/milestones/m2-real-applications.md`): its first spec, `0004`, is
done, and released as `v0.2.0-alpha.1`; its second, `0007`, is done, and
released as `v0.2.0-alpha.2`.

## Where things are

- **Knowledge bundle:** `knowledge/`, read through the `okf-memory` MCP
  server (`.mcp.json`). Start at `knowledge/index.md`.
  - Project and scope: `knowledge/project/overview.md`, unsettled points in
    `knowledge/project/open-questions.md`.
  - Domain: `knowledge/domain/glossary.md`.
  - Decisions: `knowledge/decisions/`, written per
    `knowledge/decisions/adr-convention.md`.
  - How we work: `knowledge/conventions/`.
- **Development process:** spec-driven, in ADR-0002
  (`knowledge/decisions/0002-spec-driven-development-workflow.md`).
- **Roadmap and specs:** `specs/roadmap.md`, `specs/milestones/`,
  `specs/templates/` and one folder per feature under `specs/`.
- **Code:** once there is code, use the `serena` MCP server to find symbols,
  references and implementations, and to edit by symbol, rather than reading
  whole files.

## Rules

- **Never push without being asked.**
- **One commit per spec phase and per step of `tasks.md`**, then stop, ask
  for review and continue only when told to (ADR-0002). There are no
  approval gates and no frozen phases: if the work changes the spec, the plan
  or the bundle, update them in the same commit and say so.
- **Each step is a small vertical slice** whose result can be seen and
  tested, never a technical layer alone. Read ahead in `tasks.md` to guide
  design, but don't build for a later step. At the start of each step, ask
  whether to do the whole step, one test at a time, or one test at a time with
  parts for the person to code
  (`knowledge/conventions/test-driven-steps.md`). Follow the step rules and the
  definition of done in ADR-0002.
- **Run `just lint` before every commit**, on its own, not piped into
  another command. It must pass, and so must the tests once there is code.
- **Tests:** unit tests, integration tests with envtest, and acceptance
  tests written as Gherkin fixtures and run with Godog (ADR-0006).
  Acceptance tests run only on a dedicated Kind cluster, never on a real
  cluster.
- **Change the knowledge bundle through okf** (`okf_create`, `okf_update`)
  so `log.md` and the indexes stay in sync. Details and a known okf bug:
  `knowledge/conventions/knowledge-bundle.md`.
- **Language:** English everywhere. A new domain term goes into the glossary
  before it goes into the code.
- **Commit messages** follow Conventional Commits:
  `knowledge/conventions/commits.md`.
- Read the relevant ADRs before proposing a technical choice. Proposed ones
  can be edited; accepted ones are only superseded by a new ADR.
