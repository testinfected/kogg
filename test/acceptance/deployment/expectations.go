//go:build acceptance

package deployment

import (
	"strconv"

	"github.com/cucumber/godog"
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"

	"github.com/testinfected/kogg/test/acceptance/harness"
)

// deployments are the columns of a table of Deployments.
var deployments = harness.Projection[apps.Deployment]{
	"name":     func(d apps.Deployment) string { return d.Name },
	"image":    func(d apps.Deployment) string { return container(d).Image },
	"replicas": replicas,
	"owner":    func(d apps.Deployment) string { return harness.Owner(&d) },
}

// environment are the columns of a table of the environment of a container.
var environment = harness.Projection[core.EnvVar]{
	"name":  func(e core.EnvVar) string { return e.Name },
	"value": func(e core.EnvVar) string { return e.Value },
}

// ports are the columns of a table of the ports of a container.
var ports = harness.Projection[core.ContainerPort]{
	"name":           func(p core.ContainerPort) string { return p.Name },
	"container port": func(p core.ContainerPort) string { return strconv.Itoa(int(p.ContainerPort)) },
	"protocol":       func(p core.ContainerPort) string { return string(p.Protocol) },
}

func newDeploymentExpectations(table *godog.Table) (harness.Expectations[apps.Deployment], error) {
	return harness.NewExpectations("Deployments", table, deployments)
}

func newEnvironmentExpectations(table *godog.Table) (harness.Expectations[core.EnvVar], error) {
	return harness.NewExpectations("environment variables", table, environment)
}

func newPortExpectations(table *godog.Table) (harness.Expectations[core.ContainerPort], error) {
	return harness.NewExpectations("ports", table, ports)
}

// container returns the container of a Deployment, which has one, or an
// empty one.
func container(d apps.Deployment) core.Container {
	if len(d.Spec.Template.Spec.Containers) == 0 {
		return core.Container{}
	}
	return d.Spec.Template.Spec.Containers[0]
}

func replicas(d apps.Deployment) string {
	if d.Spec.Replicas == nil {
		return ""
	}
	return strconv.Itoa(int(*d.Spec.Replicas))
}

// checkOf returns the check a probe makes, by its name in an Application.
func checkOf(probe *core.Probe) string {
	switch {
	case probe.HTTPGet != nil:
		return "http"
	case probe.TCPSocket != nil:
		return "tcp"
	case probe.Exec != nil:
		return "command"
	default:
		return ""
	}
}

// allowances returns the requests and the limits of a container, as a table
// with row headers reads them: by "requests" and "limits", then by resource
// name. What the container doesn't set is left out.
func allowances(container core.Container) map[string]map[string]string {
	allowances := make(map[string]map[string]string)
	requests := quantities(container.Resources.Requests)
	if len(requests) > 0 {
		allowances["requests"] = requests
	}
	limits := quantities(container.Resources.Limits)
	if len(limits) > 0 {
		allowances["limits"] = limits
	}
	return allowances
}

// quantities returns each quantity of resources as written, by resource name.
func quantities(resources core.ResourceList) map[string]string {
	quantities := make(map[string]string)
	for resource, qty := range resources {
		quantities[string(resource)] = qty.String()
	}
	return quantities
}
