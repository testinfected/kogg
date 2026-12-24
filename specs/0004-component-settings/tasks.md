# 0004 — Component settings: tasks

## Rules

Every step follows the step rules of ADR-0002 and meets the definition of
done in `knowledge/conventions/definition-of-done.md`. In this spec, also:

- **Outside-in:** a step starts by removing the `@wip` tag from the
  scenarios and the examples it covers and running them, then goes down
  through the envtest and unit tests ([plan](plan.md#tests)).
- **Each step brings a whole setting:** its type, its rules in the schema and
  its place in the container. The type has only the fields the step covers.
- **Every rule of the schema** gets a case in the tables of
  `api/v1alpha1/validation_test.go`, with the message people read. The
  fixtures hold the mistakes worth showing; the tables also hold the edges.
- **The CRD must be accepted by a real API server** after each new rule, as
  Kubernetes refuses rules that may cost too much. Envtest installs it, so
  `just test` tells.

## Decisions to make

| Decision | Proposal | Needed by |
| --- | --- | --- |
| Messages of the rules | Decided in the [plan](plan.md#validation): our own words, not those `controller-gen` generates | step 2 |
| Where the code of the settings lives | Decided in the [plan](plan.md#rendering): in `stateless`, until `stateful` needs it | step 2 |
| How a test tells that a container was restarted | The restart count of a pod of the component is above zero | step 4 |

## Steps

| Step | Title | Status |
| --- | --- | --- |
| 0 | Task breakdown | done |
| 1 | Walking skeleton: run a command | todo |
| 2 | Take values from Secrets and ConfigMaps | todo |
| 3 | Send requests to a component only when it is ready for them | todo |
| 4 | Restart a component that hangs | todo |
| 5 | Set the CPU and memory | todo |
| 6 | Close the feature | todo |

## Step 1 — Walking skeleton: run a command

The simplest setting, through every layer. It comes first because the
scenarios of step 2 use it to show the values a container receives.

- **Covers:** the story on the command and the arguments; the scenario of
  [`run-a-command.feature`](fixtures/run-a-command.feature).
- **Changes:**
  - **API:** `command` and `args`.
  - **Rendering:** both go to the container, and are left out when not given.
  - **Acceptance:** `a pod in the namespace gets the answer "…" from "…"`,
    which reads what the pod received from its termination message.
  - **Spec:** status `in-progress`, in the spec and in M2; M2 is
    `in-progress` too.
- **Depends on:** —
- **Done when:**
  - [x] The scenario passes, and is no longer tagged `@wip`.
  - [x] Unit tests cover a command and arguments, each alone, and neither.
  - [x] By hand on a Kind cluster: upgrading Kogg from
    `v0.1.0-alpha.1` doesn't restart the pods of an Application.
  - [x] `just ci` passes.

## Step 2 — Take values from Secrets and ConfigMaps

- **Covers:** the story on values from a Secret or a ConfigMap; the rules on
  the environment, on never reading a Secret, and on a missing one; the
  scenarios of
  [`take-values-from-secrets.feature`](fixtures/take-values-from-secrets.feature);
  the examples *Environment* of
  [`reject-invalid-settings.feature`](fixtures/reject-invalid-settings.feature).
- **Changes:**
  - **API:** `from`, with `secret` or `configMap`, and `key`. `value` becomes
    a pointer, and a variable has exactly one of the two.
  - **Rendering:** `env.go`, which still accepts a variable with neither, as
    one stored before the upgrade may have.
  - **Acceptance:** the steps that create a Secret and a ConfigMap, in a new
    `configuration` package, and `the application developer applied the
    Application:`.
- **Sub-steps:**
  - [x] A container receives values from a Secret and a ConfigMap.
  - [x] A component whose Secret is missing isn't ready, nor stalled, and
    becomes ready once it exists.
  - [ ] Invalid variables are rejected.
- **Depends on:** step 1, for the command that shows the values.
- **Done when:**
  - [ ] The two scenarios and the examples *Environment* pass, and are no
    longer tagged `@wip`.
  - [ ] Unit tests cover each source, an empty value and no value.
  - [x] By hand on the Kind cluster: `kubectl auth can-i` says that the
    manager's service account can read neither Secrets nor ConfigMaps.
  - [ ] By hand on the Kind cluster: an Application stored with a variable
    without a value keeps working after the upgrade, and can still change.
  - [ ] `just ci` passes.

## Step 3 — Send requests to a component only when it is ready for them

- **Covers:** the story on a component that can answer; the rule on the checks
  of a probe; the scenarios of
  [`check-health.feature`](fixtures/check-health.feature), except
  *A container whose liveness probe fails is restarted*; the examples *Probes*
  of
  [`reject-invalid-settings.feature`](fixtures/reject-invalid-settings.feature).
- **Changes:**
  - **API:** `probes.readiness`, with exactly one check among `http`, `tcp`
    and `command`.
  - **Rendering:** `probes.go`.
  - **Acceptance:** the step on the readiness probe of a container.
- **Depends on:** step 2, for `the application developer applied the
  Application:`.
- **Done when:**
  - [ ] The scenarios and the examples *Probes* pass, and are no longer
    tagged `@wip`.
  - [ ] *A change whose readiness probe fails doesn't replace what runs* was
    seen failing without the probe.
  - [ ] Unit tests cover each check, and no probe.
  - [ ] Envtest shows that going from one check to another, then to none,
    leaves nothing of the old one.
  - [ ] `just ci` passes.

## Step 4 — Restart a component that hangs

The second probe, and the timing both probes take: a test can't wait for
the 30 seconds Kubernetes needs by default to call a container hung.

- **Covers:** the story on a component that hangs; the rules on the timing of
  probes and on durations; the scenario *A container whose liveness probe fails
  is restarted* of [`check-health.feature`](fixtures/check-health.feature); the
  examples *Timing* of
  [`reject-invalid-settings.feature`](fixtures/reject-invalid-settings.feature).
- **Changes:**
  - **API:** `probes.liveness`; `initialDelay`, `period`, `timeout` and
    `failures` on both probes; the type `Duration`.
  - **Rendering:** durations in whole seconds.
  - **Acceptance:** `the container of the component "…" is restarted`.
- **Depends on:** step 3.
- **Done when:**
  - [ ] The scenario and the examples *Timing* pass, and are no longer
    tagged `@wip`.
  - [ ] Unit tests cover each timing, given and left out, and a duration in
    minutes.
  - [ ] Envtest covers the edges of durations: `0s` for `initialDelay` only,
    `24h` accepted and `25h` rejected.
  - [ ] `just ci` passes.

## Step 5 — Set the CPU and memory

- **Covers:** the story and the rule on CPU and memory; the rule on a removed
  setting; the scenarios of
  [`set-resources.feature`](fixtures/set-resources.feature); the examples
  *Resources* of
  [`reject-invalid-settings.feature`](fixtures/reject-invalid-settings.feature).
- **Changes:**
  - **API:** `resources`, with `cpu` and `memory`; the type `Quantity`.
  - **Rendering:** `resources.go`.
  - **Acceptance:** the steps on the requests and the limits of a container.
- **Depends on:** step 2, for `the application developer applied the
  Application:`.
- **Done when:**
  - [ ] The two scenarios and the examples *Resources* pass, and are no longer
    tagged `@wip`.
  - [ ] Unit tests cover a request alone, a limit alone and both, for CPU and
    memory.
  - [ ] Envtest covers the edges of quantities: a number and a string, zero,
    and negative ones written both ways.
  - [ ] Envtest shows that an unchanged component with every setting of the
    spec is not written again.
  - [ ] `just ci` passes.

## Step 6 — Close the feature

- **Covers:** the spec as a whole.
- **Changes:**
  - **Spec:** status `done`, in the spec and in
    [M2](../milestones/m2-real-applications.md); the spec, plan and fixtures
    describe what was built.
  - **README:** its example shows the settings.
  - **Knowledge:** ADR-0018 is accepted; what we learned goes into the bundle.
- **Depends on:** steps 1 to 5.
- **Done when:**
  - [ ] No scenario of the spec is tagged `@wip`, and `just ci` passes on
    fresh clusters.
  - [ ] By hand on the Kind cluster: the example of the spec, with images
    that exist, becomes ready.
  - [ ] After the acceptance tests, the manager logs no reconcile error
    that repeats.
  - [ ] The bundle is current, and `just lint` passes.

An alpha release comes next, as M2 plans one after each spec. It is a commit
and a tag of its own, when the user asks for it.
