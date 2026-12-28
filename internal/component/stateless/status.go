package stateless

import (
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/inspect"
)

// Status reports whether component c is ready, and if not, why, from the
// health of its Deployment as the API server stored it, with its pods. It
// shows the observations of its Deployment, and of its Service when it is
// exposed: service is nil otherwise.
func Status(c v1alpha1.Component, deployment *apps.Deployment, service *core.Service, pods ...core.Pod) v1alpha1.ComponentStatus {
	workload := inspect.Deployment(deployment, pods...)
	exposure := inspectService(service)
	return v1alpha1.ComponentStatus{
		Name:         c.Name,
		Ready:        workload.Ready,
		Message:      workload.Message,
		Observations: inspect.Merge(workload.Observations, exposure.Observations),
	}
}

// inspectService inspects the Service of a component, or returns an empty
// inspection, with no observations, when it isn't exposed and service is nil.
func inspectService(service *core.Service) inspect.Inspection {
	if service == nil {
		return inspect.Inspection{}
	}
	return inspect.Service(service)
}
