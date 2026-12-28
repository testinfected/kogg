---
type: Fact
title: KubeVela features
description: "What KubeVela (master, 1.12 pre-release) and the OAM spec offer, by area, marking what ships, what is new in 1.12, what is behind a feature gate and what is only proposed: a reference for deciding what Kogg keeps, changes or drops."
tags: [reference, kubevela, oam]
generated: { by: agent/mcp, at: "2026-12-28T04:59:31Z" }
status: stable
---

What KubeVela offers, as a reference for deciding what Kogg keeps,
changes or drops ([ADR-0003](../decisions/0003-clean-slate-oam-runtime.md),
[scope](../project/overview.md)).

**Snapshot of 2026-12-11.** Sources: the KubeVela source tree at master
`e9623b450` (2026-12-11, `v1.12.0-alpha.4` plus 49 commits), including its
design docs and KEPs; the kubevela.io docs (v1.11 is the current release,
v1.12 is in pre-release); and the OAM spec (github.com/oam-dev/spec).

Tags: untagged items ship without a feature gate; *1.12* marks what is new
in the unreleased 1.12, ungated; *alpha* and *beta* name the feature gate;
*proposed* means a design doc or KEP with no code.

## OAM specification

- Versions: v0.1 (Rudr, archived), v0.2.1, **v0.3.0** (current, matches
  KubeVela 1.x), v0.3.1 draft. KubeVela is the reference implementation and
  the spec follows it.
- v0.3.0 defines ComponentDefinition (workload plus schematic),
  WorkloadDefinition (characteristic labels `replicable`, `daemonized`,
  `exposed`, `podspecable`), TraitDefinition (`appliesToWorkloads`,
  `conflictsWith`; core, standard and extension traits), ScopeDefinition
  (application scopes, such as health or network) and Application
  (components with type, properties, traits and scopes; each change is a new
  release).
- The v0.3.1 draft proposes policies to replace scopes, and a workflow
  system; PolicyDefinition and WorkflowStepDefinition are never specified.
- KubeVela adds policies, workflow, definition revisions, application
  revisions, resource tracking and garbage collection, health and status in
  CUE, and addons. It dropped scopes.

## Application model

- An Application has components (`type`, `properties`, `traits`,
  `dependsOn`, `inputs` and `outputs` for data passing, across clusters
  too), app-wide `policies` and a `workflow`. Policies and workflows can also
  be external objects referenced by the Application; *1.12:* `workflow.ref`
  falls back to a shared Workflow in `vela-system`.
- Status: phase, conditions, per-service health and messages with trait
  status, workflow status, applied resources; *1.12:* sources and
  dependencies.
- Annotations: `publishVersion` (CI decides when a revision is created and
  deployed), `autoUpdate`, `reconcile-interval`, `service-account-name`; a
  pause label.
- Appfile (`vela.yaml`), a simplified app format.
- *alpha (`EnableCelExpressions`):* `spec.sources[]` read external data
  through SourceDefinitions, with `autoUpdate` (gate
  `EnableSourceAutoUpdate`) and a status policy.
- *alpha (`EnableCelExpressions`, plus a per-app opt-in annotation):* CEL
  expressions `$( )` in components, traits, policies and step conditions,
  reading `context`, `source`, `component.<name>.output(s)` and `each`.
  Reading another component makes an implicit `dependsOn`.
- *proposed:* v2alpha1 API with a standalone Component and app parameters
  (KEP-2.1); application templates (KEP-2.9).

## Definitions and CUE

- ComponentDefinition, TraitDefinition, PolicyDefinition,
  WorkflowStepDefinition; WorkloadDefinition is legacy. *alpha:*
  SourceDefinition, with a CUE schematic, versions and revisions.
- Schematics in code: CUE and Terraform only. The spec also mentions Helm
  and kube schematics.
- CUE template keywords: `parameter`, `output`, `outputs`, `patch`,
  `patchOutputs`, `errs`, and a large `context` (app name, revision,
  namespace, cluster, components…).
- Traits: `appliesToWorkloads` and `conflictsWith` (both enforced at
  admission), `podDisruptive`, `manageWorkload`, `controlPlaneOnly`, `stage`
  (pre-, default- or post-dispatch), `workloadRefPath`. *1.12:*
  `appliesToComponents` limits a trait by component type, crate name or
  inherited parent.
- Trait patching with CUE `patch`, and the `json-patch` and
  `json-merge-patch` traits.
- Parameters become an OpenAPI schema; VelaUX builds forms from it. *1.12:*
  one schema model for parameters and outputs, with `+ui:` markers
  (`requiresAddon`, `showWhen`, `generate`). *alpha:* strict validation of
  undeclared parameters, immutable parameters.
- *alpha (`EnableDefinitionInheritance`):* `spec.extends` (a parent, which
  can be pinned) and `spec.abstract` on component and trait definitions. A
  child only adds to its parent; `$super`, `$inherit`, `+final` and
  `+required` control what it may touch.
- *beta, on by default (`RestrictDefinitionNamespaces`):*
  `spec.restrictions` limits which namespaces may use a definition, with
  quotas (warn and limit) for components and traits.
- *1.12:* lifecycle annotations to mark a definition deprecated or retired,
  and by what; apps must opt in to use a deprecated one. A CUE `replaces`
  header lets a definition take over unpinned references to an older name.
- *1.12:* WorkflowStepDefinitions are validated at admission; policies can
  declare a typed context schema.
- CUE upgrader for old templates. CueX: external CUE packages through a
  `Package` CRD, with config, Helm and HTTP providers.
- Providers: Go functions that CUE calls through imported packages, such as
  `vela/op`, `vela/kube` and `vela/http`. The CUE fills in a call, such as
  `op.#Apply`, the engine runs the Go function, and its result flows back
  into the CUE. Workflow steps are built on them; CueX opens them to
  external providers and, behind a feature flag, to definitions. *Recalled,
  not checked against the sources.*
- defkit: a Go SDK that generates CUE, testable with `go test`, distributed
  as Go modules (`vela def *-module`, *1.12:* `publish-module`); SDK
  generation from definitions.
- *1.12:* `vela def test` runs CUE tests of definitions; every built-in
  definition has one (part of KEP-2.11).
- *proposed:* `from*` resolution (KEP-2.21), plugins (KEP-2.23).

## Versioning

- A DefinitionRevision is created on every definition change, for every
  kind. An ApplicationRevision snapshots the app and the definitions,
  policies and ancestors it uses, compressed, with garbage collection beyond
  a limit; revision numbers are never reused.
- Pins, *1.12* semantics:
  - A definition without `spec.version`: `type: name@vN` names revision N.
  - A definition with a semver `spec.version`: `@v1.2.3` is that release,
    `@v1` or `@v1.2` the highest release in that range; pre-releases only
    when written out; revision numbers no longer match. Its revisions are
    named by version.
  - Without `autoUpdate`, a range is resolved when the app's revision is
    cut, then stays; with it, the app follows new releases. A range with no
    matching release is refused, and a running app keeps its revision with
    a `DefinitionPinRefused` warning.
  - A controller flag makes `autoUpdate` the default; the annotation wins
    when present, and apps with `publishVersion` never take the default.
  - A deprecated flag restores the old reading of pins.
- Three version axes (KEP-2.20, "Crate & API Line Versioning", its 1.12
  subset implemented): definition versions, crate versions (OCI or git
  tags, with semver ranges) and addon versions.
- Crate types are referenced by API line (`type: crate/line/name`); pinning
  their revisions is refused by default, because the line and the crate's
  version are the contract.
- Rollback: `vela revision`, `vela workflow rollback`, republishing an old
  revision; `vela live-diff`; `vela show --revision` takes a semver.

Revisions started as hash-based counters; semantic versions were added on
top and, in 1.12, became the primary way to pin.

## Composition

- Shipped: `ref-objects` and `k8s-objects` components, and `dependsOn` with
  inputs and outputs between components.
- **Crates** (*1.12*): packaging, not a CRD. A crate is published to OCI, a
  Helm repository or git, and delivers versioned definitions grouped into API
  lines (`v1`, `v2beta1`…) that can coexist, plus auxiliary resources for
  the hub and the runtime clusters. It is installed inline in an addon, by
  `vela crate deploy`, or as a component.
- *alpha:* `type: crate` and `type: addon` components
  (`EnableCrateComponent`, `EnableAddonComponent`) render an owned child
  Application.
- *alpha:* definition inheritance (see Definitions) and `$( )` expressions
  between components.
- *alpha:* app-scoped and global policies that rewrite the Application
  before rendering.
- None of these builds a component from other components: crates compose
  definitions into an installable unit.
- *proposed:* compositions (KEP-2.10), component exports (KEP-2.17),
  cross-topology dependencies (KEP-2.19), component config as transforms
  (KEP-2.24), nested definition rendering.

## Delivery, apply and garbage collection

- ResourceTracker, a cluster-scoped object, records what each Application
  applied. It does what owner references can't:
  - garbage-collects what a new render no longer contains, such as the
    resources of a removed or renamed component;
  - reaches resources in other namespaces and clusters, with a finalizer
    on the Application;
  - covers any kind a CUE definition renders, which can't each be watched:
    drift is corrected by reapplying the recorded resources ("state keep");
  - backs the policies on ownership: `shared-resource`, `take-over`,
    `apply-once`, `garbage-collect`.
- Ownership is read from labels, not owner references, which can't cross
  namespaces or clusters. `owner.oam.dev/kind`, `name`, `namespace` and
  `uid` name any owner, an Application or a Component in the spoke agent.
  They were added beside `app.oam.dev/name` and `namespace`, which an
  Application's resources used to carry alone and its trackers still carry.
  A resource with only the old labels falls back to them; one with an
  incomplete `owner.oam.dev/*` set is treated as nobody's. Five pieces of
  migration code carry the change, until the oldest supported release
  writes the new labels.
- Its three types: `root`, resources deleted only with the Application;
  `versioned`, the resources of one Application generation, deleted once
  that version is no longer used; `component-revision`, the revisions of
  the components. The library, `pkg/resourcekeeper`, knows no owner kind
  and is meant to become a module of its own.
- Drift correction: the desired state is reapplied continuously.
- Three-way merge by default, or replace; owner checks stop two apps
  fighting over a resource.
- Policies: apply-once, shared-resource, take-over, read-only,
  resource-update, garbage-collect.
- Multi-stage component apply (default since v1.11); pre-dispatch dry run.
- Native `helmchart` component (no FluxCD). *1.12:* Kustomize and CUE
  post-rendering, named Helm registries, installs on the topology's
  clusters as the Application's user. The Helm library installs or upgrades
  the release while the CUE template renders, when the chart's version or
  the hash of its values changed, then KubeVela applies the same objects
  itself. In v1.12, the code seems not to run a chart's delete hooks when an
  Application is deleted.
- `k8s-objects` passes its objects through, and counts them as healthy once
  applied unless `kstatus` is enabled.
- Terraform cloud resources with connection secrets, through the external
  terraform-controller.

## Status and health

- A definition's `status` block: `details`, then `healthPolicy.isHealth`,
  then `customStatus.message`, evaluated against the rendered output and
  shown in `.status.services[]`.
- *1.12:* opt-in kstatus health in `healthPolicy` and on `k8s-objects`
  (KEP-2.30); the Ready condition follows the app's health.
- Policies can take over health checking (`manageHealthCheck`).
- The app phase is `running` only when everything is healthy; status
  metrics.
- *Status fields:* the phase is `status.status`, one of `starting`,
  `rendering`, `generatingPolicy`, `runningWorkflow`, `workflowSuspending`,
  `workflowTerminated`, `workflowFailed`, `running`, `unhealthy` and
  `deleting`: most name a stage of the workflow. `status.services[]` has one
  entry per component, with `healthy`, `workloadHealthy`, `message`,
  `details` and the same per trait. Conditions follow crossplane's style:
  `Ready`, derived from the phase, `Synced`, and an error condition per
  failed stage (`Parsed`, `Revision`, `Policy`, `Render`, `Workflow`).
  Besides `observedGeneration`, the status holds the workflow's state, the
  latest revision, the applied resources and the policies.
- *No stalled state:* a failed workflow has its phase, but a component that
  never becomes healthy stays `unhealthy`, like one that is starting.
- *proposed:* ObservabilityDefinition (KEP-2.12).

## Workflow

- Steps run in order by default, sub-steps as a DAG; `dependsOn`, `if`
  (including `always`), `timeout`, inputs and outputs, step groups.
- *1.12:* `forEach` steps over items, with a limit; ungated unless the items
  come from an expression. *alpha:* CEL conditions in `if`.
- Suspend and resume (with an optional duration), terminate, restart,
  scheduled restart, rollback, debug. A default workflow is created when
  none is declared.
- External engine module, with OAM, multi-cluster, query, config, Helm and
  Terraform providers. Standalone WorkflowRun pipelines.
- *proposed:* spoke-embedded engine (KEP-2.2), day-2 operations (KEP-2.15).

## Policies

- Topology (target clusters and namespaces), override (per-target patches),
  replication, and the delivery policies above. EnvBinding is deprecated.
- *alpha:* app-scoped and global transform policies, with priorities,
  opt-out, dry-run preview and a `vela policy` CLI. *1.12:* their changes
  reach existing apps under controller settings; global policies are
  confined to `vela-system`, and opting out needs a controller setting.

## Multi-cluster

- cluster-gateway by default; OCM optional, for pull mode.
- Join, detach, labels, aliases, probes, virtual clusters, cluster metrics.
- Topology and per-component placement, parallel deploys; `vela status`,
  `logs`, `exec` and `port-forward` across clusters.
- *1.12:* crates separate hub objects from runtime objects; affinity
  scheduling for addon, crate and helmchart components.
- *proposed:* hub and spoke split, Dispatcher CR, credential rotation
  (KEP-2.2 to 2.5); cluster infrastructure CRDs.

## GitOps and integrations

- FluxCD, Argo CD or plain CI apply the Application; `publishVersion` gates
  deploys.
- Helm, Terraform, Crossplane, OpenKruise and kruise-rollout (canary with
  traffic weights and suspend gates).

## Addons and ecosystem

- Addons package metadata, a template, resources, definitions, schemas,
  VelaQL views and config templates. Registries: Git, OSS, local, Helm;
  *1.12:* OCI. Dependencies, parameters, version requirements, install on
  managed clusters. 50+ addons, experimental until verified by end-to-end
  tests.
- *1.12:* conditional addons (scenarios, enable plans, upgrade rules,
  pruning or deprecating the definitions an upgrade drops); crates inline in
  addons.
- *1.12:* ConfigTemplate and Config CRDs (`config.oam.dev/v1alpha1`), with a
  controller, GitOps behaviour, sensitive fields and migration from the
  ConfigMap format.
- *proposed:* declarative Addon CR (KEP-2.13, in progress), multi-instance
  addons (KEP-2.22).

## CLI, UI and tooling

- `vela` CLI: app lifecycle (`up`, `status`, `workflow`, `revision`,
  `dry-run`, `live-diff`), definitions (`def` init, render, vet, apply,
  gen-api, doc-gen, modules), addons, clusters, auth, `ql`, `top`, `logs`,
  `exec`, `port-forward`, `adopt`, diagnostics.
- *1.12:* `vela crate` (init, publish, deploy, list, describe, registry),
  `vela def test`, `vela def list-deprecated`, `vela helm registry`,
  `vela auth revoke-privileges`.
- *1.12:* `vela mcp`, an MCP server with about 19 tools, read-only by
  default, with diagnosis and health lints.
- *1.12:* feature gates and pin settings are published in ConfigMaps, so the
  CLI and VelaUX behave like the controller.
- VelaQL views over an app's resources. VelaUX dashboard (projects,
  environments, delivery targets, canary UI). VelaD local stack on k3s.

## Operations and scaling

- Controller sharding; informer-cache optimisations; Prometheus metrics for
  reconcile, apply and workflow; minimum controller version per app.
- *1.12:* built-in definitions are applied by a post-rollout Job; a
  pre-upgrade check for 1.11 clusters; limits on caches, decompressed specs
  and admission work on large or deeply nested objects.
- Observability addons (Prometheus, Loki, Grafana with generated dashboards,
  Vela Prism). Tracing and alerting are not available yet.

## Security and multi-tenancy

- vela-core runs as cluster-admin by default; impersonation applies
  resources as the submitting user, and *1.12* requires the webhook for it.
- *alpha (`VerifyApplicationIdentity`):* the webhook signs the identity it
  stamps on an Application; an admission policy protects the identity keys.
- RBAC checks on definitions; `vela auth` for kubeconfigs and privileges;
  admission webhooks for every kind; namespace restrictions on definitions
  (see Definitions).
- SSRF hardening and a workflow HTTP deny-list; secrets confined to the
  app's namespace; the `addon` type and `vela-cli` step restricted to
  `vela-system`; self-generated webhook certificates and a NetworkPolicy
  (*1.12*).
- *proposed:* TenantDefinition (KEP-2.14).

## Built-in definitions

- **Components:** webservice, worker, task, cron-task, daemon, statefulset,
  k8s-objects, ref-objects, helmchart; *alpha:* addon, crate.
- **Sources** (*alpha*): configmap-local, git-file, http-get, vela-addon,
  vela-app, vela-component, vela-config, vela-env.
- **Traits:** scaler, cpuscaler, hpa, resource, storage, env, command,
  container-image, container-ports, sidecar, init-container, lifecycle,
  startup-probe, securitycontext, podsecuritycontext, service-account,
  hostalias, affinity, topologyspreadconstraints, k8s-update-strategy,
  labels, annotations, expose, gateway, pure-ingress, json-patch,
  json-merge-patch, nocalhost, service-binding (deprecated).
- **Policies:** topology, override, replication, garbage-collect,
  apply-once, shared-resource, take-over, read-only, resource-update.
- **Workflow steps (about 35):** deploy, deploy-components, apply-component,
  apply-object, apply-app, export-data, export2config, export2secret,
  read-object, read-config, create-config, suspend, step-group,
  depends-on-app, check-metrics, notification, webhook, request, Terraform
  steps, build-push-image, chat-gpt, vela-cli and others.
- **Deprecated:** apply-application, deploy2env, envbinding, raw, ingress,
  volumes, node-affinity and others.

## Design documents

- Several KEP statuses lag the code: KEP-2.16 (sources) and KEP-2.18
  (config CRDs) are implemented but not marked so; KEP-2.20 refers to a
  KEP-2.33 on conditional addons that doesn't exist, though the feature
  shipped.
