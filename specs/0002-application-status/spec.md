---
status: done    # draft → in-progress → done
size: cog       # dinghy, sloop, cog, frigate or galleon
---

# 0002 — Application status

## Goal

An application developer who applies an Application wants to know when it
runs, and what holds it back when it doesn't. This is the second spec of
milestone [M1 — First application](../milestones/m1-first-application.md):
the Application reports whether it and each of its components are ready,
in a form people and tools both read.

Once Kogg has reconciled it, the status of the Application of spec
`0001` looks like this:

```yaml
status:
  observedGeneration: 3
  conditions:
    - type: Ready
      status: "False"
      observedGeneration: 3
      reason: ComponentsNotReady
      message: "Components not ready: web"
      lastTransitionTime: "2026-12-14T10:00:00Z"
    - type: Reconciling
      status: "True"
      observedGeneration: 3
      reason: Progressing
      message: "Rolling out web (1 of 2 replicas updated)"
      lastTransitionTime: "2026-12-14T10:00:00Z"
  components:
    - name: web
      ready: false
      message: "1 of 2 replicas ready"
      observations:
        replicas: "1/2"
        address: web.demo.svc.cluster.local
    - name: mailer
      ready: true
      observations:
        replicas: "1/1"
```

Here the Application is in the namespace `demo`.

and `kubectl get applications` shows:

```text
NAME   READY   AGE
shop   False   2m
```

## Stories

- As an application developer, I want to see whether my Application is
  ready, so that I know when it serves what I applied.
- As an application developer, I want to see which components are not
  ready and why, so that I know where to look.
- As an application developer, I want to see how far each component got and
  where to reach it, so that I don't have to look up its Deployment and
  Service.
- As an application developer, I want to be told when a component can't be
  deployed because a resource of its name belongs to someone else, so that I
  rename it or remove the other resource.
- As an application developer, I want to know whether the status describes
  my latest change, and whether that change is still rolling out, so that I
  don't act on what was true before it.
- As an application developer, I want to wait for my Application with the
  usual tools, such as `kubectl wait --for=condition=Ready`, so that scripts
  and pipelines go on once it runs.
- As an application developer, I want deployment tools such as Flux to
  report at once an Application that can't become ready without me, so
  that a pipeline fails with the cause rather than after a timeout.

## Rules

- The terms *Application*, *Component*, *Ready*, *Reconciling* and
  *Stalled* are used as defined in the
  [glossary](../../knowledge/domain/glossary.md).
- The status keeps KubeVela's shape where nothing argues against it
  ([ADR-0003](../../knowledge/decisions/0003-clean-slate-oam-runtime.md)):
  `observedGeneration`, and a list of the components, each with whether it
  is ready and a message. It uses standard conditions rather than a phase,
  and the names of the [glossary](../../knowledge/domain/glossary.md):
  `components` and `ready`
  ([KubeVela's status](../../knowledge/reference/kubevela-features.md#status-and-health)).
- The status follows the Kubernetes API conventions for conditions: a list
  of standard conditions, each with a type, a status, a reason in
  UpperCamelCase, a message, the generation it describes and when it last
  changed. `Ready` is the condition that sums up the Application, true when
  all is well, as tools such as `kubectl wait` expect.
- `Reconciling` is true while the Application moves towards its latest
  generation: until Kogg has applied it, saying why while an apply fails,
  and every replica of each component runs it, available or not. It is
  absent otherwise. Tools built on `kstatus` read it as work in progress.
- `Stalled` is true while the Application can't become ready until someone
  acts, and absent otherwise, as tools built on `kstatus` expect: they read
  it as a failure. A component that is still starting, or whose pods fail,
  doesn't stall the Application: it may recover by itself.
- `Reconciling` and `Stalled` are never both true, and a ready Application
  is neither. An Application that is neither ready, reconciling nor stalled
  runs its latest generation, but some of its pods are not available: they
  say why.
- A component is ready when its workload runs what was last applied: every
  desired replica of its Deployment is updated and available. A component
  scaled to zero replicas is ready.
- An Application is ready when all its components are.
- The status says which generation of the Application it describes, so a
  status written before the latest change can be told apart.
- A foreign resource keeps its component not ready and stalls the
  Application, both with the reason `ResourceConflict`, the reason of the
  event of spec `0001`
  ([ADR-0007](../../knowledge/decisions/0007-write-resources-with-server-side-apply.md)).
- The status follows the cluster: when a component's workload becomes ready
  or stops being ready, or a conflict goes away, the status changes without
  the Application being applied again.
- Each component reports *observations*: short facts about what runs, for
  people to read, as strings, chosen by its component type. `stateless`
  reports `replicas`, as ready over desired replicas, such as `1/2`, and,
  when it has ports, `address`, the DNS name of its Service inside the
  cluster. Tools rely on the conditions and on `ready`, not on
  observations: a fact a tool needs becomes a
  field or a condition of its own. Once definitions exist, a definition
  says what its components report.
- Only Kogg writes the status.

## Acceptance criteria

| Criterion | Fixture |
| --- | --- |
| An Application whose components all run their replicas is ready, and so is each component. | `fixtures/report-readiness.feature` |
| A component whose replicas are not all available is not ready, and keeps the Application not ready, with the reason `ComponentsNotReady` and a message naming the component. | `fixtures/report-readiness.feature` |
| A component scaled to zero replicas is ready. | `fixtures/report-readiness.feature` |
| `kubectl get applications` shows whether each Application is ready. | `fixtures/report-readiness.feature` |
| A component whose resource is foreign is not ready, with the reason `ResourceConflict` and a message naming the resource, and so is the Application. | `fixtures/report-conflicts.feature` |
| An Application with a foreign resource is stalled, with the reason `ResourceConflict`; one whose component is only not ready yet is not. | `fixtures/report-conflicts.feature`, `fixtures/report-readiness.feature` |
| Once the foreign resource is gone, Kogg deploys the component and the Application becomes ready and is no longer stalled, without being applied again. | `fixtures/report-conflicts.feature` |
| Each component reports its replicas as ready over desired, and a component with ports reports the address of its Service. | `fixtures/report-observations.feature` |
| After a change, the status describes the new generation of the Application once Kogg has acted on it. | `fixtures/report-latest-change.feature` |
| Once a change has rolled out, the Application is no longer reconciling; that holds for a component whose pods are not available too. | `fixtures/report-latest-change.feature`, `fixtures/report-readiness.feature` |
| While a change can't roll out, because its new pods never become available, the Application is reconciling, with the reason `Progressing` and a message saying how many old replicas are left, and it is not ready, its component counting only the replicas of the change. | `fixtures/report-latest-change.feature` |

## Out of scope

- The causes of a pod not running, such as an image that can't be pulled or
  a container that crashes: the status says how many replicas are ready,
  and the pods and events of the Deployment say why. Reporting them is spec
  [`0007-startup-failures`](../0007-startup-failures/spec.md).
- Whether a Service has endpoints: a component with ports is ready when its
  Deployment is, as its pods back the Service.
- Rejected Applications: they are never stored, so they have no status
  (spec `0001`).
- Changing or removing components: spec `0003-application-lifecycle`. Its
  effect on the status is part of that spec.

## Open questions

- **A rollout past its progress deadline:** a change whose new pods never
  become available never rolls out, so the Application stays reconciling.
  Once the Deployment's progress deadline passes, 600 seconds by default,
  Kubernetes sets its `Progressing` condition to `False`, with the reason
  `ProgressDeadlineExceeded`, without stopping or undoing anything, and
  tools built on `kstatus` read that as stalled. Should the Application
  then be stalled rather than reconciling? That would tell the application
  developer that someone must act, and let such tools fail at once rather
  than at their own timeout, and it goes away by itself if the pods
  recover. But it rewords the rule that failing pods don't stall the
  Application, and a new component whose pods can't start passes the
  deadline too, so it would stall after 10 minutes. The lean is towards
  stalled, in a later step or spec.
- **An apply the cluster denies:** while the resources of a component fail
  to apply, the Application is reconciling, with the reason `ApplyFailed`.
  That fits a failure that goes away on retry, such as a timeout of the API
  server. But a denial, by an admission policy, a quota or an invalid
  object, lasts until someone acts, which is what stalled means, and tools
  built on `kstatus` would then wait until their own timeout rather than
  fail at once. Should a denied apply, which the API error tells apart, as
  forbidden or invalid, stall the Application? It would be settled with the
  progress deadline, as the cases where the Application is stuck rather
  than on its way, and only then get a fixture.
