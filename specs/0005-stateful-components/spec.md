---
status: draft          # draft → in-progress → done
size: frigate          # dinghy, sloop, cog, frigate or galleon
---

# 0005 — Stateful components

## Goal

An application developer runs a component that stores data, such as a
database, in the same Application as the services that use it: each replica
keeps its name and its own storage, and the data outlives the pods, the
component and the Application. This is the third spec of milestone
[M2 — Real applications](../milestones/m2-real-applications.md), and the
first component type after `stateless`: it stretches what M1 assumes, as
storage outlives pods, and some properties can't change once the component
exists.

A `stateful` component looks like a `stateless` one, with volumes:

```yaml
apiVersion: kogg.io/v1alpha1
kind: Application
metadata:
  name: shop
spec:
  components:
    - name: db
      type: stateful
      properties:
        image: postgres:18
        replicas: 1
        ports:
          - port: 5432
        env:
          - name: POSTGRES_PASSWORD
            from:
              secret: database
              key: password
        volumes:
          - name: data
            path: /var/lib/postgresql
            size: 10Gi
          - name: wal
            path: /var/lib/postgresql/wal
            size: 2Gi
            storageClass: fast
```

The Applications of M1 and of spec `0004` keep working.

## Stories

- As an application developer, I want a component whose replicas each keep
  their own storage, so that I run a database in my Application.
- As an application developer, I want each replica to keep its name, and to
  reach one by its name, so that the replicas of a database find each other
  and the services that use it know which one they talk to.
- As an application developer, I want my data to outlive the pods, the
  component and the Application, so that a mistaken change or deletion
  never loses it.
- As an application developer, I want a change to the storage that
  Kubernetes can't make to be rejected when I apply my Application, so that
  I learn it before anything changes.
- As an application developer, I want to be told why a replica doesn't get
  its storage, such as a storage class that doesn't exist, so that I fix my
  Application or ask the people who run the cluster.

## Rules

- The terms *Application*, *Component*, *Component type*, *Properties*,
  *stateless*, *stateful*, *Volume*, *Ready*, *Stalled*, *Leftover* and
  *Cause* are used as defined in the
  [glossary](../../knowledge/domain/glossary.md).
- **The same properties as `stateless`,** with the same rules (spec
  [`0001`](../0001-application-components/spec.md) and
  [`0004`](../0004-component-settings/spec.md)): `image`, `replicas`, one
  unless given, `ports`, `env`, `command`, `args`, `probes` and
  `resources`, plus `volumes`. A `stateless` component has no volumes: its
  replicas are interchangeable.
- **Replicas keep their names:** the replicas of the component `db` are
  `db-0`, `db-1` and so on, and keep their names, and their volumes, when
  their pods are restarted, moved to another node or changed.
- **Every `stateful` component has a Service named after it,** without an
  address of its own: the name `db` reaches the replicas that are ready, and
  `db-0.db` reaches the replica `db-0`, from the namespace of the
  Application. It exposes the ports of the component, as for `stateless`,
  and gives the replicas their names even without ports.
- **One at a time, in order:** the replicas start in the order of their
  names, each once the one before is ready, and stop in the reverse order.
  A change replaces them one at a time, from the last.
- **Volumes:** each volume has a `name`, the `path` where the container
  sees it, a `size` written as a Kubernetes quantity, and a `storageClass`,
  the cluster's default class unless given. Each replica has a volume of its
  own for each, which only it uses. Names and paths are unique within the
  component.
- **The data is always kept.** Removing a volume's replica by scaling down,
  removing the component, or deleting the Application leaves its volumes and
  their data. Kogg never deletes a volume: people do, with `kubectl delete
  pvc`. A replica that comes back under the same name, in the same
  namespace, finds its volumes as they were.
- **The storage can't change** once the component exists, as Kubernetes
  can't change it: adding or removing a volume, or changing the size or the
  storage class of one, is rejected when the Application is applied, and
  nothing changes. The `path` of a volume can change. Another storage needs
  another component name.
- **The type of a component can't change** once it exists, from `stateless`
  to `stateful` or back: the change is rejected when the Application is
  applied. Another type needs another component name.
- **What is ready doesn't change** (spec
  [`0002`](../0002-application-status/spec.md)): a component is ready when
  each of its replicas runs its latest change and is ready. Its message
  gives the replicas that are ready, as `0 of 1 replicas ready`, and a
  cause when there is one, as spec
  [`0007`](../0007-startup-failures/spec.md) gives them, for the replicas
  of its latest change.
- **A volume that can't be bound doesn't stall the Application:** a
  storage class may be created, or the cluster may provide the storage
  later, and the replica then starts by itself.
- **Fixing the Application is enough:** when a replica never started, such
  as for a wrong image, a later change to its component reaches it.
  Kubernetes would wait for the old pod to be ready first, so Kogg deletes
  that pod, and the replica starts again under the same name, with the same
  volumes ([plan](plan.md#a-replica-that-never-started)). Kogg deletes no
  other pod.
- **The Application owns the workload and the Service** of a `stateful`
  component, as for `stateless`, but not its volumes, which are labelled
  with the Application and the component so that people find them
  ([ADR-0015](../../knowledge/decisions/0015-ownership-and-labels.md)).
- Invalid volumes are rejected by the CRD schema
  ([ADR-0008](../../knowledge/decisions/0008-validate-with-the-crd-schema.md)).

### Causes

A `stateful` component gives the causes of spec `0007`, and one of its own,
first in their order:

| What Kubernetes reports | The message ends with |
| --- | --- |
| The volume of a replica can't be bound, such as for a storage class that doesn't exist | `volume "data" can't be bound`, then why when Kubernetes says it, as in `: storage class "fast" not found` |

## Moving from KubeVela or a StatefulSet

| Kogg | KubeVela | StatefulSet |
| --- | --- | --- |
| `type: stateful` | the component `statefulset` | a StatefulSet |
| `volumes[].name` | `pvc[].name` of the trait `storage` | `volumeClaimTemplates[].metadata.name` |
| `volumes[].path` | `pvc[].mountPath` | `volumeMounts[].mountPath` of the container |
| `volumes[].size` | `pvc[].resources.requests.storage` | `volumeClaimTemplates[].spec.resources.requests.storage` |
| `volumes[].storageClass` | `pvc[].storageClassName` | `volumeClaimTemplates[].spec.storageClassName` |
| the Service, always, without an address of its own | a Service only for exposed ports, with an address | `serviceName`, and a Service created apart |

KubeVela's trait `storage` gives every replica the same volume, and its
component `statefulset` names no Service, so its replicas have no names to
reach them by. Kogg gives each replica its own volumes and its name.

## Acceptance criteria

| Criterion | Fixture |
| --- | --- |
| A `stateful` component runs its replicas with their names, and a Service named after it without an address of its own. | `fixtures/run-stateful-components.feature` |
| A replica is reached by its name from the namespace, and the component by its own. | `fixtures/run-stateful-components.feature` |
| Each replica has its own volumes, of the size and storage class of the component. | `fixtures/run-stateful-components.feature` |
| The data of a replica outlives its pod, scaling down, the removal of its component and the deletion of its Application. | `fixtures/keep-data.feature` |
| A change that adds, removes or resizes a volume, or changes its storage class or the type of a component, is rejected when applied, and nothing changes. | `fixtures/reject-storage-changes.feature` |
| A change to the path of a volume is applied. | `fixtures/reject-storage-changes.feature` |
| An Application with an invalid volume, or a `stateless` component with volumes, is rejected when applied, and nothing is created. | `fixtures/reject-storage-changes.feature` |
| A `stateful` component is ready once its replicas are, and one whose volume can't be bound says so, and is not stalled. | `fixtures/report-stateful-status.feature` |
| A `stateful` component whose replica never started is ready once its Application is fixed. | `fixtures/report-stateful-status.feature` |

## Out of scope

- Deleting the data of a component from its Application: people delete
  volumes themselves.
- Growing a volume: Kogg could resize the volume of each replica itself,
  when its storage class allows it, and a later change can add it.
- Backups, snapshots, and restoring a replica from one.
- Volumes that several replicas share, or that a `stateless` component
  mounts: they are shared storage, not the storage of a replica.
- Mounting Secrets and ConfigMaps as files, promised for this spec by spec
  `0004`: a spec of its own, for both types, as it doesn't make a component
  stateful.
- Starting or changing replicas all at once, or changing only some of them,
  such as for a canary.
- Telling the replicas of a database apart, such as a primary and its
  copies: the image does, from the names of the replicas.
- A deletion that waits for Kogg, behind a finalizer: the data is kept, so
  there is nothing for Kogg to do when an Application goes
  ([plan of spec 0003](../0003-application-lifecycle/plan.md#deleting-an-application)).

## Open questions

- None for now.
