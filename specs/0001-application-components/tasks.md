# 0001 — Application components: tasks

## Rules

Every step follows the step rules of ADR-0002 and meets the definition of
done in `knowledge/conventions/definition-of-done.md`. In this spec, also:

- **Outside-in:** a step starts by removing the `@wip` tag from the
  scenarios it covers and watching them fail, then goes down through the
  envtest and unit tests ([plan](plan.md#tests)).
- **Every scenario starts tagged `@wip`** (step 0) and keeps the tag until
  the step that covers it, so `just ci` passes after each step.
- **Selectors and owner references are final from step 1:** a Deployment's
  selector can't change once it exists, so the `kogg.io` labels and the
  controller owner reference come with the first Deployment, even though
  their scenarios are checked later.

## Decisions to make

| Decision | Proposal | Needed by |
| --- | --- | --- |
| Refine the definition of done, as ADR-0002 requires before the first implementation step | Go linter: `golangci-lint`, pinned in mise. Coverage: no target, the scenarios and the tests at each level decide. API compatibility: not checked while the API is `v1alpha1`. Kubernetes versions: one, per ADR-0006 | step 1 |
| Versions of `controller-runtime` and `k8s.io/api` | Decided: `controller-runtime` v0.25.3 and the `k8s.io/*` modules it requires, v0.37; envtest and the Kind node image follow the minor of `k8s.io/api` | step 1.3 |
| How the acceptance suite is kept out of `go test ./...` | Decided: the `acceptance` build tag, set by `just acceptance` and `just lint` | step 1.4 |
| Namespace of a scenario | Decided: `kat-` and a random suffix, deleted after the scenario unless it failed and `KEEP_NAMESPACE` is set | step 1.4 |
| Image of the pod that calls a component by name | Decided: `curlimages/curl` 8.24.0, pinned by digest with `nginx:1.27` and loaded into Kind by `just test-images` | step 3 |
| Reason of the event for a foreign resource | Decided: `ResourceConflict`, reused by the status conditions of spec `0002` | step 5 |
| Logging | Decided: ADR-0012 | step 1.3 |
| Assertions and waits in tests | Decided: Gomega without Ginkgo, ADR-0013 | step 1.4 |
| When the GitHub Actions workflow is added | Decided: once the repository was on GitHub, after step 3; it runs `just ci` (ADR-0011) | — |

## Steps

| Step | Title | Size | Status |
| --- | --- | --- | --- |
| 0 | Task breakdown | XS | done |
| 1 | Walking skeleton: one component becomes a Deployment | XL | done |
| 2 | Several components, default replicas, environment | L | done |
| 3 | Ports become a Service | L | done |
| 4 | Reject invalid Applications | M | done |
| 5 | Leave foreign resources alone | M | done |
| 6 | Close the feature | XS | done |

## Step 1 — Walking skeleton: one component becomes a Deployment

The thinnest path through every layer, built in sub-steps that each give a
result to see: the cluster, then a manager that runs on it, then a healthy
manager, then an Application with one `stateless` component that becomes a
Deployment.

- **Covers:** the first story; the criterion "each component becomes a
  Deployment named after the component, running its image with its
  replicas"; scenario *A component becomes a Deployment* of
  [`deploy-components.feature`](fixtures/deploy-components.feature).
- **Depends on:** —
- **Sub-steps:**
  - [x] **1.1 Cluster.** `just cluster create` creates a Kind cluster on rootless
    Podman, on an IPv4-only network of our own, with kube-proxy in `nftables`
    mode, at the node image matching `k8s.io/api`; `just cluster delete` removes
    it.
    - [x] No `kind` network with IPv6 is created: the network variable is
      the one the Podman provider reads, or ADR-0009 is corrected.
    - [x] Whether `iptable_nat` is needed is known, and ADR-0009 says so.
    - [x] The definition of done is refined with the decisions above,
      through okf.
  - [x] **1.2 Skeleton manager.** A `kogg` binary that reports its
    version and waits for termination, deployed on the cluster.
    - **Changes:** `cmd/kogg` reads its version, commit and whether the
      tree was modified from the Go build information, prints them at
      start, prints them and exits with `--version`, and stops on `SIGTERM`;
      `config/manager/` with the Namespace, ServiceAccount and Deployment,
      the image as `ko://github.com/testinfected/kogg/cmd/kogg`;
      `golangci-lint` pinned in mise and run by `just lint`; recipes
      `build`, `test` and `deploy`.
    - [x] `just build` then `bin/kogg --version` prints the version.
    - [x] `just deploy` builds the image with `ko`, loads it into Kind
      through Podman (ADR-0009: `kind.local` looks for Docker) and applies
      `config/manager/`; the manager pod runs, and `kubectl logs` shows its
      version.
    - [x] Deleting the pod stops the manager at once, on `SIGTERM`.
  - [x] **1.3 Health and logging.** The manager is a `controller-runtime`
    manager, with probes and structured logs.
    - **Changes:** `controller-runtime` and the `k8s.io/*` modules in
      `go.mod`; the manager serves `/healthz` and `/readyz`, used by the
      Deployment's probes, and metrics; logs go through `logr` to `log/slog`
      with Charm's `log` handler, JSON in the cluster and text locally, the
      level set by a flag; ADR-0012 records the logging choice.
    - [x] The manager pod becomes Ready through its readiness probe.
    - [x] `/healthz`, `/readyz` and `/metrics` answer through
      `kubectl port-forward`.
    - [x] `kubectl logs` shows one JSON line per event, the first with the
      version and commit; run locally, the logs are text.
  - [x] **1.4 First scenario.** The scenario passes.
    - **Changes:** leader election, with its Role for leases, now that there is
      a controller to elect; `api/v1alpha1` with `Application`, `Component` and
      `StatelessProperties` holding `image` and `replicas`, enough for the
      scenario; `controller-gen` generates DeepCopy and the CRD into
      `config/crd/`; `internal/component/stateless` renders a Deployment with
      the final selector labels, unit-tested; `internal/application` applies it
      with server-side apply, field manager `kogg`, and the Application as
      controller owner, with RBAC markers into `config/rbac/` and an envtest
      test; the acceptance harness in `test/acceptance`, with Godog in strict
      mode, reading `specs/*/fixtures/`, skipping `@wip`, a namespace per
      scenario, the steps of the scenario, and a dump of the Application, its
      events and resources and the manager's logs on failure; recipes
      `generate`, `acceptance` and `ci`, and `test` running envtest.
    - [x] The scenario passes with `just acceptance`, and a hand-applied
      Application shows its Deployment with
      `kubectl get deploy -l kogg.io/application=<name>`.
    - [x] `just test` runs the unit and envtest tests, and they pass.
    - [x] An undefined step fails `just acceptance`.
    - [x] `just ci` runs lint, tests and acceptance on a fresh cluster, and
      passes.

## Step 2 — Several components, default replicas, environment

- **Covers:** the criteria on Deployments and on `replicas` defaulting to 1;
  scenarios *Each component becomes its own Deployment*, *Replicas default
  to one* and *Environment variables are set on the container* of
  [`deploy-components.feature`](fixtures/deploy-components.feature).
- **Changes:**
  - **API:** `replicas` defaults to 1 in the schema; `env` with `name` and
    `value`, a list keyed by `name`.
  - **Rendering:** environment variables on the container; unit tests for
    several components and for `env`.
  - **Controller:** one Deployment per component; envtest with two
    components.
  - **Acceptance:** the steps for a table of components and for a
    container's environment.
- **Depends on:** step 1.
- **Done when:**
  - [x] The three scenarios pass, and their `@wip` tags are removed.
  - [x] `kubectl get application <name> -o yaml` shows `replicas: 1` when it
    was left out.
  - [x] `just ci` passes.

## Step 3 — Ports become a Service

- **Covers:** the second and third stories; the criteria on Services and on
  labels, owners and selectors; all scenarios of
  [`expose-ports.feature`](fixtures/expose-ports.feature), and *Created
  resources are labelled and owned by the Application* of
  [`deploy-components.feature`](fixtures/deploy-components.feature).
- **Changes:**
  - **API:** `ports` with `port` and `name`, a list keyed by `port`.
  - **Rendering:** container ports, and a `ClusterIP` Service named after
    the component when there are ports, with the four labels and the
    selector on the two `kogg.io` labels; unit tests.
  - **Controller:** applies the Service with the same owner and field
    manager; watches owned Services; RBAC for Services; envtest.
  - **Acceptance:** the steps for Services, ports, labels, selectors and
    owners, and a pod that calls a component by name.
- **Depends on:** step 2.
- **Done when:**
  - [x] The scenarios pass, and their `@wip` tags are removed.
  - [x] From a pod in the namespace, `curl http://<component>` answers.
  - [x] A component without ports has no Service.
  - [x] `just ci` passes.

## Step 4 — Reject invalid Applications

- **Covers:** the fourth story; the criterion on rejected Applications; all
  scenarios of
  [`reject-invalid-applications.feature`](fixtures/reject-invalid-applications.feature).
- **Changes:**
  - **API:** the validation of the plan
    ([Validation](plan.md#validation)): the enum on `type`, the pattern and
    length of component names, `MinLength`, `Minimum` and `Maximum`, list
    sizes, and the CEL rules on unnamed ports and on the Application's
    name; ADR-0008 is followed.
  - **Tests:** an envtest case per rejection, against the generated CRD.
  - **Acceptance:** the steps that apply with strict field validation and
    check the rejection message and that nothing was created.
- **Depends on:** step 3, for ports.
- **Done when:**
  - [x] Every example of the scenario outline and both other scenarios
    pass, and their `@wip` tags are removed.
  - [x] `kubectl apply` of an invalid Application prints a message naming
    the mistake.
  - [x] `kubectl explain application.spec.components.properties` documents
    every property.
  - [x] `just ci` passes.

## Step 5 — Leave foreign resources alone

- **Covers:** the fifth story; the criterion on foreign resources; all
  scenarios of
  [`leave-foreign-resources.feature`](fixtures/leave-foreign-resources.feature).
- **Changes:**
  - **Controller:** before applying, read the existing resource; when its
    controller reference isn't the Application, leave it, log it and
    record a `Warning` event with the reason decided above
    ([ADR-0007](../../knowledge/decisions/0007-write-resources-with-server-side-apply.md));
    RBAC for events; envtest for a foreign Deployment, a foreign Service
    and a resource of another Application.
  - **Acceptance:** the steps that create a resource without Kogg and
    check it is unchanged.
- **Depends on:** step 3, for Services.
- **Done when:**
  - [x] The scenarios pass, and their `@wip` tags are removed.
  - [x] `kubectl events` on the Application shows the conflict.
  - [x] `just ci` passes.

## Step 6 — Close the feature

- **Covers:** the spec as a whole.
- **Changes:**
  - **Spec:** status `done`; the spec, plan and fixtures describe what was
    built.
  - **Milestone:** spec `0001` is `done` in
    [M1](../milestones/m1-first-application.md).
  - **Knowledge:** the glossary terms of this spec say where they are in
    the code; what we learned goes into the bundle; the ADRs of the plan
    (0005 to 0009) are accepted, after ADR-0006 settled the supported
    Kubernetes versions.
- **Depends on:** steps 1 to 5.
- **Done when:**
  - [x] No scenario of the spec is tagged `@wip`, and `just ci` passes on a
    fresh cluster.
  - [x] The spec is `done` in the spec and in M1.
  - [x] The bundle is current, and `just lint` passes.
