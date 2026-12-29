---
type: Fact
title: Kogg — project overview
description: "Kogg is an OAM runtime for Kubernetes, similar to KubeVela: a clean-slate Go operator that keeps KubeVela's good parts with a cleaner implementation and a modernized feature set, without aiming for full compatibility."
tags: [project, overview, oam]
generated: { by: agent/mcp, at: "2026-12-29T21:26:07Z" }
status: draft
---

Kogg is an Open Application Model (OAM) runtime for Kubernetes, similar
to KubeVela. It is a Kubernetes operator written in Go that reconciles an
`Application` custom resource.

## Purpose

- **An OAM runtime:** users describe their applications with OAM, and
  Kogg makes them run on Kubernetes. Its resources are in the
  `kogg.io` API group ([ADR-0004](../decisions/0004-api-group.md)).
- **A clean-slate implementation**, not a fork of KubeVela
  ([ADR-0003](../decisions/0003-clean-slate-oam-runtime.md)).
- **Not 100% compatible with KubeVela.** Kogg keeps the good parts of
  KubeVela, with a much cleaner implementation, and modernizes the feature
  set.
- **An easy transition from KubeVela**, as easy as the differences in
  feature sets allow.

## Users

Kogg has two kinds of users:

- **Platform developers** build the platform on Kubernetes: they decide
  which kinds of components, traits and policies are available, and how
  each one runs on the cluster.
- **Application developers** are the end users: they want to deploy their
  applications on Kubernetes, and describe them as Applications made of what
  the platform offers.

Both are defined in the [glossary](../domain/glossary.md).

## Scope

Working assumptions, not decisions yet:

| OAM idea | Status |
| --- | --- |
| *Application* definition, made of components | Kept: the core of Kogg |
| Components | Kept |
| Traits | Most probably kept |
| Policies | Probably kept |
| Multi-cluster delivery | Left for later, if ever |
| Workflow steps | Left for later, if ever |

### To consider

Ideas that are missing from KubeVela, or came to it as an afterthought, and
that Kogg considers from the start:

- **Versioning of components and traits:** the kinds of components and
  traits a platform developer offers have semantic versions, and an
  Application says which version it uses.
- **Component composition:** a component can be made of other components.
- **CUE for definitions:** platform developers write the definitions of
  components, traits and policies in CUE, as in KubeVela, which also eases
  the transition from it. Templates get a cleaner shape than KubeVela's; a
  converter from KubeVela definitions may come later.
- **Inspection shared by every kind of component:** what Kogg knows of
  each kind of Kubernetes resource, its health and its observations,
  written in Go for its built-in types, serves the components defined in
  CUE too. A component whose resources run pods reports why they don't
  start as a `stateless` one does, without its definition saying how
  ([ADR-0021](../decisions/0021-inspect-each-kind-of-resource.md)).
- **A `kogg` CLI:** a command line for application developers, which lists
  Applications with their details, shows the details of one, and streams
  the logs of every container of an Application. It reads what the
  manager writes, and reuses its code rather than repeating it.

What is still to confirm is in the [open questions](open-questions.md).

## Where it stands

- An application developer can deploy an Application made of `stateless`
  components, see whether it is ready, and change or delete it. The first
  release, `v0.1.0-alpha.1`, does this. What comes next is in
  `specs/roadmap.md`.
- Since then, a component takes settings: its command and
  arguments, variables from Secrets and ConfigMaps, readiness and liveness
  probes, and CPU and memory (spec `0004`, the first of M2), released as
  `v0.2.0-alpha.1`. Each spec of M2 gives an alpha of `0.2.0`.
- Since then, on `main`, a component that doesn't run says why in its
  status, found in the pods of its latest change: a missing Secret,
  ConfigMap or key, an image that can't be pulled, pods that can't be
  scheduled or created, a command that can't start, a container that
  exits, goes over its memory limit or fails its readiness probe (spec
  `0007`). No release has it yet.
- The operator is built on `controller-runtime`
  ([ADR-0005](../decisions/0005-controller-runtime.md)).
- KubeVela's source is kept next to it in the IDE as a reference, and its
  features are listed in [KubeVela features](../reference/kubevela-features.md).
- What modernizing the feature set means is an
  [open question](open-questions.md).

## How it is built

- Work is planned and specified feature by feature, as described in
  [ADR-0002](../decisions/0002-spec-driven-development-workflow.md). The
  roadmap is in `specs/roadmap.md`.
- Terms of the domain are defined in the [glossary](../domain/glossary.md).
- The repository and its tools are described in
  [repository layout and tools](../conventions/repository.md).
