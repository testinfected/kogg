# 0007 — Startup failures: plan

How [spec 0007](spec.md) is built, on top of the status of
[spec 0002](../0002-application-status/plan.md). The choices that outlive
the feature are ADRs, listed in [Decisions](#decisions).

The component's message gains a cause, found in the pods of its latest
change. The API doesn't change: the controller reads pods and ReplicaSets,
a new package `internal/health` describes the health of the Deployment and
its pods, and `internal/component/stateless` turns it into the status of
the component.

What this plan says of Kubernetes was tried on Kind 1.37, with throwaway
Deployments that each failed in one way.

## API

No change. `ComponentStatus` already has a `message`, which gains the cause
after the replicas, and the CRD stays the same.

## Reconciliation

### What Kogg reads

For a component that isn't ready, the controller reads, from the cache:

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
ReplicaSet may not exist yet, gives no cause: the replicas say enough.

### Finding the cause

The cause is part of the *health* of the Deployment, which a new package
describes
([ADR-0021](../../knowledge/decisions/0021-describe-the-health-of-each-kind-of-resource.md)):

- **`internal/health`** holds one pure function per kind of resource, over
  plain Kubernetes objects, knowing nothing of Kogg's API or of the type of
  component. Components defined in CUE will reuse it, and so may a `kogg`
  CLI ([scope](../../knowledge/project/overview.md#to-consider)).
  - **Pods:** the cause that stops a pod, or none.
  - **Deployments:** from the Deployment and its latest pods, whether it is
    ready, and if not, `N of M replicas ready` and the cause: its condition
    `ReplicaFailure` first, then the earliest cause of its pods. The
    readiness and the rollout of a Deployment move here from `stateless`,
    unchanged, before the first cause.
- **`internal/component/stateless`** turns the health of its Deployment
  into the status of the component, with its details. `Status` takes the
  pods:

```go
func Status(c v1alpha1.Component, deployment *apps.Deployment,
    pods []core.Pod) v1alpha1.ComponentStatus
```

Each pod that isn't ready gives the first cause that applies, in this order;
then the component gives the earliest among its pods, the first pod by name
among equals, so the message doesn't change with the order of the list:

| Cause | Where Kubernetes says it | Message |
| --- | --- | --- |
| Pods can't be created | Deployment: condition `ReplicaFailure` | `pods can't be created:` and the message, without `pods "…" is forbidden:` |
| Pods can't be scheduled | Pod: condition `PodScheduled` false, reason `Unschedulable` | `pods can't be scheduled:` and the message, up to `. preemption:` |
| Image can't be pulled | Container waiting: `ErrImagePull`, `ImagePullBackOff` or `InvalidImageName` | `image "…" can't be pulled`, with the image of the container |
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
  not the API. The unit tests pin the wordings seen on Kind.

### Watches and cache

Following
[ADR-0020](../../knowledge/decisions/0020-read-pods-through-a-filtered-cache.md),
proposed:

- **The cache** of the manager holds only the pods and ReplicaSets labelled
  `kogg.io/component`, set in `cmd/kogg` with `cache.Options.ByObject`.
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
| Unit | Each cause of a pod in that state; a container that waits for nothing wrong; a running container with an old last state; a message Kogg doesn't recognise. For a Deployment: the order among its pods, equal causes, `ReplicaFailure` before the causes of its pods, the cause at the end of the message, and the tests of readiness and rollout moved from `stateless` | `internal/health` |
| Unit | The status and details of a component, from the health of its Deployment | `internal/component/stateless` |
| Integration (envtest) | A pod of the latest ReplicaSet whose status changes changes the message without the Application being applied again; a pod of an older ReplicaSet changes nothing. Envtest runs no kubelet and no Deployment controller, so the tests create the ReplicaSet and the pod and write their status. | `internal/application` |
| Acceptance (Kind) | Both fixtures of the spec, and the changed message of spec `0002` | `test/acceptance` |

- **Test data:** the `aDeployment` recipe moves from the tests of
  `stateless` to `internal/apitest`, as the tests of `health` need it too;
  an `aPod` recipe and its facts go in the tests of `internal/health`,
  until a second package needs them.
- **Acceptance steps** to add:
  - `the component "…" of the Application "…" is not ready, with a message
    containing "…"`, in the `application` package, for causes that quote
    Kubernetes.
  - `the namespace allows no pods`, which creates a `ResourceQuota` of zero
    pods, in a new `namespace` package.
- **Spec `0002`** changes with the first step: in `report-readiness.feature`,
  the component whose image doesn't exist reports why.

## Decisions

Relies on:

- [ADR-0015](../../knowledge/decisions/0015-ownership-and-labels.md): the
  labels that select the pods of a component.
- [ADR-0016](../../knowledge/decisions/0016-report-status-with-kstatus-conditions.md):
  conditions, and a status written only when it changes.

Extracted from this plan:

- [ADR-0020](../../knowledge/decisions/0020-read-pods-through-a-filtered-cache.md),
  proposed: read pods and ReplicaSets through a cache of what Kogg labels.
  To accept when the feature is closed.
- [ADR-0021](../../knowledge/decisions/0021-describe-the-health-of-each-kind-of-resource.md),
  proposed: describe the health of each kind of Kubernetes resource in
  `internal/health`. To accept when the feature is closed.
