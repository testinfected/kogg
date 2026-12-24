# Roadmap

The milestones of Kogg, in delivery order. Each milestone groups several
specs; the workflow is described in
[ADR-0002](../knowledge/decisions/0002-spec-driven-development-workflow.md).

| Milestone | Goal | Status | Target |
| --- | --- | --- | --- |
| [M1 — First application](milestones/m1-first-application.md) | An application developer deploys an Application made of components, sees whether it is running, and changes or removes it. | done | — |
| [M2 — Real applications](milestones/m2-real-applications.md) | An application developer runs a real application: services configured and checked as in production, components that store data, and one-off tasks. | in-progress | — |
| M3 — Component definitions | A platform developer writes the component types their platform offers, in CUE. | to write | — |
| M4 — Existing software | An application developer includes software that wasn't written for Kogg in their Application, from its manifests or from its Helm chart. | to write | — |

M4 comes after M3 because both need Kogg to create any kind of resource:
to know what it created, and with which permissions
([open questions](../knowledge/project/open-questions.md)). M4 finishes what
M3 leaves of that, then adds raw resources, then Helm charts.
