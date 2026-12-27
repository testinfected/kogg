---
type: Decision
title: "ADR-0018: Shape of the API"
description: "Kogg's API has a simpler shape of its own rather than the shape of the Kubernetes API, and keeps the words of Kubernetes where they are the common ones."
tags: [adr, api, kubevela]
generated: { by: agent/mcp, at: "2026-12-27T23:09:06Z" }
status: stable
decided: "2026-12-27"
---

## Context

Most settings of a component end up in a field of a Kubernetes resource:
environment variables, probes, CPU and memory. Kogg could give them the shape
they have there, as KubeVela does for many of them, or a shape of its own.

The Kubernetes API serves every use of a container, and carries names that
make sense at that scale, such as `configMapKeyRef` or
`initialDelaySeconds`. An application developer only needs a small part of it.
Copying its shape is free to design and lets people paste from a Deployment,
but passes that complexity on to them.

[ADR-0003](0003-clean-slate-oam-runtime.md) asks for a cleaner design than
KubeVela's, while moving an Application from it stays mechanical.

## Decision

We will design the properties of Kogg's API for the application developer who
writes them, rather than copy the shape of the Kubernetes API:

- **Group what belongs together:** `probes` holds `readiness` and `liveness`,
  and `resources.memory` holds its `request` and its `limit`.
- **Drop what the context already says:** `from: { secret: database, key:
  password }` rather than `valueFrom`, `secretKeyRef` and `name`.
- **Write values with their unit:** `period: 20s` rather than
  `periodSeconds: 20`.
- **Keep the words of Kubernetes for its concepts,** such as `readiness`,
  `request` and `limit`, and its notations, such as `100m` and `128Mi`.
  People know them, and they lead to the right documentation.
- **Offer only what a spec asks for,** and leave room to add the rest without
  changing what exists.

This covers the properties people write in an Application. The status keeps
following the Kubernetes conventions, which tools read
([ADR-0016](0016-report-status-with-kstatus-conditions.md)).

## Consequences

- Applications are shorter and easier to read, and errors point at the
  setting that is wrong.
- What is copied from a Deployment or from KubeVela has to be translated. Each
  translation is one to one, and the spec of the feature has a table of the
  names.
- `kubectl` rejects an unknown field, such as `valueFrom` written out of
  habit, but a client that doesn't check strictly has it dropped without a
  word. The schema must reject what is left where it would be misleading, such
  as a variable without a value.
- Each setting needs its own types, schema and mapping to Kubernetes, rather
  than the types of `k8s.io/api`.
- The component types to come, and later the definitions of the platform
  developer, follow the same principles.
