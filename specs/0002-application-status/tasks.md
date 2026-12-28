# 0002 — Application status: tasks

## Rules

Every step follows the step rules of ADR-0002 and meets the definition of
done in `knowledge/conventions/definition-of-done.md`. In this spec, also:

- **Outside-in:** a step starts by removing the `@wip` tag from the
  scenarios it covers and watching them fail, then goes down through the
  envtest and unit tests ([plan](plan.md#tests)).
- **Every scenario is tagged `@wip`** until the step that covers it, so
  `just ci` passes after each step. The tags are already in the fixtures.
- **A scenario is taken by the step that builds what it checks.** A step
  such as `is not reconciling` passes trivially before `Reconciling`
  exists, so a scenario that checks it waits for the step that adds the
  condition.
- **Envtest has no Deployment controller:** the integration tests write a
  Deployment's status themselves to make a component ready or not.

## Decisions to make

| Decision | Proposal | Needed by |
| --- | --- | --- |
| Reason of `Ready` when it is true | Decided: `ComponentsReady`, as in the [plan](plan.md#conditions) | step 1 |
| How `they see:` reads what `kubectl get` shows | Ask the API server for a `Table`, as `kubectl` does, through the REST client of the harness, without running `kubectl` | step 2 |
| Reason of `Reconciling` when an apply fails | `ApplyFailed`, as in the [plan](plan.md#conditions) | step 4 |
| Cluster domain in a component's address | Decided in the plan: `cluster.local`, until a cluster needs another one | step 3 |
| How Kogg writes the status | Decided: ADR-0016, a merge patch with an optimistic lock, only when it changes | step 1 |

## Steps

| Step | Title | Size | Status |
| --- | --- | --- | --- |
| 0 | Task breakdown | XS | done |
| 1 | Walking skeleton: an Application whose components run is ready | L | done |
| 2 | Say which components are not ready, and show it in `kubectl get` | S | done |
| 3 | Report the details of components | S | done |
| 4 | Report the latest change while it rolls out | L | done |
| 5 | Report conflicts with foreign resources | L | done |
| 6 | Close the feature | XS | done |

## Step 1 — Walking skeleton: an Application whose components run is ready

The thinnest path through every layer: the Application gets a status, the
controller writes it from the Deployments it applies, and the acceptance
suite waits on it.

- **Covers:** the first story and the `kubectl wait` story; the rules on a
  ready component, a ready Application, the status's generation and a
  status that follows the cluster; the criteria "an Application whose
  components all run their replicas is ready" and "a component scaled to
  zero replicas is ready"; scenarios *An Application whose components run
  is ready* and *A component scaled to zero is ready* of
  [`report-readiness.feature`](fixtures/report-readiness.feature).
- **Changes:**
  - **API:** the status subresource; `ApplicationStatus` with
    `observedGeneration`, `conditions` and `components`, each with `name`
    and `ready`; the constants of the `Ready` condition and its reasons
    `ComponentsReady` and `ComponentsNotReady`, in
    `api/v1alpha1/conditions.go`; CRD and DeepCopy regenerated. The
    `Ready` message names the components that aren't ready, in their
    order: the condition needs a message, and naming them costs nothing.
  - **Readiness:** `stateless.Status` from the Deployment returned by the
    apply: ready once rolled out with every desired replica available,
    zero included; unit tests over Deployment states, including a stale
    `observedGeneration`.
  - **Controller:** keeps the applied Deployment of each component,
    computes the `Ready` condition and the components, and writes the
    status with a merge patch and an optimistic lock only when it changed
    ([ADR-0016](../../knowledge/decisions/0016-report-status-with-kstatus-conditions.md)),
    leaving a write that conflicts to the reconciliation the newer
    Application brings, so it logs no error;
    unit tests of the conditions; RBAC on `applications/status`; envtest:
    the status is written with `observedGeneration`, and follows a
    Deployment status written by the test, with no new apply.
  - **Acceptance:** the steps `the Application "…" is ready`, which waits
    for `Ready` on the latest generation, and `the components of the
    Application "…" are:`; an empty cell of a table of components leaves
    its property out, as the fixtures of this spec need.
  - **Spec:** status `in-progress`, here and in
    [M1](../milestones/m1-first-application.md).
- **Depends on:** —
- **Done when:**
  - [x] The two scenarios pass, and their `@wip` tags are removed.
  - [x] `kubectl wait --for=condition=Ready application/<name>` returns
    once a hand-applied Application runs.
  - [x] `kubectl get application <name> -o yaml` shows the status, and
    `kubectl explain application.status` documents it.
  - [x] The manager writes the status once per change: its logs and the
    Application's `resourceVersion` don't move while nothing changes.
  - [x] `just ci` passes.

## Step 2 — Say which components are not ready, and show it in `kubectl get`

- **Covers:** the second story; the criteria on a component whose replicas
  are not all available, its reason and message, and on
  `kubectl get applications`; scenario *Listing Applications shows whether
  they are ready* of
  [`report-readiness.feature`](fixtures/report-readiness.feature).
- **Changes:**
  - **API:** `message` on a component; the `Ready` and `Age` printer
    columns.
  - **Readiness:** the message `<n> of <desired> replicas ready` on a
    component that isn't ready; unit tests.
  - **Acceptance:** the steps `the application developer lists the
    Applications` and `they see:`, as decided above. The steps on a
    component that isn't ready wait for step 4, the first scenario to use
    them.
- **Depends on:** step 1.
- **Done when:**
  - [x] The scenario passes, and its `@wip` tag is removed.
  - [x] `kubectl get applications` shows `NAME`, `READY` and `AGE`.
  - [x] `kubectl describe application <name>` shows which component isn't
    ready and why.
  - [x] `just ci` passes.

## Step 3 — Report the details of components

- **Covers:** the story on how far each component got and where to reach
  it; the rule on details; the criterion on replicas and addresses; all of
  [`report-details.feature`](fixtures/report-observations.feature), since
  renamed `report-observations.feature` by spec `0007`.
- **Changes:**
  - **API:** `details` on a component, a map of strings, documented as
    facts for people that tools must not rely on.
  - **Readiness:** `stateless.Status` reports `replicas` as available over
    desired, and `address` when the component is exposed; unit tests.
  - **Acceptance:** the step `the details of the component "…" of the
    Application "…" are:`, with `<namespace>` replaced by the namespace of
    the scenario.
- **Depends on:** step 1.
- **Done when:**
  - [x] The scenario passes, and its `@wip` tag is removed.
  - [x] From a pod in the namespace, the reported `address` answers.
  - [x] `just ci` passes.

## Step 4 — Report the latest change while it rolls out

- **Covers:** the story on the latest change; the rules on `Reconciling`,
  on the generation of each condition, and on an Application that is
  neither ready, reconciling nor stalled; the criteria on the generation,
  on a change that has rolled out and on a change that can't roll out;
  all of
  [`report-latest-change.feature`](fixtures/report-latest-change.feature),
  and scenario *A component that can't run keeps the Application not ready*
  of [`report-readiness.feature`](fixtures/report-readiness.feature).
- **Changes:**
  - **API:** the constants of the `Reconciling` condition and its reasons
    `Progressing` and `ApplyFailed`.
  - **Readiness:** `stateless.RolloutOf` returns the `Rollout` of the
    Deployment, which tells whether it is done, every pod running the
    latest template, available or not, and says how far it has gone, such
    as `1 of 2 replicas updated` or `1 of 1 replicas updated, 1 old
    replica left`; `stateless.Status` takes its readiness from it; unit
    tests. While pods of an older template remain, the message of a
    component that isn't ready must not count them: today it counts every
    available pod, such as `3 of 2 replicas ready` during a surge. The
    Deployment status doesn't count the updated pods that are available,
    so the message counts the available ones less those of an older
    template, never below zero: exact while the older pods are
    available, as when a change can't roll out.
  - **Controller:** each component reports its status, its rollout and
    the error of its apply, if any. `Reconciling` is set while components
    roll out, naming each with its rollout, such as `Rolling out web (1 of
    2 replicas updated), mailer (…)`, or, first, while applies fail, with
    the reason `ApplyFailed` and `Failed to apply mailer: Deployment: …`,
    and removed otherwise. A failing component doesn't stop the others,
    and the errors are returned after the status is written; unit tests;
    envtest: `Reconciling` is set until the test writes a rolled-out
    Deployment status, and an apply denied by a `ValidatingAdmissionPolicy`
    is reported, doesn't stop the next component, and is retried.
  - **Acceptance:** the step `is reconciling, with the reason "…" and a
    message containing "…"`; the steps `the status of the Application "…"
    describes its latest generation`, `is not reconciling` and
    `is not stalled`, which wait for the Application to settle on its
    latest generation, then check the condition; the step `is not ready,
    with the reason "…" and a message containing "…"`; the `message`
    column of `the components of the Application "…" are:`, checked only
    when the table has it.
- **Depends on:** step 2, for the component's message.
- **Done when:**
  - [x] The three scenarios pass, and the `@wip` tags of the first two
    are removed.
  - [x] While a hand-applied change rolls out,
    `kubectl get application <name> -o yaml` shows `Reconciling`, and it
    is gone once the rollout ends.
  - [x] An Application with an image that can't be pulled is not ready and
    not reconciling.
  - [x] `just ci` passes.

## Step 5 — Report conflicts with foreign resources

- **Covers:** the stories on foreign resources and on tools such as Flux;
  the rules on `Stalled` and on a conflict; the criteria on a foreign
  resource, a stalled Application and a conflict that goes away; all of
  [`report-conflicts.feature`](fixtures/report-conflicts.feature).
- **Changes:**
  - **API:** the constants of the `Stalled` condition and the reason
    `ResourceConflict` on `Ready` and `Stalled`, moved from the controller
    to the API package.
  - **Controller:** a conflict on a Deployment or a Service makes its
    component not ready, with the message naming the resource, and sets
    `Stalled`; `Reconciling` and `Stalled` are never both set; the watch on
    Deployments and Services, whoever controls them, mapped to the
    Applications with a component of their name
    ([plan](plan.md#watches)); unit tests; envtest: deleting a foreign
    Deployment or Service, or the Deployment of another Application, lets
    the component deploy, in tests where only the new watch can wake the
    Application.
  - **Acceptance:** the steps `is stalled, with the reason "…"` and, in
    the `deployment` package, `the Deployment "…" is deleted`.
- **Depends on:** step 4, for `Reconciling`.
- **Done when:**
  - [x] The two scenarios pass, and their `@wip` tags are removed.
  - [x] `kubectl wait --for=condition=Stalled application/<name>` returns
    for a hand-applied Application blocked by a foreign Deployment, and the
    Application becomes ready once that Deployment is deleted.
  - [x] `just ci` passes.

## Step 6 — Close the feature

- **Covers:** the spec as a whole.
- **Changes:**
  - **Spec:** status `done`; the spec, plan and fixtures describe what was
    built.
  - **Milestone:** spec `0002` is `done` in
    [M1](../milestones/m1-first-application.md).
  - **Knowledge:** the glossary terms *Ready*, *Reconciling*, *Stalled*
    and *Details* say where they are in the code; what we learned goes
    into the bundle; ADR-0016 is accepted.
- **Depends on:** steps 1 to 5.
- **Done when:**
  - [x] No scenario of the spec is tagged `@wip`, and `just ci` passes on a
    fresh cluster.
  - [x] After the acceptance tests, the manager logs no reconcile error
    that repeats.
  - [x] The spec is `done` in the spec and in M1.
  - [x] The bundle is current, and `just lint` passes.
