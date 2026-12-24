# 0004 — Component settings: plan

How [spec 0004](spec.md) is built, on top of the rendering of
[spec 0001](../0001-application-components/plan.md). The choices that outlive
the feature are ADRs, listed in [Decisions](#decisions).

Each setting takes the same path: a type in the API, rules in the CRD schema,
and a field of the container in the Deployment. The controller, the status and
the permissions don't change.

What this plan says of Kubernetes was tried on Kind, with throwaway
resources.

## API

`StatelessProperties` gets four optional fields, and `EnvVar` a second way to
give a value:

```go
type StatelessProperties struct {
    // Image, Replicas, Ports and Env as before
    Command   []string   `json:"command,omitempty"`
    Args      []string   `json:"args,omitempty"`
    Probes    *Probes    `json:"probes,omitempty"`
    Resources *Resources `json:"resources,omitempty"`
}

// Exactly one of Value and From
type EnvVar struct {
    Name  string       `json:"name"`
    Value *string      `json:"value,omitempty"`
    From  *ValueSource `json:"from,omitempty"`
}

// Exactly one of Secret and ConfigMap
type ValueSource struct {
    Secret    string `json:"secret,omitempty"`
    ConfigMap string `json:"configMap,omitempty"`
    Key       string `json:"key"`
}

type Probes struct {
    Readiness *Probe `json:"readiness,omitempty"`
    Liveness  *Probe `json:"liveness,omitempty"`
}

// Exactly one of HTTP, TCP and Command
type Probe struct {
    HTTP    *HTTPCheck `json:"http,omitempty"` // path and port
    TCP     *TCPCheck  `json:"tcp,omitempty"`  // port
    Command []string   `json:"command,omitempty"`

    InitialDelay *Duration `json:"initialDelay,omitempty"`
    Period       *Duration `json:"period,omitempty"`
    Timeout      *Duration `json:"timeout,omitempty"`
    Failures     *int32    `json:"failures,omitempty"`
}

type Resources struct {
    CPU    *Allowance `json:"cpu,omitempty"`
    Memory *Allowance `json:"memory,omitempty"`
}

type Allowance struct {
    Request *Quantity `json:"request,omitempty"`
    Limit   *Quantity `json:"limit,omitempty"`
}
```

- **Named for what they are**, not for `stateless`, as `stateful` and `task`
  take the same settings.
- **`Value` becomes a pointer**, to tell an empty value from none.
- **`Duration` and `Quantity` are types of our own** that wrap those of
  Kubernetes. `controller-gen` refuses rules on a field whose type is
  Kubernetes's, and the schema needs a maximum length
  ([Validation](#validation)).
- **No default in the schema:** a setting left out is left out of the
  Deployment, and Kubernetes gives it the default the spec states.

### Validation

All in the CRD schema
([ADR-0008](../../knowledge/decisions/0008-validate-with-the-crd-schema.md)),
with messages in the words of the spec rather than those `controller-gen`
generates:

| What | Rule |
| --- | --- |
| Variable | Exactly one of `value` and `from` |
| `from` | Exactly one of `secret` and `configMap`, neither empty; `key` is required, at most 253 letters, digits, `-`, `_` and `.`, as in Kubernetes |
| Probe | Exactly one check among `http`, `tcp` and `command`; `failures` at least 1 |
| `http` | `path` starts with `/`; `port` from 1 to 65535, as for `tcp` |
| `command` of a probe | At least one item |
| Duration | Whole seconds, at most 24 hours; at least `1s`, except `initialDelay` |
| Quantity | The notation of Kubernetes, not negative, written as a number or a string |
| `cpu`, `memory` | `request` not above `limit` |

- **Rules have a budget.** Kubernetes estimates what each rule may cost, and
  refuses a CRD that goes over it, as it did when quantities had no maximum
  length. Quantities take at most 32 characters, and durations 16.
- **The maximum of 24 hours** keeps a duration within the 32 bits that
  Kubernetes gives its seconds. No probe needs more.
- **Applications already stored** with a variable that has neither `value` nor
  `from` keep working after an upgrade: Kubernetes only warns while that
  variable doesn't change. They still get an empty variable, so rendering must
  accept one.

## Reconciliation

### Rendering

`internal/component/stateless` maps each setting to the container of the
Deployment, sending only what the component gives:

| Setting | Field of the container |
| --- | --- |
| `command`, `args` | `command`, `args` |
| `env[].from` | `env[].valueFrom.secretKeyRef` or `configMapKeyRef`, with `name` and `key` |
| `probes.readiness`, `probes.liveness` | `readinessProbe`, `livenessProbe` |
| `http`, `tcp`, `command` | `httpGet`, `tcpSocket`, `exec.command` |
| `initialDelay`, `period`, `timeout`, `failures` | `initialDelaySeconds`, `periodSeconds`, `timeoutSeconds`, `failureThreshold` |
| `resources.*.request`, `resources.*.limit` | `resources.requests`, `resources.limits` |

- **One file for each setting:** `env.go`, `probes.go` and `resources.go`,
  next to `stateless.go`. They move to a package of their own when `stateful`
  needs them, in spec `0005`, not before.
- **Changing or removing a setting** needs no code. With server-side apply,
  going from one check to another, from a `value` to a `from`, or removing a
  probe leaves nothing of the old one, not even the defaults Kubernetes had
  added.
- **Upgrading Kogg restarts nothing:** the Deployment of a component
  without the new settings is the same as before.

### What doesn't change

- **Watches:** Kogg watches neither Secrets nor ConfigMaps. When one that
  was missing appears, the kubelet starts the pods, the Deployment's status
  changes, and that reconciles the Application.
- **Status:** readiness probes already count in the available replicas
  that `Ready` is computed from.
- **RBAC:** no permission is added, so none on Secrets or ConfigMaps.
- **Logs and events:** a variable is never logged with its value.

## Integration points

- **The kubelet** reads the Secrets and the ConfigMaps, runs the probes and
  restarts the containers. It retries a pod whose Secret is missing by itself,
  which took about 12 seconds when tried; a step waits up to 30.
- **Quotas and limit ranges** of a namespace may refuse pods, or add
  resources to them. Kogg doesn't see it: the pods are missing, and the
  component isn't ready.
- **What the schema lets through** and Kubernetes still refuses, such as a
  variable name it doesn't accept, is reported as `ApplyFailed` by spec
  `0002`.

## Tests

| Level | What | Where |
| --- | --- | --- |
| Unit | The container for each setting, given and left out; each check; durations in seconds; an empty value and no value | `internal/component/stateless` |
| Integration (envtest) | Each validation rule, with its message, in the tables of valid and invalid Applications; the edges the fixtures leave out, such as negative quantities, `24h` and `25h` | `api/v1alpha1` |
| Integration (envtest) | An unchanged component with every setting is not written again | `internal/application` |
| Acceptance (Kind) | All fixtures of the spec | `test/acceptance` |

**Acceptance steps** to add:

- `the application developer applied the Application:`, in the `application`
  package.
- `a pod in the namespace gets the answer "…" from "…"`, in the `pod` package.
  The curl pod writes the body as its termination message, which the step
  reads from the status of the pod, apart from the errors in its logs.
- `the container of the component "…" is restarted`, in the `pod` package.
- `the container of the Deployment "…" has a readiness probe that checks "…"`,
  `… has the resources:` and `… has no requests and no limits`, in the
  `deployment` package.
- `the Secret "…" with:`, `the Secret "…" is created with:` and
  `the ConfigMap "…" with:`, in a new `configuration` package.

**One table of examples for each setting** in
[`reject-invalid-settings.feature`](fixtures/reject-invalid-settings.feature),
each with its own `@wip` tag, so that a step enables its own examples only.

## Decisions

Relies on:

- [ADR-0006](../../knowledge/decisions/0006-test-levels-and-acceptance-harness.md):
  test levels, Godog on Kind.
- [ADR-0007](../../knowledge/decisions/0007-write-resources-with-server-side-apply.md):
  server-side apply, which removes the fields Kogg stops sending.
- [ADR-0008](../../knowledge/decisions/0008-validate-with-the-crd-schema.md):
  validation by the CRD schema only.
- [ADR-0018](../../knowledge/decisions/0018-shape-of-the-api.md), proposed:
  the shape of the settings. To accept when the feature is closed.

None is extracted from this plan.
