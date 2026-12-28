---
status: done    # draft → in-progress → done
size: sloop     # dinghy, sloop, cog, frigate or galleon
---

# 0003 — Application lifecycle

## Goal

An application developer changes their Application, or deletes it, and the
cluster follows: what the Application lists runs, and what it no longer
lists is gone. This is the last spec of milestone
[M1 — First application](../milestones/m1-first-application.md), after
which the Application is the only resource to manage.

Changing a component already updates its Deployment and its Service (spec
`0001`), and the status says when the change has rolled out (spec `0002`).
What is missing is the removal of what a change leaves behind: the
Deployment and the Service of a removed component, and the Service of a
component that no longer has ports.

## Stories

- As an application developer, I want a change to my Application to reach
  what runs on the cluster, so that I never edit a Deployment or a Service.
- As an application developer, I want what a component created to be
  removed when I remove the component, so that nothing I no longer want
  keeps running.
- As an application developer, I want a component to stop being exposed when
  I remove its ports, so that nothing reaches it by mistake.
- As an application developer, I want what runs today to stay while a
  change is blocked, so that a mistake in it doesn't leave me with nothing.
- As an application developer, I want a change someone made by hand to a
  resource of my Application to be undone, so that the Application always
  describes what runs.
- As an application developer, I want deleting my Application to remove all
  it created and nothing else, so that I clean up in one command.

## Rules

- The terms *Application*, *Component*, *Foreign resource*, *Ready*,
  *Reconciling* and *Stalled* are used as defined in the
  [glossary](../../knowledge/domain/glossary.md).
- Kogg removes a Deployment or a Service that the Application controls and
  that none of its components needs any more. Only the controller owner
  reference tells what the Application controls, never a label
  ([ADR-0015](../../knowledge/decisions/0015-ownership-and-labels.md)), so
  a foreign resource is never removed.
- Kogg removes resources only once every component of the Application has
  been applied, without a conflict or a failure. Until then, what the
  Application no longer lists keeps running, and the status says what is in
  the way (spec `0002`).
- Kogg doesn't wait for the new pods to be ready before it removes
  resources. Renaming a component removes one component and adds another,
  so the application may be interrupted.
- A removed component leaves the status at once. Pods that are still
  shutting down are not reported.
- While a resource can't be removed, the Application is reconciling, with
  the reason `RemoveFailed` and a message naming the resource, and Kogg
  tries again. It is not ready either, as a ready Application is never
  reconciling
  ([ADR-0016](../../knowledge/decisions/0016-report-status-with-kstatus-conditions.md)).
  When all its components are ready, the message says so, for example
  `All components are ready, but failed to remove Service "api": <cause>`.
- Kogg puts back what someone changes by hand in the fields it manages, and
  creates again a resource someone deletes. Fields it doesn't manage are
  left alone
  ([ADR-0007](../../knowledge/decisions/0007-write-resources-with-server-side-apply.md)).
- Deleting an Application deletes what it controls through owner
  references, without a finalizer
  ([ADR-0007](../../knowledge/decisions/0007-write-resources-with-server-side-apply.md)).
  Kogg leaves an Application that is being deleted alone, so each
  `--cascade` option of `kubectl delete` does what it says.

## Acceptance criteria

| Criterion | Fixture |
| --- | --- |
| Changing the image, the replicas or the ports of a component changes its Deployment and its Service. | `fixtures/change-components.feature` |
| A component added to an Application is deployed, and the others are unchanged. | `fixtures/change-components.feature` |
| Removing a component removes its Deployment and its Service, and leaves the other components running. | `fixtures/remove-components.feature` |
| Removing the ports of a component removes its Service, and keeps its Deployment. | `fixtures/remove-components.feature` |
| Removing a component whose name is taken by a foreign resource leaves that resource unchanged, and the Application is no longer stalled. | `fixtures/remove-components.feature` |
| While a component has a conflict, what the Application no longer lists keeps running; it is removed once the conflict is gone. | `fixtures/remove-components.feature` |
| A Deployment changed or deleted by hand is put back as the Application describes it. | `fixtures/undo-manual-changes.feature` |
| Deleting an Application removes its Deployments and Services, and leaves foreign resources unchanged. | `fixtures/delete-application.feature` |
| Deleting an Application and waiting for its resources to go, as `kubectl delete --cascade=foreground` does, finishes. | `fixtures/delete-application.feature` |

## Out of scope

- Keeping the resources of a removed component on request. For a deleted
  Application, `kubectl delete --cascade=orphan` does it.
- Renaming a component without interruption, and removing or deploying
  components in a chosen order.
- Going back to an earlier version of an Application: applying the earlier
  manifest again does it.
- Pausing Kogg, so that a change made by hand stays.
- Letting another controller, such as an autoscaler, own a field Kogg
  manages, such as `replicas`.

## Open questions

- None for now.
