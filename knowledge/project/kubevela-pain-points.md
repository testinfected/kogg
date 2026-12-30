---
type: Fact
title: What annoys application developers in KubeVela
description: "What is missing or annoying in KubeVela, from the experience of an application developer who uses it, and where Kogg stands on each point."
tags: [project, kubevela, users]
generated: { by: agent/mcp, at: "2026-12-30T21:38:28Z" }
status: draft
---

What is missing or annoying in KubeVela, as told by an application
developer who uses it, so that Kogg does better. The list grows as more
comes to mind. It was started on 2026-12-30, and is experience, not a
reading of KubeVela's source, which is in
[KubeVela features](../reference/kubevela-features.md).

**In the tracker** gives issues of `github.com/kubevela/kubevela` on the
same point, from a reading of its 2,405 issues on 2026-12-30. Some are
closed, fixed or not: they show what hurt, not what is still broken.

**Check each new spec against this list:** does it fix one of these points,
or bring one back?

## 1. A status that doesn't say what is wrong

Problems are poorly reported. The status is incomplete, or gives no cause:
people have to dig through the child resources to understand a problem.

- **In the tracker:** the status can also be wrong. An Application is
  healthy when it isn't (#4293, #6639), or keeps running its workflow when
  it has failed (#6942, #7045).
- **Kogg today:** the status of a component gives the cause, found in its
  pods (spec `0007`).
- **To keep in mind:** every new type of component, trait or kind of
  resource gives its causes too, including those written in CUE
  ([ADR-0021](../decisions/0021-inspect-each-kind-of-resource.md)).

## 2. A resource tracker that can't be relied on

- Namespaces stay stuck while they are deleted with their Applications,
  when users have lost their permissions by then.
- The tracker records wrong versions of an Application, which it then can't
  apply again, nor keep from drifting.

Where Kogg stands:

- **In the tracker:** worse, KubeVela deletes the resources of a running
  Application, from 2022 to 2026 (#3245, #5256, #6221, #6746, #7278,
  #7816). One cause is a change quickly followed by its reverse: the
  tracker compares generations where the workflow compares contents. The
  status still said healthy, and one person lost the data of their volumes.
  A deletion as a user who lacks a permission never ends (#4700).
- **Kogg today:** it has no tracker and no finalizer. It lists what the
  Application controls, and the garbage collector deletes it
  ([ADR-0017](../decisions/0017-remove-what-an-application-no-longer-needs.md)).
- **To keep in mind:** a record and a finalizer, and acting as the user who
  applied the Application, are both considered for later
  ([open questions](open-questions.md#implementation)). Together they would
  bring this problem back. A record needs one meaning of *current*, shared
  by what applies and what removes.

## 3. Letting something else own part of the spec

It is hard to name the parts of a resource that may drift, which limits
working with other controllers, such as a horizontal autoscaler or a batch
scheduler.

- **In the tracker:** the policy `apply-once` on `spec.replicas` still
  overwrites an autoscaler at times (#8137), and the weights of a canary
  are put back (#7967).
- **Kogg today:** it owns only the fields it sends, by server-side apply
  ([ADR-0007](../decisions/0007-write-resources-with-server-side-apply.md)).
  A `stateless` component without `replicas` leaves that field to others.
  For a field it does send, Kogg takes it back, and an Application has no
  way to say otherwise.
- **To keep in mind:** a type sends no field that the Application leaves
  out, unless it has to. An Application may need a way to hand over a field
  it does set.

## 4. Components and traits can't be composed

A component can't be made of other components, nor a trait of other traits.

- **In the tracker:** composition is asked for (#6990), and traits get in
  each other's way when they patch the same component (#3300, #2939).
- **Kogg today:** nothing yet. Composition of components is considered from
  the start ([scope](overview.md#to-consider)); its questions are open
  ([composition](open-questions.md#composition)).
- **To keep in mind:** traits need composing too, not only components.

## 5. Policies that feel like patches

Policies are awkward to use most of the time, and feel like a cheap patch
over something missing: `override`, `garbage-collect` and
`shared-resource`.

- **In the tracker:** a component kept by `garbage-collect` silently stops
  being updated (#6591), and `shared-resource` breaks later applies
  (#6863).
- **Kogg today:** it has no policies.
- **To keep in mind:** before adding a policy, look for the default or the
  property that makes it needless. Keeping the data of `stateful`
  components, always, is one: KubeVela needs a `garbage-collect` policy for
  it (spec `0005`).

## 6. A Helm component that can't be relied on

The component `helm` is unreliable, maybe because of FluxCD, which it is
built on.

- **In the tracker:** FluxCD is part of it: people find it too heavy a
  dependency (#3745), and its addon hard to enable. KubeVela is too: a
  release that was ready left its Application unhealthy until its workflow
  was restarted by hand (#5207). KubeVela now has a component `helmchart`
  without FluxCD, which had troubles of its own, such as credentials that
  were ignored without a word (#7113).
- **Kogg today:** nothing yet. Helm charts come in M4, and the lean is to
  embed the Helm library
  ([existing software](open-questions.md#existing-software)).
- **To keep in mind:** the health of a release is read again each time it
  changes, not once when it is installed, and a chart that fails says why,
  as the other components do.

## 7. An unchanged Application doesn't pick up a new definition

When a definition is updated, there is no way to render an Application again
without changing it.

- **In the tracker:** #6451 and #6584 ask for it. #3168 is the opposite: an
  updated trait restarted the pods of every Application that used it.
  KubeVela has the annotation `autoUpdate`, and one that restarts the
  workflow, so what is missing may be a simple, visible way.
- **Kogg today:** it has no definitions. It renders every component at each
  reconciliation, and keeps no rendered copy.
- **To keep in mind:** both sides are right, so the Application chooses: it
  follows new versions, or stays on its own until someone says otherwise.
  Its status could say that a newer version exists.

## 8. Components without proper versions

Component types have no proper versions.

- **In the tracker:** one of the most discussed requests (#6435, #3573).
  Semantic versions came since, with surprises: an Application that names
  no version gets the last one applied, not the highest (#6795), and a
  definition can change without its version changing (#6843).
- **Kogg today:** nothing yet. Semantic versions are considered from the
  start ([versioning](open-questions.md#versioning)).
- **To keep in mind:** a published version never changes, and the version an
  Application runs is in its status.

## 9. Definitions in CUE that render poorly

The rendering of component and trait definitions written in CUE is poor and
incomplete.

- **In the tracker:** a mistake in a value drops every annotation of a patch
  without an error (#5749), a patch depends on how a value is written
  (#6510), two traits that import the same package fail together (#3937),
  and `vela dry-run` couldn't render what the controller could (#7010).
- **Kogg today:** nothing yet: definitions in CUE come in M3.
- **To keep in mind:** a definition renders whole or fails, saying where. A
  definition is checked when it is applied, not when it is first used. The
  controller and the command line render with the same code.

## 10. Definitions that are poorly documented

The documentation generated from the definitions of components and traits is
poor, and doesn't support every construct of CUE.

- **In the tracker:** `vela show` drops the parameters of a definition that
  imports a package (#6847), or failed on one (#7012), and crashed when
  writing Markdown (#6259). A number between two bounds, such as `>=1 &
  <=3599`, gave no schema (#5767).
- **In its source:** when parameters combine constraints in another way than
  a choice (`|`), the generator writes "Unsupported Composition Type"
  (`references/docgen/parser.go`). A list of values shows only their kind,
  such as `[]string`, without what they must satisfy.
- **Kogg today:** `kubectl explain` documents the built-in types, from the
  comments of the API in the CRD.
- **To keep in mind:** the documentation is part of definitions from M3,
  not an extra. It covers every construct Kogg accepts in the parameters
  of a definition: choices, bounds, patterns, defaults, conditions and
  imports. One Kogg can't document is an error when the definition is
  applied, never a gap in its documentation.
