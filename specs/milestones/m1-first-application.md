---
status: done           # planned → in-progress → done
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

| Spec | Value delivered | Depends on | Size | Status |
| --- | --- | --- | --- | --- |
| [`0001-application-components`](../0001-application-components/spec.md) | An Application deploys its components with the built-in `stateless` type. | — | frigate | done |
| [`0002-application-status`](../0002-application-status/spec.md) | The application developer sees whether the Application and its components are ready. | `0001` | cog | done |
| [`0003-application-lifecycle`](../0003-application-lifecycle/spec.md) | The application developer changes or removes components and the cluster follows. | `0001` | sloop | done |

## Release points

- After `0003`: a first alpha release, `v0.1.0-alpha.1`, cut with GoReleaser
  ([ADR-0010](../../knowledge/decisions/0010-release-with-goreleaser.md)).
  It ships the manager image and an `install.yaml` resolved by `ko` from the
  plain YAML manifests
  ([ADR-0005](../../knowledge/decisions/0005-controller-runtime.md),
  [ADR-0009](../../knowledge/decisions/0009-images-with-ko-and-podman.md)).
  Setting up the release is part of the milestone.

### Release tasks

The release has no spec, as it changes nothing in what Kogg does. Each step
follows the step rules of
[ADR-0002](../../knowledge/decisions/0002-spec-driven-development-workflow.md):
one commit, then a review.

| Step | Title | Size | Status |
| --- | --- | --- | --- |
| 1 | Rehearse the release on a laptop | M | done |
| 2 | Release from CI, on a tag | M | done |
| 3 | Cut `v0.1.0-alpha.1`, and close M1 | S | done |

**Step 1 — Rehearse the release on a laptop.** `just release-snapshot`
produces what a release would publish, and publishes nothing.

- **Changes:** GoReleaser in `mise.toml`; the GoReleaser configuration, with the
  changelog grouped by commit type, the checksums, and alphas marked as
  pre-releases; the recipe `release-snapshot`; `install.yaml` resolved from the
  manifests `just deploy` applies.
- **Done when:**
  - [x] `just release-snapshot` gives an `install.yaml`, its checksum and the
    release notes, and pushes nothing.
  - [x] The image is built for `amd64` and `arm64`, and `install.yaml` names
    it by digest.
  - [x] `just lint` checks the GoReleaser configuration, and `just ci`
    passes.

**Step 2 — Release from CI, on a tag.** Pushing a tag `vX.Y.Z` runs
everything `just ci` runs, then publishes.

- **Changes:** the recipe `release`, which refuses to run outside CI; a
  workflow for tags that calls it, with only the permissions it needs; cosign
  in `mise.toml`; the image pushed to `ghcr.io/testinfected/kogg`; the image
  and the checksums signed.
- **Depends on:** step 1.
- **Done when:**
  - [x] The workflow passes `just lint`, and holds no logic of its own.
  - [x] Nothing is published when `just ci` fails: the job that publishes
    waits for it, and is the only one allowed to.
  - [x] `just release` refuses to run on a laptop.

**Step 3 — Cut `v0.1.0-alpha.1`, and close M1.** The first tag is also the
first real run of the workflow. If it fails after publishing something, the
next try is `v0.1.0-alpha.2`.

- **Changes:** the tag, pushed once a person has agreed; the README says how
  to install Kogg and how to verify a release; ADR-0010 is accepted; M1 is
  `done`, here and in the [roadmap](../roadmap.md).
- **Depends on:** step 2. GitHub may create the package as private: its
  owner then makes it public, in the settings of the package.
- **Done when:**
  - [x] The image can be pulled without signing in to GitHub.
  - [x] On a fresh Kind cluster, `kubectl apply -f` with the address of the
    released `install.yaml` installs Kogg, and the Application of the README
    gets its Deployments and its Service.
  - [x] The manager reports the version `v0.1.0-alpha.1`.
  - [x] cosign verifies the image and the checksums, with the commands the
    README gives.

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
