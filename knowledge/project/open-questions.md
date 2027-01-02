---
type: Fact
title: Open questions
description: "Questions about Kogg's purpose, scope, API, implementation and delivery that are not settled yet."
tags: [project, questions]
generated: { by: agent/mcp, at: "2027-01-02T01:36:24Z" }
status: draft
---

Questions about Kogg that are not settled yet. When one is answered,
the concept it concerns is updated, an ADR is recorded if it settles a design
choice, and the question is removed
([maintaining the bundle](../conventions/knowledge-bundle.md)).

## Purpose and scope

1. **Traits and policies:** the core is an Application made of components;
   traits are most probably kept, and policies probably ([scope](overview.md)).
   What confirms them, and which traits and policies come first? KubeVela's
   built-ins are listed in
   [KubeVela features](../reference/kubevela-features.md). Its policies
   [feel like patches](kubevela-pain-points.md#5-policies-that-feel-like-patches)
   to an application developer: is there a better place for what each one
   does? Multi-cluster delivery and workflow steps are left for later, if
   ever.
2. **Modernizing:** what else does modernizing the feature set mean in
   practice: which features change, which are new, which are dropped?
   Versioning and composition are already being considered
   ([scope](overview.md)).

## Versioning

1. **What is versioned:** the kinds of components and traits only, or
   policies too?
2. **Pinning:** versions are semantic ([scope](overview.md)). Does an
   Application pin an exact version, a range such as `^1.2`, or default to
   the latest? What happens to running Applications when a platform
   developer publishes a new version that matches their range, and how does
   an Application pick it up without being changed
   ([pain points](kubevela-pain-points.md#7-an-unchanged-application-doesnt-pick-up-a-new-definition))?
   In kro, an instance follows the latest revision or stays on its own, and
   its status shows both
   ([kro](../reference/kro-and-configuration-languages.md#worth-borrowing)).
3. **Lifecycle:** can a version be deprecated or removed while Applications
   still use it, and how is an Application moved to a newer version?

## CUE

1. **Scope of CUE:** is CUE used for every kind of definition (components,
   traits, policies), and is it the only way to write one, or can a
   definition also be plain Kubernetes templates or Go code? The lean is
   to keep CUE as the only full language, and to describe a definition by
   what goes in and out, so that another one, such as YAML with CEL, stays
   possible
   ([languages](../reference/kro-and-configuration-languages.md#languages-for-definitions)).
2. **Template shape:** templates get a cleaner shape than KubeVela's
   (`parameter`, `output`, `outputs`, `context`, `patch`)
   ([scope](overview.md)). What does it look like, and what in KubeVela's
   shape does it fix?
3. **Converter:** is a converter from KubeVela definitions to the new shape
   worth building, and when?
4. **CUE in Applications:** do application developers ever write CUE, or
   only plain YAML values checked against a definition's CUE schema? And
   how do they read what a definition accepts: does its documentation come
   from CUE itself, as an OpenAPI schema can't say all that CUE can
   ([pain points](kubevela-pain-points.md#10-definitions-that-are-poorly-documented))?
5. **Inspection of CUE components:** how does a definition get the
   inspections Kogg writes in Go, such as the causes of pods that don't
   start (spec `0007`), and pick the observations its components show?
   Inspections take plain Kubernetes objects and know nothing of the type
   of component that made them
   ([ADR-0021](../decisions/0021-inspect-each-kind-of-resource.md)), so
   they fit any definition, in any language. The lean is that a definition
   calls nothing, to confirm in M3 on a real one:
   - **By default,** Kogg inspects each resource a definition renders, by
     its kind, and makes the status of the component from that. The
     definition says nothing about its status, and gains from each kind
     Kogg learns to inspect. A kind it doesn't know is judged with the
     rules of `kstatus`.
   - **To adjust its status,** a definition reads the results of the same
     inspections, as data in its `context`, and writes its own `ready`,
     `message` and observations.
   - **Kogg reads what an inspection takes,** such as the pods of a
     Deployment. The kind of a resource tells which related objects it is
     judged from, so a definition names none, as the types of spec `0005`
     don't. Naming some, to look at the raw objects, can come later if a
     definition needs it.
6. **Go functions for definitions:** does Kogg offer CUE packages whose
   functions it writes in Go, as KubeVela's providers do
   ([KubeVela features](../reference/kubevela-features.md#definitions-and-cue))?
   The lean is no: Kogg evaluates plain CUE, through CUE's public Go API,
   with nothing wrapped around it, so that upgrading CUE stays easy.
   - KubeVela needs an engine for its providers, which finds the calls in
     the CUE, runs them, and evaluates again with their results. It is
     about 4,900 lines, without its tests. As of CUE 0.18, the public API
     has no way to add functions written in Go.
   - Rendering and status stay pure: the same data gives the same
     resources and the same status, which can be tested without a cluster.
     Inspections reach the definition as data (question 5).
   - What data can't do is run a function on a value the definition has
     just computed. If definitions need helpers CUE lacks, such as reading
     quantities or durations, they would only compute, never read the
     cluster.
7. **Teaching Kogg a new kind:** how does a platform add the inspection of
   a kind Kogg doesn't know, such as the custom resource of a database
   operator, for its definitions to use? The lean, for after M3, is a
   custom resource rather than code. It names the kind and the related
   objects it needs, and judges them with expressions. Its result reaches
   definitions in `context`, as those written in Go do (question 5).
   - **CEL rather than CUE** for its expressions, to confirm: judging is a
     few conditions and messages, not building resources. Kubernetes
     already uses CEL for such rules, and can limit what an expression
     costs to run. CUE stays the language of definitions. Against it: a
     second language to learn, and some care for fields that may be
     missing.
   - **When it is worth it:** `kstatus` comes first, then the inspections
     Kogg has for common kinds. A definition can also judge the resources
     it renders by itself. This adds reuse across definitions, and related
     objects, such as the pods an operator makes.
   - **Kogg reads, the inspection judges.** Related objects are found only
     by their owner or the labels of the component, so that an inspection
     can't read the objects of someone else.
   - **It is for platform developers,** as it concerns the whole cluster.
     They grant Kogg the permissions on the new kind, for example with a
     role aggregated into Kogg's own.
   - **What it costs:** a watch opened while Kogg runs, and room in the
     cache, for each kind.
     [ADR-0020](../decisions/0020-read-pods-through-a-filtered-cache.md)
     closes the set of kinds Kogg reads, so it would need a new decision.
   - **Its name:** in the [glossary](../domain/glossary.md), an inspection
     is the result, so the resource may need another name, such as
     `InspectionDefinition`.
   - **Set aside:** WebAssembly modules, unless real cases don't fit in
     expressions; a service Kogg calls, one more thing to run and secure;
     and Go's `plugin` package, which needs the exact versions Kogg was
     built with.

## Composition

1. **Who composes:** does a platform developer define a component kind made
   of others, does an application developer compose components inside an
   Application, or both?
2. **Boundaries:** do traits and policies apply to a composite component as
   a whole, to its parts, or both? How are values passed to the parts, and
   how are their status and outputs exposed? In kro, a part gives values
   in its status, and its parent passes them to the others
   ([kro](../reference/kro-and-configuration-languages.md#worth-borrowing)).
3. **Versions:** how do composition and versioning interact: does a
   composite pin the versions of its parts?
4. **Traits:** can a trait be made of other traits, as a component of
   others
   ([pain points](kubevela-pain-points.md#4-components-and-traits-cant-be-composed))?

## API

The API group is `kogg.io`
([ADR-0004](../decisions/0004-api-group.md)).

1. **Versions:** the API starts at `v1alpha1`. Is a conversion path to
   later versions planned, and from which version on?
2. **Groups:** do all resources stay in `kogg.io`, or are some split
   into more specific groups later?

## Implementation

The operator is built on `controller-runtime`, without the Kubebuilder scaffold,
with a layout of its own ([ADR-0005](../decisions/0005-controller-runtime.md)).
Resources are written with server-side apply
([ADR-0007](../decisions/0007-write-resources-with-server-side-apply.md)),
Applications are validated by the CRD schema until definitions exist
([ADR-0008](../decisions/0008-validate-with-the-crd-schema.md)), and the image
is built with `ko` ([ADR-0009](../decisions/0009-images-with-ko-and-podman.md)).

1. **Cluster domain:** the address a component reports in its observations
   ends in `cluster.local` (spec `0002-application-status`), which is
   wrong on a cluster set up with another domain. Kubernetes doesn't
   expose the domain through its API. The proposal is to take it from a
   flag of the manager first, then from the search list of the manager's
   own `/etc/resolv.conf`, as Knative does, and to fall back to
   `cluster.local`. The manager would learn it once at startup. The choice
   would be an ADR.
2. **Stuck Applications:** should an Application be
   [stalled](../domain/glossary.md), rather than reconciling, once a
   rollout passes its progress deadline, or when the cluster denies an
   apply? Both last until someone acts. The arguments are in the open
   questions of spec `0002-application-status`, and the lean is towards
   stalled.
3. **Finding what to remove:** Kogg lists the resources an Application
   controls, and keeps no record of what it applied
   ([ADR-0017](../decisions/0017-remove-what-an-application-no-longer-needs.md)).
   Is that still enough once definitions can create any kind of resource,
   or resources go to another namespace or cluster? To revisit at the latest
   with the definitions of M3. An owner reference can't name an Application
   from a cluster-wide resource, or from another namespace, and Helm charts
   often have such resources. The likely answer is a record of what was
   applied, and a finalizer. A change would be a new ADR. It must avoid
   what hurts in KubeVela
   ([pain points](kubevela-pain-points.md#2-a-resource-tracker-that-cant-be-relied-on)):
   namespaces stuck while they are deleted, and a record that is wrong. So
   an Application whose resources are all in its own namespace would need
   no finalizer, and Kogg could trust the cluster over the record. The lean
   is to record **where to look, not what was applied:** the kinds an
   Application has used, and later its namespaces, written before the
   resources are applied, as the ApplySets of `kubectl` do. Kogg then lists
   those, and the resources themselves say whose they are.
   - **In its own namespace,** the kinds are enough, and the owner
     reference still says whose a resource is.
   - **In other namespaces,** a mark on the resource takes the place of the
     owner reference, and a finalizer that of the garbage collector. The
     mark has to name the resource it is on, not only the Application: a
     resource copied with its labels must not pass for one of Kogg's.
   - **In other clusters,** what happens to an Application that is deleted
     while one of them can't be reached?
4. **Permissions:** Kogg applies with its own permissions, so whoever can
   write an Application gets what Kogg may do. Today that is little: the
   built-in types render into the namespace of the Application. It matters
   once a definition, a manifest or a chart can create any kind of
   resource, or resources go to another namespace or cluster. The lean is
   that Kogg acts as the person who applied the Application, so that one
   can only apply where they may. Only writes would act as someone else:
   applying and removing what an Application controls. The cache keeps
   reading with Kogg's own identity, to report status
   ([ADR-0020](../decisions/0020-read-pods-through-a-filtered-cache.md)).
   The controller makes every write, and component types are pure, so it
   would change in one place. What happens when that identity loses its
   permissions, or is deleted, while the Application still runs? In
   KubeVela, namespaces then stay stuck while they are deleted
   ([pain points](kubevela-pain-points.md#2-a-resource-tracker-that-cant-be-relied-on)),
   so removing what Kogg created may have to keep Kogg's own identity. To
   settle with the first spec that renders outside the namespace of the
   Application, in an ADR, choosing one of two ways:
   - **Impersonate the user,** as KubeVela does behind its alpha feature
     gate `AuthenticateApplication`: a mutating webhook writes the name
     and groups of the user who applies an Application into its
     annotations, and the controller sends `Impersonate-User` and
     `Impersonate-Group` with its requests. The annotations are only as
     safe as the webhook: with the gate off, a user could write them, and
     become administrator of the cluster (KubeVela's issue #7139). Kogg
     would need a webhook, which it doesn't have
     ([ADR-0008](../decisions/0008-validate-with-the-crd-schema.md)), and
     the user would be the last one to change the Application.
   - **Act as a service account chosen for the Application,** as Flux
     does, and as kro does for its `Graph` resources, with an account of
     the same namespace. Who chooses it, and who may?
5. **Fields left to others:** how does an Application hand over a field it
   sets, or that Kogg always sends, to another controller, such as an
   autoscaler or a batch scheduler
   ([pain points](kubevela-pain-points.md#3-letting-something-else-own-part-of-the-spec))?
   Leaving out a property, such as `replicas`, already leaves its field to
   others.

## Existing software

An application developer will include raw Kubernetes resources and Helm
charts as components, in milestone M4 (`specs/roadmap.md`).

1. **Raw resources:** objects written in the Application are applied like
   any other, with the same conflict checks. Is their health always judged
   with the rules of `kstatus`? The lean is yes, where KubeVela makes it
   optional.
2. **Helm charts:** who owns the objects of a chart? The lean is to embed
   the Helm library and let Helm own them, while Kogg owns the release:
   install, upgrade, uninstall and health, as Flux's helm-controller does.
   Rendering the chart and applying it ourselves is simpler, but leaves us
   the hooks, and charts that generate a password may change it at each
   render. KubeVela does both, and needs code to keep them from clashing
   ([KubeVela features](../reference/kubevela-features.md)).
3. **Flux:** for platforms that run it, is a definition that creates a
   `HelmRelease` enough? It would need M3 and no Helm code in Kogg.

## Command line

The manager parses its few flags with the standard library's `flag`
package. A `kogg` CLI will list Applications with their details, show the
details of one, and stream the logs of every container of an Application
([scope](overview.md#to-consider)).

1. **Parsing:** when parsing gets more complex, as in a `kogg` CLI,
   [Kong](https://github.com/alecthomas/kong) is the library to consider.
2. **Terminal output:** a CLI would use the charm.sh libraries, like the
   manager's logs, which are to use Charm's `log` (step 1.3 of spec
   `0001`).
3. **What the CLI shows:** does it show only what the manager wrote in the
   status, or read the pods itself, with the code of the manager, for what
   the status leaves out, such as the cause of every pod? It finds the pods
   and the containers of an Application by their labels
   ([ADR-0015](../decisions/0015-ownership-and-labels.md)).

## Delivery

1. **Distribution:** the deployment manifests are plain YAML
   ([ADR-0005](../decisions/0005-controller-runtime.md)), and `ko resolve`
   turns them into one install file per release
   ([ADR-0009](../decisions/0009-images-with-ko-and-podman.md)), released
   with GoReleaser ([ADR-0010](../decisions/0010-release-with-goreleaser.md)).
   Is a Helm chart wanted on top for people who install that way?
2. **Tracker:** where are the steps of a spec synced to, if anywhere
   ([ADR-0002](../decisions/0002-spec-driven-development-workflow.md))?
