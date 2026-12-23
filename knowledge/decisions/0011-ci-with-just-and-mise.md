---
type: Decision
title: "ADR-0011: CI with just and mise"
description: "The CI pipeline is a set of just recipes with tools pinned by mise, run the same way locally and on GitHub Actions, whose workflows only install mise and call a recipe."
tags: [adr, ci, build]
generated: { by: agent/mcp, at: "2026-12-23T07:14:57Z" }
status: stable
decided: "2026-12-23"
---

## Context

Kogg needs continuous integration: lint, unit and integration tests,
acceptance tests on Kind, and releases from CI
([ADR-0010](0010-release-with-goreleaser.md)). The pipeline must run the
same way on a laptop, so a failure in CI can be reproduced and fixed
locally. The [repository conventions](../conventions/repository.md) already
ask for the pipeline to be a set of `just` recipes, and ADR-0006 sets up the
acceptance cluster with `just`
([ADR-0006](0006-test-levels-and-acceptance-harness.md)). mise installs the
tools ([repository conventions](../conventions/repository.md)).

The acceptance tests run Kind on rootless Podman
([ADR-0009](0009-images-with-ko-and-podman.md)), which needs the host's
container engine, cgroups and kernel.

The options considered:

- **`just` recipes and mise**, with the CI service only installing mise and
  calling a recipe.
- **Dagger**: pipelines as Go code, run in containers by an engine that
  itself runs as a privileged container, with caching and isolation. Its
  Podman support is less mature than Docker's, and Kind inside it means
  nesting containers.
- **`act`**, which emulates GitHub Actions locally: useful to debug
  workflow files, not to run a pipeline the same way.
- **Mage, Taskfile or mise tasks**: task runners that overlap with `just`.
- **Earthly**, whose maintenance future is uncertain, and **Nix**, a much
  larger step than mise for reproducible tools.

## Decision

We will define the CI pipeline as **`just` recipes**, with tools installed
by **mise**, and run it on **GitHub Actions** as a thin wrapper:

- `just ci` runs everything a change must pass: lint, unit and integration
  tests, and the acceptance tests on Kind clusters it creates and deletes,
  apart from the cluster a developer works with: `kogg-ci-oldest` and
  `kogg-ci-newest`, for the oldest and the newest supported Kubernetes
  ([ADR-0006](0006-test-levels-and-acceptance-harness.md)). The two run at
  the same time, with just's `[parallel]`, each line of output labelled
  with its version. Each stage
  is also a recipe of its own.
- A workflow installs mise with its GitHub Action, then calls recipes.
  Workflows hold no logic of their own beyond triggers, permissions,
  secrets and caches, and pin the actions they use by commit. The cache
  keeps the Go modules and builds, the analysis of `golangci-lint` and the
  tools of `bin/` between runs. `.github/workflows/ci.yml`
  runs `just ci` on every push to `main` and every pull request.
- A fresh runner is prepared by `just ci-runner`, so a Kind cluster runs on
  rootless Podman there as it does on a developer's machine: cgroup
  controllers delegated to the user, a user systemd and its Podman socket,
  and the kernel modules Kind's network needs.
- `just lint` checks the workflows with `actionlint`, and the shell of their
  steps with `shellcheck`, which `actionlint` runs.
- `just release` runs GoReleaser and only runs in CI, on a tag.
  `.github/workflows/release.yml` first runs the workflow of a change, then
  calls it in a job of its own: only that job may publish, and it uses no
  cache.
  `just release-snapshot` runs the same release locally without publishing
  anything.
- The tool versions in `mise.toml` are pinned, so CI and laptops use the
  same versions.

## Consequences

- What CI runs, anyone can run with `just ci`, with the same tool versions.
- The workflows stay small, and moving to another CI service means
  rewriting only the wrapper.
- Kind on Podman runs directly on the runner, without nested containers.
- Steps outside mise, such as Podman, the kernel modules and the cgroup
  delegation, can still differ between a laptop and a runner. The first CI
  run of the acceptance tests shows how much.
- There is no caching beyond what Go and the CI service provide. Dagger can
  still be called from a recipe for a stage that needs it.
- `mise.toml` must be pinned before CI runs, and kept up to date, for
  example by a dependency bot.
- Hosting on GitHub is assumed, which also points to `ghcr.io` for images.
