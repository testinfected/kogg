---
type: Decision
title: "ADR-0010: Release with GoReleaser"
description: "Releases are cut on a vX.Y.Z tag by GoReleaser from CI: ko resolve builds the image and the install file, and GoReleaser adds the changelog, checksums, cosign signatures and the GitHub release, and later the CLI binaries."
tags: [adr, release, build]
generated: { by: agent/mcp, at: "2026-12-23T07:14:06Z" }
status: stable
decided: "2026-12-23"
---

## Context

A Kogg release ships the manager image and an install file: the CRDs,
RBAC and the manager's Deployment, pinned to the image's digest. `ko` builds
and pushes the image, and `ko resolve` produces the install file from the
plain YAML manifests in `config/`
([ADR-0009](0009-images-with-ko-and-podman.md)). A `kogg` CLI, like
KubeVela's `vela`, may come later, with binaries for several operating
systems and architectures.

Around the artifacts, a release needs release notes, checksums, signatures,
software bills of materials (SBOMs) and a GitHub release. Commit messages
follow Conventional Commits ([commits](../conventions/commits.md)), so
release notes can be grouped by type.

The options:

- **A `just` recipe** running `ko resolve` and `gh release create`: enough
  for an image and one file, but signing, checksums, notes and a CLI are
  scripts of our own.
- **GoReleaser**, the usual release tool for Go projects: builds binaries
  and archives, groups the changelog with regular expressions on commit
  messages, computes checksums, signs with cosign, generates SBOMs and
  publishes the GitHub release. Its free edition covers all of this. Its
  `ko` integration (`kos`) builds images, but doesn't rewrite `ko://`
  references in YAML as `ko resolve` does.

Milestone M1 ends with a first alpha release
(`specs/milestones/m1-first-application.md`).

## Decision

We will release with **GoReleaser**, using its free edition, on a semantic
version tag `vX.Y.Z`:

- A person chooses the version when tagging. While there are few releases
  and the API still changes, a tool that derives it from the commits is
  more to maintain than it saves.
- A `before` hook runs `ko resolve` into `install.yaml`, on the manifests
  that `just deploy` applies and in the same order, the namespace first. It
  builds the manager image for `amd64` and `arm64`, pushes it, and pins it
  by digest.
- The image goes to GitHub's registry, as `ghcr.io/testinfected/kogg`,
  tagged with the version. CI publishes there with the token GitHub gives
  each run, so there is no account or secret to manage.
- cosign signs the image and the checksums without a key, with the identity
  of the workflow that ran.
- GoReleaser groups the changelog by Conventional Commit type, computes
  checksums, and publishes the GitHub release with `install.yaml` attached.
- A published version is never replaced: a release that turns out wrong is
  followed by a new one.
- When a `kogg` CLI exists, its binaries are built and archived by the
  same GoReleaser configuration.
- Releases run from CI, not from a laptop
  ([ADR-0011](0011-ci-with-just-and-mise.md)).
- It is set up for M1's first release, not before.

## Consequences

- One configuration file describes a release, and a CLI is a `builds`
  entry away.
- Images and the install file keep coming from `ko`, so the manifests used
  for the acceptance tests and for a release are resolved the same way.
- GoReleaser and cosign are installed with mise. The release workflow needs
  permission to write releases and packages, and to ask GitHub for the
  identity cosign signs with, but no stored secret.
- Releases depend on CI ([ADR-0011](0011-ci-with-just-and-mise.md)), and
  can be rehearsed locally with `just release-snapshot`. It runs a real
  release without publishing, in a temporary clone with a tag of its own, as
  GoReleaser writes no release notes with `--snapshot`.
