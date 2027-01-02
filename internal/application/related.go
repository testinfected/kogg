package application

import (
	"context"
	"fmt"

	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component"
	"github.com/testinfected/kogg/internal/inspect"
)

// judgedFrom returns an empty object of each kind that resources, those of a
// component, are judged from.
func judgedFrom(resources []component.Resource) []client.Object {
	var kinds []client.Object
	for _, resource := range resources {
		kinds = append(kinds, inspect.JudgedFrom(resource.Object())...)
	}
	return kinds
}

// relatedTo returns the related objects of component c, of these kinds only,
// read from the cache by the labels of the component. Its pod template gives
// them to its pods and its ReplicaSets.
func (r *Reconciler) relatedTo(ctx context.Context, app *v1alpha1.Application, c v1alpha1.Component, kinds []client.Object) (component.Related, error) {
	var replicaSets apps.ReplicaSetList
	var pods core.PodList
	lists := map[string]client.ObjectList{
		"ReplicaSet": &replicaSets,
		"Pod":        &pods,
	}
	for _, kind := range kinds {
		list, known := lists[kindOf(kind)]
		if !known {
			return component.Related{}, fmt.Errorf("it is judged from a %s, a kind Kogg doesn't read", kindOf(kind))
		}
		if err := r.List(ctx, list, client.InNamespace(app.Namespace), componentLabels(app, c)); err != nil {
			return component.Related{}, fmt.Errorf("failed to list its objects of kind %s: %w", kindOf(kind), err)
		}
	}
	return component.Related{ReplicaSets: replicaSets.Items, Pods: pods.Items}, nil
}

// componentLabels selects the resources of component c of app by their
// labels.
func componentLabels(app *v1alpha1.Application, c v1alpha1.Component) client.MatchingLabels {
	return client.MatchingLabels{v1alpha1.ApplicationLabel: app.Name, v1alpha1.ComponentLabel: c.Name}
}
