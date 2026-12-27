package stateless

import (
	kube "k8s.io/api/core/v1" //nolint:importas // the apply configurations of core are core here
	core "k8s.io/client-go/applyconfigurations/core/v1"

	"github.com/testinfected/kogg/api/v1alpha1"
)

// resourceRequirements returns the requests and the limits of the container,
// or nil when the component sets none.
func resourceRequirements(resources *v1alpha1.Resources) *core.ResourceRequirementsApplyConfiguration {
	if resources == nil {
		return nil
	}
	requests, limits := kube.ResourceList{}, kube.ResourceList{}
	allot(requests, limits, kube.ResourceCPU, resources.CPU)
	allot(requests, limits, kube.ResourceMemory, resources.Memory)
	if len(requests) == 0 && len(limits) == 0 {
		return nil
	}
	requirements := core.ResourceRequirements()
	if len(requests) > 0 {
		requirements.WithRequests(requests)
	}
	if len(limits) > 0 {
		requirements.WithLimits(limits)
	}
	return requirements
}

// allot adds the request and the limit of allowance a for resource name to
// requests and limits, when they are given.
func allot(requests, limits kube.ResourceList, name kube.ResourceName, a *v1alpha1.Allowance) {
	if a == nil {
		return
	}
	if a.Request != nil {
		requests[name] = a.Request.Quantity
	}
	if a.Limit != nil {
		limits[name] = a.Limit.Quantity
	}
}
