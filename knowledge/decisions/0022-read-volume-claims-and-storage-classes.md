---
type: Decision
title: "ADR-0022: Read volume claims and storage classes, never write them"
description: "Kogg reads the volume claims of its components from the cache restricted to the label kogg.io/component, and every storage class, only to report why a volume can't be bound; it has no permission to create, change or delete either, so it can't delete stored data."
tags: [adr, reconciliation, cache, storage, status]
generated: { by: agent/mcp, at: "2026-12-29T22:16:23Z" }
status: draft
---

## Context

Spec `0005-stateful-components` gives each replica of a `stateful`
component volumes of its own, through the claims a StatefulSet creates, and
says why a volume can't be bound. On Kind, a claim whose storage class
doesn't exist only says `Pending`; its pod is unschedulable with `pod has
unbound immediate PersistentVolumeClaims`, and only an event of the claim
names the class. The spec also promises that Kogg never deletes stored
data.

[ADR-0020](0020-read-pods-through-a-filtered-cache.md) restricts the cache
to the pods and ReplicaSets Kogg labels, and leaves each new kind to a
choice of its own.

The options were:

- **Read the events of the claims:** they name the cause, but events are
  many, short-lived and worded for people, and Kogg reads none so far.
- **Report the scheduler's message only,** as spec `0007` already does: no
  new kind to read, but `pod has unbound immediate PersistentVolumeClaims`
  names neither the volume nor the class.
- **Read the claims and the storage classes:** the claim says that it is
  pending and which class it asks for, and the class either exists or
  doesn't.

## Decision

We will read the claims of components and the storage classes, and never
write either:

- **Claims** are cached restricted to the label `kogg.io/component`, as
  pods are. The StatefulSet controller copies the labels of the pod
  selector to the claims it creates, so those of Kogg's components carry
  it. A change to such a claim reconciles the Application named by its
  label `kogg.io/application`.
- **Storage classes** are cached whole: a cluster has a handful, and they
  rarely change. They aren't watched: a class created later lets its claim
  bind, and the claim's watch sees it.
- Kogg may `get`, `list` and `watch` claims and storage classes, and
  nothing else: not `create`, `update`, `patch` or `delete`. The claims are
  the StatefulSet controller's, and their data is people's to delete.

## Consequences

- A volume that can't be bound names itself, and its storage class when it
  doesn't exist, without Kogg reading events.
- Kogg can't delete stored data, even by mistake: the API server would
  refuse it. Deleting data from an Application, if it ever comes, needs a
  new decision, and new permissions.
- Memory grows with the claims Kogg's components have, not with the
  cluster's, plus the storage classes.
- A claim someone labels `kogg.io/component` is read, and reconciles the
  Application it names, which costs a reconcile and changes nothing unless
  a pod of that component mounts it.
