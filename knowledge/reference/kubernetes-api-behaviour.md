---
type: Fact
title: Kubernetes API behaviour Kogg relies on
description: "What building Kogg taught about the Kubernetes API that its documentation doesn't make obvious: CEL rules in a CRD schema, and server-side apply with values Kubernetes stores in a form of its own."
tags: [kubernetes, crd, cel, server-side-apply]
generated: { by: agent/mcp, at: "2026-12-27T23:09:19Z" }
status: stable
---

Each point was found while building a spec, and checked on Kind or envtest
with Kubernetes 1.35 and 1.37.

## CEL rules in a CRD schema

Kogg validates Applications with the CRD schema
([ADR-0008](../decisions/0008-validate-with-the-crd-schema.md)), often with
CEL rules (`x-kubernetes-validations`).

- **A rule that fails to run rejects the object,** as if it were false. A
  rule that can't handle every value the schema lets through turns into a
  confusing error, such as `no such overload`.
- **`quantity()` and `duration()` take a string.** A quantity written as a
  number or a string (`x-kubernetes-int-or-string`) needs
  `quantity(string(self))`, or a number makes the rule fail.
- **Rules have a cost budget.** Kubernetes estimates the worst case of each
  rule from the schema, and refuses a CRD over budget. A string without a
  maximum length may be very long, so a rule on it can cost too much:
  quantities need `maxLength`, and durations didn't.
- **Messages differ by where the rule sits.** A rule on a string prints its
  value, as in `period: Invalid value: "0s": …`. A rule on an object prints
  none, as in `resources.cpu: Invalid value: the request must not be above
  the limit`. Tests that match messages must expect the right form.
- **Type errors read differently by client:** server-side apply reports
  `expected string, got …`, a plain create `must be of type string`.

## Server-side apply and values Kubernetes rewrites

Kogg writes its resources with server-side apply
([ADR-0007](../decisions/0007-write-resources-with-server-side-apply.md)).

- **A value Kubernetes stores in a form of its own doesn't cause a write.**
  A CPU of `0.5` is stored as `500m`, a period of `1m` as 60 seconds. When
  Kogg applies the same Application again, the API server compares the
  objects in its own form, finds nothing to change, and the
  `resourceVersion` stays the same. The envtest
  `TestUnchangedComponentWithEverySettingIsLeftAsItIs` checks this for every
  setting of a component.
- **The `resourceVersion` changes on every write,** even one that changes
  nothing visible, unlike the `generation`, which counts changes to the spec.
  It is what shows that nothing was written.

## Containers

- **A container that goes over its memory limit** is stopped
  (`OOMKilled`, exit code 137) and started again, with a longer wait each
  time. During the wait, `kubectl get pods` shows `OOMKilled` in `STATUS`,
  not `CrashLoopBackOff`.
- **A pod whose Secret or ConfigMap is missing** waits, and the kubelet
  starts it by itself once it exists, about 12 seconds later when tried.
