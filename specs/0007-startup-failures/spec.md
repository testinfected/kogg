---
status: done           # draft → in-progress → done
size: cog              # dinghy, sloop, cog, frigate or galleon
---

# 0007 — Startup failures

## Goal

An application developer whose component doesn't run wants to know why
from its Application, without looking up its pods and their events. This is
the second spec of milestone
[M2 — Real applications](../milestones/m2-real-applications.md): the
settings of spec [`0004`](../0004-component-settings/spec.md) add ways for a
component not to start, such as a missing Secret, and the component types
to come add more.

Until now, a component whose pods don't start says how many replicas are
ready (spec [`0002`](../0002-application-status/spec.md)). With this spec,
it also says why:

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: ComponentsNotReady
      message: "Components not ready: api"
  components:
    - name: api
      ready: false
      message: '0 of 1 replicas ready: Secret "database" not found'
      observations:
        replicas: "0/1"
```

## Stories

- As an application developer, I want the status of a component to say why
  its pods don't start, so that I fix the cause without reading pods and
  events.
- As an application developer, I want to be told which Secret, ConfigMap or
  key is missing, so that I create it.
- As an application developer, I want to be told that the image of a
  component can't be pulled, or that its command can't start, so that I fix
  the Application.
- As an application developer, I want to be told that a container crashes or
  goes over its memory limit, so that I read its logs or give it more memory.
- As an application developer, I want to be told that no node can run the
  pods of a component, or that the cluster refuses to create them, so that I
  lower what the component asks for, or ask the people who run the cluster.
- As an application developer, I want the cause to go away once the pods
  run, so that the status never tells me about a problem that is fixed.

## Rules

- The terms *Application*, *Component*, *Ready*, *Reconciling*, *Stalled*
  and *Cause* are used as defined in the
  [glossary](../../knowledge/domain/glossary.md).
- **The cause ends the message of the component,** after the replicas that
  are ready, as in `0 of 1 replicas ready: image "api:2.0" can't be pulled`.
  It replaces the message of spec `0002`, whose fixtures change with it. A
  ready component has no message, as before. The causes are listed
  [below](#causes).
- **Kogg writes the messages in its own words,** quoting the names of what
  is missing. It quotes Kubernetes only where its message holds what the
  application developer needs and Kogg can't say better, without the names
  of pods or namespaces.
- **One cause for each component,** the earliest in the order of the table:
  a pod that can't be scheduled is further from running than one whose
  image can't be pulled. Several pods with the same cause give it once, and
  among pods whose causes come at the same place, such as two exit codes,
  the first pod by name gives it, so that the message doesn't change with
  the order in which Kubernetes lists the pods.
- **Only the pods of the latest change count,** as for the replicas that are
  ready (spec `0002`): while a change can't roll out, the cause is that of
  its new pods, and the old pods that still run say nothing.
- **The message changes only when the cause does.** It names no count of
  restarts and no time, so a container that crashes again and again doesn't
  rewrite the status each time.
- **The status follows the pods:** a cause appears when the pods meet it,
  and goes away once they run, without the Application being applied again.
- **No value of a Secret or a ConfigMap appears in a message:** Kubernetes
  names the Secret and the key, never the value.
- **Failing pods don't stall the Application,** as spec `0002` states: a
  Secret may be created, a node may free memory, and the pods then start by
  themselves. The Application is not ready, and not reconciling once its
  latest change has rolled out.
- **The Ready condition names the components that are not ready,** as in
  `Components not ready: api`, without their causes: the components give
  them, and the condition stays short whatever their number.

### Causes

In the order that picks one cause for a component:

| What Kubernetes reports | The message ends with |
| --- | --- |
| The ReplicaSet can't create pods, such as when a quota refuses them | `pods can't be created:` and what Kubernetes says, as in `exceeded quota: no-pods, …` |
| No node can run a pod | `pods can't be scheduled:` and what Kubernetes says, as in `0/1 nodes are available: 1 Insufficient memory` |
| The image can't be pulled | `image "registry.example.com/api:2.0" can't be pulled`, then why when Kubernetes says it: `: not found`, `: registry unreachable`, or `: not found, or access refused`, as a registry answers alike for an image that doesn't exist and one it refuses |
| A Secret or a ConfigMap doesn't exist | `Secret "database" not found`, or `ConfigMap "settings" not found` |
| A key doesn't exist | `key "password" not found in Secret "database"`, or in a ConfigMap |
| The command can't start | `the container can't start:` and what Kubernetes says, as in `exec: "/bin/api": stat /bin/api: no such file or directory` |
| The container goes over its memory limit | `the container goes over its memory limit, and is restarted` |
| The container exits | `the container exits with code 3, and is restarted` |
| The container runs, and its readiness probe fails | `its readiness probe fails` |

## Acceptance criteria

| Criterion | Fixture |
| --- | --- |
| A component whose Secret, ConfigMap or key doesn't exist says which, and becomes ready once it exists, without its message. | `fixtures/report-why-pods-dont-start.feature` |
| A component whose image can't be pulled says so. | `fixtures/report-why-pods-dont-start.feature` |
| A component whose pods no node can run says so, with what the scheduler reports. | `fixtures/report-why-pods-dont-start.feature` |
| A component whose pods the cluster refuses to create says so, with what Kubernetes reports. | `fixtures/report-why-pods-dont-start.feature` |
| While a change can't roll out, the component gives the cause of its new pods. | `fixtures/report-why-pods-dont-start.feature` |
| A component whose command can't start says so, with what Kubernetes reports. | `fixtures/report-why-containers-fail.feature` |
| A component whose container exits says with which code, and one that goes over its memory limit says so. | `fixtures/report-why-containers-fail.feature` |
| A component whose readiness probe fails says so. | `fixtures/report-why-containers-fail.feature` |
| An Application whose pods fail is not ready, and not stalled. | `fixtures/report-why-pods-dont-start.feature` |

## Out of scope

- Stalling the Application when a cause lasts until someone acts, such as an
  image that doesn't exist, or a change past its progress deadline: an
  [open question](../../knowledge/project/open-questions.md) of the
  implementation, settled with the denied applies of spec `0002`.
- Recording an event for each cause: the status says it, and Kubernetes
  already records events on the pods.
- The logs of a container that crashes: Kogg never reads logs, and
  `kubectl logs` shows them.
- Causes of a failing liveness probe beyond the restarts it gives: the
  container is restarted, and its message says it exits.
- A column for the cause in `kubectl get applications`: `READY` stays the
  only one, and `kubectl describe` shows the message.
- The causes of the component types to come, such as a volume that can't be
  bound for `stateful`, or a task that fails: each type's spec adds its own.
- The wordings of container runtimes other than containerd, such as CRI-O:
  Kogg reads containerd's, which Kind and most clusters run. Another
  runtime's wording gives the short form of a cause, such as `image "…"
  can't be pulled`, until a later change reads it too.

## Open questions

- None for now.
