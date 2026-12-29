<p align="center">
  <img src="assets/kogg.svg" alt="Kogg, a cog ship carrying crates" width="160">
</p>

<h1 align="center">Kogg</h1>

<p align="center">
  Describe an application as one resource made of components, and Kogg runs
  it on Kubernetes.
</p>

<p align="center">
  <a href="https://github.com/testinfected/kogg/actions/workflows/ci.yml"><img src="https://github.com/testinfected/kogg/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-blue" alt="License: Apache 2.0"></a>
</p>

Kogg is an [Open Application Model](https://oam.dev) runtime for Kubernetes,
in the spirit of [KubeVela](https://kubevela.io). It keeps KubeVela's model
of Applications made of components, with a clean-slate implementation and a
smaller, modern feature set.

> [!WARNING]
> Kogg is in early development: its releases are alphas, for trying it out.
> Its API, `kogg.io/v1alpha1`, will change.

## An Application

An application developer writes one Application:

```yaml
apiVersion: kogg.io/v1alpha1
kind: Application
metadata:
  name: shop
spec:
  components:
    - name: web
      type: stateless
      properties:
        image: nginx:1.27
        replicas: 2
        ports:
          - port: 80
            name: http
        probes:
          readiness:
            http:
              path: /
              port: 80
    - name: mailer
      type: stateless
      properties:
        image: registry.example.com/mailer:1.4
        env:
          - name: SMTP_HOST
            value: smtp.example.com
          - name: SMTP_PASSWORD
            from:
              secret: smtp
              key: password
        probes:
          liveness:
            tcp:
              port: 2525
            period: 30s
        resources:
          memory:
            request: 64Mi
            limit: 128Mi
```

Kogg turns each component into a Deployment, and a component with ports
into a Service named after it, so other components reach it by its name.
The Application owns them: deleting it deletes them. An invalid Application
is rejected when it's applied, and Kogg leaves alone any resource it didn't
create.

A component can take its passwords from Secrets, tell Kubernetes how to check
that it works, and say how much CPU and memory it needs, in a shape simpler
than a Deployment's. A component that doesn't run says why in the status of
the Application, such as a missing Secret or an image that can't be pulled,
without anyone looking up its pods.

## Install

Kogg is tested on Kubernetes 1.35 and 1.37. Install a
[release](https://github.com/testinfected/kogg/releases) as an administrator
of the cluster:

```sh
VERSION=v0.2.0-alpha.2
RELEASE=https://github.com/testinfected/kogg/releases/download/$VERSION
kubectl apply -f $RELEASE/install.yaml
kubectl -n kogg-system rollout status deployment/kogg-manager
```

Then save the Application above as `shop.yaml`, with an image of your own for
`mailer` that listens on port 2525, as that one doesn't exist. Create the
Secret it reads, and apply it:

```sh
kubectl create secret generic smtp --from-literal=password=change-me
kubectl apply -f shop.yaml
kubectl get applications,deployments,services
```

To uninstall Kogg, run `kubectl delete -f $RELEASE/install.yaml`. **This also
deletes every Application of the cluster, and what Kogg created for them.**

### Verify a release

The workflow that builds a release signs its image and its checksums.
[cosign](https://docs.sigstore.dev/cosign/) checks that they come from this
repository, at that version:

```sh
IDENTITY=https://github.com/testinfected/kogg/.github/workflows/release.yml@refs/tags/$VERSION
ISSUER=https://token.actions.githubusercontent.com

cosign verify ghcr.io/testinfected/kogg:$VERSION \
  --certificate-identity $IDENTITY --certificate-oidc-issuer $ISSUER

curl -L --remote-name-all \
  $RELEASE/install.yaml $RELEASE/checksums.txt $RELEASE/checksums.txt.sigstore.json
cosign verify-blob checksums.txt --bundle checksums.txt.sigstore.json \
  --certificate-identity $IDENTITY --certificate-oidc-issuer $ISSUER
sha256sum --check checksums.txt
```

## What works today

`v0.1.0-alpha.1` is the result of milestone
[M1, First application](specs/milestones/m1-first-application.md):

| Spec | Status |
| --- | --- |
| [Application components](specs/0001-application-components/spec.md): the built-in `stateless` type, Deployments and Services, validation | Done |
| [Application status](specs/0002-application-status/spec.md): `Ready`, `Reconciling` and `Stalled` conditions, per-component status | Done |
| [Application lifecycle](specs/0003-application-lifecycle/spec.md): changing and removing components | Done |

The alphas of `0.2.0` add the specs of milestone
[M2, Real applications](specs/milestones/m2-real-applications.md), one
each:

| Spec | Status | Since |
| --- | --- | --- |
| [Component settings](specs/0004-component-settings/spec.md): command and arguments, variables from Secrets and ConfigMaps, readiness and liveness probes, CPU and memory | Done | `v0.2.0-alpha.1` |
| [Startup failures](specs/0007-startup-failures/spec.md): why a component doesn't run, such as a missing Secret, an image that can't be pulled, or a container that exits, in its status | Done | `v0.2.0-alpha.2` |

M2 goes on with the component types `stateful` and `task`, each in an
alpha of its own. Component
definitions written by platform developers follow in M3
([roadmap](specs/roadmap.md)).

## Try the latest code

Kogg also runs from its source, on a local [Kind](https://kind.sigs.k8s.io)
cluster, on rootless Podman. [mise](https://mise.jdx.dev) installs every tool at
the pinned version, and [just](https://just.systems) runs the tasks:

```sh
mise install
just cluster create
just deploy
export KUBECONFIG=$(just cluster kubeconfig)
kubectl apply -f examples/1-shop.yaml
kubectl get applications,deployments,services
```

[`examples/`](examples/README.md) has more Applications to try, such as one with
a readiness probe.

## Develop

| Task | Recipe |
| --- | --- |
| Lint the code, the docs and the workflows | `just lint` |
| Run the unit and integration tests | `just test` |
| Run the acceptance tests on the Kind cluster | `just acceptance` |
| Run the manager locally against the cluster | `just run` |
| Regenerate the CRD, the RBAC role and the deep copies | `just generate` |
| Run every check, on fresh clusters, as CI does | `just ci` |
| Report the coverage of the tests, and the ratio of code to test | `just coverage` |
| Count the lines of production code, tests and specs | `just stats` |

Work follows a spec-driven process: each feature has a spec, a plan,
examples written in Gherkin that run as acceptance tests, and a task list,
under [`specs/`](specs/). Decisions and the domain's vocabulary live in the
knowledge bundle, under [`knowledge/`](knowledge/index.md), starting with
the [overview](knowledge/project/overview.md).

## License

Kogg is licensed under the [Apache License 2.0](LICENSE). See
[`NOTICE`](NOTICE).
