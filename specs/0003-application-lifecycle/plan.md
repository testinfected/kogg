# 0003 — Application lifecycle: plan

How [spec 0003](spec.md) is built, on top of the controller of
[spec 0001](../0001-application-components/plan.md) and the status of
[spec 0002](../0002-application-status/plan.md). The choices that outlive
the feature are ADRs, listed in [Decisions](#decisions).

Much of the spec already works: server-side apply changes the resources of a
component, the watches undo changes made by hand, and owner references
delete the resources of a deleted Application. What is new is:

- removing what the Application no longer needs;
- saying so in the status when that fails;
- leaving alone an Application that is being deleted.

## API

No type or field changes. `api/v1alpha1/conditions.go` gets one reason,
`RemoveFailed`, for `Ready` and `Reconciling`.

| Condition | Status | Reason | Message |
| --- | --- | --- | --- |
| `Reconciling` | `True` | `RemoveFailed`, when a resource couldn't be removed; it comes before `Progressing` | `Failed to remove Service "api": <cause>`; each resource is named, separated by commas |
| `Ready` | `False` | `RemoveFailed`, when all components are ready but a resource couldn't be removed | `All components are ready, but failed to remove Service "api": <cause>`; each resource is named, as for `Reconciling` |

- **When components aren't ready either**, `Ready` keeps the reason
  `ComponentsNotReady` and its message: it says first what keeps the
  application from running. `Reconciling` still says what couldn't be
  removed.
- **`RemoveFailed` never meets `ApplyFailed` or `ResourceConflict`**, as
  nothing is removed until every component is applied.

## Reconciliation

### Flow

The flow of spec 0002, with steps 2 and 4 added:

1. Get the Application. If it is gone, stop.
2. **If it is marked for deletion, stop.** The garbage collector deletes
   its resources ([Deleting an Application](#deleting-an-application)).
3. Apply the resources of each component, and keep its conflict or failure.
4. **If no component has a conflict or a failure, remove the leftovers**
   ([Removing leftovers](#removing-leftovers)), and keep each failure.
5. Compute the status, and write it if it changed. An Application deleted
   meanwhile has no status to write, which is no failure.
6. Return the failures of steps 3 and 4, so they are retried with backoff.

What a reconciliation found is now more than a list of components, so it
becomes the type spec 0002 had in mind: a `reconciliation` holds the
components and the removal of each leftover, failed or not. The status is
computed from it, and it gives the error to return.

### Removing leftovers

A leftover is a Deployment or a Service that the Application controls and
none of its components needs. A component needs the Deployment of its name,
and the Service of its name when it is exposed.

- **Finding them:** list the Deployments and the Services of the namespace
  from the cache, and keep those whose controller owner reference has the
  Application's UID. Labels aren't used, as anyone can edit them. The
  informers already exist, so listing costs no request to the API server.
- **Removing them:** delete each one with the UID and the resource version
  read as preconditions, and background propagation, so the garbage
  collector deletes the pods. A failure doesn't stop the others.
- **Already going:** a leftover marked for deletion is skipped, and one
  that is not found is gone. Neither is a failure.
- **Changed since it was read:** the preconditions fail with a conflict.
  That is no failure: the newer resource is on its way to the cache, and its
  arrival reconciles the Application again, as for the status.
- **Failing to list them:** the error is returned, so it is logged and
  retried, but the status doesn't report it, as it is about no resource. The
  lists come from the cache, so this is not expected.
- **Log:** one line at the info level for each resource removed, with its
  kind and name.

An Application read from a stale cache could miss a component added since,
and remove its resources. The newer Application then reconciles it and
creates them again.

**Later:** what a component needs is knowledge of its type, and belongs in
`internal/component/stateless`. It is in `internal/application` for now, in
two halves that must agree: `applyResources` applies the Service of an
exposed component, and `needs` keeps it. Both move to the component type
together, once `stateful` shows what the two have in common
([M2](../milestones/m2-real-applications.md)).

### Deleting an Application

Owner references do the work, without a finalizer
([ADR-0007](../../knowledge/decisions/0007-write-resources-with-server-side-apply.md)).
What happens depends on how the Application is deleted:

| `kubectl delete` | What Kubernetes does | Kogg |
| --- | --- | --- |
| `--cascade=background`, the default | Deletes the Application, then its resources | Finds no Application, and stops |
| `--cascade=foreground` | Marks the Application, deletes its resources, then the Application | Stops at step 2. Otherwise it would create the resources again, and the deletion would never finish |
| `--cascade=orphan` | Marks the Application, removes the owner references, then deletes it | Stops at step 2. Otherwise it would report the resources as foreign |

#### No condition for the deletion

An Application being deleted gets no condition that says so:

- **Tools already know.** `kstatus` reads `metadata.deletionTimestamp`
  before any condition, and `kubectl wait --for=delete` waits for the end.
- **Kogg would have nothing to add**, as the garbage collector does the
  work, and would have to keep reconciling an Application that is going.

The price is that `kubectl get applications` may still show `READY True`
while the resources of an Application deleted in the foreground go.

This is worth another look once Kogg has deletion work of its own, behind a
finalizer, such as resources in another namespace or the data of a
`stateful` component. A deletion can then be stuck because of Kogg, and
only Kogg can say why.

### Watches

None is added:

- A leftover is owned by the Application, so `Owns` reconciles it when the
  leftover changes.
- When a conflict goes away, the watch on foreign resources of spec 0002
  reconciles the Application, which then removes its leftovers.

### RBAC

The ClusterRole gets one verb:

| Resource | Added verb |
| --- | --- |
| `deployments.apps` | delete |
| `services` | delete |

## Integration points

- **The garbage collector** deletes the resources of a deleted Application,
  and the pods of a removed Deployment. Envtest has none, so what depends on
  it is tested on Kind.
- **Tools built on `kstatus`**, such as Flux, read a failed removal as in
  progress, and wait for it.

## Tests

| Level | What | Where |
| --- | --- | --- |
| Unit | Conditions when a removal failed: alone, with a component rolling out, with a component not ready; several failures | `internal/application` |
| Integration (envtest) | The leftovers of a removed component and of removed ports go; a resource the Application doesn't control stays, even with Kogg's labels; nothing goes while a component has a conflict or fails to apply; a removal denied by an admission policy is reported, then retried; an Application marked for deletion creates nothing; one deleted before its status is written is no failure; nothing writes to the Deployment of an unchanged component | `internal/application` |
| Acceptance (Kind) | All fixtures of the spec | `test/acceptance` |

**An Application marked for deletion** is made in envtest with a finalizer
of the test's own, which keeps it there once deleted.

**Acceptance steps** to add:

- `the application developer deletes the Application "…"`, and the same step
  ending with `, waiting for its resources to go`, which deletes it in the
  foreground, in the `application` package.
- `the Application "…" is gone`, in the `application` package.
- `someone changes the image of the Deployment "…" to "…"`, in the
  `deployment` package.

**Steps to change:** `there are no Deployments` and `there are no Services`
check once, as they only followed a rejected Application. They now wait
for the resources to go, and check that they stay so.

## Decisions

Relies on:

- [ADR-0006](../../knowledge/decisions/0006-test-levels-and-acceptance-harness.md):
  test levels, Godog on Kind.
- [ADR-0007](../../knowledge/decisions/0007-write-resources-with-server-side-apply.md):
  server-side apply, and deletion through owner references.
- [ADR-0015](../../knowledge/decisions/0015-ownership-and-labels.md):
  ownership from the controller owner reference.
- [ADR-0016](../../knowledge/decisions/0016-report-status-with-kstatus-conditions.md):
  the conditions and when they are set.

Extracted from this plan:

- [ADR-0017](../../knowledge/decisions/0017-remove-what-an-application-no-longer-needs.md):
  find leftovers by listing what the Application controls, remove them once
  every component is applied, and leave an Application being deleted alone.
