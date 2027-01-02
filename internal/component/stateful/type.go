package stateful

import (
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component"
	"github.com/testinfected/kogg/internal/inspect"
)

// Type is the built-in stateful type.
type Type struct{}

// Kinds returns an empty object of each kind a stateful component is made
// of: its Service and its StatefulSet.
func (Type) Kinds() []client.Object {
	return []client.Object{&core.Service{}, &apps.StatefulSet{}}
}

// Render renders component c of the Application named application in
// namespace.
func (Type) Render(application, namespace string, c v1alpha1.Component) component.Rendered {
	return rendered{
		component: c,
		service: component.NewResource(
			&core.Service{Name: c.Name, Namespace: namespace},
			Service(application, namespace, c)),
		statefulSet: component.NewResource(
			&apps.StatefulSet{Name: c.Name, Namespace: namespace},
			StatefulSet(application, namespace, c)),
	}
}

// rendered is a stateful component as Render renders it.
type rendered struct {
	component   v1alpha1.Component
	service     component.Resource
	statefulSet component.Resource
}

// Resources returns the resources of the component, in the order they are
// applied: its Service, then its StatefulSet, whose pods get their names
// under the Service.
func (r rendered) Resources() []component.Resource {
	return []component.Resource{r.service, r.statefulSet}
}

// Report returns what the component tells about itself, from its resources as
// applied.
func (r rendered) Report(component.Related) (component.Report, error) {
	statefulSet, err := r.appliedStatefulSet()
	if err != nil {
		return component.Report{}, err
	}
	service, err := r.appliedService()
	if err != nil {
		return component.Report{}, err
	}
	workload, exposure := inspect.StatefulSet(statefulSet), inspect.Service(service)
	return component.Report{
		Status: v1alpha1.ComponentStatus{
			Name:         r.component.Name,
			Ready:        workload.Ready,
			Message:      workload.Message,
			Observations: inspect.Merge(workload.Observations, exposure.Observations),
		},
		Rollout: inspect.RolloutOfStatefulSet(statefulSet),
	}, nil
}

// appliedStatefulSet returns the StatefulSet of the component as applied.
func (r rendered) appliedStatefulSet() (*apps.StatefulSet, error) {
	var statefulSet apps.StatefulSet
	if err := r.statefulSet.ReadAs(&statefulSet); err != nil {
		return nil, err
	}
	return &statefulSet, nil
}

// appliedService returns the Service of the component as applied.
func (r rendered) appliedService() (*core.Service, error) {
	var service core.Service
	if err := r.service.ReadAs(&service); err != nil {
		return nil, err
	}
	return &service, nil
}
