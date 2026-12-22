---
type: Decision
title: "ADR-0016: Report status with kstatus conditions"
description: "Kogg reports the status of its resources with standard conditions rather than a phase: Ready always present, Reconciling and Stalled only while true as kstatus reads them, each with the generation it describes, written by Kogg alone and only when it changes."
tags: [adr, api, status, conditions, kstatus]
generated: { by: agent/mcp, at: "2026-12-22T04:30:05Z" }
status: stable
decided: 2026-12-21
---

## Context

Spec `specs/0002-application-status` gives the Application a status:
whether it and each of its components are [ready](../domain/glossary.md),
and what holds them back. People read it with `kubectl`, and tools wait on
it: `kubectl wait`, and deployment tools such as Flux and Argo CD.

KubeVela reports a `phase` with a dozen values, such as `running` or
`workflowSuspending`, next to a few conditions
([KubeVela's status](../reference/kubevela-features.md#status-and-health)).
A tool has to know every phase to tell progress from failure.

The Kubernetes API conventions prefer conditions to a phase. `kstatus`,
the library behind Flux, `kpt` and `cli-utils`, computes whether a
resource is current, in progress or failed from three conditions, read
together with `observedGeneration`:

- `Ready`, true when all is well, the condition `kubectl wait` uses;
- `Reconciling`, *abnormal-true*: set while the resource is in progress;
- `Stalled`, abnormal-true too: set when the resource can't progress
  without help, which `kstatus` reports as a failure.

Every resource Kogg will add later, such as definitions, needs a status
too, so the choice outlives spec 0002.

## Decision

We will report the status of every Kogg resource with **standard
conditions** that `kstatus` reads, and no phase.

- **`Ready`** sums up the resource and is always present, `True` or
  `False`.
- **`Reconciling`** and **`Stalled`** are present only while true, and
  removed otherwise, as `kstatus` expects of abnormal-true conditions.
  They are never both true, and a ready resource is neither.
- **Each condition** has a reason in UpperCamelCase, a message for
  people, the generation it describes, and a `lastTransitionTime` that
  only moves when its status changes. Types and reasons are constants of
  the API package.
- **`status.observedGeneration`** says which generation the whole status
  describes.
- **Only Kogg writes the status**, through the status subresource, with a
  merge patch and an optimistic lock, and only when it differs from the
  stored one, so a status write doesn't start an endless loop of
  reconciliations.
- **A write that conflicts is no error.** The resource was read from a
  cache that hasn't seen a newer version yet, often Kogg's own last
  write. That version is on its way to the cache, and its arrival
  reconciles the resource again, so Kogg drops the write without logging
  an error or retrying.
- Facts for people that no tool relies on go into free-form fields of the
  resource's own status, such as a component's *details*. A fact a tool
  needs becomes a field or a condition.

## Consequences

- `kubectl wait --for=condition=Ready`, Flux and every `kstatus`-based
  tool understand Kogg's resources with no plugin or health check of
  their own.
- A tool can tell an old status from a fresh one, by comparing
  `observedGeneration` with `metadata.generation`.
- Users coming from KubeVela lose the `phase` column. The `Ready` column
  and the conditions' reasons replace it.
- A merge patch replaces the list of conditions as a whole. That is safe
  only because Kogg is the sole writer; if another controller ever writes
  conditions on a Kogg resource, the write moves to server-side apply.
- Every new resource has to define what *Ready*, *Reconciling* and
  *Stalled* mean for it, in its spec.
