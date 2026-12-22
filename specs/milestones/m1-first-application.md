---
status: in-progress    # planned → in-progress → done
target: —              # target release, or — when not set
estimate: — d          # most probable (optimistic–pessimistic), in person-days
---

# M1 — First application

## Goal

An application developer deploys an Application made of components on a
Kubernetes cluster, sees whether it is running, and changes or removes it
with one resource.

## Scope

The scope as a user sees it. Nothing is set in stone: these are working
assumptions, revised as the specs are written.

| Feature | Content |
| --- | --- |
| Application of components | An Application lists components; each component uses the built-in `stateless` type and gets its workload created. |
| Application status | The Application reports whether it and each of its components are ready, with standard conditions. |
| Application lifecycle | Changing an Application updates its workloads; removing a component or the Application removes what was created for it. |

## Component type

M1 has one built-in component type, `stateless`: a long-running container
whose replicas are interchangeable.

- **Parameters:** `image`, `ports`, `replicas` and `env`, and nothing more
  until a fixture needs it.
- **Creates:** a Deployment, and a Kubernetes Service when `ports` are given.
  A component with ports is a server; one without is a worker. The role is a
  parameter, not a type.
- **Reference:** a component names it with `type: stateless`, leaving room
  for a version later
  ([open questions](../../knowledge/project/open-questions.md)).
- **Family:** the name is about state, not role, so later types follow the
  Kubernetes workload kinds: `stateful`, `task`, `scheduled-task`.
- **Temporary in Go:** `stateless` is written in Go for M1. When definitions
  arrive, it becomes the first definition written in CUE, and M1's
  fixtures must pass unchanged.
- **From KubeVela:** it covers both `webservice` and `worker`.

## Specs

The specs of the milestone, in the order they are built.

| Spec | Value delivered | Depends on | Status |
| --- | --- | --- | --- |
| [`0001-application-components`](../0001-application-components/spec.md) | An Application deploys its components with the built-in `stateless` type. | — | done |
| [`0002-application-status`](../0002-application-status/spec.md) | The application developer sees whether the Application and its components are ready. | `0001` | done |
| [`0003-application-lifecycle`](../0003-application-lifecycle/spec.md) | The application developer changes or removes components and the cluster follows. | `0001` | in-progress |

## Release points

- After `0003`: a first alpha release, `v0.1.0-alpha.1`, cut with GoReleaser
  ([ADR-0010](../../knowledge/decisions/0010-release-with-goreleaser.md)).
  It ships the manager image and an `install.yaml` resolved by `ko` from the
  plain YAML manifests
  ([ADR-0005](../../knowledge/decisions/0005-controller-runtime.md),
  [ADR-0009](../../knowledge/decisions/0009-images-with-ko-and-podman.md)).
  Setting up the release is part of the milestone; its registry and CI are
  open questions of ADR-0010.

## Out of scope

- Other component types: `stateful` and `task` come in
  [M2](m2-real-applications.md), `scheduled-task` later.
- Component definitions written by platform developers, and the CUE template
  shape: a built-in type comes first, so the API and the reconciliation can
  be settled before the definition model. Definitions come in M3, after the
  types of [M2](m2-real-applications.md).
- Traits and policies.
- Versioning and composition of components.
- Multi-cluster delivery and workflow steps.
