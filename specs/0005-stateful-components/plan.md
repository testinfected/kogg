# 0005 — Stateful components: plan

How [spec 0005](spec.md) is built. The choices that outlive the feature are
ADRs, listed in [Decisions](#decisions).

A `stateful` component becomes a StatefulSet and a Service without an
address of its own. Before it can, the controller stops knowing which
resources a `stateless` component needs: each component type says it, as
[M2 plans](../milestones/m2-real-applications.md#why-types-before-definitions).
`internal/inspect` gains the StatefulSet, and a cause for volumes that read
their claims.

What this plan says of Kubernetes was tried on Kind 1.37, with a throwaway
StatefulSet and Service.

## API

- **`ComponentType`** gains `stateful`, as `ComponentTypeStateful`.
- **`StatelessProperties` becomes `Properties`,** shared by both types, as
  `stateful` takes every property of `stateless`. It gains `volumes`. A
  struct for each type would need a union the CRD schema can't tell apart
  by the sibling `type`; definitions, in M3, give each type its own
  parameters anyway. The glossary changes with it.
- **`Volume`**, in a list keyed by `name` (`+listType=map`), at most 16:
  - `name`: a DNS label of at most 63 characters, as for a component.
  - `path`: an absolute path, by a CEL rule on `self.startsWith('/')`.
  - `size`: a `Quantity`, as for resources, above zero by a CEL rule.
  - `storageClass`: optional, a DNS subdomain. Without it, the claim names
    no class, and Kubernetes gives it the cluster's default.
  - On the list, a CEL rule that each path is used by one volume only.
    Duplicate names are refused by the list's key.

Rules on `Component`, where `type` and `properties` meet:

| Rule | CEL | Message |
| --- | --- | --- |
| Only `stateful` has volumes | `self.type == 'stateful' \|\| !has(self.properties.volumes)` | `only a stateful component has volumes` |
| The type can't change | `self.type == oldSelf.type` | `the type of a component can't change` |
| The volumes can't change | the names, sizes and storage classes of `self` and `oldSelf`, in order, are the same | `the volumes of a component can't change` |

- **Transition rules** (`oldSelf`) apply to a component only when it
  existed before. `components` is a list keyed by `name`, so the API server
  pairs each component with its earlier self. A new name is a new
  component, which is how the spec's *another component name* works.
- **The volumes are compared as written,** in order: a size rewritten
  differently, `64Mi` as `67108864`, is a change, and so is a new order,
  as the StatefulSet refuses both. Paths are left out of the comparison:
  they belong to the container, which can change.
- **The cost budget:** at most 64 components with at most 16 volumes keeps
  the rules well within it; `envtest` checks the CRD loads.

`ComponentStatus` doesn't change: `ready`, `message` and `observations`
mean the same for both types.

## Component types

### The boundary

The controller knows `stateless` in five places: `deploymentOf`,
`serviceOf`, `applyResources`, `reconciled`, and `needs`, which must agree
with `applyResources`, as the
[plan of spec 0003](../0003-application-lifecycle/plan.md#removing-leftovers)
says.
Each type now says it itself, behind one interface in
`internal/component`. As in KubeVela, a type renders and judges, and
something else reads: there, a generic engine reads back the resources a
definition rendered, and its CUE status judges them, without seeing pods.
Here, the controller reads, and a type also names the related objects it
judges from, from a closed set:

```go
// A Type renders the resources of its components, and names the related
// objects their status is judged from.
type Type interface {
    // Needs names the related objects the status of a component is judged
    // from; the controller reads those, and only those.
    Needs() []Need
    // Kinds returns an empty object of each kind the type may render,
    // whatever the component.
    Kinds() []client.Object
    // Render renders component c of the Application.
    Render(application, namespace string, c v1alpha1.Component) Rendered
}

// Rendered is a component as its type renders it. It keeps its resources,
// and judges them once applied.
type Rendered interface {
    // Resources returns the resources of the component, in the order they
    // are applied.
    Resources() []Resource
    // Report returns what the component tells about itself, from its
    // resources as applied and the related objects its type needs. It fails
    // when a resource can't be read as applied.
    Report(related Related) (Report, error)
}

// Report is what a component tells about itself once it is applied.
type Report struct {
    Status  v1alpha1.ComponentStatus // for people
    Rollout inspect.Rollout          // how far it has gone
}

// NewResource returns the resource that object names, for Kogg to apply
// configuration, which can be given an owner.
func NewResource[C Ownable[C]](object client.Object, configuration C) Resource

func (r Resource) OwnedBy(owner *meta.OwnerReferenceApplyConfiguration)
func (r Resource) Object() client.Object                     // to read it
func (r Resource) Configuration() runtime.ApplyConfiguration // what Kogg applies
func (r Resource) ReadAs(object client.Object) error         // as applied

// Need is a kind of related object a type judges from. Its value is the
// name a definition will give it.
type Need string

const (
    ReplicaSets    Need = "replicaSets"
    Pods           Need = "pods"
    Claims         Need = "claims"
    StorageClasses Need = "storageClasses"
)

// Related holds the related objects of a component, those its type needs.
type Related struct {
    ReplicaSets    []apps.ReplicaSet            // by the labels of the component
    Pods           []core.Pod                   // by the labels of the component
    Claims         []core.PersistentVolumeClaim // by the labels of the component
    StorageClasses []storage.StorageClass       // all of them
}
```

- **The set of related kinds is closed,** because the cache and the RBAC
  already close it: each kind needs its place in the cache
  ([ADR-0020](../../knowledge/decisions/0020-read-pods-through-a-filtered-cache.md),
  [ADR-0022](../../knowledge/decisions/0022-read-volume-claims-and-storage-classes.md))
  and its permissions. A new kind is a new `Need`, a field, a cache entry,
  permissions and a decision, together.
- **The type says what, the controller says how:** it reads a namespaced
  kind by the labels of the component, in the namespace of the
  Application, and a kind without a namespace whole. A type can't choose a
  selector, so it can't read the objects of another component. A need the
  controller can't read is a failure of the component.
- **`stateless`** needs `ReplicaSets` and `Pods`; **`stateful`** needs
  `Pods`, `Claims` and `StorageClasses`.
- **Types stay pure:** `Report` takes plain objects, which tests make with
  recipes, without a client, as
  [ADR-0021](../../knowledge/decisions/0021-inspect-each-kind-of-resource.md)
  wants.
- **`Rendered` keeps its resources,** such as the Deployment and the
  Service of a `stateless` component, and judges them as the API server
  stored them: the apply writes its response into each configuration, which
  `ReadAs` reads into a typed object.
- **`builtin.TypeOf(c)`** returns the type of `c`, from its `type`. It is in
  a package of its own, `internal/component/builtin`, as the types import
  `internal/component`. A type Kogg doesn't know is an error, though the
  schema refuses it: after a rollback, an Application may hold one that a
  newer Kogg stored. That component fails, and the others are deployed.
- **`applyResources`** gives each resource its owner and applies it, in
  turn, with the conflict and failure handling it has today, and stops at
  the first failure.
- **`needs(c, resource)` becomes `renders(app, c, resource)`,** which tells
  whether the type of `c` renders a resource of the kind and the name of
  `resource`, so that `needs` names only what a type judges from. It agrees
  with what is applied by construction. A type Kogg doesn't know may render
  any resource, so Kogg keeps what it can't identify.
- **`Kinds()`,** from step 2, names the kinds a type may render. The
  controller watches the kinds of every type, and looks for leftovers among
  them. What the components of an Application render isn't enough to know
  where to look: a `stateless` component that loses its ports renders no
  Service any more, and leaves one behind. A resource of a kind its type
  doesn't declare is a failure of the component, so that a forgotten kind
  shows at once. The permissions stay written by hand.
- **`removeLeftovers`** reads the Application again from the API server
  before it removes anything, and removes nothing if it changed, was
  replaced or is gone since.
- **In M3,** a definition written in CUE can declare its needs as data,
  such as `needs: ["pods", "claims"]`, with the values of `Need`, and get
  what Kogg found by inspecting them in `context`, as the
  [open questions](../../knowledge/project/open-questions.md) say.
- The first step moves only `stateless` behind the interface, and changes
  no behaviour but that of an unknown type; the names settled there.

### Shared rendering

The container of a component, with its image, command, arguments, ports,
environment, probes and resources, moves from `stateless` to
`internal/component/container`, as the plan of spec 0004 foresaw. The labels
and selector move to `internal/component`, as Services and Deployments carry
them too. `stateless` and `stateful` build their pod templates from both.

### `stateful`

A new package, `internal/component/stateful`, renders:

- **The Service**, named after the component, always: `clusterIP: None`,
  the selector of the component, and its ports when it has some. On Kind,
  `db` resolves to every replica that is ready, and `db-0.db` to the
  replica `db-0`, ports or not.
- **The StatefulSet**, named after the component:
  - `serviceName` is the name of the component;
  - `replicas`, and the pod template from `container`, each volume mounted
    at its `path`;
  - `volumeClaimTemplates`, one for each volume, in order, named after it,
    with `ReadWriteOnce`, its size as a request, and its storage class;
  - `podManagementPolicy: OrderedReady` and a `RollingUpdate` strategy,
    Kubernetes's defaults, written so the order doesn't depend on them;
  - `persistentVolumeClaimRetentionPolicy` left out: its default keeps the
    claims both when the StatefulSet is deleted and when it scales down.
- **The claims** are the StatefulSet controller's, named
  `<volume>-<component>-<n>`, as `data-db-0`. They carry the labels of the
  pod selector, `kogg.io/application` and `kogg.io/component`, and no owner:
  neither the Application nor the StatefulSet deletes them.

## Reconciliation

### What Kogg reads

For each component it applied, the controller reads from the cache what
its type needs, and nothing else: the ReplicaSets and pods of a
`stateless` component, by its labels, as for spec `0007`; the pods and
claims of a `stateful` one, by its labels, and the storage classes, whole,
as a cluster has a handful.

### Finding the cause

- **`inspect.StatefulSet(s, claims, classes, pods...)`** gives its health,
  as `inspect.Deployment` does: ready when the StatefulSet controller has
  seen the latest generation, every desired replica is updated and ready,
  and `currentRevision` is `updateRevision`, as `kstatus` judges it.
  Otherwise `N of M replicas ready`, and the cause. Its observations: the
  replicas, as `2/3`.
- **`inspect.RolloutOfStatefulSet`** gives its rollout, from `replicas`,
  `updatedReplicas` and the generation, so the Reconciling condition says
  `Rolling out db (1 of 2 replicas updated)`.
- **`inspect.PodsOfLatestStatefulSetChange(s, pods)`**: the pods whose
  label `controller-revision-hash` is the StatefulSet's `updateRevision`,
  none while the generation is unseen or the revision is empty. No
  ControllerRevision is read: the label holds its name.
- **The cause of a volume** comes first, before the scheduler's:

| What Kubernetes reports | Where | Message |
| --- | --- | --- |
| The pod is unschedulable, one of its claims is `Pending`, and the storage class of the claim doesn't exist | the condition `PodScheduled` of the pod; the claim, by the `persistentVolumeClaim` of a volume of the pod; the storage classes | `volume "data" can't be bound: storage class "fast" not found` |
| The pod is unschedulable, and one of its claims is `Pending` for another reason | the same condition; the claim | `volume "data" can't be bound` |

A `Pending` claim isn't enough: on Kind, the claim of a healthy replica
stays `Pending` for more than a second while its volume is made. The pod
has no condition `PodScheduled` then, whereas it is `False`, with the
reason `Unschedulable`, when the storage class doesn't exist.

On Kind, the pod of a claim whose class doesn't exist is unschedulable,
with `0/1 nodes are available: pod has unbound immediate
PersistentVolumeClaims. not found`. The claim's status says only
`Pending`, and only its event says `storageclass.storage.k8s.io
"does-not-exist" not found`. Kogg reads no events, so it checks the class
itself. The volume is named as the component names it, from the name of
the pod's volume.

### A replica that never started

With `OrderedReady`, the StatefulSet controller waits for a pod that never
started to be ready before it replaces it, even when the template has
changed since. Tried on Kind, with Kubernetes 1.35 and 1.37:

| The pod of the replica | After the template is fixed |
| --- | --- |
| Its container exits, again and again | The pod is replaced, and the replica is ready |
| Its image can't be pulled | The pod stays, in `ErrImagePull`; `updateRevision` moves on, and no pod has it |

The second is likely for every pod that stays `Pending`, such as for a
missing Secret; step 7 checks them. Such a component would also lose its
cause, as no pod is of its latest change. So the controller deletes the pod
of a replica when all of these hold:

- the pod is `Pending`, so none of its containers ever ran;
- it isn't of the StatefulSet's `updateRevision`, and the StatefulSet
  controller has seen the latest generation;
- the StatefulSet controls it, and it isn't being deleted already.

The StatefulSet controller then makes the pod again, from the fixed
template, with the same name and claims. The type stays pure: it says which
pods to delete, and the controller deletes them. Kogg only reads pods today
(ADR-0020), so deleting one is a decision of its own, an ADR written with
step 7.

### Watches and cache

- **One table for the needs,** in the controller, from step 8: the kind
  each `Need` names, whether only the objects of components are read, by
  their label, and whether it is watched. The filters of the cache, the
  watches and what is listed for a component come from it. A kind forgotten
  in the cache or the watches would otherwise go unnoticed: Kogg would hold
  every object of that kind in the cluster, or report an old status. The
  fields of `Related` and the permissions stay written by hand.
- **Claims** join the cache restricted to the label `kogg.io/component`,
  which the StatefulSet controller copies to them from the selector, and a
  watch maps each to the Application of its label `kogg.io/application`,
  so a claim that binds clears its cause.
- **Storage classes** are cached whole, and not watched: a class created
  later lets its claim bind, which the claim's watch sees.
- **StatefulSets** are owned, as Deployments are, and watched for a
  foreign one in the way of a component. Both come from the `Kinds` of the
  types.
- These extend
  [ADR-0020](../../knowledge/decisions/0020-read-pods-through-a-filtered-cache.md)
  to two new kinds, in a new ADR,
  [ADR-0022](../../knowledge/decisions/0022-read-volume-claims-and-storage-classes.md).

### Permissions

- `statefulsets` of `apps`: the verbs Deployments have.
- `pods`: `delete`, besides reading them, for
  [a replica that never started](#a-replica-that-never-started).
- `persistentvolumeclaims`: `get`, `list` and `watch`, never `create`,
  `update` or `delete`. Kogg can't delete a volume: the RBAC says what the
  spec promises.
- `storageclasses` of `storage.k8s.io`: `get`, `list` and `watch`.

### What doesn't change

- **Deleting an Application:** the garbage collector deletes the
  StatefulSet and the Service, and leaves the claims, which have no owner.
  No finalizer.
- **Conflicts and failed applies** behave as for `stateless`: a foreign
  StatefulSet or Service is reported as a conflict, and an apply the API
  server refuses is a failure of the component.
- **Status writes** only when it changes (ADR-0016).

## Integration points

- **The StatefulSet controller** creates the claims and the pods, in order,
  and keeps the claims as its retention policy says.
- **The storage provisioner** of the cluster, `rancher.io/local-path` on
  Kind, with `WaitForFirstConsumer`, binds a claim once its pod is
  scheduled. Its class is `standard`, the default.
- **CoreDNS** gives the replicas their names through the Service without an
  address of its own.

## Tests

| Level | What | Where |
| --- | --- | --- |
| Unit | The StatefulSet and Service of a component, with and without ports and volumes; the container moved to `container`, its tests with it | `internal/component/stateful`, `internal/component/container` |
| Unit | The needs of each type, and the status of a rendered component from its resources as applied and a `Related` made with recipes; `renders` for each kind and name | `internal/component/stateless`, `internal/component/stateful`, `internal/application` |
| Unit | The health, rollout and observations of a StatefulSet, its pods of the latest change, the cause of a pending claim with and without its class, and its rank before the scheduler's | `internal/inspect` |
| Unit | The schema's rules: volumes only on `stateful`, paths, sizes, names; the type and the volumes that can't change, a path that can | `api/v1alpha1`, with the envtest of the CRD as for spec `0004` |
| Integration (envtest) | A `stateful` component is applied as a StatefulSet and a Service; a claim that binds changes the message; a removed `stateful` component leaves its claims, and its StatefulSet is a leftover. Envtest runs no StatefulSet controller: the tests create the claims and write the statuses. | `internal/application` |
| Acceptance (Kind) | The four fixtures of the spec | `test/acceptance` |

- **Test data:** `AStatefulSet` and `AClaim` recipes in `internal/apitest`,
  with states that read as sentences, such as `Pending` and `Bound`.
- **Acceptance steps** to add, as the fixtures need them:
  - `the StatefulSets are:` and `there are no StatefulSets`;
  - `the volumes are:`, over the claims of the namespace, with the columns
    a scenario names: `name`, `size`, `storage class`, `application`,
    `component`;
  - `the pods of the component "…" are:`;
  - `the replica "…" writes|wrote "…" to "…"`, by `kubectl exec`;
  - `the pod "…" is deleted`;
  - `the container of the StatefulSet "…" has the volumes:`;
  - an `address` column for `the Services are:`, `none` for a Service
    without an address of its own;
  - `the application developer deleted the Application "…", waiting for its
    resources to go`, the past of the existing step.
- **Scenarios clean up** by deleting their namespace, as today, which also
  deletes its claims and their volumes.

## Decisions

Relies on:

- [ADR-0007](../../knowledge/decisions/0007-write-resources-with-server-side-apply.md):
  server-side apply of the StatefulSet and Service.
- [ADR-0008](../../knowledge/decisions/0008-validate-with-the-crd-schema.md):
  the rules on volumes and on changes, in the CRD schema.
- [ADR-0015](../../knowledge/decisions/0015-ownership-and-labels.md): what
  the Application owns, and the labels that find the claims.
- [ADR-0017](../../knowledge/decisions/0017-remove-what-an-application-no-longer-needs.md):
  a removed component's StatefulSet is a leftover; its claims, which the
  Application doesn't control, are not.
- [ADR-0020](../../knowledge/decisions/0020-read-pods-through-a-filtered-cache.md)
  and
  [ADR-0021](../../knowledge/decisions/0021-inspect-each-kind-of-resource.md):
  the cache, and the inspection of each kind.

Extracted from this plan:

- [ADR-0022](../../knowledge/decisions/0022-read-volume-claims-and-storage-classes.md),
  proposed: read the claims of components through the filtered cache, and
  the storage classes whole, never writing either. To accept when the
  feature is closed.
