package stateless

import (
	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component"
	"github.com/testinfected/kogg/internal/inspect"
)

// Type is the built-in stateless type.
type Type struct{}

// Needs names the related objects the status of a stateless component is
// judged from: its ReplicaSets tell which of its pods are of its latest
// change, and those pods tell why it isn't ready.
func (Type) Needs() []component.Need {
	return []component.Need{component.ReplicaSets, component.Pods}
}

// Kinds returns an empty object of each kind a stateless component may be
// made of: its Deployment, and its Service when it is exposed.
func (Type) Kinds() []client.Object {
	return []client.Object{&apps.Deployment{}, &core.Service{}}
}

// Render renders component c of the Application named application in
// namespace.
func (Type) Render(application, namespace string, c v1alpha1.Component) component.Rendered {
	r := rendered{
		component: c,
		deployment: component.NewResource(
			&apps.Deployment{Name: c.Name, Namespace: namespace},
			Deployment(application, namespace, c)),
	}
	if Exposed(c) {
		r.service = new(component.NewResource(
			&core.Service{Name: c.Name, Namespace: namespace},
			Service(application, namespace, c)))
	}
	return r
}

// rendered is a stateless component as Render renders it.
type rendered struct {
	component  v1alpha1.Component
	deployment component.Resource
	service    *component.Resource // nil when the component isn't exposed
}

// Resources returns the resources of the component, in the order they are
// applied: its Deployment, then its Service when it is exposed.
func (r rendered) Resources() []component.Resource {
	resources := []component.Resource{r.deployment}
	if r.service != nil {
		resources = append(resources, *r.service)
	}
	return resources
}

// Report returns what the component tells about itself, from its resources as
// applied, and from its ReplicaSets and its pods.
func (r rendered) Report(related component.Related) (component.Report, error) {
	deployment, err := r.appliedDeployment()
	if err != nil {
		return component.Report{}, err
	}
	service, err := r.appliedService()
	if err != nil {
		return component.Report{}, err
	}
	pods := inspect.PodsOfLatestChange(deployment, related.ReplicaSets, related.Pods)
	return component.Report{
		Status:  Status(r.component, deployment, service, pods...),
		Rollout: inspect.RolloutOf(deployment),
	}, nil
}

// appliedDeployment returns the Deployment of the component as applied.
func (r rendered) appliedDeployment() (*apps.Deployment, error) {
	var deployment apps.Deployment
	if err := r.deployment.ReadAs(&deployment); err != nil {
		return nil, err
	}
	return &deployment, nil
}

// appliedService returns the Service of the component as applied, or nil
// when the component isn't exposed.
func (r rendered) appliedService() (*core.Service, error) {
	if r.service == nil {
		return nil, nil
	}
	var service core.Service
	if err := r.service.ReadAs(&service); err != nil {
		return nil, err
	}
	return &service, nil
}
