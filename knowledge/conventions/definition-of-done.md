---
type: Process
title: Definition of done
description: "What every step of a spec's tasks.md must meet before it is done: a common list for every step, plus additions for the API, the controller and end-to-end tests."
tags: [conventions, process, quality, sdd]
generated: { by: agent/mcp, at: "2026-12-26T02:48:46Z" }
status: draft
---

A step of a spec's `tasks.md` is done when it meets the common list below,
plus the list for each part of the project it touches
([ADR-0002](../decisions/0002-spec-driven-development-workflow.md)).

Refined before the first implementation step, with the decisions of
spec `0001`'s `tasks.md`. It changes as we learn, like any concept.

## Every step

- **Every item of the step's "Done when" list** in `tasks.md` has been
  verified, including seeing and testing its result.
- **The acceptance test** driven by the step's fixture passes, and so do all
  the other tests.
- **`just lint` passes**, including `golangci-lint` once there is Go code.
- **The spec, plan and fixtures describe what was built.** Any change to an
  earlier phase is in the same commit and was reported at review.
- **`tasks.md` is current:** the step is `done` in the steps table, and the
  decisions it needed are made.
- **The knowledge bundle is current:** new terms are in the
  [glossary](../domain/glossary.md) before they appear in the code, choices
  that outlive the feature are ADRs, and answered questions are removed from
  [open questions](../project/open-questions.md).
- **Each feature has an example** in `examples/`: a new one, or an existing
  one updated to show it. It was applied on Kind, and the README there says
  what to run and what to expect.
- **No code for a later step**, no dead code, and no `TODO` without a step or
  an open question to point to.
- **The commit follows the [commit conventions](commits.md)** and has been
  reviewed by a person.

## API

- Generated code and manifests, if any, are current.
- New fields are validated and defaulted, and documented so they read well
  in `kubectl explain`.
- Status is reported with standard conditions.
- API compatibility isn't checked while the API is `v1alpha1`. How it is
  checked is decided before the first beta version.

## Controller

- Reconciliation is idempotent, and tested against a real API server.
- Created resources have owner references, and secondary resources are
  watched rather than polled.
- The controller is granted only the permissions it uses.
- A test of a guard, such as leaving a foreign resource alone, sets up the
  case only that guard stops. Otherwise another rule of the API server, such
  as an immutable field, can reject the change first and the test passes
  without the guard.
- After the acceptance tests, the manager logs no reconcile error that
  repeats: tests can pass while the controller retries in a loop.
- Log messages follow the Kubernetes style: a capital letter, no final
  period, past tense, the object type named, balanced key-value pairs.
- There is no code coverage target: the scenarios and the tests at each level
  decide what is tested.

## End to end

- A user-visible behaviour has an acceptance test: a Gherkin fixture run by
  Godog on a dedicated Kind cluster, never on a real cluster
  ([ADR-0006](../decisions/0006-test-levels-and-acceptance-harness.md)).
- Controllers and webhooks have integration tests with envtest.
- The oldest and the newest supported Kubernetes versions are tested
  ([ADR-0006](../decisions/0006-test-levels-and-acceptance-harness.md)).
- A test of how Kogg reacts to a change waits until Kogg has reported the
  state before it, such as a stalled Application, then makes the change.
  Otherwise a reconciliation already on its way can see the change, and the
  test passes without the watch it is meant to prove. In envtest, also wait
  for the Application to settle, as writing its status reconciles it once
  more. On Kind, also wait for its components to be ready, as each update of
  a Deployment that is still starting wakes Kogg.
- A test that a resource stays compares its UID, not only its name, when
  Kogg could create it again. Otherwise the test passes on a replacement.
- A test that passes at once is seen failing once, by breaking what it
  protects. It must fail on the assertion that matters, not on an earlier
  step: read the message, not only the result. Break a copy of the file
  rather than the file itself: `go test -overlay` takes it, and so does
  `just deploy` with `GOFLAGS=-overlay=<file>`. Then deploy the real build
  again.
