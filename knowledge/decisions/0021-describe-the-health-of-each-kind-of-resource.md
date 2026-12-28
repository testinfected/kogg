---
type: Decision
title: "ADR-0021: Describe the health of each kind of Kubernetes resource"
description: "The package internal/health describes the health of each kind of Kubernetes resource Kogg creates, one function per kind over plain Kubernetes objects, knowing nothing of Kogg's API, so built-in types, components defined in CUE and a kogg CLI share it."
tags: [adr, status, health, packages]
generated: { by: agent/mcp, at: "2026-12-28T04:43:10Z" }
status: draft
---

## Context

Kogg judges whether a component runs from the resources it creates. Until
spec `0007`, that knowledge lives in `internal/component/stateless`, next to
the rendering of the type: whether a Deployment rolled out, how many of its
replicas are ready, and soon why its pods don't start.

Yet it describes Deployments and pods, not `stateless` components:

- **Components defined in CUE** (M3) render Deployments, StatefulSets, Jobs
  and the pods they run. Their health is that of the same resources, and
  writing it again in each definition is what KubeVela asks of its
  platform developers
  ([KubeVela's status](../reference/kubevela-features.md#status-and-health)).
- **A `kogg` CLI** may show the health of an Application's resources, or of
  pods the status leaves out
  ([open questions](../project/open-questions.md#command-line)).
- **The built-in types to come,** `stateful` and `task` (specs `0005` and
  `0006`), run StatefulSets and Jobs.

`kstatus`, which ADR-0016 follows for the conditions Kogg writes, also
computes whether any resource is current, in progress or failed. Its
library does it from unstructured objects, with a short message, and
gives no cause: it can't say that a pod waits for a Secret.

## Decision

We will describe the health of each kind of Kubernetes resource Kogg
creates in one package, **`internal/health`**.

- **One function per kind,** over the typed object of that kind and the
  objects its health depends on, such as a Deployment and its latest pods.
  Kinds come one at a time, with the spec that needs them: Pods and
  Deployments with spec `0007`, then StatefulSets, Jobs and the others.
- **Plain Kubernetes objects only:** the package knows nothing of Kogg's
  API, of components or of their types. It reads the objects it is given,
  and never the API server.
- **What a health says:** whether the resource is ready, and if not, a
  message for people, such as `0 of 1 replicas ready: Secret "database"
  not found`. Its readiness agrees with the rules of `kstatus` for that
  kind; its message says more.
- **Types map health to their status:** `stateless` turns the health of
  its Deployment into a component's status and details. The controller
  finds the objects; `health` judges them.

## Consequences

- A definition in CUE can get the health of what it renders without
  writing it: how is still open
  ([open questions](../project/open-questions.md#cue)). Objects rendered
  from CUE are unstructured, and are converted to their type first.
- A `kogg` CLI, in the same module, can import `internal/health`.
- The rollout and readiness of Deployments move from `stateless` to
  `health`, with spec `0007`.
- Each kind Kogg creates needs its function. A kind with none, such as the
  raw resources of M4, may fall back on `kstatus`, which knows every native
  kind but gives no cause.
- Tests of health need only objects in a given state, which recipes make,
  with no cluster.
