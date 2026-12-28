# 0002 — Application status: plan

How [spec 0002](spec.md) is built, on top of the controller of
[spec 0001](../0001-application-components/plan.md). The choices that
outlive the feature are ADRs, linked where they apply and listed in
[Decisions](#decisions).

## API

The `Application` of `kogg.io/v1alpha1` gets a status subresource, a
`Ready` column and the types below, in `api/v1alpha1`.

```go
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
type Application struct {
    metav1.TypeMeta   `json:",inline"`
    metav1.ObjectMeta `json:"metadata,omitempty"`

    Spec   ApplicationSpec   `json:"spec"`
    Status ApplicationStatus `json:"status,omitempty"`
}

type ApplicationStatus struct {
    // The generation of the Application this status describes.
    ObservedGeneration int64 `json:"observedGeneration,omitempty"`

    // +listType=map
    // +listMapKey=type
    Conditions []metav1.Condition `json:"conditions,omitempty"`

    // +listType=map
    // +listMapKey=name
    Components []ComponentStatus `json:"components,omitempty"`
}

type ComponentStatus struct {
    Name    string `json:"name"`
    Ready   bool   `json:"ready"`
    Message string `json:"message,omitempty"`

    // Facts for people to read, chosen by the component type.
    Observations map[string]string `json:"observations,omitempty"`
}
```

A custom column replaces the default ones, so `Age` is declared again.
`kubectl get applications` then shows `NAME`, `READY` and `AGE`, as in the
spec.

### Conditions

Condition types and reasons are constants in `api/v1alpha1/conditions.go`,
so tools and tests use the same names. A condition that is false under
the rules of the spec is removed, not set to `False`, except `Ready`,
which is always present
([ADR-0016](../../knowledge/decisions/0016-report-status-with-kstatus-conditions.md)).

| Condition | Status | Reason | Message |
| --- | --- | --- | --- |
| `Ready` | `True` | `ComponentsReady` | `All components are ready` |
| `Ready` | `False` | `ComponentsNotReady` | `Components not ready: web, mailer` |
| `Ready` | `False` | `ResourceConflict`, when a component has a conflict | `Components not ready: web` |
| `Reconciling` | `True` | `Progressing` | `Rolling out web (1 of 2 replicas updated)`, or `Rolling out web (1 of 1 replicas updated, 1 old replica left)` while pods of an older template remain once all are updated; each component that rolls out is named, in the order of the Application: `Rolling out web (1 of 2 replicas updated), mailer (0 of 1 replicas updated)` |
| `Reconciling` | `True` | `ApplyFailed`, when a resource failed to apply; it comes before `Progressing` | `Failed to apply mailer: Deployment: <cause>`; each component that failed is named |
| `Stalled` | `True` | `ResourceConflict` | `Deployment "web" exists and the Application doesn't control it` |

Each condition carries the generation it describes. Components are named
in the order of the Application. `Reconciling` and `Stalled` are never
both set: with a conflict, the Application is stalled whatever its other
components do, as it can't become ready until someone acts. An apply that
fails meanwhile is still logged and retried. The message of `Stalled` names
the conflict of each component, separated by commas.

### Example resources

There are no example resources yet. The status is shown in the spec and
checked by the fixtures.

## Reconciliation

The controller of spec 0001 keeps its flow and learns what it observes
while applying. Readiness of `stateless` is computed in
`internal/component/stateless`, and the conditions of the Application in
`internal/application`. Both are pure functions, unit-tested.

### Flow

1. Get the Application. If it is gone, stop.
2. For each component, as in spec 0001, check ownership, then apply its
   Deployment and its Service. Keep what each one shows:
   - a **conflict**: the kind and name of the foreign resource;
   - a **failure**: the kind of the resource that failed to apply, and the
     cause. It doesn't stop the next component;
   - otherwise the **Deployment returned by the apply**. Server-side apply
     returns the stored object, with the new `metadata.generation` and the
     status the Deployment controller last wrote, so a change that hasn't
     rolled out yet shows as such. The cache would still show the previous
     Deployment, and a stale `observedGeneration` there would read as rolled
     out.
3. Compute what each component tells about itself: its status with
   `stateless.Status` and its rollout with `stateless.RolloutOf`, or its
   conflict or failure. Then compute the Application's
   status from them and the existing conditions, so that
   `lastTransitionTime` only moves when a condition changes
   (`meta.SetStatusCondition`).
4. If the status differs from the stored one, write it to the status
   subresource with a merge patch and an optimistic lock. An Application
   read from a stale cache fails the patch with a conflict. That is no
   error: the newer Application is on its way to the cache, and its arrival
   reconciles it again, so the reconciliation ends quietly.
5. Return the failures of step 2, if any, after the status is written, so
   they are retried with backoff. A conflict isn't retried: the
   [watches](#watches) tell when it goes away.

Writing the status changes the Application, which reconciles it again.
That reconciliation computes the same status and writes nothing, so the
loop ends.

**Later:** what a reconciliation found could become a type of its own,
such as `reconciliation`, holding what each component told and the error
to return. The status would be computed from it, and `Reconcile` would
return its error, rather than passing a list of components with an error
beside it. Each component carries its own conflict and failure for now;
the type is worth it once the result grows further.

### Readiness of a `stateless` component

`stateless.Status(component, deployment)` returns the `ComponentStatus`,
and `stateless.RolloutOf(deployment)` the `Rollout` of the Deployment,
which tells whether it is `Done` and says how far it has gone: one
function per intention. The zero `Rollout` is done, so a component that
reports none has rolled out. With `desired` the replicas of the
Deployment's spec, `old` the pods left of an older template,
`status.replicas` less `status.updatedReplicas`, and `ready` the
available ones of the latest template, `status.availableReplicas` less
`old`, never below zero:

| Fact | Rule |
| --- | --- |
| Rolled out | `status.observedGeneration` ≥ `metadata.generation`, `status.updatedReplicas` equals `desired`, and `old` is zero: every pod runs the latest template, available or not |
| Ready | Rolled out, and `status.availableReplicas` equals `desired`. Zero desired replicas is ready once rolled out |
| Message, when not ready | `ready` of `desired`, such as `1 of 2 replicas ready`, which spec `0007` ends with why the pods don't run |
| `observations.replicas` | `ready/desired`, such as `1/2` |
| `observations.address` | `web.demo.svc.cluster.local`, only when the component is exposed |

A replica is counted as ready when it is available: with Kogg's
Deployments, whose `minReadySeconds` is 0, the two are the same.
The address assumes the cluster domain `cluster.local`. Making it
configurable waits until a cluster needs it.

A conflict on the Deployment or the Service makes the component not ready,
with the message `<Kind> "<name>" exists and the Application doesn't
control it`, and no observations. When both are foreign, the component reports
the Deployment first, and the Service once the Deployment is resolved. The
warning event of spec 0001 stays, recorded when the status doesn't report
the conflict yet, rather than each time the foreign resource changes.

### Watches

- `For(Application)`, `Owns(Deployment)` and `Owns(Service)`, as in spec
  0001: the status follows its Deployments as their controller updates
  them, without a requeue.
- **Foreign resources:** a foreign Deployment or Service has no owner
  reference to the Application it blocks, so `Owns` doesn't tell that
  Application when it goes away. The controller also maps every Deployment
  and Service to the Applications of its namespace that have a component of
  its name, whoever controls it: the resource of another Application is
  foreign too. It goes through the Applications of the namespace in the
  cache. A field index on the names of the components would save that, but
  creating one needs the API server before the manager starts, so Kogg
  would exit rather than serve its probes when it can't reach it; it can
  come once a namespace is large enough to need it. The informers are the
  ones `Owns` already started, so this costs no new watch on the API
  server. For the Application that controls the resource, the queue merges
  the request with the one of `Owns`. A stalled Application is also
  reconciled when the resource in its way changes: it finds the same
  conflict and writes no status.

### RBAC

One rule is added to the ClusterRole of spec 0001:

| Resource | Verbs |
| --- | --- |
| `applications.kogg.io/status` | get, patch |

## Integration points

- **The Deployment controller** writes the status that readiness is
  computed from. Envtest has no Deployment controller: the integration
  tests write the Deployment's status themselves.
- **`kubectl wait --for=condition=Ready`** and the `Ready` column read the
  `Ready` condition.
- **Tools built on `kstatus`**, such as Flux, read `Reconciling` and
  `Stalled` together with `observedGeneration`.

## Tests

| Level | What | Where |
| --- | --- | --- |
| Unit | Readiness of `stateless` from Deployment states: ready, rolling out, pods unavailable, zero replicas, stale `observedGeneration`, observations and address | `internal/component/stateless`, then `internal/inspect` (spec `0007`) |
| Unit | Conditions of the Application from component statuses: all ready, not ready, conflict, rolling out, apply failed; `Reconciling` and `Stalled` never both set; `lastTransitionTime` kept when nothing changes | `internal/application` |
| Integration (envtest) | Status written with `observedGeneration`; the status follows a Deployment status written by the test; an apply denied by an admission policy is reported and retried; a foreign Deployment or Service stalls the Application, and its deletion lets the component deploy; the CRD's columns | `internal/application`, `api/v1alpha1` |
| Acceptance (Kind) | All fixtures of the spec | `test/acceptance` |

**Acceptance steps**, in the `application` package unless stated:

- `the Application "…" is ready` and `is not ready, with the reason "…" and
  a message containing "…"`, which wait for the `Ready` condition of the
  latest generation.
- `is reconciling, with the reason "…" and a message containing "…"`,
  which waits for the `Reconciling` condition of the latest generation.
- `is stalled, with the reason "…"`, `is not stalled` and `is not
  reconciling`, which wait for the Application to settle on its latest
  generation, then check the condition.
- `the components of the Application "…" are:`, where the `message`
  column is checked only when the table has it.
- `the component "…" of the Application "…" is ready` and `is not ready,
  with a message containing "…"`, added by spec `0007`, so that a scenario
  checks one component without the cause at the end of its message.
- `the observations of the component "…" of the Application "…" are:`, where
  `<namespace>` stands for the namespace of the scenario.
- `the status of the Application "…" describes its latest generation`.
- `the application developer lists the Applications` and `they see:`,
  which read the Table that `kubectl get` reads, through the API, without
  running `kubectl`.
- `the Deployment "…" is deleted`, in the `deployment` package.

The steps that already exist, such as `the Deployment "…" created without
Kogg, running "…"` and `the Deployments are:`, are reused. The image
`nginx:1.27` is already loaded by `just test-images`. The images under
`registry.invalid` never resolve, so their pods stay unavailable.

## Decisions

Relies on:

- [ADR-0003](../../knowledge/decisions/0003-clean-slate-oam-runtime.md):
  KubeVela's status shape where nothing argues against it.
- [ADR-0006](../../knowledge/decisions/0006-test-levels-and-acceptance-harness.md):
  test levels, Godog on Kind.
- [ADR-0007](../../knowledge/decisions/0007-write-resources-with-server-side-apply.md):
  server-side apply and foreign resources, which become a conflict in the
  status.
- [ADR-0013](../../knowledge/decisions/0013-test-assertions-with-gomega.md):
  assertions and waits.
- [ADR-0015](../../knowledge/decisions/0015-ownership-and-labels.md):
  ownership from the controller owner reference.

Extracted from this plan:

- [ADR-0016](../../knowledge/decisions/0016-report-status-with-kstatus-conditions.md):
  report status with the `Ready`, `Reconciling` and `Stalled` conditions
  that `kstatus` reads, set only when true except `Ready`, and written by
  Kogg alone, only when it changes.
