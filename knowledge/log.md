# Log

## 2027-01-02

* **Update** [2027-01-02T02:36:33Z]: Updated concept `domain/glossary.md`. — Say when a stateful component is ready.

* **Update** [2027-01-02T01:36:24Z]: Updated concept `project/open-questions.md`. — CUE definitions name no related objects: the kind of a resource tells which ones it is judged from.

## 2026-12-31

* **Update** [2026-12-31T06:09:06Z]: Updated concept `project/kubevela-pain-points.md`. — Add objects that grow huge: revisions that copy every definition, and statuses that list every resource.

* **Update** [2026-12-31T05:58:48Z]: Updated concept `project/open-questions.md`. — Lean towards recording the kinds and namespaces an Application has used, not each resource, to find what to remove.

* **Update** [2026-12-31T05:21:17Z]: Updated concept `project/open-questions.md`. — Lean towards a custom resource, with expressions probably in CEL, for a platform to teach Kogg how to inspect a new kind, after M3.

## 2026-12-30

* **Update** [2026-12-30T23:45:06Z]: Updated concept `project/open-questions.md`. — Lean towards giving inspections to definitions as data, with a status by default, and towards plain CUE with no engine around it.
* **Update** [2026-12-30T21:56:27Z]: Updated concept `project/kubevela-pain-points.md`. — Add two ideas from KCL for Kogg's own errors: suggest the closest name, and messages written by the author of a definition.
* **Update** [2026-12-30T21:56:27Z]: Updated concept `project/open-questions.md`. — Lean towards CUE as the only full language, with room for another, and link what kro does for versions, composition and permissions.
* **Creation** [2026-12-30T21:56:22Z]: Documented concept `reference/kro-and-configuration-languages.md` (kro, and languages other than CUE). — Record what kro does that Kogg can borrow or should avoid, and how Pkl, KCL and CEL compare with CUE.
* **Update** [2026-12-30T21:44:07Z]: Updated concept `project/kubevela-pain-points.md`. — Add which traits apply to which components, never enforced for three years, and the errors of CUE, the same in 0.12 and 0.18.
* **Update** [2026-12-30T21:38:28Z]: Updated concept `project/open-questions.md`. — Ask where the documentation of a definition comes from.
* **Update** [2026-12-30T21:38:28Z]: Updated concept `project/kubevela-pain-points.md`. — Add the poor documentation of definitions, and the CUE constructs it doesn't support.
* **Update** [2026-12-30T21:35:59Z]: Updated concept `project/open-questions.md`. — Correct the identity KubeVela keeps in annotations, which users could forge; ask how an unchanged Application picks up a new version.
* **Update** [2026-12-30T21:35:59Z]: Updated concept `project/kubevela-pain-points.md`. — Add four points (Helm, picking up a changed definition, versioning, rendering of definitions), and what KubeVela's issue tracker says of each.
* **Update** [2026-12-30T21:26:37Z]: Updated concept `project/open-questions.md`. — Connect the pain points of KubeVela: policies, composing traits, a finalizer that must not block a namespace, an identity that loses its permissions, and fields left to other controllers.
* **Creation** [2026-12-30T21:26:20Z]: Documented concept `project/kubevela-pain-points.md` (What annoys application developers in KubeVela). — Record five pain points of KubeVela from an application developer's experience, to check later specs against.
* **Update** [2026-12-30T20:44:43Z]: Updated concept `project/open-questions.md`. — Permissions: say what acts as someone else before the two ways, so the list stays tight.
* **Update** [2026-12-30T20:44:06Z]: Updated concept `project/open-questions.md`. — Permissions: add acting as the user who applied the Application, by impersonation, as KubeVela does behind a feature gate. CUE: note the plan of spec 0005, where a type names the related objects it judges from.

## 2026-12-29

* **Update** [2026-12-29T22:16:43Z]: Updated concept `domain/glossary.md`. — Name in the code what the plan of spec 0005 introduces: component.Type, v1alpha1.Properties, the stateful package and v1alpha1.Volume.
* **Creation** [2026-12-29T22:16:23Z]: Documented concept `decisions/0022-read-volume-claims-and-storage-classes.md` (ADR-0022: Read volume claims and storage classes, never write them). — Propose ADR-0022, extracted from the plan of spec 0005.
* **Update** [2026-12-29T22:03:18Z]: Updated concept `domain/glossary.md`. — Add stateful and Volume, for spec 0005.
* **Update** [2026-12-29T21:39:09Z]: Updated concept `project/overview.md`. — Spec 0007 is released as v0.2.0-alpha.2.
* **Update** [2026-12-29T21:36:52Z]: Updated concept `reference/kubernetes-api-behaviour.md`. — Quote the message of ImagePullBackOff without a trailing space.
* **Update** [2026-12-29T21:26:07Z]: Updated concept `project/overview.md`. — Spec 0007 is done on main: a component that doesn't run says why in its status; no release has it yet.
* **Update** [2026-12-29T21:25:35Z]: Updated concept `reference/kubernetes-api-behaviour.md`. — Add what spec 0007 taught: the wordings of the kubelet, containerd and the scheduler, where each version shows a container's end, and how to find the pods of a Deployment's latest change.
* **Update** [2026-12-29T21:25:05Z]: Updated concept `decisions/0021-inspect-each-kind-of-resource.md`. — Accepted, as spec 0007 closes: internal/inspect gives the health and observations of Deployments and Services.
* **Update** [2026-12-29T21:25:05Z]: Updated concept `decisions/0020-read-pods-through-a-filtered-cache.md`. — Accepted, as spec 0007 closes: the cache holds only the pods and ReplicaSets labelled kogg.io/component.
* **Update** [2026-12-29T20:41:38Z]: Updated concept `conventions/repository.md`. — Add octocov and gocloc, run by just coverage and just stats, and .octocov.yml; list the ReplicaSet recipe and the states that take orders.
* **Update** [2026-12-29T00:27:05Z]: Updated concept `conventions/repository.md`. — Tests nest recipes in mint: f.Mint, AListOf and TheSame; APod and AContainer in apitest (spec 0007, sub-step 1.4)

## 2026-12-28

* **Update** [2026-12-28T18:19:04Z]: Updated concept `project/open-questions.md`. — The address is reported in observations.

* **Update** [2026-12-28T18:19:04Z]: Updated concept `domain/glossary.md`. — Observations is now the name in the code: the status field and inspect.Inspection.

* **Update** [2026-12-28T18:02:02Z]: Updated concept `decisions/0021-inspect-each-kind-of-resource.md`. — A health says why only from the objects it is given; a reason for tools may come once something reads it.

* **Update** [2026-12-28T05:09:37Z]: Updated concept `domain/glossary.md`. — Ready comes from the health inspect.Deployment gives.

* **Update** [2026-12-28T05:09:37Z]: Updated concept `conventions/repository.md`. — internal/inspect, and ADeployment moved to apitest, for spec 0007 sub-step 1.1.

* **Update** [2026-12-28T05:02:31Z]: Updated concept `project/open-questions.md`. — CUE question 6: pure functions for rendering, functions that read the cluster for health and status.

* **Update** [2026-12-28T04:59:31Z]: Updated concept `project/open-questions.md`. — CUE question 6: Go functions offered to definitions, as KubeVela's providers.

* **Update** [2026-12-28T04:59:31Z]: Updated concept `reference/kubevela-features.md`. — Add providers: Go functions CUE calls through imported packages, as recalled.

* **Update** [2026-12-28T04:53:22Z]: Updated concept `project/open-questions.md`. — CUE question 5 asks how definitions get inspections, ADR-0021.

* **Update** [2026-12-28T04:53:22Z]: Updated concept `project/overview.md`. — Shared health becomes a shared inspection: health and observations.

* **Update** [2026-12-28T04:53:22Z]: Updated concept `domain/glossary.md`. — Add Inspection and Observations, which replace Details, for ADR-0021; Health and Cause live in internal/inspect.

* **Update** [2026-12-28T04:52:02Z]: Updated concept `decisions/0021-inspect-each-kind-of-resource.md`. — Renamed from describe-the-health-of-each-kind-of-resource: inspect gives health and observations; details become observations.

* **Update** [2026-12-28T04:44:03Z]: Updated concept `project/overview.md`. — Link the shared health to ADR-0021.

* **Update** [2026-12-28T04:44:03Z]: Updated concept `domain/glossary.md`. — Add Health, for ADR-0021: the health of each kind of Kubernetes resource; Cause moves to internal/health.

* **Creation** [2026-12-28T04:43:10Z]: Documented concept `decisions/0021-describe-the-health-of-each-kind-of-resource.md` (ADR-0021: Describe the health of each kind of Kubernetes resource). — Proposed while planning spec 0007: health per kind of resource, shared by every kind of component and a future CLI.

* **Update** [2026-12-28T04:35:52Z]: Updated concept `project/open-questions.md`. — Add how CUE components get Kogg's health checks, and what a kogg CLI shows.

* **Update** [2026-12-28T04:35:52Z]: Updated concept `project/overview.md`. — To consider: health shared by Go and CUE components, and a kogg CLI.

* **Update** [2026-12-28T02:23:53Z]: Updated concept `conventions/sizes.md`. — Renamed from step-sizes: features get ship sizes, checked against the points of their steps.

* **Update** [2026-12-28T01:39:50Z]: Updated concept `conventions/step-sizes.md`. — Spell sub-steps as ADR-0002 does.

* **Creation** [2026-12-28T01:38:44Z]: Documented concept `conventions/step-sizes.md` (Step sizes). — Steps get a size from spec 0007 on; the done specs were sized afterwards, from their commits.

## 2026-12-27

* **Update** [2026-12-27T23:55:13Z]: Updated concept `domain/glossary.md`. — Add Cause, for spec 0007: why a component that isn't ready doesn't run.
* **Creation** [2026-12-27T23:54:29Z]: Documented concept `decisions/0020-read-pods-through-a-filtered-cache.md` (ADR-0020: Read pods through a cache of what Kogg labels). — Proposed while planning spec 0007, which reports why pods don't start.
* **Update** [2026-12-27T23:18:42Z]: Updated concept `project/overview.md`. — Component settings ship in v0.2.0-alpha.1; each spec of M2 gives an alpha of 0.2.0.
* **Update** [2026-12-27T23:09:47Z]: Updated concept `project/overview.md`. — Spec 0004 is done: components take settings on main, not yet released.
* **Creation** [2026-12-27T23:09:19Z]: Documented concept `reference/kubernetes-api-behaviour.md` (Kubernetes API behaviour Kogg relies on). — Lessons from spec 0004, tried on Kubernetes 1.35 and 1.37.
* **Update** [2026-12-27T23:09:06Z]: Updated concept `conventions/repository.md`. — Describe internal/apitest, the shared recipes of Kogg's API, and when a recipe moves there.
* **Update** [2026-12-27T23:09:06Z]: Updated concept `decisions/0018-shape-of-the-api.md`. — Accepted as spec 0004 closes: its settings were built in this shape.
* **Update** [2026-12-27T20:42:22Z]: Updated concept `conventions/test-driven-steps.md`. — When a step adds a helper, look for older code that does the same by hand, and propose moving it in a refactor commit of its own.

## 2026-12-26

* **Update** [2026-12-26T03:24:23Z]: Updated concept `conventions/test-driven-steps.md`. — A third way to do a step: one test at a time, with parts for the person to code.
* **Update** [2026-12-26T02:48:46Z]: Updated concept `conventions/repository.md`. — The examples folder.
* **Update** [2026-12-26T02:48:46Z]: Updated concept `conventions/definition-of-done.md`. — Each feature comes with an example, new or updated, that was applied on Kind.

## 2026-12-24

* **Update** [2026-12-24T19:45:59Z]: Updated concept `decisions/0019-website-on-github-pages.md`. — The site waits for M3 at least: the README is enough until then.
* **Creation** [2026-12-24T19:43:31Z]: Documented concept `decisions/0019-website-on-github-pages.md` (ADR-0019: Website on GitHub Pages). — Proposed: Hugo, GitHub Pages, and Cloudflare for DNS only.

## 2026-12-23

* **Creation** [2026-12-23T21:37:59Z]: Documented concept `decisions/0018-shape-of-the-api.md` (ADR-0018: Shape of the API). — Proposed while drafting spec 0004, whose settings first copied the shape of the Kubernetes API.
* **Update** [2026-12-23T20:21:28Z]: Updated concept `reference/kubevela-features.md`. — How helmchart and k8s-objects work, read from the code of v1.12.
* **Update** [2026-12-23T20:21:28Z]: Updated concept `project/open-questions.md`. — Raw resources, Helm charts and the permissions they need, for M4.
* **Update** [2026-12-23T07:14:57Z]: Updated concept `decisions/0011-ci-with-just-and-mise.md`. — Accepted: every change since the first CI run, and the first release, went through it.
* **Update** [2026-12-23T07:14:06Z]: Updated concept `project/overview.md`. — Kogg has its first release, v0.1.0-alpha.1.
* **Update** [2026-12-23T07:14:06Z]: Updated concept `decisions/0010-release-with-goreleaser.md`. — Accepted: v0.1.0-alpha.1 was released this way, and installed from its public address.
* **Update** [2026-12-23T06:44:28Z]: Updated concept `decisions/0011-ci-with-just-and-mise.md`. — The release workflow runs the checks of a change first, then publishes from a job of its own.
* **Update** [2026-12-23T06:35:01Z]: Updated concept `decisions/0010-release-with-goreleaser.md`. — A release is rehearsed with just release-snapshot, in a temporary clone.
* **Update** [2026-12-23T05:58:16Z]: Updated concept `decisions/0010-release-with-goreleaser.md`. — Images go to ghcr.io, versions are chosen by hand, signatures are keyless; ko resolves the manifests just deploy applies.
* **Update** [2026-12-23T04:58:24Z]: Updated concept `project/open-questions.md`. — Whether listing what an Application controls is still enough once definitions create any kind.
* **Update** [2026-12-23T04:58:24Z]: Updated concept `project/overview.md`. — What Kogg does today, now that there is code.
* **Update** [2026-12-23T04:58:24Z]: Updated concept `conventions/definition-of-done.md`. — A test that passes at once is seen failing on the assertion that matters, against a broken copy.
* **Update** [2026-12-23T04:58:24Z]: Updated concept `domain/glossary.md`. — Ready and Reconciling take into account a leftover that can't be removed.
* **Update** [2026-12-23T04:58:24Z]: Updated concept `decisions/0017-remove-what-an-application-no-longer-needs.md`. — Accepted, as built by spec 0003, with what happens when a removal fails.

## 2026-12-22

* **Update** [2026-12-22T22:47:18Z]: Updated concept `conventions/definition-of-done.md`. — On Kind, a test of a reaction also waits for the components to be ready.
* **Update** [2026-12-22T22:23:09Z]: Updated concept `conventions/definition-of-done.md`. — A test that a resource stays compares its UID, as Kogg may have created it again.
* **Update** [2026-12-22T21:29:04Z]: Updated concept `domain/glossary.md`. — Leftover says where it is in the code.
* **Update** [2026-12-22T13:56:07Z]: Updated concept `domain/glossary.md`. — New term from the plan of spec 0003: leftover.
* **Creation** [2026-12-22T13:56:00Z]: Documented concept `decisions/0017-remove-what-an-application-no-longer-needs.md` (ADR-0017: Remove what an Application no longer needs). — Proposed with the plan of spec 0003.
* **Update** [2026-12-22T04:30:05Z]: Updated concept `project/open-questions.md`. — Stuck Applications: whether a passed progress deadline or a denied apply stalls the Application.
* **Update** [2026-12-22T04:30:05Z]: Updated concept `conventions/definition-of-done.md`. — A test of a reaction waits for the state before the change; the oldest and newest Kubernetes are tested, as in ADR-0006.
* **Update** [2026-12-22T04:30:05Z]: Updated concept `domain/glossary.md`. — Ready, Reconciling, Stalled, Details and foreign resource say where they are in the code.
* **Update** [2026-12-22T04:30:05Z]: Updated concept `decisions/0016-report-status-with-kstatus-conditions.md`. — Accepted, as built by spec 0002.

## 2026-12-18

* **Update** [2026-12-18T04:34:35Z]: Updated concept `conventions/repository.md`. — How an order of mint reads: That, ThatHas and ThatIs, then And, AndHas and AndIs.
* **Update** [2026-12-18T01:54:43Z]: Updated concept `conventions/repository.md`. — Pointers with new(expr) rather than ptr.To; test data with internal/mint, dot-imported.

## 2026-12-17

* **Update** [2026-12-17T05:22:34Z]: Updated concept `conventions/repository.md`. — Go 1.27 generic methods: on concrete types only, accepted by golangci-lint and gopls.
* **Update** [2026-12-17T04:59:17Z]: Updated concept `project/open-questions.md`. — Open question on the cluster domain of component addresses: flag, then detection, then cluster.local.
* **Update** [2026-12-17T04:49:24Z]: Updated concept `conventions/test-driven-steps.md`. — Show each failed assertion as the test runner prints it, not a one-line summary.

## 2026-12-16

* **Update** [2026-12-16T00:02:01Z]: Updated concept `project/open-questions.md`. — Answered: Kogg leaves alone an Application whose namespace is being deleted.

## 2026-12-15

* **Update** [2026-12-15T23:54:49Z]: Updated concept `conventions/commits.md`. — Examples of commit subjects for each phase and step of a spec.
* **Update** [2026-12-15T23:54:49Z]: Updated concept `decisions/0002-spec-driven-development-workflow.md`. — Work outside a step needs no spec but keeps specs true; tasks.md says when a step must not be released alone; open question on finding specs from the code.
* **Update** [2026-12-15T23:42:03Z]: Updated concept `decisions/0002-spec-driven-development-workflow.md`. — At the start of each step the agent asks how to do it: the whole step, or one test at a time.
* **Creation** [2026-12-15T23:41:55Z]: Documented concept `conventions/test-driven-steps.md` (A step of tasks.md, one test at a time). — Add the test-driven way of doing a step of tasks.md
* **Update** [2026-12-15T04:01:53Z]: Updated concept `conventions/repository.md`. — How the acceptance suite reads its tables: expectations through a projection, inputs per concept.
* **Update** [2026-12-15T02:51:52Z]: Updated concept `decisions/0016-report-status-with-kstatus-conditions.md`. — A status write that conflicts is no error: the newer resource reconciles it again.
* **Update** [2026-12-15T02:38:16Z]: Updated concept `conventions/repository.md`. — gopls is pinned in mise for Serena, .serena/ is not committed, and just lint checks the Markdown of specs/.
* **Creation** [2026-12-15T02:10:33Z]: Documented concept `decisions/0016-report-status-with-kstatus-conditions.md` (ADR-0016: Report status with kstatus conditions). — Proposed with the plan of spec 0002 application status.

## 2026-12-14

* **Update** [2026-12-14T05:51:21Z]: Updated concept `conventions/repository.md`. — The README and the logo.
* **Update** [2026-12-14T05:44:00Z]: Updated concept `decisions/0004-api-group.md`. — The API group is named after the project's own domain, kogg.io.
* **Update** [2026-12-14T05:43:47Z]: Updated concept `reference/kubevela-features.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:47Z]: Updated concept `project/overview.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:47Z]: Updated concept `project/open-questions.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:47Z]: Updated concept `domain/glossary.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:47Z]: Updated concept `decisions/0015-ownership-and-labels.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:47Z]: Updated concept `decisions/0014-license-under-apache-2.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:47Z]: Updated concept `decisions/0013-test-assertions-with-gomega.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:47Z]: Updated concept `decisions/0012-logging.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:47Z]: Updated concept `decisions/0011-ci-with-just-and-mise.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:47Z]: Updated concept `decisions/0010-release-with-goreleaser.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:47Z]: Updated concept `decisions/0009-images-with-ko-and-podman.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:47Z]: Updated concept `decisions/0007-write-resources-with-server-side-apply.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:47Z]: Updated concept `decisions/0006-test-levels-and-acceptance-harness.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:47Z]: Updated concept `decisions/0005-controller-runtime.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:46Z]: Updated concept `decisions/0004-api-group.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:46Z]: Updated concept `decisions/0003-clean-slate-oam-runtime.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:46Z]: Updated concept `decisions/0001-record-architecture-decisions.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:46Z]: Updated concept `conventions/repository.md`. — Katamaran is renamed Kogg.
* **Update** [2026-12-14T05:43:46Z]: Updated concept `conventions/knowledge-bundle.md`. — Katamaran is renamed Kogg.
* **Creation** [2026-12-14T05:20:56Z]: Documented concept `decisions/0015-ownership-and-labels.md` (ADR-0015: Ownership in owner references, selection in fixed labels). — Ownership and labels of the resources Katamaran creates.
* **Update** [2026-12-14T05:18:28Z]: Updated concept `reference/kubevela-features.md`. — KubeVela's owner labels and their migration.
* **Update** [2026-12-14T05:12:28Z]: Updated concept `reference/kubevela-features.md`. — What KubeVela's ResourceTracker is for, and its types.
* **Update** [2026-12-14T05:04:08Z]: Updated concept `domain/glossary.md`. — Details, for spec 0002.
* **Update** [2026-12-14T04:57:40Z]: Updated concept `reference/kubevela-features.md`. — The fields of KubeVela's Application status.
* **Update** [2026-12-14T04:48:15Z]: Updated concept `domain/glossary.md`. — Reconciling, for spec 0002.
* **Update** [2026-12-14T04:42:32Z]: Updated concept `domain/glossary.md`. — Stalled, for spec 0002.
* **Update** [2026-12-14T04:29:33Z]: Updated concept `domain/glossary.md`. — Ready, for spec 0002.
* **Update** [2026-12-14T04:22:12Z]: Updated concept `decisions/0011-ci-with-just-and-mise.md`. — The acceptance tests run on both versions at the same time.
* **Update** [2026-12-14T04:13:33Z]: Updated concept `decisions/0009-images-with-ko-and-podman.md`. — Accepted at the close of spec 0001.
* **Update** [2026-12-14T04:13:33Z]: Updated concept `decisions/0008-validate-with-the-crd-schema.md`. — Accepted at the close of spec 0001.
* **Update** [2026-12-14T04:13:33Z]: Updated concept `decisions/0007-write-resources-with-server-side-apply.md`. — Accepted at the close of spec 0001.
* **Update** [2026-12-14T04:13:33Z]: Updated concept `decisions/0006-test-levels-and-acceptance-harness.md`. — Accepted at the close of spec 0001.
* **Update** [2026-12-14T04:13:33Z]: Updated concept `decisions/0005-controller-runtime.md`. — Accepted at the close of spec 0001.
* **Update** [2026-12-14T04:13:33Z]: Updated concept `decisions/0011-ci-with-just-and-mise.md`. — CI runs the acceptance tests on the oldest and newest supported Kubernetes.
* **Update** [2026-12-14T04:13:33Z]: Updated concept `decisions/0006-test-levels-and-acceptance-harness.md`. — Supported Kubernetes versions: the three latest minor releases, the oldest and newest tested.
* **Update** [2026-12-14T04:05:47Z]: Updated concept `conventions/definition-of-done.md`. — Lessons of spec 0001: tests that reach the guard, and reconcile errors in the logs.
* **Update** [2026-12-14T04:05:34Z]: Updated concept `domain/glossary.md`. — Where the terms of spec 0001 are in the code; foreign resource.

## 2026-12-13

* **Update** [2026-12-13T23:10:05Z]: Updated concept `project/open-questions.md`. — Reconciliation in a terminating namespace.
* **Update** [2026-12-13T23:10:05Z]: Updated concept `decisions/0006-test-levels-and-acceptance-harness.md`. — Steps that check resources left alone wait for them to settle.
* **Update** [2026-12-13T21:42:18Z]: Updated concept `decisions/0005-controller-runtime.md`. — The envtest start has a package of its own.
* **Update** [2026-12-13T21:42:17Z]: Updated concept `decisions/0006-test-levels-and-acceptance-harness.md`. — How the steps treat a rejected Application.
* **Update** [2026-12-13T21:28:17Z]: Updated concept `decisions/0011-ci-with-just-and-mise.md`. — The CI workflow caches Go and the tools of bin/.
* **Update** [2026-12-13T21:19:37Z]: Updated concept `decisions/0011-ci-with-just-and-mise.md`. — shellcheck checks the shell of the workflows.
* **Update** [2026-12-13T21:17:04Z]: Updated concept `decisions/0011-ci-with-just-and-mise.md`. — The CI workflow, the runner setup and actionlint.
* **Update** [2026-12-13T21:08:51Z]: Updated concept `decisions/0014-license-under-apache-2.md`. — A NOTICE file names the copyright holder.
* **Creation** [2026-12-13T21:00:44Z]: Documented concept `decisions/0014-license-under-apache-2.md` (ADR-0014: License under Apache 2.0). — Propose the license.
* **Update** [2026-12-13T20:43:03Z]: Updated concept `decisions/0009-images-with-ko-and-podman.md`. — The test images are pinned and loaded into Kind.
* **Update** [2026-12-13T20:19:35Z]: Updated concept `decisions/0006-test-levels-and-acceptance-harness.md`. — One package per domain concept, with its steps and examples.
* **Update** [2026-12-13T20:11:59Z]: Updated concept `decisions/0006-test-levels-and-acceptance-harness.md`. — Step groups are unexported.
* **Update** [2026-12-13T20:10:20Z]: Updated concept `decisions/0006-test-levels-and-acceptance-harness.md`. — Steps are grouped in one struct per domain concept.
* **Update** [2026-12-13T19:14:54Z]: Updated concept `decisions/0009-images-with-ko-and-podman.md`. — The cluster module: create, delete and list.
* **Update** [2026-12-13T19:11:52Z]: Updated concept `decisions/0009-images-with-ko-and-podman.md`. — The cluster is a --cluster recipe argument.
* **Update** [2026-12-13T19:09:04Z]: Updated concept `decisions/0011-ci-with-just-and-mise.md`. — just ci runs on a cluster of its own.
* **Update** [2026-12-13T19:09:00Z]: Updated concept `decisions/0009-images-with-ko-and-podman.md`. — The recipes take a cluster name; clusters share the network.
* **Update** [2026-12-13T18:30:00Z]: Updated concept `decisions/0005-controller-runtime.md`. — The scheme has a package of its own.
* **Update** [2026-12-13T18:26:21Z]: Updated concept `conventions/repository.md`. — Promoted fields in struct literals.
* **Update** [2026-12-13T18:11:38Z]: Updated concept `decisions/0005-controller-runtime.md`. — The +kubebuilder markers belong to controller-gen.
* **Update** [2026-12-13T18:09:18Z]: Updated concept `conventions/repository.md`. — Kubernetes import aliases.
* **Update** [2026-12-13T18:02:48Z]: Updated concept `conventions/repository.md`. — The layout as built in step 1.4.
* **Update** [2026-12-13T18:02:48Z]: Updated concept `decisions/0005-controller-runtime.md`. — The Namespace has a file of its own, applied first.
* **Update** [2026-12-13T17:53:15Z]: Updated concept `project/open-questions.md`. — Testing answered by ADR-0013.
* **Creation** [2026-12-13T17:53:15Z]: Documented concept `decisions/0013-test-assertions-with-gomega.md` (ADR-0013: Test assertions with Gomega). — Proposed at the start of step 1.4 of spec 0001.
* **Update** [2026-12-13T05:51:18Z]: Updated concept `conventions/repository.md`. — gotestsum runs the tests.
* **Update** [2026-12-13T05:48:58Z]: Updated concept `project/open-questions.md`. — Ginkgo considered and left out.
* **Update** [2026-12-13T05:45:51Z]: Updated concept `project/open-questions.md`. — Assertion library to consider for the tests.
* **Creation** [2026-12-13T05:20:02Z]: Documented concept `decisions/0012-logging.md` (ADR-0012: Logging). — Proposed with step 1.3 of spec 0001.
* **Update** [2026-12-13T05:13:35Z]: Updated concept `project/open-questions.md`. — Kong and charm.sh to consider for the command line.
* **Update** [2026-12-13T04:49:03Z]: Updated concept `conventions/repository.md`. — The manager and its manifests exist.
* **Update** [2026-12-13T04:49:03Z]: Updated concept `decisions/0009-images-with-ko-and-podman.md`. — Images are loaded into Kind through Podman, not kind.local.
* **Update** [2026-12-13T04:32:30Z]: Updated concept `decisions/0009-images-with-ko-and-podman.md`. — What the first acceptance cluster showed: systemd scope, network variable, kernel modules, kubeconfig.
* **Update** [2026-12-13T04:30:02Z]: Updated concept `conventions/definition-of-done.md`. — Refined before the first implementation step.
* **Update** [2026-12-13T04:19:51Z]: Updated concept `conventions/repository.md`. — Tool versions are pinned.
* **Update** [2026-12-13T04:18:45Z]: Updated concept `conventions/repository.md`. — CI follows ADR-0011.
* **Update** [2026-12-13T04:18:45Z]: Updated concept `decisions/0010-release-with-goreleaser.md`. — CI is chosen in ADR-0011.
* **Creation** [2026-12-13T04:18:45Z]: Documented concept `decisions/0011-ci-with-just-and-mise.md` (ADR-0011: CI with just and mise). — Proposed: CI as just recipes, GitHub Actions as a wrapper.
* **Update** [2026-12-13T04:15:57Z]: Updated concept `project/open-questions.md`. — Distribution points to ADR-0010.
* **Creation** [2026-12-13T04:15:57Z]: Documented concept `decisions/0010-release-with-goreleaser.md` (ADR-0010: Release with GoReleaser). — Proposed: releases with GoReleaser and ko.
* **Update** [2026-12-13T04:12:15Z]: Updated concept `decisions/0009-images-with-ko-and-podman.md`. — The acceptance cluster is IPv4 only, with kube-proxy in nftables mode.
* **Update** [2026-12-13T04:09:07Z]: Updated concept `project/open-questions.md`. — Implementation and distribution follow the ADRs of spec 0001's plan.
* **Update** [2026-12-13T04:09:07Z]: Updated concept `conventions/repository.md`. — Layout, ko and Podman from the plan of spec 0001.
* **Update** [2026-12-13T04:08:51Z]: Updated concept `decisions/0006-test-levels-and-acceptance-harness.md`. — Steps, strict mode, @wip, Kubernetes version and Podman settled with the plan of spec 0001.
* **Update** [2026-12-13T04:08:51Z]: Updated concept `decisions/0005-controller-runtime.md`. — Layout settled with the plan of spec 0001.
* **Creation** [2026-12-13T04:08:39Z]: Documented concept `decisions/0009-images-with-ko-and-podman.md` (ADR-0009: Images with ko, containers with Podman). — Proposed with the plan of spec 0001.
* **Creation** [2026-12-13T04:08:39Z]: Documented concept `decisions/0008-validate-with-the-crd-schema.md` (ADR-0008: Validate Applications with the CRD schema). — Proposed with the plan of spec 0001.
* **Creation** [2026-12-13T04:08:39Z]: Documented concept `decisions/0007-write-resources-with-server-side-apply.md` (ADR-0007: Write resources with server-side apply). — Proposed with the plan of spec 0001.
* **Update** [2026-12-13T03:52:50Z]: Updated concept `domain/glossary.md`. — Added Properties for spec 0001.
* **Update** [2026-12-13T03:50:32Z]: Updated concept `project/open-questions.md`. — The API starts at v1alpha1.
* **Update** [2026-12-13T03:41:01Z]: Updated concept `domain/glossary.md`. — Added Component, Component type and stateless for milestone M1.
* **Update** [2026-12-13T03:29:21Z]: Updated concept `conventions/repository.md`. — kubebuilder removed from the tools.
* **Update** [2026-12-13T03:29:21Z]: Updated concept `decisions/0005-controller-runtime.md`. — kubebuilder is no longer installed.

## 2026-12-12

* **Update** [2026-12-12T04:49:48Z]: Updated concept `conventions/definition-of-done.md`. — Acceptance tests as Godog fixtures on Kind, integration tests with envtest.
* **Update** [2026-12-12T04:49:48Z]: Updated concept `decisions/0002-spec-driven-development-workflow.md`. — Fixtures are Gherkin .feature files run with Godog (ADR-0006).
* **Creation** [2026-12-12T04:49:48Z]: Documented concept `decisions/0006-test-levels-and-acceptance-harness.md` (ADR-0006: Test levels and acceptance harness). — Proposed: envtest, Kind and Godog fixtures.
* **Update** [2026-12-12T04:30:33Z]: Updated concept `project/overview.md`. — Product name spelled Katamaran.
* **Update** [2026-12-12T04:30:33Z]: Updated concept `conventions/knowledge-bundle.md`. — The product is Katamaran; lowercase only in code.
* **Update** [2026-12-12T04:30:33Z]: Updated concept `reference/kubevela-features.md`. — Product name spelled Katamaran.
* **Update** [2026-12-12T04:30:33Z]: Updated concept `decisions/0005-controller-runtime.md`. — Product name spelled Katamaran.
* **Update** [2026-12-12T04:30:33Z]: Updated concept `decisions/0004-api-group.md`. — Product name spelled Katamaran.
* **Update** [2026-12-12T04:30:33Z]: Updated concept `decisions/0003-clean-slate-oam-runtime.md`. — Product name spelled Katamaran.
* **Update** [2026-12-12T04:30:33Z]: Updated concept `decisions/0001-record-architecture-decisions.md`. — Product name spelled Katamaran.
* **Update** [2026-12-12T04:30:32Z]: Updated concept `domain/glossary.md`. — Product name spelled Katamaran.
* **Update** [2026-12-12T04:30:32Z]: Updated concept `project/open-questions.md`. — Product name spelled Katamaran.
* **Update** [2026-12-12T04:26:15Z]: Updated concept `project/open-questions.md`. — Distribution question narrowed: manifests are plain YAML.
* **Update** [2026-12-12T04:26:15Z]: Updated concept `decisions/0005-controller-runtime.md`. — Deployment manifests are plain YAML.
* **Update** [2026-12-12T04:23:50Z]: Updated concept `conventions/repository.md`. — Link ADR-0005.
* **Update** [2026-12-12T04:23:50Z]: Updated concept `project/overview.md`. — Link ADR-0005.
* **Update** [2026-12-12T04:23:50Z]: Updated concept `project/open-questions.md`. — Framework question answered by ADR-0005.
* **Creation** [2026-12-12T04:23:50Z]: Documented concept `decisions/0005-controller-runtime.md` (ADR-0005: Build on controller-runtime). — Proposed: controller-runtime without the Kubebuilder scaffold.
* **Update** [2026-12-12T04:18:36Z]: Updated concept `conventions/repository.md`. — Commit the Vale project vocabulary.
* **Update** [2026-12-12T04:18:13Z]: Updated concept `conventions/repository.md`. — The task file is justfile.
* **Update** [2026-12-12T04:15:22Z]: Updated concept `reference/kubevela-features.md`. — Refreshed from KubeVela master e9623b450 (v1.12.0-alpha.4+49).
* **Update** [2026-12-12T04:02:28Z]: Updated concept `conventions/knowledge-bundle.md`. — Add the reference section; reference concepts are dated snapshots.
* **Update** [2026-12-12T04:02:28Z]: Updated concept `conventions/repository.md`. — Add the reference section.
* **Update** [2026-12-12T04:02:19Z]: Updated concept `project/open-questions.md`. — Link the KubeVela features reference.
* **Update** [2026-12-12T04:02:19Z]: Updated concept `project/overview.md`. — Link the KubeVela features reference.
* **Creation** [2026-12-12T04:02:15Z]: Documented concept `reference/kubevela-features.md` (KubeVela features). — Snapshot of 2026-12-11 from the KubeVela source, docs and the OAM spec.
* **Update** [2026-12-12T03:49:58Z]: Updated concept `project/open-questions.md`. — Template shape: cleaner than KubeVela's; ask what it looks like and whether to build a converter.
* **Update** [2026-12-12T03:49:58Z]: Updated concept `project/overview.md`. — Cleaner template shape; converter maybe later.
* **Update** [2026-12-12T03:48:51Z]: Updated concept `decisions/0004-api-group.md`. — Back to Proposed for review.
* **Update** [2026-12-12T03:48:13Z]: Updated concept `project/overview.md`. — API group katamaran.io.
* **Update** [2026-12-12T03:48:13Z]: Updated concept `project/open-questions.md`. — API group answered by ADR-0004.
* **Update** [2026-12-12T03:48:13Z]: Updated concept `decisions/0004-api-group.md`. — Record the decision date.
* **Creation** [2026-12-12T03:48:13Z]: Documented concept `decisions/0004-api-group.md` (ADR-0004: API group). — Accepted: own API group katamaran.io.
* **Update** [2026-12-12T03:43:47Z]: Updated concept `project/open-questions.md`. — Questions on CUE.
* **Update** [2026-12-12T03:43:47Z]: Updated concept `project/overview.md`. — Easy transition from KubeVela; CUE for definitions under consideration.
* **Update** [2026-12-12T03:43:47Z]: Updated concept `decisions/0003-clean-slate-oam-runtime.md`. — Easy transition from KubeVela; migration question narrowed to how.
* **Update** [2026-12-12T03:40:09Z]: Updated concept `project/open-questions.md`. — Version scheme answered: semantic versions.
* **Update** [2026-12-12T03:40:09Z]: Updated concept `project/overview.md`. — Components and traits have semantic versions.
* **Update** [2026-12-12T03:38:44Z]: Updated concept `project/open-questions.md`. — Questions on versioning and composition.
* **Update** [2026-12-12T03:38:44Z]: Updated concept `project/overview.md`. — To consider: versioning of components and traits, and component composition.
* **Update** [2026-12-12T03:36:16Z]: Updated concept `decisions/0002-spec-driven-development-workflow.md`. — Stories name the users from the glossary.
* **Update** [2026-12-12T03:36:16Z]: Updated concept `domain/glossary.md`. — Add platform developer and application developer.
* **Update** [2026-12-12T03:36:16Z]: Updated concept `project/open-questions.md`. — Users question answered.
* **Update** [2026-12-12T03:36:16Z]: Updated concept `project/overview.md`. — Users: platform developers and application developers.
* **Update** [2026-12-12T03:34:57Z]: Updated concept `project/open-questions.md`. — Narrow the good-parts question to traits and policies.
* **Update** [2026-12-12T03:34:57Z]: Updated concept `project/overview.md`. — Scope as working assumptions: Application and components, probably traits and policies; multi-cluster and workflow later, if ever.
* **Update** [2026-12-12T03:31:36Z]: Updated concept `project/open-questions.md`. — Goal and compatibility answered by ADR-0003; ask which parts to keep and what to modernize.
* **Update** [2026-12-12T03:31:36Z]: Updated concept `project/overview.md`. — Purpose and relation to KubeVela.
* **Creation** [2026-12-12T03:31:36Z]: Documented concept `decisions/0003-clean-slate-oam-runtime.md` (ADR-0003: Clean-slate OAM runtime). — Proposed from the project's stated purpose.
* **Update** [2026-12-12T03:20:16Z]: Updated concept `conventions/repository.md`. — Go 1.27: language version and pinned toolchain in go.mod.
* **Update** [2026-12-12T03:18:31Z]: Updated concept `conventions/repository.md`. — mise reads the Go version from go.mod.
* **Update** [2026-12-12T03:15:20Z]: Updated concept `conventions/repository.md`. — mise also installs the operator toolchain and uv for Serena.
* **Update** [2026-12-12T02:44:17Z]: Updated concept `decisions/0001-record-architecture-decisions.md`. — Accepted.
* **Creation** [2026-12-12T02:44:07Z]: Documented concept `conventions/definition-of-done.md` (Definition of done). — Draft of the definition of done, to refine before the first implementation step.
* **Creation** [2026-12-12T02:44:06Z]: Documented concept `conventions/repository.md` (Repository layout and tools). — Repository layout and the agent tooling.
* **Creation** [2026-12-12T02:44:06Z]: Documented concept `conventions/commits.md` (Commits and pushing). — Conventional Commits, one reviewed commit per spec phase and step.
* **Creation** [2026-12-12T02:44:06Z]: Documented concept `conventions/knowledge-bundle.md` (Maintaining the knowledge bundle). — How to read, change and check the bundle.
* **Creation** [2026-12-12T02:44:06Z]: Documented concept `decisions/0002-spec-driven-development-workflow.md` (ADR-0002: Spec-driven development workflow). — Proposed SDD workflow.
* **Creation** [2026-12-12T02:44:06Z]: Documented concept `decisions/0001-record-architecture-decisions.md` (ADR-0001: Record architecture decisions). — First ADR: adopt ADRs.
* **Creation** [2026-12-12T02:44:06Z]: Documented concept `decisions/adr-convention.md` (ADR convention (Nygard style for OKF)). — Defines how ADRs are written in OKF.
* **Creation** [2026-12-12T02:44:06Z]: Documented concept `domain/glossary.md` (Glossary). — Seeded with the first domain terms.
* **Creation** [2026-12-12T02:44:06Z]: Documented concept `project/open-questions.md` (Open questions). — Questions raised while setting up the bundle.
* **Creation** [2026-12-12T02:44:06Z]: Documented concept `project/overview.md` (Katamaran — project overview). — First description of the project.
* **Creation**: Initialized OKF v0.3 knowledge bundle.
