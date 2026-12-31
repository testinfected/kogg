// Package container renders the container of a component from its properties.
// The built-in types share it: each puts the container in the pods of the
// resource it renders.
package container

import (
	core "k8s.io/client-go/applyconfigurations/core/v1"

	"github.com/testinfected/kogg/api/v1alpha1"
)

// Of renders the container of component c, named after it.
func Of(c v1alpha1.Component) *core.ContainerApplyConfiguration {
	return core.Container().
		WithName(c.Name).
		WithImage(c.Properties.Image).
		WithCommand(c.Properties.Command...).
		WithArgs(c.Properties.Args...).
		WithReadinessProbe(readinessProbe(c.Properties.Probes)).
		WithLivenessProbe(livenessProbe(c.Properties.Probes)).
		WithResources(resourceRequirements(c.Properties.Resources)).
		WithPorts(ports(c.Properties.Ports)...).
		WithEnv(env(c.Properties.Env)...)
}

// ports returns the ports of the container, in their order.
func ports(ports []v1alpha1.Port) []*core.ContainerPortApplyConfiguration {
	result := make([]*core.ContainerPortApplyConfiguration, 0, len(ports))
	for _, p := range ports {
		port := core.ContainerPort().WithContainerPort(p.Port).WithProtocol("TCP")
		if p.Name != "" {
			port.WithName(p.Name)
		}
		result = append(result, port)
	}
	return result
}
