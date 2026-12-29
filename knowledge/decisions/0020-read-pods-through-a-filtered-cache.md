---
type: Decision
title: "ADR-0020: Read pods through a cache of what Kogg labels"
description: "Kogg reads the pods and ReplicaSets of its components, only to report why they don't run, from a cache that holds only the objects labelled kogg.io/component, and never writes them."
tags: [adr, reconciliation, cache, status]
generated: { by: agent/mcp, at: "2026-12-29T21:25:05Z" }
status: stable
decided: "2026-12-29"
---

## Context

Spec `0007-startup-failures` reports why the pods of a component don't
run. Only the pods say it: the kubelet writes why a container waits or
ended, the scheduler why a pod has no node. Which pods belong to the latest
change is known from the ReplicaSet of the Deployment's latest revision.
Until now, Kogg read only Applications, Deployments and Services.

controller-runtime reads through a cache that watches every object of a
kind the manager reads, in every namespace. A cluster can have tens of
thousands of pods, most of them not Kogg's, and a pod's status changes
often.

The options were:

- **Watch every pod and ReplicaSet:** the default, and the simplest, but
  memory and traffic grow with the cluster, not with what Kogg runs.
- **Read pods without a cache, at each reconcile:** nothing kept in memory,
  but a request to the API server for each reconcile, and no watch, so the
  status wouldn't follow a pod that changes.
- **Watch only the pods and ReplicaSets Kogg labels:** the labels
  `kogg.io/application` and `kogg.io/component` of
  [ADR-0015](0015-ownership-and-labels.md) are on every pod of a component,
  and Kubernetes copies them to its ReplicaSets.

## Decision

We will read the pods and ReplicaSets of components from the cache of the
manager, restricted to the objects that carry the label
`kogg.io/component`:

- The cache of the manager selects pods and ReplicaSets by that label, so
  it holds only Kogg's, whatever the size of the cluster.
- A change to such a pod reconciles the Application named by its label
  `kogg.io/application`, in its namespace, so the status follows the pods.
- Kogg only reads them: it may `get`, `list` and `watch` pods and
  ReplicaSets, never write or delete them, and never reads logs.
- What Kogg finds in them goes to the status only. Ownership stays in owner
  references, as ADR-0015 decides: a label on a pod says which component it
  serves, not who controls it.

## Consequences

- Memory and traffic grow with the pods Kogg runs, not with the cluster.
- Anyone who can label a pod can make Kogg read it, and so reconcile the
  Application it names. That costs a reconcile, and the status reads only
  the pods of the Deployment's latest ReplicaSet, so such a pod changes
  nothing.
- Every change to a pod of a component starts a reconcile, which applies
  the component's resources again. Server-side apply writes nothing when
  nothing changed, and the status is written only when it differs
  ([ADR-0016](0016-report-status-with-kstatus-conditions.md)).
- Code that reads other pods, or other kinds, through the cache gets none:
  each new kind needs its own choice.
- Definitions, in M3, will have to say how their components report why
  they don't run, and which resources Kogg reads for it.
