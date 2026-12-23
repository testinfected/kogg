---
type: Decision
title: "ADR-0017: Remove what an Application no longer needs"
description: "Kogg finds the resources an Application no longer needs by listing those it controls, without a record of what it applied, removes them only once every component is applied, and leaves an Application being deleted to the garbage collector."
tags: [adr, reconciliation, ownership]
generated: { by: agent/mcp, at: "2026-12-23T04:58:24Z" }
status: stable
decided: 2026-12-22
---

## Context

Server-side apply removes the fields Kogg stops sending, but not a whole
resource it stops applying, such as the Service of a component whose ports
were removed. [ADR-0007](0007-write-resources-with-server-side-apply.md)
left that removal to spec `specs/0003-application-lifecycle`.

There are two ways to know what to remove:

- **List what the Application controls**, and remove what no component
  needs. The controller owner reference already says what is the
  Application's ([ADR-0015](0015-ownership-and-labels.md)), and the
  resources are in the cache, as Kogg watches their kinds. It only finds
  the kinds Kogg lists.
- **Record what was applied**, in the status or in an object of its own,
  as KubeVela does with its ResourceTracker
  ([KubeVela features](../reference/kubevela-features.md)). It covers any
  kind, namespace and cluster, but the record can be lost or differ from the
  cluster, and must be written before each apply to miss nothing.

Removing too early is a risk of its own. When a component is renamed, and
the new one can't be applied, removing the old one first leaves nothing
running.

Deleting an Application is left to the garbage collector. With
`kubectl delete --cascade=foreground`, the Application stays, marked for
deletion, until its resources are gone. Kogg reconciled it meanwhile and
created them again, so the deletion never finished.

## Decision

We will find what to remove by listing the resources the Application
controls, and keep no record of what was applied.

- After applying the components, Kogg lists the resources of each kind it
  creates in the Application's namespace, and removes those that the
  Application controls and no component needs.
- It does so only when every component was applied, without a conflict or a
  failure. It doesn't wait for them to be ready.
- Each removal carries the UID and the resource version that Kogg read,
  so a resource replaced or handed over since is left alone.
- A resource that can't be removed keeps the Application reconciling and
  not ready ([ADR-0016](0016-report-status-with-kstatus-conditions.md)), and
  Kogg tries again.
- Kogg does nothing for an Application marked for deletion: the garbage
  collector removes, or orphans, its resources as the person asked.

## Consequences

- There is no record to keep, migrate or repair, and a removal that was
  missed is made up for by the next reconciliation.
- A foreign resource is never removed, as it isn't listed as the
  Application's.
- A blocked change leaves what runs in place, at the price of leftovers
  staying until the conflict or the failure is resolved.
- A new kind of resource has to be added to those Kogg lists, watches and
  may delete. Definitions, which could create any kind, will need another
  way to know the kinds to list, or a record: that is for their ADR.
- Resources in another namespace or cluster would need a record too, as
  owner references can't reach them.
