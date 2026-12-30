---
type: Reference
title: "kro, and languages other than CUE"
description: "What Kogg can borrow from kro, which composes resources through generated CRDs and CEL, and how Pkl, KCL and CEL compare with CUE for writing definitions."
tags: [reference, prior-art, kro, cue, cel, definitions, composition]
generated: { by: agent/mcp, at: "2026-12-30T21:56:22Z" }
status: stable
---

A snapshot of 2026-12-30, from the documentation of kro v0.11.0, the source
of `pkl-go` 0.15.0, and tests of KCL 0.13.4 run from Go. It informs the
[open questions](../project/open-questions.md) on CUE, composition and
versioning. Nothing here is decided.

## kro

kro (Kube Resource Orchestrator, `github.com/kubernetes-sigs/kro`) is a
project of a Kubernetes SIG, with an API in alpha. A platform developer
writes a `ResourceGraphDefinition`: a schema and templates of resources,
linked with CEL expressions. kro generates a CRD from it, and each object of
that kind creates the resources. A definition can use the kind of another
one, which is how it composes.

### Worth borrowing

- **Checking a definition when it is applied,** against the schemas of the
  cluster: unknown fields, wrong types, and cycles between resources.
- **Revisions of a definition.** Each change makes a numbered, immutable
  snapshot. An instance follows the latest or stays on its own until it is
  moved, and its status shows the revision it runs and the one it moves to.
  Staying on a revision is behind a feature gate.
- **Refusing a breaking change** to the schema of a definition, unless an
  annotation allows it.
- **Composing through outputs.** A database gives its connection string in
  its status, and its parent passes it to the web application. The
  references also give the order in which resources are created.
- **Patches that own only their fields,** with a field manager of their own,
  and release them when they are removed. This could be a model for traits.
- **Acting as a service account** of the same namespace, for its `Graph`
  resources, which needs no webhook.

### To avoid

- **A CRD for each type of component.** It gives `kubectl explain` and
  permissions for each type, but an application becomes many separate
  objects. kro doesn't offer several versions of one API yet.
- **A broken definition that blocks every instance.** In kro, instances stop
  progressing until it is fixed. Kogg should keep the last good version.
- **Readiness as true or false only.** `readyWhen` can't say why something
  isn't ready
  ([pain points](../project/kubevela-pain-points.md#1-a-status-that-doesnt-say-what-is-wrong)).
- **Removing with an identity that may be gone.** kro deletes the resources
  of a `Graph` as its service account, and waits for them to be gone. A
  namespace may get stuck if the account is deleted first. This wasn't
  tested.

## Languages for definitions

| | CUE | CEL | Pkl | KCL |
| --- | --- | --- | --- | --- |
| Runs in Go as | a Go library | a Go library | a separate process, or a C library of about 100 MB that needs CGO | a Rust library of 19 MB, loaded at run time |
| Suits | whole resources and their constraints | one value or condition | whole resources | whole resources |
| Errors | hard to read | not tested | not tested | clear |

Crossplane runs languages as functions, each in its own container. Its
function for Pkl is archived, with 4 stars. Those for Go templates, KCL and
CUE have 104, 89 and 27.

### KCL

KCL was given the eight mistakes that
[CUE explains badly](../project/kubevela-pain-points.md#12-errors-from-cue-that-people-cant-read).
Most of its errors are clear:

- a misspelled name gives `Cannot add member 'replica' to schema
  'Parameter', did you mean '["replicas"]'?`;
- an unknown choice lists those accepted;
- a rule can carry a message written by the author of the definition. Without
  one, the error is only `Check failed on the condition`.

Inside a controller, it is a risk:

- endless recursion crashes the whole process, which Go can't recover from;
- a definition can read the files of the controller;
- a heavy loop still ran after 15 seconds, when it was stopped;
- it writes its library to disk, where the manager's file system is
  read-only, and that library needs glibc.

The same tests weren't run on CUE. They should be before definitions are
built on it, above all a definition that is slow to evaluate.

## What it suggests for Kogg

- **Keep CUE as the only full language,** for now. Each language also needs
  readable errors, documentation, validation and versions, which KubeVela
  doesn't manage for CUE alone.
- **Describe a definition by what goes in and out:** its parameters, its
  resources and its status. Another language then stays possible.
- **YAML with CEL is the first candidate for a second one,** for simple
  definitions, as Kubernetes users already know both.
- **KCL or Pkl would run in a separate process,** if people ask for them.
- **Two ideas for Kogg's own errors:** suggest the closest name when a
  parameter is misspelled, and let the author of a definition write the
  message of a rule.
