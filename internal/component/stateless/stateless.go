// Package stateless renders the resources of a component of the built-in
// stateless type: a long-running container whose replicas are
// interchangeable.
package stateless

import (
	apps "k8s.io/client-go/applyconfigurations/apps/v1"
	core "k8s.io/client-go/applyconfigurations/core/v1"
	meta "k8s.io/client-go/applyconfigurations/meta/v1"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component"
	"github.com/testinfected/kogg/internal/component/container"
	"github.com/testinfected/kogg/internal/component/service"
)

// Deployment renders the Deployment of component c of the Application named
// application in namespace, as the apply configuration of the fields
// Kogg manages.
func Deployment(application, namespace string, c v1alpha1.Component) *apps.DeploymentApplyConfiguration {
	labels := component.Labels(application, c.Name)
	spec := apps.DeploymentSpec().
		WithSelector(meta.LabelSelector().WithMatchLabels(component.Selector(application, c.Name))).
		WithTemplate(core.PodTemplateSpec().
			WithLabels(labels).
			WithSpec(core.PodSpec().WithContainers(container.Of(c))))
	if c.Properties.Replicas != nil {
		spec.WithReplicas(*c.Properties.Replicas)
	}
	return apps.Deployment(c.Name, namespace).
		WithLabels(labels).
		WithSpec(spec)
}

// Exposed tells whether component c is reachable inside the cluster, through
// a Service: it is when it has ports.
func Exposed(c v1alpha1.Component) bool {
	return len(c.Properties.Ports) > 0
}

// Service renders the Service of component c of the Application named
// application in namespace, which makes the component reachable by its name.
// Only an Exposed component has one.
func Service(application, namespace string, c v1alpha1.Component) *core.ServiceApplyConfiguration {
	return core.Service(c.Name, namespace).
		WithLabels(component.Labels(application, c.Name)).
		WithSpec(core.ServiceSpec().
			WithType("ClusterIP").
			WithSelector(component.Selector(application, c.Name)).
			WithPorts(service.Ports(c.Properties.Ports)...))
}
