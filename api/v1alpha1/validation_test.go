package v1alpha1_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	"github.com/testinfected/kogg/api/v1alpha1"
	. "github.com/testinfected/kogg/internal/apitest"
	. "github.com/testinfected/kogg/internal/mint"
	"github.com/testinfected/kogg/internal/scheme"
	"github.com/testinfected/kogg/internal/testenv"
)

// k8s is a client of the envtest API server, which has the generated CRD.
var k8s client.Client

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	cfg, stop, err := testenv.Start()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer stop()
	scheme, err := scheme.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if k8s, err = client.New(cfg, client.Options{Scheme: scheme}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return m.Run()
}

// application returns an Application named name with the components, given
// as YAML, as a client sends it.
func application(t *testing.T, name, components string) *unstructured.Unstructured {
	t.Helper()
	doc := fmt.Sprintf(`
apiVersion: kogg.io/v1alpha1
kind: Application
metadata:
  name: %s
  namespace: default
spec:
  components: %s
`, name, components)
	var app unstructured.Unstructured
	NewWithT(t).Expect(yaml.Unmarshal([]byte(doc), &app.Object)).To(Succeed())
	return &app
}

// create creates a resource with strict field validation, as kubectl
// does.
func create(t *testing.T, resource *unstructured.Unstructured, opts ...client.CreateOption) error {
	return k8s.Create(t.Context(), resource, append(opts, client.FieldValidation("Strict"))...)
}

func TestValidApplicationIsAccepted(t *testing.T) {
	g := NewWithT(t)

	app := application(t, "valid", `[{name: web, type: stateless, properties: {image: nginx:1.27, replicas: 2, ports: [{port: 80, name: http}, {port: 443, name: https}], env: [{name: A, value: b}]}}]`)

	g.Expect(create(t, app)).To(Succeed())
}

func TestStatefulComponentIsAccepted(t *testing.T) {
	g := NewWithT(t)

	app := application(t, "stateful", `[{name: db, type: stateful, properties: {image: nginx:1.27}}]`)

	g.Expect(create(t, app, client.DryRunAll)).To(Succeed())
}

func TestStatefulComponentWithVolumesIsAccepted(t *testing.T) {
	g := NewWithT(t)

	app := application(t, "volumes", `[{name: db, type: stateful, properties: {image: nginx:1.27, volumes: [{name: data, path: /data, size: 64Mi}, {name: logs, path: /logs, size: 32Mi, storageClass: standard}]}}]`)

	g.Expect(create(t, app, client.DryRunAll)).To(Succeed())
}

func TestValidVariablesAreAccepted(t *testing.T) {
	cases := []struct {
		variable string
		name     string
		env      string
	}{
		{"empty value", "empty-value", `{name: A, value: ""}`},
		{"value from a Secret", "from-secret", `{name: A, from: {secret: credentials, key: tls.key}}`},
		{"value from a ConfigMap", "from-config-map", `{name: A, from: {configMap: settings, key: LOG_level-1}}`},
		{"key of 253 characters", "longest-key", `{name: A, from: {secret: s, key: ` + strings.Repeat("k", 253) + `}}`},
	}
	for _, c := range cases {
		t.Run(c.variable, func(t *testing.T) {
			g := NewWithT(t)

			app := application(t, c.name, `[{name: web, type: stateless, properties: {image: nginx:1.27, env: [`+c.env+`]}}]`)

			g.Expect(create(t, app)).To(Succeed())
		})
	}
}

func TestValidProbesAreAccepted(t *testing.T) {
	cases := []struct {
		probe     string
		name      string
		readiness string
	}{
		{"request", "http-probe", `{http: {path: /, port: 80}}`},
		{"request with a query", "http-probe-with-query", `{http: {path: "/ready?full=1", port: 80}}`},
		{"request to the lowest port", "http-probe-lowest-port", `{http: {path: /, port: 1}}`},
		{"request to the highest port", "http-probe-highest-port", `{http: {path: /, port: 65535}}`},
		{"connection to the lowest port", "tcp-probe-lowest-port", `{tcp: {port: 1}}`},
		{"connection to the highest port", "tcp-probe-highest-port", `{tcp: {port: 65535}}`},
		{"command", "command-probe", `{command: [ls]}`},
		{"no initial delay", "no-initial-delay", `{tcp: {port: 80}, initialDelay: 0s}`},
		{"shortest period and timeout", "shortest-period-and-timeout", `{tcp: {port: 80}, period: 1s, timeout: 1s}`},
		{"single failure", "single-failure", `{tcp: {port: 80}, failures: 1}`},
		{"period of 24 hours", "period-of-24-hours", `{tcp: {port: 80}, period: 24h}`},
	}
	for _, c := range cases {
		t.Run(c.probe, func(t *testing.T) {
			g := NewWithT(t)

			app := application(t, c.name, `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: `+c.readiness+`}}}]`)

			g.Expect(create(t, app)).To(Succeed())
		})
	}
}

func TestValidResourcesAreAccepted(t *testing.T) {
	cases := []struct {
		resources string
		name      string
		setting   string
	}{
		{"quantity written as a number", "quantity-as-number", `{cpu: {request: 2}}`},
		{"quantity written as a string", "quantity-as-string", `{cpu: {request: "2"}}`},
		{"zero", "zero-quantity", `{memory: {request: 0}}`},
		{"request equal to its limit", "request-equal-to-limit", `{cpu: {request: 500m, limit: 500m}}`},
		{"request below its limit, in other units", "request-below-limit-in-other-units", `{memory: {request: 512Mi, limit: 1Gi}}`},
		{"request below its limit, written as numbers", "request-below-limit-as-numbers", `{cpu: {request: 1, limit: 2}}`},
	}
	for _, c := range cases {
		t.Run(c.resources, func(t *testing.T) {
			g := NewWithT(t)

			app := application(t, c.name, `[{name: web, type: stateless, properties: {image: nginx:1.27, resources: `+c.setting+`}}]`)

			g.Expect(create(t, app)).To(Succeed())
		})
	}
}

func TestEmptyValueOfAVariableIsAcceptedFromGo(t *testing.T) {
	g := NewWithT(t)

	web := AComponent.ThatHas(Env, []v1alpha1.EnvVar{{Name: "A", Value: new("")}})
	app := Mint(AnApplication.ThatHas(AppName, "empty-value-from-go").AndHas(Namespace, "default").
		AndHas(Components, AListOf(web)))

	g.Expect(k8s.Create(t.Context(), app)).To(Succeed())
}

func TestInvalidApplicationsAreRejected(t *testing.T) {
	cases := []struct {
		mistake    string
		name       string
		components string
		message    string
	}{
		{"unknown type", "unknown-type", `[{name: web, type: webserver, properties: {image: nginx:1.27}}]`, "spec.components[0].type: Unsupported value"},
		{"missing image", "missing-image", `[{name: web, type: stateless, properties: {replicas: 2}}]`, "spec.components[0].properties.image: Required value"},
		{"empty image", "empty-image", `[{name: web, type: stateless, properties: {image: ""}}]`, "spec.components[0].properties.image in body should be at least 1 chars long"},
		{"negative replicas", "negative-replicas", `[{name: web, type: stateless, properties: {image: nginx:1.27, replicas: -1}}]`, "spec.components[0].properties.replicas in body should be greater than or equal to 0"},
		{"port out of range", "port-out-of-range", `[{name: web, type: stateless, properties: {image: nginx:1.27, ports: [{port: 0}]}}]`, "spec.components[0].properties.ports[0].port in body should be greater than or equal to 1"},
		{"port above 65535", "port-above-range", `[{name: web, type: stateless, properties: {image: nginx:1.27, ports: [{port: 65536}]}}]`, "spec.components[0].properties.ports[0].port in body should be less than or equal to 65535"},
		{"unknown property", "unknown-property", `[{name: web, type: stateless, properties: {image: nginx:1.27, replica: 2}}]`, `unknown field "spec.components[0].properties.replica"`},
		{"invalid name", "invalid-name", `[{name: Web, type: stateless, properties: {image: nginx:1.27}}]`, "spec.components[0].name in body should match"},
		{"unnamed ports", "unnamed-ports", `[{name: web, type: stateless, properties: {image: nginx:1.27, ports: [{port: 80}, {port: 443}]}}]`, "spec.components[0].properties.ports: Invalid value: ports must all be named when there are several"},
		{"invalid port name", "invalid-port-name", `[{name: web, type: stateless, properties: {image: nginx:1.27, ports: [{port: 80, name: HTTP}]}}]`, "spec.components[0].properties.ports[0].name in body should match"},
		{"variable with a value and a source", "value-and-source", `[{name: web, type: stateless, properties: {image: nginx:1.27, env: [{name: A, value: b, from: {secret: s, key: k}}]}}]`, "spec.components[0].properties.env[0]: Invalid value: a variable takes either a value or from"},
		{"variable with neither a value nor a source", "no-value-nor-source", `[{name: web, type: stateless, properties: {image: nginx:1.27, env: [{name: A}]}}]`, "spec.components[0].properties.env[0]: Invalid value: a variable takes either a value or from"},
		{"source with a Secret and a ConfigMap", "secret-and-config-map", `[{name: web, type: stateless, properties: {image: nginx:1.27, env: [{name: A, from: {secret: s, configMap: c, key: k}}]}}]`, "spec.components[0].properties.env[0].from: Invalid value: from takes either a secret or a configMap"},
		{"source with neither a Secret nor a ConfigMap", "no-secret-nor-config-map", `[{name: web, type: stateless, properties: {image: nginx:1.27, env: [{name: A, from: {key: k}}]}}]`, "spec.components[0].properties.env[0].from: Invalid value: from takes either a secret or a configMap"},
		{"empty name of a Secret", "empty-secret-name", `[{name: web, type: stateless, properties: {image: nginx:1.27, env: [{name: A, from: {secret: "", key: k}}]}}]`, "spec.components[0].properties.env[0].from.secret in body should be at least 1 chars long"},
		{"empty name of a ConfigMap", "empty-config-map-name", `[{name: web, type: stateless, properties: {image: nginx:1.27, env: [{name: A, from: {configMap: "", key: k}}]}}]`, "spec.components[0].properties.env[0].from.configMap in body should be at least 1 chars long"},
		{"empty key", "empty-key", `[{name: web, type: stateless, properties: {image: nginx:1.27, env: [{name: A, from: {secret: s, key: ""}}]}}]`, "spec.components[0].properties.env[0].from.key in body should match"},
		{"key with a character Kubernetes refuses", "invalid-key", `[{name: web, type: stateless, properties: {image: nginx:1.27, env: [{name: A, from: {secret: s, key: tls/key}}]}}]`, "spec.components[0].properties.env[0].from.key in body should match"},
		{"key above 253 characters", "key-too-long", `[{name: web, type: stateless, properties: {image: nginx:1.27, env: [{name: A, from: {secret: s, key: ` + strings.Repeat("k", 254) + `}}]}}]`, "spec.components[0].properties.env[0].from.key: Too long: may not be more than 253 bytes"},
		{"probe without a check", "probe-without-check", `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: {}}}}]`, "spec.components[0].properties.probes.readiness: Invalid value: a probe makes exactly one check: http, tcp or command"},
		{"probe with two checks", "probe-with-two-checks", `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: {tcp: {port: 80}, command: [ls]}}}}]`, "spec.components[0].properties.probes.readiness: Invalid value: a probe makes exactly one check: http, tcp or command"},
		{"probe with every check", "probe-with-every-check", `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: {http: {path: /, port: 80}, tcp: {port: 80}, command: [ls]}}}}]`, "spec.components[0].properties.probes.readiness: Invalid value: a probe makes exactly one check: http, tcp or command"},
		{"probe with an empty command", "empty-probe-command", `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: {command: []}}}}]`, "spec.components[0].properties.probes.readiness.command in body should have at least 1 items"},
		{"path of a probe without a leading slash", "relative-probe-path", `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: {http: {path: healthz, port: 80}}}}}]`, "spec.components[0].properties.probes.readiness.http.path in body should match"},
		{"http port of a probe out of range", "http-probe-port-out-of-range", `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: {http: {path: /, port: 0}}}}}]`, "spec.components[0].properties.probes.readiness.http.port in body should be greater than or equal to 1"},
		{"http port of a probe above 65535", "http-probe-port-above-range", `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: {http: {path: /, port: 65536}}}}}]`, "spec.components[0].properties.probes.readiness.http.port in body should be less than or equal to 65535"},
		{"tcp port of a probe out of range", "tcp-probe-port-out-of-range", `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: {tcp: {port: 0}}}}}]`, "spec.components[0].properties.probes.readiness.tcp.port in body should be greater than or equal to 1"},
		{"tcp port of a probe above 65535", "tcp-probe-port-above-range", `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: {tcp: {port: 65536}}}}}]`, "spec.components[0].properties.probes.readiness.tcp.port in body should be less than or equal to 65535"},
		{"period of zero", "period-of-zero", `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: {tcp: {port: 80}, period: 0s}}}}]`, `spec.components[0].properties.probes.readiness.period: Invalid value: "0s": a period is in whole seconds, at least 1s`},
		{"period under a second", "period-under-a-second", `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: {tcp: {port: 80}, period: 500ms}}}}]`, `spec.components[0].properties.probes.readiness.period: Invalid value: "500ms": a period is in whole seconds, at least 1s`},
		{"period with part of a second", "period-with-part-of-a-second", `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: {tcp: {port: 80}, period: 1500ms}}}}]`, `spec.components[0].properties.probes.readiness.period: Invalid value: "1500ms": a duration is in whole seconds`},
		{"period above 24 hours", "period-above-24-hours", `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: {tcp: {port: 80}, period: 25h}}}}]`, `spec.components[0].properties.probes.readiness.period: Invalid value: "25h": a duration is at most 24h`},
		{"period without a unit", "period-without-a-unit", `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: {tcp: {port: 80}, period: 20}}}}]`, "spec.components[0].properties.probes.readiness.period in body must be of type string"},
		{"timeout of zero", "timeout-of-zero", `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: {tcp: {port: 80}, timeout: 0s}}}}]`, `spec.components[0].properties.probes.readiness.timeout: Invalid value: "0s": a timeout is in whole seconds, at least 1s`},
		{"timeout under a second", "timeout-under-a-second", `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: {tcp: {port: 80}, timeout: 500ms}}}}]`, `spec.components[0].properties.probes.readiness.timeout: Invalid value: "500ms": a timeout is in whole seconds, at least 1s`},
		{"no failures", "no-failures", `[{name: web, type: stateless, properties: {image: nginx:1.27, probes: {readiness: {tcp: {port: 80}, failures: 0}}}}]`, "spec.components[0].properties.probes.readiness.failures in body should be greater than or equal to 1"},
		{"unreadable quantity", "unreadable-quantity", `[{name: web, type: stateless, properties: {image: nginx:1.27, resources: {memory: {limit: lots}}}}]`, "spec.components[0].properties.resources.memory.limit in body should match"},
		{"negative quantity written as a number", "negative-quantity-as-number", `[{name: web, type: stateless, properties: {image: nginx:1.27, resources: {cpu: {request: -1}}}}]`, "spec.components[0].properties.resources.cpu.request: Invalid value: -1: a quantity must not be negative"},
		{"negative quantity written as a string", "negative-quantity-as-string", `[{name: web, type: stateless, properties: {image: nginx:1.27, resources: {memory: {limit: "-64Mi"}}}}]`, `spec.components[0].properties.resources.memory.limit: Invalid value: "-64Mi": a quantity must not be negative`},
		{"request above its limit", "request-above-limit", `[{name: web, type: stateless, properties: {image: nginx:1.27, resources: {cpu: {request: "2", limit: "1"}}}}]`, "spec.components[0].properties.resources.cpu: Invalid value: the request must not be above the limit"},
		{"request above its limit, written as numbers", "request-above-limit-as-numbers", `[{name: web, type: stateless, properties: {image: nginx:1.27, resources: {memory: {request: 2, limit: 1}}}}]`, "spec.components[0].properties.resources.memory: Invalid value: the request must not be above the limit"},
		{"no components", "no-components", `[]`, "spec.components in body should have at least 1 items"},
		{"duplicate component names", "duplicate-names", `[{name: web, type: stateless, properties: {image: nginx:1.27}}, {name: web, type: stateless, properties: {image: nginx:1.28}}]`, `spec.components[1]: Duplicate value: {"name":"web"}`},
		{"name longer than a label value", "a-name-that-is-much-longer-than-sixty-three-characters-the-label-limit", `[{name: web, type: stateless, properties: {image: nginx:1.27}}]`, "the name of an Application must be at most 63 characters"},
	}
	for _, c := range cases {
		t.Run(c.mistake, func(t *testing.T) {
			g := NewWithT(t)

			err := create(t, application(t, c.name, c.components))

			g.Expect(err).To(MatchError(ContainSubstring(c.message)))
		})
	}
}
