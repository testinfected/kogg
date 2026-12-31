---
status: in-progress    # planned → in-progress → done
target: —              # target release, or — when not set
estimate: — d          # most probable (optimistic–pessimistic), in person-days
---

# M2 — Real applications

## Goal

An application developer runs a real application with Kogg: its services
are configured and checked as in production, its data is stored, and its
one-off tasks run, all described in one Application.

## Scope

The scope as a user sees it. Nothing is set in stone: these are working
assumptions, revised as the specs are written.

| Feature | Content |
| --- | --- |
| Component settings | A component takes values from Secrets and ConfigMaps, and sets its health probes, its CPU and memory, its command and its arguments. |
| Startup failures | The status says why the pods of a component don't start, such as a missing Secret or an image that can't be pulled. |
| Component type `stateful` | A component whose replicas each keep an identity and their own storage, such as a database. |
| Component type `task` | A component that runs once to completion, such as a database migration. |

## Why types before definitions

Definitions, written in CUE by platform developers, are the next milestone,
M3. A definition model designed from `stateless` alone would be a guess, so
M2 first adds two types that behave differently:

- `stateful` stretches what M1 assumes: storage outlives pods, and some
  fields can't change once the workload exists.
- `task` breaks it: a task finishes rather than stays available.

Both are written in Go, as `stateless` is, behind the same boundary with the
controller. When definitions arrive, they are rewritten in CUE, and the
fixtures of M1 and M2 must pass unchanged.

Until spec `0005`, the controller decided which resources a `stateless`
component needs
([plan of spec 0003](../0003-application-lifecycle/plan.md#removing-leftovers)).
Its first step moved that to the component types
([plan of spec 0005](../0005-stateful-components/plan.md#the-boundary)), as
`stateful` needs other resources.

## Specs

The specs of the milestone, in the order they are built, which isn't the
order of their numbers.

| Spec | Value delivered | Depends on | Size | Status |
| --- | --- | --- | --- | --- |
| [`0004-component-settings`](../0004-component-settings/spec.md) | The application developer configures a component and tells Kubernetes how to check it and what it needs. | `0001` | cog | done |
| [`0007-startup-failures`](../0007-startup-failures/spec.md) | The application developer reads in the status why a component doesn't start, without looking at its pods. | `0002`, `0004` | cog | done |
| [`0005-stateful-components`](../0005-stateful-components/spec.md) | The application developer runs a component that stores data. | `0003`, `0004` | frigate | in-progress |
| `0006-task-components` | The application developer runs a task once, and sees whether it succeeded. | `0003`, `0004` | cog | to write |

## Questions the specs must settle

- **Data of a removed component:** spec `0003` removes what a component
  created. Is the storage of a `stateful` component removed with it, or kept
  until someone deletes it? Settled by spec
  [`0005`](../0005-stateful-components/spec.md#rules): always kept.
- **Changes Kubernetes refuses:** what happens when a change touches a field
  that can't change, such as the volumes of a StatefulSet or the pod
  template of a Job? For volumes, settled by spec
  [`0005`](../0005-stateful-components/spec.md#rules): rejected when
  applied. Spec `0006` settles it for Jobs.
- **Ready for a task:** is a task ready once it has succeeded, and what does
  the Application report while it runs, or when it fails?
- **Running a task again:** which changes to the Application run it again?

## Release points

- After each spec: an alpha release, so that each type is tried on real
  applications before the definition model is designed. They are alphas of
  `0.2.0`, one minor version for each milestone: spec `0004` gives
  `v0.2.0-alpha.1`, spec `0007` `v0.2.0-alpha.2`, the next spec
  `v0.2.0-alpha.3`.

## Out of scope

- Component definitions written by platform developers: M3.
- `scheduled-task`: it is close to `task`, and a good first type to write
  as a definition, to prove M3.
- Traits, such as exposing an application outside the cluster, and policies.
- Tasks that run before or after other components, which needs an order
  between components.
- Versioning and composition of components.
- Multi-cluster delivery and workflow steps.
