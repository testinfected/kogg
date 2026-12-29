# 0007 — Startup failures: plan

How [spec 0007](spec.md) is built, on top of the status of
[spec 0002](../0002-application-status/plan.md). The choices that outlive
the feature are ADRs, listed in [Decisions](#decisions).

The component's message gains a cause, found in the pods of its latest
change. The controller reads pods and ReplicaSets, a new package
`internal/inspect` gives the health and the observations of the Deployment,
its pods and the Service, and `internal/component/stateless` picks from
them the status of the component.

What this plan says of Kubernetes was tried on Kind 1.37, with throwaway
Deployments that each failed in one way.

## API

`ComponentStatus` already has a `message`, which gains the cause after the
replicas. Its field `details` is renamed `observations`, the word of
[ADR-0021](../../knowledge/decisions/0021-inspect-each-kind-of-resource.md),
with the same entries. No one stores Applications yet, so nothing migrates
them.

## Reconciliation

### What Kogg reads

For each component it applied, the controller reads from the cache, which
costs no call to the API server; only a component that isn't ready uses
what it read:

1. **The latest ReplicaSet** of its Deployment: the one owned by the
   Deployment whose annotation `deployment.kubernetes.io/revision` is the
   Deployment's. Its label `pod-template-hash` marks the pods of the latest
   change.
2. **The pods of the component** with that hash, by the labels
   `kogg.io/application` and `kogg.io/component`
   ([ADR-0015](../../knowledge/decisions/0015-ownership-and-labels.md)).

The Deployment itself says when the ReplicaSet can't create pods: its
condition `ReplicaFailure`, with the reason `FailedCreate`, carries the
message of the API server, such as a quota that refuses them.

A ready component needs none of it, and an unseen generation, whose latest
ReplicaSet may not exist yet, gives no cause: the replicas say enough. Nor
does a Deployment without a revision, or whose latest ReplicaSet isn't in
the cache yet: Kogg can't tell which pods are of the latest change.
`inspect.PodsOfLatestChange` picks them, so that a CLI could too.

### Finding the cause

The cause is part of the *health* of the Deployment, which a new package
gives with its *observations*
([ADR-0021](../../knowledge/decisions/0021-inspect-each-kind-of-resource.md)):

- **`internal/inspect`** holds one pure function per kind of resource, over
  plain Kubernetes objects, knowing nothing of Kogg's API or of the type of
  component. Components defined in CUE will reuse it, and so may a `kogg`
  CLI ([scope](../../knowledge/project/overview.md#to-consider)).
  - **Pods:** the cause that stops a pod, or none.
  - **Deployments:** from the Deployment and its latest pods, whether it is
    ready, and if not, `N of M replicas ready` and the cause: its condition
    `ReplicaFailure` first, then the earliest cause of its pods. Its
    observations: the replicas, as `2/3`.
  - **Services:** the address inside the cluster, as an observation.
- **`internal/component/stateless`** turns the health of its Deployment
  into the readiness and message of the component, and shows the
  observations of its Deployment and Service.

The readiness, rollout and replicas of a Deployment and the address of a
Service move from `stateless` to `inspect`, unchanged, before the first
cause. `Status` takes the pods:

```go
func Status(c v1alpha1.Component, deployment *apps.Deployment,
    service *core.Service, pods ...core.Pod) v1alpha1.ComponentStatus
```

Each pod that isn't ready gives the first cause that applies, in this order;
then the component gives the earliest among its pods, the first pod by name
among equals, so the message doesn't change with the order of the list:

| Cause | Where Kubernetes says it | Message |
| --- | --- | --- |
| Pods can't be created | Deployment: condition `ReplicaFailure` | `pods can't be created:` and the message, without `pods "…" is forbidden:` |
| Pods can't be scheduled | Pod: condition `PodScheduled` false, reason `Unschedulable` | `pods can't be scheduled:` and the message, up to `. preemption:` |
| Image can't be pulled | Container waiting: `ErrImagePull`, `ImagePullBackOff` or `InvalidImageName` | `image "…" can't be pulled`, with the image of the container, then why from the message, as containerd words it: ending with `: not found` gives `: not found`; `no such host`, `connection refused` or `i/o timeout` give `: registry unreachable`; `401 Unauthorized`, `403 Forbidden` or `pull access denied` give `: not found, or access refused`. Any other wording gives the image alone |
| Secret, ConfigMap or key missing | Container waiting: `CreateContainerConfigError` | rewritten from the message: `secret "x" not found` gives `Secret "x" not found`, `couldn't find key k in Secret ns/x` gives `key "k" not found in Secret "x"`, and the same for ConfigMaps |
| Command can't start | Container waiting: `RunContainerError` or `CreateContainerError`, or ended: `StartError` | `the container can't start:` and the message, from `error during container init:` on when it says so |
| Memory | Container ended: `OOMKilled` | `the container goes over its memory limit, and is restarted` |
| Exit | Container ended, any other reason | `the container exits with code N, and is restarted` |
| Readiness | Container running, not ready | `its readiness probe fails` |

- **A container that ended** is read from its current state when it is
  `terminated`, as on Kubernetes 1.37 during the back-off, or from its last
  state when it waits with `CrashLoopBackOff`, as older versions show.
  Never from the last state of a running container: that one ended before,
  and may have recovered since.
- **A container that waits for another reason,** such as
  `ContainerCreating`, or a pod that isn't scheduled yet, gives no cause: it
  is still starting.
- **A message of Kubernetes that Kogg doesn't recognise** is quoted as it
  is, rather than lost: the kubelet and the container runtime word them,
  not the API. The unit tests pin the wordings seen on Kind. An image that
  can't be pulled is the exception: its message names addresses and
  servers, too long to quote, so the image alone is given.
- **Each cause has its rank,** its place in the table, so that the
  component takes the lowest among its pods, after sorting them by name.

### Watches and cache

Following
[ADR-0020](../../knowledge/decisions/0020-read-pods-through-a-filtered-cache.md):

- **The cache** of the manager holds only the pods and ReplicaSets labelled
  `kogg.io/component`, set with `cache.Options.ByObject` by
  `application.CacheOptions`, which both `cmd/kogg` and the manager of the
  envtests use. Step 1 filters the pods; the ReplicaSets join with step 5.
- **A watch on pods** maps each pod to the Application of its label
  `kogg.io/application`, in its namespace. The Deployment's own watch
  already brings the condition `ReplicaFailure`.
- **No watch on ReplicaSets:** a new ReplicaSet changes its Deployment's
  status, which reconciles the Application, and its pods follow.

### Permissions

`get`, `list` and `watch` on `pods` and on `apps` `replicasets`, from
markers next to the others in `internal/application/controller.go`. Still
none on Secrets or ConfigMaps, and no `pods/log`.

### What doesn't change

- **The conditions:** `Ready` keeps the reason `ComponentsNotReady` and
  names the components; `Reconciling` and `Stalled` behave as before.
- **The status is written only when it changes**
  ([ADR-0016](../../knowledge/decisions/0016-report-status-with-kstatus-conditions.md)):
  a container that crashes again gives the same message, so the reconciles
  its restarts start write nothing.
- **Conflicts and failed applies** keep their messages: the component has
  no pods of its own to read.

## Integration points

- **The kubelet and the container runtime** write why a container waits or
  ended, in words that may change between versions: a cause Kogg doesn't
  recognise falls back to their message.
- **The scheduler** writes why a pod has no node, with counts that depend
  on the cluster, which the fixtures match only in part.
- **The Deployment controller** copies the failure of its ReplicaSet to the
  condition `ReplicaFailure`.
- **Quotas and admission policies** that refuse pods are reported through
  that condition: Kogg's apply of the Deployment succeeds, only its pods
  are refused.

## Tests

| Level | What | Where |
| --- | --- | --- |
| Unit | Each cause of a pod in that state; a container that waits for nothing wrong; a running container with an old last state; a message Kogg doesn't recognise. For a Deployment: the order among its pods, equal causes, `ReplicaFailure` before the causes of its pods, the cause at the end of the message, and the tests of readiness, rollout, replicas and address moved from `stateless` | `internal/inspect` |
| Unit | The status and observations of a component, from the inspections of its Deployment and Service | `internal/component/stateless` |
| Integration (envtest) | A pod of the latest ReplicaSet whose status changes changes the message without the Application being applied again; a pod of an older ReplicaSet changes nothing. Envtest runs no kubelet and no Deployment controller, so the tests create the ReplicaSet and the pod and write their status. A cache made from `CacheOptions` holds no pod without the label. | `internal/application` |
| Acceptance (Kind) | Both fixtures of the spec, and the changed message of spec `0002` | `test/acceptance` |

- **Test data:** the `aDeployment` recipe moves from the tests of
  `stateless` to `internal/apitest`, as the tests of `inspect` need it too;
  so does an `APod` recipe, with its facts `PodName`, `PodImage` and
  `WaitingReason`, as the tests of `inspect`, `stateless` and the
  controller need it.
- **Nested recipes in `mint`,** a refactoring right after step 1: an
  attribute whose value is an `Order[V]`, which the recipe mints with
  `f.Mint(a, otherwise)` when the outer order is minted, and
  `AListOf(orders...)`, an order for a list, minted by `f.Mint` too. A
  recipe is reused inside another, such as a container inside a pod, and
  orders stay shareable, since each `Mint` makes fresh values.
  `TheSame(value)` is an order that always gives a value a test already
  has, such as an object read from the API server: it ignores the facts it
  is given, and every mint shares the value; a `TheSameListOf` for a list
  of such values waits until a test needs one. The pods of `inspect` and
  the components of an Application in the tests move to it, a container
  as a pair of its spec and its status, minted by `AContainer`.
- **Acceptance steps** to add, in the `application` package, both with
  step 1, where spec `0002`'s scenario checks only the readiness of its
  components and leaves the cause to this spec:
  - `the component "…" of the Application "…" is ready`.
  - `the component "…" of the Application "…" is not ready, with a message
    containing "…"`, also for causes that quote Kubernetes.
  - `the namespace allows no pods`, which creates a `ResourceQuota` of zero
    pods, in a new `namespace` package.
- **Spec `0002`** changes with the first step: in `report-readiness.feature`,
  the component whose image doesn't exist reports why, and
  `report-details.feature` becomes `report-observations.feature`, with the
  step `the observations of the component "…" of the Application "…" are:`.

## Decisions

Relies on:

- [ADR-0015](../../knowledge/decisions/0015-ownership-and-labels.md): the
  labels that select the pods of a component.
- [ADR-0016](../../knowledge/decisions/0016-report-status-with-kstatus-conditions.md):
  conditions, and a status written only when it changes.

Extracted from this plan:

- [ADR-0020](../../knowledge/decisions/0020-read-pods-through-a-filtered-cache.md),
  accepted when the feature closed: read pods and ReplicaSets through a
  cache of what Kogg labels.
- [ADR-0021](../../knowledge/decisions/0021-inspect-each-kind-of-resource.md),
  accepted when the feature closed: inspect each kind of Kubernetes
  resource in `internal/inspect`, for its health and its observations.
