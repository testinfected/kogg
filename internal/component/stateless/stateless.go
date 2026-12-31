// Package stateless renders the resources of a component of the built-in
// stateless type: a long-running container whose replicas are
// interchangeable.
package stateless

import (
	"k8s.io/apimachinery/pkg/util/intstr"
	apps "k8s.io/client-go/applyconfigurations/apps/v1"
	core "k8s.io/client-go/applyconfigurations/core/v1"
	meta "k8s.io/client-go/applyconfigurations/meta/v1"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component"
	"github.com/testinfected/kogg/internal/component/container"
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
			WithPorts(servicePorts(c.Properties.Ports)...))
}

// servicePorts returns the ports of the Service, each to the same port of
// the container, in their order.
func servicePorts(ports []v1alpha1.Port) []*core.ServicePortApplyConfiguration {
	result := make([]*core.ServicePortApplyConfiguration, 0, len(ports))
	for _, p := range ports {
		port := core.ServicePort().
			WithPort(p.Port).
			WithTargetPort(intstr.FromInt32(p.Port)).
			WithProtocol("TCP")
		if p.Name != "" {
			port.WithName(p.Name)
		}
		result = append(result, port)
	}
	return result
}
