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
> Kogg is in early development and has no release yet. Its API,
> `kogg.io/v1alpha1`, will change.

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
    - name: mailer
      type: stateless
      properties:
        image: registry.example.com/mailer:1.4
        env:
          - name: SMTP_HOST
            value: smtp.example.com
```

Kogg turns each component into a Deployment, and a component with ports
into a Service named after it, so other components reach it by its name.
The Application owns them: deleting it deletes them. An invalid Application
is rejected when it's applied, and Kogg leaves alone any resource it didn't
create.

## What works today

Milestone [M1, First application](specs/milestones/m1-first-application.md),
is under way:

| Spec | Status |
| --- | --- |
| [Application components](specs/0001-application-components/spec.md): the built-in `stateless` type, Deployments and Services, validation | Done |
| [Application status](specs/0002-application-status/spec.md): `Ready`, `Reconciling` and `Stalled` conditions, per-component status | Done |
| [Application lifecycle](specs/0003-application-lifecycle/spec.md): changing and removing components | Done |

What is left of M1 is a first alpha release. Next comes
[M2, Real applications](specs/milestones/m2-real-applications.md), with
settings such as Secrets and health probes, and the component types
`stateful` and `task`. Component definitions written by platform developers
follow in M3 ([roadmap](specs/roadmap.md)).

## Try it

Kogg runs on a local [Kind](https://kind.sigs.k8s.io) cluster, on rootless
Podman. [mise](https://mise.jdx.dev) installs every tool at the pinned
version, and [just](https://just.systems) runs the tasks:

```sh
mise install
just cluster create
just deploy
export KUBECONFIG=$(just cluster kubeconfig)
kubectl apply -f my-application.yaml
kubectl get applications,deployments,services
```

## Develop

| Task | Recipe |
| --- | --- |
| Lint the code, the docs and the workflows | `just lint` |
| Run the unit and integration tests | `just test` |
| Run the acceptance tests on the Kind cluster | `just acceptance` |
| Run the manager locally against the cluster | `just run` |
| Regenerate the CRD, the RBAC role and the deep copies | `just generate` |
| Run every check, on fresh clusters, as CI does | `just ci` |

Work follows a spec-driven process: each feature has a spec, a plan,
examples written in Gherkin that run as acceptance tests, and a task list,
under [`specs/`](specs/). Decisions and the domain's vocabulary live in the
knowledge bundle, under [`knowledge/`](knowledge/index.md), starting with
the [overview](knowledge/project/overview.md).

## License

Kogg is licensed under the [Apache License 2.0](LICENSE). See
[`NOTICE`](NOTICE).
