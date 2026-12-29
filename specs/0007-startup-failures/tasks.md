# 0007 — Startup failures: tasks

## Rules

Every step follows the step rules of ADR-0002 and meets the definition of
done in `knowledge/conventions/definition-of-done.md`, and is sized as
`knowledge/conventions/sizes.md` says. In this spec, also:

- **Outside-in:** a step starts by removing the `@wip` tag from the
  scenarios it covers and running them, then goes down through the envtest
  and unit tests ([plan](plan.md#tests)).
- **Each step brings whole causes:** where Kubernetes reports them, their
  message, and their place in the order of the
  [plan](plan.md#finding-the-cause). The order has only the causes of the
  steps done so far.
- **Every wording of Kubernetes that Kogg rewrites** gets a unit test with
  the message as Kind gave it, and a case for a wording Kogg doesn't
  recognise.

## Decisions to make

| Decision | Proposal | Needed by |
| --- | --- | --- |
| Why an image can't be pulled | Decided in the [spec](spec.md#causes): `can't be pulled` in step 1, then why, as containerd words it, in step 6 | step 6 |
| How a scenario makes the cluster refuse pods | A `ResourceQuota` of zero pods in the namespace of the scenario | step 3 |
| How long a scenario waits for a container that fails | The harness's usual wait: the first exit and the first `OOMKilled` come within seconds, before the back-off grows | step 4 |
| Whether the Ready condition gives the causes | Decided in the [spec](spec.md#rules): no, the components say them | step 8 |

## Steps

| Step | Title | Size | Status |
| --- | --- | --- | --- |
| 0 | Task breakdown | XS | done |
| 1 | Walking skeleton: an image that can't be pulled | XL | done |
| 2 | A missing Secret, ConfigMap or key | S | done |
| 3 | Pods that can't be scheduled or created | M | done |
| 4 | Containers that fail | M | done |
| 5 | Only the pods of the latest change | M | done |
| 6 | Why an image can't be pulled | S | done |
| 7 | One cause among several pods | S | done |
| 8 | Close the feature | S | done |

## Step 1 — Walking skeleton: an image that can't be pulled

The cause that spec `0002` already shows without saying it, through every
layer: the cache, the watch, the permissions, and the message. The pods of
the component are read by their labels only; step 5 narrows them to the
latest change.

- **Covers:** the first story; the rules on the message, the status that
  follows the pods and the Application that isn't stalled; the scenario
  *A component whose image can't be pulled says so* of
  [`report-why-pods-dont-start.feature`](fixtures/report-why-pods-dont-start.feature);
  the scenario *A component that can't run keeps the Application not
  ready* of spec `0002`, whose message changes.
- **Changes:**
  - **Manager:** the cache holds only the pods labelled
    `kogg.io/component` (ADR-0020), from `application.CacheOptions`.
  - **Controller:** reads the pods of each component from the cache, and
    watches pods, mapped to the Application of their label; permissions to
    `get`, `list` and `watch` pods.
  - **Inspect:** the health of a Deployment takes its pods, with the image
    as the only cause of pods; `stateless.Status` takes the pods too.
  - **Tests:** an `APod` recipe in `internal/apitest`.
  - **Spec:** status `in-progress`, in the spec and in M2. Spec `0002`'s
    scenario checks the readiness of each component and the start of the
    message, and leaves the cause to this spec.
- **Sub-steps,** each its own commit (XL, see
  `knowledge/conventions/sizes.md`):
  1. **Inspect Deployments and Services (S), done:** a refactoring that
     moves the readiness, rollout and replicas of Deployments and the
     address of Services from `stateless` to the new package
     `internal/inspect`, with their tests and nothing else changed, and the
     `aDeployment` recipe to `internal/apitest` as `ADeployment`
     (ADR-0021). The address now comes from the Service the controller
     applied, which `stateless.Status` receives; the spec became
     `in-progress` with it.
  2. **Call details observations (S), done:** the field `details` of a
     component's status becomes `observations`, in the API, the CRD, the
     code and the acceptance step; spec `0002`'s `report-details.feature`
     becomes `report-observations.feature`, and its spec and plan follow.
  3. **Report an image that can't be pulled (L), done:** everything else
     above, and the acceptance steps on the readiness of one component. The
     pods are read for every component, since the cache makes it cheap,
     rather than only for one that isn't ready, which would have split
     `stateless.Status` in two; an envtest checks the filter of the cache,
     so only the role was left to check by hand.
  4. **Nested recipes in `mint` (S), done:** a refactoring after the step,
     so the pods of step 4 can hold containers made by their own recipe, and
     `TheSame` for values a test already has (see the plan's tests).
     `AListOf` makes a list an order of its own, minted by `f.Mint`, rather
     than a `MintAll` beside it; `shop` and `change` take orders.
- **Depends on:** —
- **Done when:**
  - [x] The scenario passes and is no longer tagged `@wip`, and that of spec
    `0002` passes with its new message.
  - [x] Unit tests cover each waiting reason of an image, a ready pod, and a
    pod still starting.
  - [x] Envtest shows that a pod whose status changes changes the message,
    without the Application being applied again.
  - [x] The role grants only reading pods, checked by hand on Kind, and the
    cache holds no pod without the label, checked by an envtest.
  - [x] `just ci` passes.

## Step 2 — A missing Secret, ConfigMap or key

The causes that spec `0004` made possible, rewritten in Kogg's words.

- **Covers:** the story on what is missing; the rule on values that never
  appear; the scenarios *A component whose Secret doesn't exist says so,
  until it exists* and *A component says which ConfigMap or key is
  missing* of
  [`report-why-pods-dont-start.feature`](fixtures/report-why-pods-dont-start.feature).
- **Changes:**
  - **Inspect:** `CreateContainerConfigError`, rewritten from the wordings of
    the kubelet, quoted as is when Kogg doesn't recognise them.
  - **Example:** the README of `examples/` shows the message of
    `2-greeter.yaml` before its settings exist.
- **Depends on:** step 1.
- **Done when:**
  - [x] Both scenarios pass, and are no longer tagged `@wip`.
  - [x] Unit tests cover a missing Secret, ConfigMap and key, and a wording
    Kogg doesn't recognise.
  - [x] The example shows the message on Kind, then none once its settings
    exist.
  - [x] `just ci` passes.
- **As built:** the rewrites are a table of patterns and replacements,
  tried in order, the first that recognises the message winning. The key of
  a Secret and of a ConfigMap share one, as the kubelet spells their kind as
  Kogg does; the namespace it adds is dropped. The message of the container
  status carries no `Error:` prefix, which only the event adds. The kubelet
  stops at the first value it can't resolve, so the example names its
  ConfigMap, which comes first.

## Step 3 — Pods that can't be scheduled or created

The causes before a pod reaches a node, one on the pod and one on the
Deployment.

- **Covers:** the story on pods no node can run or the cluster refuses; the
  scenarios *A component whose pods no node can run says so* and *A
  component whose pods the cluster refuses to create says so* of
  [`report-why-pods-dont-start.feature`](fixtures/report-why-pods-dont-start.feature).
- **Changes:**
  - **Inspect:** the condition `PodScheduled` of a pod, quoted without the
    advice on preemption, first among the causes of pods; the condition
    `ReplicaFailure` of a Deployment, quoted without the names of pods,
    before the causes of its pods.
  - **Acceptance:** `the component "…" of the Application "…" is not ready,
    with a message containing "…"`, and `the namespace allows no pods`, in
    a new `namespace` package.
- **Depends on:** step 1.
- **Done when:**
  - [x] Both scenarios pass, and are no longer tagged `@wip`.
  - [x] Unit tests cover both causes, what is left out of their messages,
    and the order against an image that can't be pulled.
  - [x] `just ci` passes.
- **As built:** the scheduler's message is cut at the space before
  `preemption:`, so its own full stop stays and a message without that
  advice is kept whole.
  The prefix `pods can't be created:` is Kogg's, so it comes before any
  refusal, one Kogg recognises (`pods "…" is forbidden:` dropped) or not,
  such as an admission webhook's. The table of rewrites became a type of
  its own, `rewrites`, shared by missing settings and refused pods. A test
  of the order holds a pod both unschedulable and pulling, which a real pod
  never is; swapping either order in the code makes it fail.

## Step 4 — Containers that fail

The causes of a container that starts, or tries to, then fails, whose state
differs between versions of Kubernetes.

- **Covers:** the story on containers that crash or go over their memory
  limit, and the one on the command; the rule on a message that changes
  only with the cause; the scenarios of
  [`report-why-containers-fail.feature`](fixtures/report-why-containers-fail.feature).
- **Changes:**
  - **Inspect:** the command that can't start, the memory, the exit code, and
    the readiness probe, from the current state of a container that ended
    or its last state while it waits with `CrashLoopBackOff`.
  - **Example:** the README of `examples/` shows the message of
    `5-thumbnails.yaml` once it goes over its limit.
- **Depends on:** step 1.
- **Done when:**
  - [x] The four scenarios pass, and are no longer tagged `@wip`, on both
    versions of `just ci`.
  - [x] Unit tests cover each cause, both states of a container that ended,
    and a running container whose last state ended.
  - [x] Envtest shows that a container that ends again, with a restart count
    one higher, writes no status.
  - [x] `just ci` passes.
- **As built:** Kind on 1.37 showed the ends in the current state, exit code
  137 for `OOMKilled`, and a command that can't start as a waiting
  `RunContainerError` or an ended `StartError`, both with the runtime's
  message. A container's causes follow its life: waiting, running, ended;
  one function reads where its end is, so the versions meet there only. A
  start failure is checked before the memory and the exit code, which would
  otherwise read `exits with code 128`. The runtime's message is kept from
  `error during container init:` on, by a third table of rewrites. The
  envtest was checked by a change that only alters the message from the
  second restart. The example shows that between two restarts the component
  is ready, its message empty: its container runs without a readiness probe.

## Step 5 — Only the pods of the latest change

Until now, the old pods of a change that can't roll out are read too, and
may hide the cause of the new ones, or give one of their own.

- **Covers:** the rule on the pods of the latest change; the scenario
  *While a change can't roll out, the component gives the cause of its new
  pods* of
  [`report-why-pods-dont-start.feature`](fixtures/report-why-pods-dont-start.feature).
- **Changes:**
  - **Manager:** the cache holds only the ReplicaSets labelled
    `kogg.io/component` too.
  - **Controller:** finds the latest ReplicaSet of the Deployment, by its
    revision, and reads only the pods of its `pod-template-hash`; no cause
    while the Deployment controller hasn't seen the latest generation;
    permissions to `get`, `list` and `watch` ReplicaSets.
- **Depends on:** step 1.
- **Done when:**
  - [x] The scenario passes, and is no longer tagged `@wip`.
  - [x] Envtest shows that a pod of an older ReplicaSet changes nothing.
  - [x] Unit tests or envtest cover a Deployment whose latest ReplicaSet
    isn't in the cache yet.
  - [x] `just ci` passes.
- **As built:** the scenario passed before any change, since the old pods
  ran fine; its old version now exits with code 3. It still passes before
  the change, because its last step waits until the message is right: by
  hand on Kind, the message gave the old pods' cause for a few seconds. The
  envtest is the red that drives the step. The pods of the latest change
  are picked by `inspect.PodsOfLatestChange`, pure, so that a CLI could use
  it: none while the generation is unseen, the same rule as the rollout,
  none for a Deployment without a revision, and none until its latest
  ReplicaSet, controlled by it, is cached. The recipes link objects by
  states that take orders: `OwnedBy` for a ReplicaSet, `MadeBy` for a pod,
  with `Superseded`, `OfAnOlderChange`, `Recreated` and `Unrevised`.

## Step 6 — Why an image can't be pulled

Until now, an image that can't be pulled gives only `can't be pulled`,
whether the image doesn't exist, the registry refuses it or can't be
reached.

- **Covers:** the cause *The image can't be pulled* of the
  [spec](spec.md#causes), with why; the scenarios that name an image of
  `registry.invalid` in
  [`report-why-pods-dont-start.feature`](fixtures/report-why-pods-dont-start.feature)
  change with it.
- **Changes:**
  - **`inspect`:** the waiting message of a container whose image can't be
    pulled is rewritten, as containerd words it, into `not found`,
    `registry unreachable`, or `not found, or access refused`; any other
    wording gives the image alone. The README of `examples/` shows no image
    that can't be pulled, so it doesn't change.
- **Depends on:** step 1.
- **Done when:**
  - [x] The scenarios pass with `registry unreachable` on both versions of
    `just ci`: `registry.invalid` resolves nowhere, without the cluster
    pulling from the internet.
  - [x] Unit tests cover each wording, with the message as Kind gave it, and
    a wording Kogg doesn't recognise.
  - [x] `just ci` passes.
- **As built:** Kind gave the three wordings from pods whose image is a tag
  that doesn't exist on Docker Hub, a registry that doesn't resolve, and a
  repository that doesn't exist on ghcr.io, which answers `403 Forbidden`
  as for a private one. Unlike the other causes, a wording no rewrite
  recognises isn't quoted: `rewrites` gained `recognise`, which says
  whether one does, and `rewrite` falls back on the message itself through
  it.

## Step 7 — One cause among several pods

Found while closing the feature: the component gave the cause of the first
pod of the list that had one, not the earliest cause in the order of the
[spec](spec.md#causes), and the cache lists pods in no order of their own,
so two pods failing differently could make the message change at each
reconcile.

- **Covers:** the rule *One cause for each component* of the
  [spec](spec.md#rules), across pods.
- **Changes:**
  - **`inspect`:** each cause has its rank in the order of the causes; the
    component gives the earliest among its pods, the first pod by name
    among equals.
- **Depends on:** steps 1 to 6.
- **Done when:**
  - [x] Unit tests show that the earliest cause wins whatever the order of
    the pods, and the first pod by name among equals. No scenario: Kind
    can't make two pods of one component fail differently on purpose.
  - [x] `just ci` passes.
- **As built:** every function that says a cause returns a `cause`, its
  words with its `rank`, whose zero value is no cause. `causeOf` sorts the
  pods by name and takes the first cause of lowest rank, with
  `slices.MinFunc`, which keeps the first among equals. Within a pod, the
  causes of its scheduling and of each container compete the same way.

## Step 8 — Close the feature

- **Covers:** the spec as a whole.
- **Changes:**
  - **Spec:** status `done`, in the spec and in
    [M2](../milestones/m2-real-applications.md); its open questions are
    answered; the spec, plan and fixtures describe what was built.
  - **Knowledge:** ADR-0020 and ADR-0021 are accepted; what we learned goes into
    the bundle, such as the wordings of the kubelet.
  - **Examples:** the README of `examples/` names the release its examples
    run on, which shows the causes of this spec, in the commit of that
    release.
- **Depends on:** steps 1 to 7.
- **Done when:**
  - [x] No scenario of the spec is tagged `@wip`, and `just ci` passes on
    fresh clusters.
  - [x] By hand on the Kind cluster: each example that fails shows its
    cause, and the manager's memory doesn't grow with pods of other
    namespaces.
  - [x] After the acceptance tests, the manager logs no reconcile error
    that repeats.
  - [x] The bundle is current, and `just lint` passes.
- **As built:** reading the spec against the code found that the earliest
  cause among pods wasn't picked, which became step 7. On Kind, `greeter`,
  `catalog` once broken and `thumbnails` gave their causes as the README of
  `examples/` says, and `search` is ready between its restarts. 500 pending
  pods without Kogg's labels in another namespace left the manager's heap
  where it was, about 11 MiB, while 500 labelled ones added about 3.6 MiB.
  After the 77 scenarios, the manager logged no error at all. The README of
  `examples/` names its release in the commit of the release, as for spec
  `0004`: naming `v0.2.0-alpha.2` before its tag would send readers to a
  release that doesn't exist.

An alpha release comes next, `v0.2.0-alpha.2`, as M2 plans one after each
spec. It is a commit and a tag of its own, when the user asks for it.
