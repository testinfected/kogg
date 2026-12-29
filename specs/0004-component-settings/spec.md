---
status: done    # draft → in-progress → done
size: cog       # dinghy, sloop, cog, frigate or galleon
---

# 0004 — Component settings

## Goal

An application developer runs a real service with Kogg: it reads its
passwords and settings from the cluster, receives requests only when it can
answer them, restarts when it hangs, and says how much CPU and memory it
needs. This is the first spec of milestone
[M2 — Real applications](../milestones/m2-real-applications.md), and the
other component types of M2 take the same settings.

A component with all its settings looks like this:

```yaml
apiVersion: kogg.io/v1alpha1
kind: Application
metadata:
  name: shop
spec:
  components:
    - name: api
      type: stateless
      properties:
        image: registry.example.com/api:2.0
        command: ["/bin/api"]
        args: ["--verbose"]
        ports:
          - port: 8080
        env:
          - name: SMTP_HOST
            value: smtp.example.com
          - name: LOG_LEVEL
            from:
              configMap: api-settings
              key: log-level
          - name: DATABASE_PASSWORD
            from:
              secret: database
              key: password
        probes:
          readiness:
            http:
              path: /ready
              port: 8080
          liveness:
            http:
              path: /alive
              port: 8080
            period: 20s
        resources:
          cpu:
            request: 100m
          memory:
            request: 128Mi
            limit: 256Mi
```

Every setting is optional, and the Applications of M1 keep working. Only a
variable without a value is no longer accepted: it has to say `value: ""`.

## Stories

- As an application developer, I want an environment variable to take its
  value from a Secret or a ConfigMap, so that I keep passwords out of my
  Application, and settings that differ between clusters too.
- As an application developer, I want to say how to tell that a component
  can answer requests, so that it receives none before, and a change that
  doesn't work never replaces what does.
- As an application developer, I want to say how to tell that a component
  hangs, so that it is restarted without me.
- As an application developer, I want to say how much CPU and memory a
  component needs and may use, so that it gets its share and can't starve
  the others.
- As an application developer, I want to choose the command and the
  arguments of a component, so that I run an image without building another
  one.
- As an application developer, I want a mistake in these settings to be
  rejected when I apply my Application, so that I fix it before anything
  changes.

## Rules

- The terms *Application*, *Component*, *Properties*, *stateless*, *Ready*
  and *Reconciling* are used as defined in the
  [glossary](../../knowledge/domain/glossary.md).
- The settings have a shape of their own, simpler than that of the Kubernetes
  API, and keep its words for its concepts
  ([ADR-0018](../../knowledge/decisions/0018-shape-of-the-api.md)).
- **Environment:** a variable has either a `value`, which may be empty, or a
  `from`, and never neither: a source written in a way Kogg doesn't know must
  not become an empty password. `from` names a `secret` or a `configMap` in
  the namespace of the Application, and the `key` to take from it.
- **Probes:** `probes` takes `readiness` and `liveness`. Each makes one check:
  `http` with a `path` and a `port`, `tcp` with a `port`, or `command`, which
  succeeds when the command does. Both take:
  - `initialDelay`, the time before the first check, `0s` unless given;
  - `period`, the time between two checks, `10s` unless given;
  - `timeout`, the time a check may take, `1s` unless given;
  - `failures`, how many checks in a row must fail, `3` unless given.
- Durations have a unit, such as `20s` or `1m`, and are whole seconds, as
  Kubernetes takes nothing finer, up to 24 hours.
- **Resources:** `cpu` and `memory` each take a `request`, what the component
  needs, and a `limit`, the most it may use, written as Kubernetes quantities.
  A request can't be above its limit. Without a request, Kubernetes takes the
  limit as the request.
- **Kogg never reads a Secret or a ConfigMap,** and has no permission to:
  Kubernetes gives the values to the container. No value appears in the
  status, the events or the logs of Kogg.
- Kogg can't tell in advance that a Secret, a ConfigMap or a key doesn't
  exist. The pods wait for it, so the component isn't ready, and the
  Application isn't stalled: they start by themselves once it exists.
- A change to a Secret or a ConfigMap doesn't restart the pods that use it.
  They read the new value when they next start, as with any Deployment.
- A setting removed from a component is removed from its Deployment
  ([ADR-0007](../../knowledge/decisions/0007-write-resources-with-server-side-apply.md)).
- What is ready doesn't change (spec
  [`0002`](../0002-application-status/spec.md)): Kubernetes only counts a
  replica as available once its readiness probe succeeds.
- Invalid settings are rejected by the CRD schema
  ([ADR-0008](../../knowledge/decisions/0008-validate-with-the-crd-schema.md)).

## Moving from KubeVela or a Deployment

Each setting translates one to one:

| Kogg | KubeVela's `webservice` | Container of a Deployment |
| --- | --- | --- |
| `command` | `cmd` | `command` |
| `args` | `args` | `args` |
| `env[].from.secret` and `key` | `env[].valueFrom.secretKeyRef` | the same as KubeVela |
| `env[].from.configMap` and `key` | `env[].valueFrom.configMapKeyRef` | the same as KubeVela |
| `probes.readiness`, `probes.liveness` | `readinessProbe`, `livenessProbe` | the same as KubeVela |
| `http`, `tcp`, `command` in a probe | `httpGet`, `tcpSocket`, `exec.command` | the same as KubeVela |
| `initialDelay`, `period`, `timeout` | `initialDelaySeconds`, `periodSeconds`, `timeoutSeconds` | the same as KubeVela |
| `failures` | `failureThreshold` | the same as KubeVela |
| `resources.cpu.request` | `cpu`, which also sets the limit unless `limit` is given | `resources.requests.cpu` |
| `resources.cpu.limit` | `limit.cpu` | `resources.limits.cpu` |

`memory` translates as `cpu` does.

## Acceptance criteria

| Criterion | Fixture |
| --- | --- |
| A container receives the values its component takes from a Secret and a ConfigMap. | `fixtures/take-values-from-secrets.feature` |
| A component whose Secret doesn't exist is not ready, and becomes ready once it exists. | `fixtures/take-values-from-secrets.feature` |
| A container runs the command and the arguments of its component. | `fixtures/run-a-command.feature` |
| A component is ready once its readiness probe succeeds, whichever check it makes. | `fixtures/check-health.feature` |
| While the readiness probe of a change fails, what ran before keeps answering. | `fixtures/check-health.feature` |
| A container whose liveness probe fails is restarted. | `fixtures/check-health.feature` |
| A container has the CPU and memory requests and limits of its component. | `fixtures/set-resources.feature` |
| Removing the settings of a component removes them from its container. | `fixtures/set-resources.feature` |
| An Application with an invalid environment variable, probe or resource is rejected when applied, and nothing is created. | `fixtures/reject-invalid-settings.feature` |

## Out of scope

- Creating Secrets and ConfigMaps from an Application: they exist beforehand.
- Taking every key of a Secret or a ConfigMap at once: it can be added when
  someone needs it, but the Application would no longer say what the component
  receives.
- Restarting the pods when a Secret or a ConfigMap changes: Kogg would have to
  read them.
- Credentials for private images in a component: they go on the default
  service account of the namespace, once for all its Applications.
- Saying why pods don't start, such as `secret "database" not found`: until
  spec `0007-startup-failures`, the component shows `0 of 1 replicas ready`.
- Mounting Secrets or ConfigMaps as files: a spec of its own, for every
  type. The storage of `stateful` components comes with spec
  [`0005`](../0005-stateful-components/spec.md).
- Startup probes, HTTP headers and HTTPS in probes, and gRPC checks.
- Resources other than CPU and memory, such as GPUs.
- Defaults or limits that a platform developer imposes: definitions, in M3.
- Scaling with the load.

## Open questions

- None for now.
