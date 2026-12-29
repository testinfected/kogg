---
type: Decision
title: "ADR-0021: Inspect each kind of Kubernetes resource"
description: "The package internal/inspect gives the health and the observations of each kind of Kubernetes resource Kogg creates, one function per kind over plain Kubernetes objects, knowing nothing of Kogg's API, so built-in types, components defined in CUE and a kogg CLI share it; a component's details become observations."
tags: [adr, status, health, packages]
generated: { by: agent/mcp, at: "2026-12-29T21:25:05Z" }
status: stable
decided: "2026-12-29"
---

## Context

Kogg judges whether a component runs, and what people should know of it,
from the resources it creates. Until spec `0007`, that knowledge lives in
`internal/component/stateless`, next to the rendering of the type: whether
a Deployment rolled out, how many of its replicas are ready, the address of
its Service, and soon why its pods don't start.

Yet it describes Deployments, Services and pods, not `stateless`
components:

- **Components defined in CUE** (M3) render Deployments, StatefulSets, Jobs
  and the pods they run. Their health is that of the same resources, and
  writing it again in each definition is what KubeVela asks of its
  platform developers
  ([KubeVela's status](../reference/kubevela-features.md#status-and-health)).
- **A `kogg` CLI** may show the health and the facts of an Application's
  resources, or of pods the status leaves out
  ([open questions](../project/open-questions.md#command-line)).
- **The built-in types to come,** `stateful` and `task` (specs `0005` and
  `0006`), run StatefulSets and Jobs.

`kstatus`, which ADR-0016 follows for the conditions Kogg writes, also
computes whether any resource is current, in progress or failed. Its
library does it from unstructured objects, with a short message, and
gives no cause: it can't say that a pod waits for a Secret.

## Decision

We will inspect each kind of Kubernetes resource Kogg creates in one
package, **`internal/inspect`**, which gives its *health* and its
*observations*.

- **One function per kind,** over the typed object of that kind and the
  objects its inspection depends on, such as a Deployment and its latest
  pods, which gives both at once. Kinds come one at a time, with the spec
  that needs them: Deployments, Services and Pods with spec `0007`, then
  StatefulSets, Jobs and the others.
- **Plain Kubernetes objects only:** the package knows nothing of Kogg's
  API, of components or of their types. It reads the objects it is given,
  and never the API server.
- **What a health says:** whether the resource is ready, and if not, a
  message for people, such as `0 of 1 replicas ready: Secret "database"
  not found`. Its readiness agrees with the rules of `kstatus` for that
  kind; its message says more.
- **Only what the objects say:** a health says why from the objects it is
  given and nothing else, such as a Deployment that its controller hasn't
  seen yet, or the containers of its pods. What needs Kogg's own knowledge
  isn't health and stays in the controller: a foreign resource in the way,
  an apply that failed, or what the Application means, such as a component
  scaled to zero on purpose.
- **What observations say:** short facts for people about what runs, each
  named, such as `replicas: 2/3` for a Deployment or `address:
  web.shop.svc.cluster.local` for a Service. No tool relies on them
  (ADR-0016).
- **Types pick what they show:** `stateless` turns the health of its
  Deployment into a component's readiness and message, and shows the
  observations of its Deployment and Service that matter to people. The
  controller finds the objects; `inspect` judges them.
- **The status says *observations*:** the field `details` of a component's
  status is renamed `observations`, so the API uses the same word.

## Consequences

- A definition in CUE can get the health and the observations of what it
  renders without writing them: how is still open
  ([open questions](../project/open-questions.md#cue)). Objects rendered
  from CUE are unstructured, and are converted to their type first.
- A `kogg` CLI, in the same module, can import `internal/inspect`.
- The rollout, readiness and replicas of Deployments, and the address of
  Services, move from `stateless` to `inspect` with spec `0007`, which also
  renames `details`. No one stores Applications yet, so the rename needs no
  migration.
- Each kind Kogg creates needs its function. A kind with none, such as the
  raw resources of M4, may fall back on `kstatus`, which knows every native
  kind but gives no cause and no observations.
- Tests of inspections need only objects in a given state, which recipes
  make, with no cluster.
- A health can also give a reason, a short code for tools, such as
  `ImageNotPulled`, from the same objects as its message. None is given
  until something reads it, such as the `kogg` CLI, or a rule that some
  causes stall an Application.
