// Package service renders what the Services of the built-in types share. Each
// type renders its own Service, as whether it has an address depends on the
// type.
package service

import (
	"k8s.io/apimachinery/pkg/util/intstr"
	core "k8s.io/client-go/applyconfigurations/core/v1"

	"github.com/testinfected/kogg/api/v1alpha1"
)

// Ports returns the ports of the Service, each to the same port of the
// container, in their order.
func Ports(ports []v1alpha1.Port) []*core.ServicePortApplyConfiguration {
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
