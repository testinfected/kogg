# 0003 — Application lifecycle: tasks

## Rules

Every step follows the step rules of ADR-0002 and meets the definition of
done in `knowledge/conventions/definition-of-done.md`. In this spec, also:

- **Outside-in:** a step starts by removing the `@wip` tag from the
  scenarios it covers and running them, then goes down through the envtest
  and unit tests ([plan](plan.md#tests)).
- **Some scenarios pass at once**, as what they check already works or is a
  guard that nothing threatens yet. Such a test must be seen failing once:
  take away what it protects, watch it fail, and put it back. A scenario on
  the default deletion is an exception: it relies on the owner references
  alone, and without them it fails before it reaches the deletion.
- **Every scenario is tagged `@wip`** until the step that covers it, so
  `just ci` passes after each step. The tags are already in the fixtures.
- **Envtest has no garbage collector and no Deployment controller:** what
  depends on them is tested on Kind.
- **A test that something stays** first waits until Kogg has reported the
  latest generation. Otherwise it passes before Kogg has acted.

## Decisions to make

| Decision | Proposal | Needed by |
| --- | --- | --- |
| How Kogg finds leftovers, and when it removes them | Decided in the plan: list what the Application controls, once every component is applied ([ADR-0017](../../knowledge/decisions/0017-remove-what-an-application-no-longer-needs.md), proposed) | step 1 |
| Where the protection of a blocked change goes | Decided: in step 1, so no step removes what still has to run | step 1 |
| Whether a condition says that the Application is being deleted | Decided in the [plan](plan.md#no-condition-for-the-deletion): no, until Kogg has deletion work of its own | step 3 |
| Shape of the `reconciliation` type | Decided: its components and the removal of each leftover, each telling whether it failed | step 4 |

## Steps

| Step | Title | Size | Status |
| --- | --- | --- | --- |
| 0 | Task breakdown | XS | done |
| 1 | Walking skeleton: a removed component goes, once the others are applied | M | done |
| 2 | Stop exposing a component whose ports are removed | XS | done |
| 3 | Delete an Application, whichever way | S | done |
| 4 | Report a removal that fails | M | done |
| 5 | Protect what already works: changes, and changes made by hand | XS | done |
| 6 | Close the feature | XS | done |

## Step 1 — Walking skeleton: a removed component goes, once the others are applied

The thinnest path through every layer: the controller finds the Deployment
and the Service of a component that is gone, and removes them. The
protection of a blocked change comes with it, as without it a component
renamed to a name that is taken would leave nothing running.

- **Covers:** the stories on removing a component and on a blocked change;
  the rules on what Kogg removes, on waiting until every component is
  applied, and on a removed component leaving the status; the scenarios of
  [`remove-components.feature`](fixtures/remove-components.feature), except
  *Removing the ports of a component removes its Service*.
- **Changes:**
  - **Controller:** once no component has a conflict or a failure, list the
    Deployments and the Services the Application controls in its namespace,
    and delete those whose name is no component's, with the UID and the
    resource version read as preconditions and background propagation. Skip
    those already marked for deletion. A resource not found, or changed
    since it was read, is no failure.
  - **Failures:** a removal that fails doesn't stop the others. It is
    returned, so it is logged and retried. The status doesn't report it
    until step 4.
  - **Log:** one line at the info level for each resource removed.
  - **RBAC:** `delete` on Deployments and Services.
  - **Knowledge:** the glossary says where *Leftover* is in the code.
  - **Spec:** status `in-progress`, in the spec, in M1 and in the README.
- **Sub-steps:**
  - [x] A removed component's Deployment and Service go, the others stay.
  - [x] A resource the Application doesn't control stays, even with Kogg's
    labels, and so does one handed over since Kogg read it.
  - [x] Nothing goes while a component has a conflict or fails to apply, and
    leftovers go once that is resolved.
- **Depends on:** —
- **Done when:**
  - [x] The four scenarios pass, and are no longer tagged `@wip`.
  - [x] Envtest covers each sub-step, with a conflict and with an apply
    denied by an admission policy.
  - [x] Taking away the check on the owner, then the one on conflicts and
    failures, makes a test fail each time.
  - [x] By hand on the Kind cluster: renaming a component replaces its
    Deployment, and the manager logs what it removed.
  - [x] `just ci` passes.

## Step 2 — Stop exposing a component whose ports are removed

A component that stays may no longer need its Service.

- **Covers:** the story on removing ports; the scenario *Removing the ports
  of a component removes its Service* of
  [`remove-components.feature`](fixtures/remove-components.feature).
- **Changes:**
  - **Controller:** a component needs the Service of its name only when it
    is exposed.
  - **Acceptance:** `there are no Services` waits for them to go, then
    checks that it stays so.
- **Depends on:** step 1.
- **Done when:**
  - [x] The scenario passes, and is no longer tagged `@wip`.
  - [x] Envtest shows that the Service goes and the Deployment stays, and
    that the Service comes back with the ports.
  - [x] `just ci` passes.

## Step 3 — Delete an Application, whichever way

The default deletion already worked. In the foreground, Kogg created the
resources again as they were deleted, and the deletion never finished.

- **Covers:** the story and the rule on deleting an Application; the
  scenarios of
  [`delete-application.feature`](fixtures/delete-application.feature).
- **Changes:**
  - **Controller:** nothing is done for an Application marked for deletion.
  - **Acceptance:** the steps that delete an Application, in the background
    and in the foreground, and `the Application "…" is gone`. `there are no
    Deployments` waits, as `there are no Services` does since step 2.
- **Depends on:** step 2, for `there are no Services`.
- **Done when:**
  - [x] The three scenarios pass, and are no longer tagged `@wip`. The one
    in the foreground was seen failing first.
  - [x] Envtest shows that Kogg doesn't create a deleted Deployment again
    while its Application is marked for deletion.
  - [x] By hand on the Kind cluster: with `--cascade=orphan`, the resources
    stay, and Kogg reports no conflict.
  - [x] `just ci` passes.

## Step 4 — Report a removal that fails

Until this step, a failed removal was only in the logs, and the Application
could say it was ready.

- **Covers:** the rule on a resource that can't be removed. It has no
  scenario, as making a removal fail takes a policy on the cluster: envtest
  covers it.
- **Changes:**
  - **API:** the reason `RemoveFailed`.
  - **Controller:** the `reconciliation` type holds the components and the
    removal of each leftover, and gives the error to return. The status is
    computed from it, with the conditions of the
    [plan](plan.md#api).
- **Depends on:** step 1.
- **Done when:**
  - [x] Unit tests cover each row of the plan's table, a component that is
    not ready at the same time, one that rolls out, and several failures.
  - [x] Envtest shows a removal denied by an admission policy: the
    Application is reconciling and not ready, with the message of the spec,
    then ready once the policy is gone and the leftover removed.
  - [x] By hand on the Kind cluster: `kubectl wait --for=condition=Ready`
    waits while a removal is denied.
  - [x] `just ci` passes.

## Step 5 — Protect what already works: changes, and changes made by hand

Server-side apply and the watches already do this. The scenarios keep it so.

- **Covers:** the stories on changing an Application and on changes made by
  hand; the rule on what Kogg puts back; the scenarios of
  [`change-components.feature`](fixtures/change-components.feature) and
  [`undo-manual-changes.feature`](fixtures/undo-manual-changes.feature).
- **Changes:**
  - **Acceptance:** the step `someone changes the image of the Deployment
    "…" to "…"`.
  - **Envtest:** nothing writes to the Deployment of a component that didn't
    change.
  - **Controller:** none.
- **Depends on:** —
- **Done when:**
  - [x] The four scenarios pass, and are no longer tagged `@wip`.
  - [x] Each was seen failing. Those on changes made by hand need a Kogg that
    does nothing more once the Application is ready: without the watches on
    Deployments, the Application never becomes ready, and they stop there.
  - [x] `just ci` passes.

## Step 6 — Close the feature

This is the last spec of milestone M1, which stays in progress until its
first release is out.

- **Covers:** the spec as a whole.
- **Changes:**
  - **Spec:** status `done`; the spec, plan and fixtures describe what was
    built.
  - **Milestone:** spec `0003` is `done` in
    [M1](../milestones/m1-first-application.md) and in the README. M1 stays
    `in-progress`, as its release is part of it.
  - **Knowledge:** ADR-0017 is accepted; what we learned goes into the
    bundle.
- **Depends on:** steps 1 to 5.
- **Done when:**
  - [x] No scenario of the spec is tagged `@wip`, and `just ci` passes on a
    fresh cluster.
  - [x] After the acceptance tests, the manager logs no reconcile error
    that repeats.
  - [x] The spec is `done` in the spec and in M1.
  - [x] The bundle is current, and `just lint` passes.
