---
type: Decision
title: "ADR-0019: Website on GitHub Pages"
description: "Kogg's website, kogg.io, is a static site built with Hugo from a folder of this repository, published to GitHub Pages with each release, with Cloudflare for DNS only."
tags: [adr, website, documentation]
generated: { by: agent/mcp, at: "2026-12-24T19:45:59Z" }
status: draft
---

## Context

Kogg has a first release and a README, which introduces the project, explains
how to install it and says what works. The documentation of the settings, the
component types and the messages of the status will outgrow it. The project
owns the domain `kogg.io`, also its API group
([ADR-0004](0004-api-group.md)). It is registered with Cloudflare, which
serves its DNS.

The people to serve are application developers, the administrators who install
Kogg and, once M3 brings definitions, platform developers. Contributors have
this bundle and `specs/`, on GitHub.

The site has to cost nothing, and little work to keep up. The repository is
public, tools are installed with mise, and the pipeline is a set of `just`
recipes ([ADR-0011](0011-ci-with-just-and-mise.md)). Changes are committed to
`main`, which holds settings that the last release doesn't know.

The hosts considered, all with a free plan and a custom domain:

- **GitHub Pages:** up to 1 GB, and 100 GB of traffic a month as a soft
  limit. It publishes from a workflow without a secret to store. It has
  neither previews of pull requests nor redirects set by the site, and
  doesn't allow running an online business.
- **Cloudflare Pages:** 500 builds a month, previews, redirects and headers.
  The domain is already there. Publishing from a workflow needs a Cloudflare
  API token stored as a secret.
- **Netlify and Vercel:** one more account each, for nothing the first two
  lack. The free plan of Netlify also runs out sooner.

The generators considered:

- **Hugo:** a single binary, which mise can pin.
- **Astro Starlight:** made for documentation and more complete as it comes,
  but brings Node.js and its packages to keep up to date.

## Decision

We will publish Kogg's website at `kogg.io` as a static site:

- **Built with Hugo** from a `site/` folder of this repository, so a change to
  Kogg and to its documentation can be one commit.
- **Hosted on GitHub Pages**, and published by GitHub Actions through a
  `just` recipe, like the rest of the pipeline.
- **Published with each release**, so that it describes the version people can
  install, not `main`.
- **Cloudflare serves the DNS only.** The records of the site don't go through
  its proxy, which would keep GitHub from seeing them and from issuing the
  certificate for HTTPS. The domain is verified on GitHub before any record
  points to it, so nobody else can claim it for a site of theirs.
- **Written for the people who use Kogg.** Decisions, conventions and specs
  stay in the repository, and the site links to them where useful.

We won't build it before milestone M3 is done: until then, the README is enough
for what Kogg does. The first version has a home page, a page to get started, a
reference of the component types, and how to write definitions. The site also
serves the install file of the latest release at `kogg.io/install.yaml`, copied
when it is published.

## Consequences

- People have one short address to discover, install and learn Kogg, and the
  README can shrink to an introduction with links.
- There is no server, no new account and no secret to look after.
- Moving to another host is changing the DNS records and the publishing job.
  Cloudflare Pages is the first candidate, if outside contributors come to
  need previews, or if Kogg becomes a business.
- The home page and the documentation become part of what a release needs: a
  setting isn't done until the site describes it. The definition of done has
  to say so once the site exists.
- Hugo gives less than a tool made for documentation: a theme has to be
  chosen or written, then maintained.
- By default, GitHub only lets the default branch publish to Pages. The
  settings of the repository have to allow the release tags.
- The site is some way off: the limits of the free plans, and the state of the
  tools, are to check again before accepting this decision.
- An address given to people has to keep working. Without redirects, a page
  that moves needs an alias, which Hugo can generate.

## Open questions

- **Corrections between releases:** how to publish a fix to the site without
  the documentation of what isn't released yet? A branch from the last release
  tag would do; so would marking what is new in the next version.
- **When:** after M3, or after M4, which adds existing software?
- **Theme:** an existing one for documentation, or a small one of our own?
- **Reference:** written by hand, or generated from the CRD, as the
  descriptions of the settings are already there?
