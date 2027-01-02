# 0005 — Stateful components: tasks

## Rules

Every step follows the step rules of ADR-0002 and meets the definition of
done in `knowledge/conventions/definition-of-done.md`, and is sized as
`knowledge/conventions/sizes.md` says. In this spec, also:

- **Outside-in:** a step starts by removing the `@wip` tag from the
  scenarios it covers and running them, then goes down through the envtest
  and unit tests ([plan](plan.md#tests)). The first step to cover part of a
  fixture moves its tag from the feature to the scenarios still to come.
- **A kind is judged only from what its causes use so far:** its row in
  `inspect.JudgedFrom`, a field in `Related`, a place in the cache and
  permissions come together, in the step whose cause uses them.
- **Stateless components don't change:** their fixtures and tests pass at
  every step, with no change to what they expect.
- **No release between steps 2 and 5:** until step 5, a change to the
  storage or the type of a component is accepted, then fails when Kogg
  applies it.

## Decisions to make

| Decision | Proposal | Needed by |
| --- | --- | --- |
| The names of the interface | Decided in step 1.1: those of the [plan](plan.md#the-boundary), `Type`, `Render`, `Rendered`, `Report`, `Related`. `Needs` went away in step 2.2 | step 1 |
| How a scenario writes to the volume of a replica | `kubectl exec`, as the [plan](plan.md#tests) says | step 3 |
| What Kogg does with a replica that never started, once its component is fixed | Decided in the [spec](spec.md#rules): Kogg deletes its pod, and the StatefulSet makes it again | step 7 |
| How a type says which pods to delete | A field of `Report`, beside `Status`, from the same `Related`; `stateless` names none | step 7 |

## Steps

| Step | Title | Size | Status |
| --- | --- | --- | --- |
| 0 | Task breakdown | XS | done |
| 1 | Component types behind one interface | L | done |
| 2 | Walking skeleton: a stateful component without volumes | L | done |
| 3 | Volumes for each replica | L | in progress |
| 4 | Keep the data | S | todo |
| 5 | Reject changes to the storage and the type | M | todo |
| 6 | Why a replica doesn't start | S | todo |
| 7 | A fix reaches a replica that never started | M | todo |
| 8 | A volume that can't be bound | L | todo |
| 9 | Close the feature | S | todo |

## Step 1 — Component types behind one interface

Two sub-steps, each its own commit: 1.1 moves code and changes no
behaviour but that of a type Kogg doesn't know, and 1.2 fixes a gap found
while writing the tests of 1.1.

### 1.1 — Move `stateless` behind the interface (M), done

The one sub-step that adds nothing to see: it moves `stateless` behind the
interface, so that step 2 adds a type and not a second path through the
controller. What shows it works is that no test of behaviour changes.

- **Covers:** no scenario; every fixture of the specs done so far keeps
  passing.
- **Changes:**
  - **Component types:** `component.Type`, `Rendered`, `Resource`, `Need`
    with `ReplicaSets` and `Pods` only, `Related`, `Report`, and
    `builtin.TypeOf`; `stateless` implements them.
  - **Controller:** `applyResources` and `removeLeftovers` go through the
    type; it reads what the type needs; `needs` becomes `renders`;
    `deploymentOf`, `serviceOf` and `reconciled` go. The struct `component`
    becomes `outcome`, and holds the `Report`.
  - **Tests:** an envtest for a change that is undone at once, which made
    KubeVela delete what an Application ran
    (`knowledge/project/kubevela-pain-points.md`), and one for a component
    whose type Kogg doesn't know, as after a rollback.
  - **Spec:** status `in-progress`, in the spec and in
    [M2](../milestones/m2-real-applications.md).
- **Depends on:** —
- **Done when:**
  - [x] No fixture and no envtest changes what it expects.
  - [x] Envtest shows that an Application changed, then changed back before
    Kogg reconciles it, keeps its resources: the same ones, by their UID.
  - [x] Envtest shows that a component of an unknown type fails, keeps its
    resources, and doesn't stop the others.
  - [x] The controller no longer imports `stateless`.
  - [x] Unit tests cover the needs of `stateless`, its report from a
    `Related` made with recipes, and `renders` for each kind and name.
  - [x] `just ci` passes.

### 1.2 — Remove nothing for a change undone meanwhile (S), done

Kogg removes leftovers from the Application it read when it started to
reconcile. When a component was missing then, and is back since, Kogg
removes what the component runs, and the next reconcile creates it again:
the component is down for a moment. KubeVela users lost running
applications to changes undone at once
(`knowledge/project/kubevela-pain-points.md`).

- **Covers:** no scenario, as its timing can't be told in a fixture.
- **Changes:**
  - **Controller:** before it removes leftovers, it reads the Application
    again from the API server, not from the cache, and removes nothing if
    its spec changed or it was replaced. The newer Application is
    reconciled in its turn. An Application without leftovers costs no
    extra read. `neededBy` becomes `renderedBy`, so that "needs" only
    means related objects.
- **Depends on:** 1.1.
- **Done when:**
  - [x] Envtest shows that a component put back while Kogg reconciles the
    Application without it keeps its resources: the same ones, by their
    UID.
  - [x] Envtest shows that nothing is removed when the Application is
    replaced or deleted meanwhile, or can't be read again.
  - [x] Envtest still shows that the resources of a removed component go.
  - [x] `just ci` passes.

## Step 2 — Walking skeleton: a stateful component without volumes

A second type through every layer: the API, the StatefulSet and the
Service, the permissions, the watch, the status and the leftovers. It has
no storage yet, and its message gives no cause. Two sub-steps, each its
own commit.

### 2.1 — Make room for a second type (M), done

- **Covers:** no scenario; every fixture of the specs done so far keeps
  passing.
- **Changes:**
  - **API:** `StatelessProperties` becomes `Properties`.
  - **Component types:** each type declares its `Kinds`, starting with
    `stateless`; the container moves to `internal/component/container`, the
    labels and selector to `internal/component`.
  - **Controller:** owns, watches and looks for leftovers among the `Kinds`
    of every type, and refuses to apply a resource of a kind its type
    doesn't declare.
- **Depends on:** step 1.
- **Done when:**
  - [x] No fixture and no envtest changes what it expects.
  - [x] The controller names no kind that a type renders, but for its
    permissions.
  - [x] A unit test shows that a resource of an undeclared kind is an error.
    The controller checks it before it applies anything, which no test
    covers: no built-in type gets it wrong.
  - [x] `just ci` passes.

### 2.2 — The `stateful` type (M), done

- **Covers:** the rules on the shared properties, the Service without an
  address, the order of the replicas, what is ready, and ownership; the
  scenario *A stateful component without ports still has its Service* of
  [`run-stateful-components.feature`](fixtures/run-stateful-components.feature).
- **Changes:**
  - **API:** `ComponentTypeStateful`.
  - **Component types:** `internal/component/stateful` renders the Service,
    then the StatefulSet, and declares both kinds. `Needs` goes away: what
    it takes to judge a resource depends on its kind, not on the type that
    renders it.
  - **Inspection:** `inspect.StatefulSet`, with its health and the replicas
    in its observations, and `inspect.RolloutOfStatefulSet`; a table of the
    kinds each kind is judged from, which replaces `Needs`: ReplicaSets and
    pods for a Deployment, nothing yet for a StatefulSet.
  - **Controller:** the permissions on `statefulsets`.
  - **Tests:** the recipe `AStatefulSet`; the column `address` of `the
    Services are:`.
- **Depends on:** 2.1.
- **Done when:**
  - [x] The scenario passes and is no longer tagged `@wip`.
  - [x] Unit tests cover the StatefulSet and the Service, with and without
    ports, and the health and rollout of a StatefulSet: an unseen
    generation, replicas not updated, not ready, and all ready.
  - [x] Envtest shows a StatefulSet whose status changes changes the
    component, a foreign StatefulSet reported as a conflict, and the
    StatefulSet of a removed component deleted, the only one of its type.
  - [x] An unchanged Application writes nothing when reconciled again.
  - [x] `just ci` passes.

## Step 3 — Volumes for each replica

Two sub-steps, each its own commit: 3.1 gives each replica its volumes, and
3.2 refuses invalid ones. Between the two, Kogg ignores the volumes of a
`stateless` component, and only the API server of the cluster refuses a
path or a name it can't use, once Kogg applies the StatefulSet.

### 3.1 — Give each replica its volumes (M), done

- **Covers:** the first two stories; the rules on names and volumes; the
  other scenarios of
  [`run-stateful-components.feature`](fixtures/run-stateful-components.feature);
  *A stateful component is ready once its replicas are* of
  [`report-stateful-status.feature`](fixtures/report-stateful-status.feature).
- **Changes:**
  - **API:** `Volume`, and `volumes` as a list keyed by `name`, of 16 at
    most: without a limit, the rule on each size costs too much for the API
    server, which refuses the CRD.
  - **Component types:** the claim templates of the StatefulSet, and the
    mounts of its container.
  - **Tests:** the steps `the StatefulSets are:`, `the volumes are:`, `the
    pods of the component "…" are:` and `the replica "…" writes "…" to
    "…"`. An Application is in place, for a `Given`, once its status
    describes its latest generation, whatever the types of its components.
    The log of a failed scenario shows its StatefulSets and claims.
- **Depends on:** step 2.
- **Done when:**
  - [x] The scenarios pass and are no longer tagged `@wip`.
  - [x] Unit tests cover no volume, one and several, with and without a
    storage class.
  - [x] The manager's role grants nothing on claims.
  - [x] An Application whose size is written another way than Kubernetes
    does, such as `1024Mi`, writes nothing when reconciled again.
  - [x] `just ci` passes.

### 3.2 — Reject invalid volumes (M)

- **Covers:** the rule on invalid volumes; the rule *Invalid volumes are
  rejected* of
  [`reject-storage-changes.feature`](fixtures/reject-storage-changes.feature).
- **Changes:**
  - **API:** the schema's rules on names, paths, sizes and storage classes,
    and the rule that only a `stateful` component has volumes.
  - **Tests:** the step `there are no StatefulSets`.
- **Depends on:** 3.1.
- **Done when:**
  - [ ] The scenarios of the rule pass and are no longer tagged `@wip`.
  - [ ] Envtest covers each rule of the schema, and a valid volume at the
    limit of each.
  - [ ] The examples of the specs done so far are still accepted.
  - [ ] `just ci` passes.

## Step 4 — Keep the data

Kubernetes keeps the claims by default, so this step mostly proves it. Any
code it needs is a sign that the plan was wrong.

- **Covers:** the third story; the rule that the data is always kept;
  [`keep-data.feature`](fixtures/keep-data.feature).
- **Changes:**
  - **Tests:** the steps `the pod "…" is deleted`, `the replica "…" wrote
    "…" to "…"`, and `the application developer deleted the Application
    "…", waiting for its resources to go`; an envtest for the claims of a
    removed component.
- **Depends on:** step 3.
- **Done when:**
  - [ ] The feature passes and is no longer tagged `@wip`.
  - [ ] Envtest shows that removing a component leaves its claims.
  - [ ] By hand on Kind: the claims have no owner, and `kubectl delete pvc`
    with Kogg's labels deletes them.
  - [ ] `just ci` passes.

## Step 5 — Reject changes to the storage and the type

The first transition rules of the CRD, which compare a component with what
it was.

- **Covers:** the fourth story; the rules on the storage and the type that
  can't change; the rest of
  [`reject-storage-changes.feature`](fixtures/reject-storage-changes.feature).
- **Changes:**
  - **API:** the rules `the type of a component can't change` and `the
    volumes of a component can't change` ([plan](plan.md#api)).
  - **Tests:** the step `the container of the StatefulSet "…" has the
    volumes:`.
- **Depends on:** step 3.
- **Done when:**
  - [ ] The feature passes and is no longer tagged `@wip`.
  - [ ] Envtest covers a volume added, removed, resized, renamed, reordered
    and given another storage class; all volumes removed, and the first
    one added; a path that changes; a new component beside an old one; and
    a component removed, then added with other volumes.
  - [ ] The API server accepts the CRD with the oldest and the newest
    supported Kubernetes: the rules stay within its cost budget.
  - [ ] `just ci` passes.

## Step 6 — Why a replica doesn't start

The causes of spec `0007`, for the pods of a StatefulSet.

- **Covers:** the rule on the message and its cause; *A replica whose
  container fails gives the cause of spec 0007* of
  [`report-stateful-status.feature`](fixtures/report-stateful-status.feature).
- **Changes:**
  - **Inspection:** `inspect.PodsOfLatestStatefulSetChange`, by the label
    `controller-revision-hash`; `inspect.StatefulSet` takes the pods, and a
    StatefulSet is judged from them.
  - **Component types:** `stateful` gives the pods to the inspection.
- **Depends on:** step 2.
- **Done when:**
  - [ ] The scenario passes and is no longer tagged `@wip`.
  - [ ] Unit tests cover a pod of an earlier change, an unseen generation,
    and an empty `updateRevision`.
  - [ ] Envtest shows a pod whose status changes changes the message of a
    `stateful` component.
  - [ ] `just ci` passes.

## Step 7 — A fix reaches a replica that never started

Found while writing these tasks, by trying it on Kind
([plan](plan.md#a-replica-that-never-started)).

- **Covers:** the rule that fixing the Application is enough; *A replica
  that never started runs once its component is fixed* of
  [`report-stateful-status.feature`](fixtures/report-stateful-status.feature).
- **Changes:**
  - **Component types:** `stateful` says which pods to delete.
  - **Controller:** deletes the pod of such a replica, under the conditions
    of the plan; the permission to `delete` pods.
  - **Knowledge:** an ADR, as Kogg only read pods until now; what
    Kubernetes does goes into the reference on its behaviour.
- **Depends on:** step 6.
- **Done when:**
  - [ ] The scenario passes on the oldest and the newest supported
    Kubernetes, and is no longer tagged `@wip`.
  - [ ] Tried on Kind: a pod that waits for a missing Secret, and one that
    can't be scheduled, once their component is fixed.
  - [ ] Envtest shows the pods left alone: one that ran, one of the latest
    change, one the StatefulSet doesn't control, and one of a `stateless`
    component.
  - [ ] `just ci` passes.

## Step 8 — A volume that can't be bound

- **Covers:** the fifth story; the rule that a volume that can't be bound
  doesn't stall; the [cause of the spec](spec.md#causes); *A component
  whose volume can't be bound says so* of
  [`report-stateful-status.feature`](fixtures/report-stateful-status.feature).
- **Changes:**
  - **Inspection:** the cause of a pending claim, ranked first, for a pod
    that is unschedulable only ([plan](plan.md#finding-the-cause)); a
    StatefulSet leads to claims too, and a claim to storage classes.
  - **Component types:** both in `Related`, and given to the inspection.
  - **Controller:** first, one table says how Kogg reads each related
    kind, and the cache, the watches and the lists come from it
    ([plan](plan.md#watches-and-cache)). Then claims in the cache by their
    label, and watched; storage classes in the cache, whole; permissions to
    `get`, `list` and `watch` both.
  - **Tests:** the recipe `AClaim`.
- **Depends on:** step 6.
- **Done when:**
  - [ ] The scenario passes, and no fixture of the spec is tagged `@wip`.
  - [ ] Unit tests cover a class that doesn't exist, one that does, a claim
    without a class, a bound claim, a pending claim whose pod isn't
    unschedulable, and the rank before the scheduler's cause.
  - [ ] Envtest shows that a claim that binds changes the message, without
    the Application being applied again.
  - [ ] The role only reads claims and storage classes.
  - [ ] By hand on Kind: once the missing storage class is created, the
    replica starts by itself; a healthy component never shows the cause
    while it starts.
  - [ ] `just ci` passes.

## Step 9 — Close the feature

- **Covers:** the spec as a whole.
- **Changes:**
  - **Spec:** status `done`, in the spec and in
    [M2](../milestones/m2-real-applications.md); the spec, plan and
    fixtures describe what was built.
  - **Knowledge:** ADR-0022 and the ADR of step 7 are accepted; the
    glossary, the overview and the reference on Kubernetes are current.
  - **Examples:** a `stateful` component in `examples/`. Its README names
    the release it runs on in the commit of that release.
- **Depends on:** steps 1 to 8.
- **Done when:**
  - [ ] No scenario of the spec is tagged `@wip`, and `just ci` passes on
    fresh clusters.
  - [ ] By hand on the Kind cluster: the PostgreSQL of the spec's example
    runs, with a storage class the cluster has, and keeps a table when its
    pod is deleted.
  - [ ] After the acceptance tests, the manager logs no reconcile error
    that repeats.
  - [ ] The bundle is current, and `just lint` passes.

An alpha release comes next, `v0.2.0-alpha.3`, as M2 plans one after each
spec. It is a commit and a tag of its own, when the user asks for it.
