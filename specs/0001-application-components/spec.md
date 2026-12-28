---
status: done    # draft → in-progress → done
size: frigate   # dinghy, sloop, cog, frigate or galleon
---

# 0001 — Application components

## Goal

The core of Kogg ([overview](../../knowledge/project/overview.md)): an
application developer describes an application as one Application made of
components, and Kogg runs it on Kubernetes. This is the first spec of
milestone [M1 — First application](../milestones/m1-first-application.md).

Every component uses the built-in `stateless` type. An Application looks
like this:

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

## Stories

- As an application developer, I want to describe my application as one
  Application listing its components, so that I deploy it without writing
  Deployments and Services.
- As an application developer, I want a component that declares ports to be
  reachable inside the cluster by its name, so that other components can
  call it.
- As an application developer, I want a component without ports to run
  without being exposed, so that workers stay internal.
- As an application developer, I want a mistake in my Application to be
  rejected when I apply it, so that I fix it before anything is deployed.
- As an application developer, I want Kogg to leave alone the resources
  it didn't create, so that it never takes over workloads managed by someone
  else.

## Rules

- The terms *Application*, *Component*, *Component type* and *stateless*
  are used as defined in the [glossary](../../knowledge/domain/glossary.md).
- `stateless` takes the parameters `image`, `ports`, `replicas` and `env`,
  and nothing more until a fixture needs it
  ([M1](../milestones/m1-first-application.md)).
- Resources are in the `kogg.io` API group
  ([ADR-0004](../../knowledge/decisions/0004-api-group.md)).
- Kogg is a clean-slate runtime that eases the transition from KubeVela
  ([ADR-0003](../../knowledge/decisions/0003-clean-slate-oam-runtime.md)): an
  Application keeps KubeVela's shape (`components`, `name`, `type`,
  `properties`) where nothing argues against it.
- The controller is built on `controller-runtime`
  ([ADR-0005](../../knowledge/decisions/0005-controller-runtime.md)), and
  the fixtures run with Godog on a Kind cluster
  ([ADR-0006](../../knowledge/decisions/0006-test-levels-and-acceptance-harness.md)).
- The API version is `v1alpha1`.
- The Deployment and Service of a component take the component's name, so
  other components reach it by that name, as in KubeVela. When two
  Applications in one namespace have a component of the same name, the
  second leaves the first's resources alone.
- Resources and pods are labelled with `kogg.io/application` and
  `kogg.io/component`, which are the only labels selectors use: a
  selector can't change once a Deployment exists, so its keys are ours. They
  also get the recommended labels `app.kubernetes.io/managed-by: kogg`
  and `app.kubernetes.io/part-of: <application>`, so generic tools group
  them; the other `app.kubernetes.io/*` labels are left to the application
  developer
  ([ADR-0015](../../knowledge/decisions/0015-ownership-and-labels.md)).
- A component gives *properties*: the values of its type's *parameters*, as
  in KubeVela ([glossary](../../knowledge/domain/glossary.md)).
- Invalid Applications are rejected by the CRD schema while `stateless` is
  the only type. Once definitions exist, the type is only known at run time,
  and validation moves to a webhook.

## Acceptance criteria

| Criterion | Fixture |
| --- | --- |
| Each component of an Application becomes a Deployment named after the component, running its image with its replicas and environment. | `fixtures/deploy-components.feature` |
| `replicas` defaults to 1. | `fixtures/deploy-components.feature` |
| The resources created for a component are owned by the Application, labelled with its Application and component, and select their pods with Kogg's labels only. | `fixtures/deploy-components.feature` |
| A component that declares ports gets a Service named after the component, exposing those ports. | `fixtures/expose-ports.feature` |
| A component without ports gets no Service. | `fixtures/expose-ports.feature` |
| An Application with an unknown type, a missing image, a duplicate component name, an invalid port, several ports not all named, or a name longer than 63 characters is rejected when applied, and nothing is created. | `fixtures/reject-invalid-applications.feature` |
| A Deployment or Service that Kogg didn't create is left unchanged, even when its name is the one a component would use. | `fixtures/leave-foreign-resources.feature` |

## Out of scope

- Reporting progress and readiness in the Application's status: spec
  `0002-application-status`. This includes reporting a name conflict with a
  foreign resource.
- Changing an Application, removing a component or deleting the
  Application: spec `0003-application-lifecycle`.
- Other component types, definitions written by platform developers,
  traits and policies ([M1](../milestones/m1-first-application.md)).
- Other parameters of `stateless`, such as command, arguments, probes,
  resources, volumes, `env` values from Secrets or ConfigMaps, and Service
  types other than `ClusterIP`.
- Prefixing resource names with the Application's name: names are the
  component's for now.

## Open questions

- None for now.
