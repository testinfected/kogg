---
type: Fact
title: What annoys application developers in KubeVela
description: "What is missing or annoying in KubeVela, from the experience of an application developer who uses it, and where Kogg stands on each point."
tags: [project, kubevela, users]
generated: { by: agent/mcp, at: "2026-12-30T21:26:20Z" }
status: draft
---

What is missing or annoying in KubeVela, as told by an application
developer who uses it, so that Kogg does better. The list grows as more
comes to mind. It was started on 2026-12-30, and is experience, not a
reading of KubeVela's source, which is in
[KubeVela features](../reference/kubevela-features.md).

**Check each new spec against this list:** does it fix one of these points,
or bring one back?

## 1. A status that doesn't say what is wrong

The status is incomplete, or gives no cause: people have to dig through the
child resources to understand a problem.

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

- **Kogg today:** it has no tracker and no finalizer. It lists what the
  Application controls, and the garbage collector deletes it
  ([ADR-0017](../decisions/0017-remove-what-an-application-no-longer-needs.md)).
- **To keep in mind:** a record and a finalizer, and acting as the user who
  applied the Application, are both considered for later
  ([open questions](open-questions.md#implementation)). Together they would
  bring this problem back.

## 3. Letting something else own part of the spec

It is hard to name the parts of a resource that may drift, which limits
working with other controllers, such as a horizontal autoscaler or a batch
scheduler.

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

- **Kogg today:** nothing yet. Composition of components is considered from
  the start ([scope](overview.md#to-consider)); its questions are open
  ([composition](open-questions.md#composition)).
- **To keep in mind:** traits need composing too, not only components.

## 5. Policies that feel like patches

Policies are awkward to use most of the time, and feel like a cheap patch
over something missing: `override`, `garbage-collect` and
`shared-resource`.

- **Kogg today:** it has no policies.
- **To keep in mind:** before adding a policy, look for the default or the
  property that makes it needless. Keeping the data of `stateful`
  components, always, is one: KubeVela needs a `garbage-collect` policy for
  it (spec `0005`).
