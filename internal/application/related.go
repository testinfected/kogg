package application

import (
	"context"
	"fmt"

	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component"
)

// relatedTo returns the related objects of component c, of the kinds in
// needs only, read from the cache by the labels of the component. Its pod
// template gives them to its pods and its ReplicaSets.
func (r *Reconciler) relatedTo(ctx context.Context, app *v1alpha1.Application, c v1alpha1.Component, needs []component.Need) (component.Related, error) {
	var replicaSets apps.ReplicaSetList
	var pods core.PodList
	lists := map[component.Need]client.ObjectList{
		component.ReplicaSets: &replicaSets,
		component.Pods:        &pods,
	}
	for _, need := range needs {
		list, known := lists[need]
		if !known {
			return component.Related{}, fmt.Errorf("unknown need %q", need)
		}
		if err := r.List(ctx, list, client.InNamespace(app.Namespace), componentLabels(app, c)); err != nil {
			return component.Related{}, fmt.Errorf("failed to list its %s: %w", need, err)
		}
	}
	return component.Related{ReplicaSets: replicaSets.Items, Pods: pods.Items}, nil
}

// componentLabels selects the resources of component c of app by their
// labels.
func componentLabels(app *v1alpha1.Application, c v1alpha1.Component) client.MatchingLabels {
	return client.MatchingLabels{v1alpha1.ApplicationLabel: app.Name, v1alpha1.ComponentLabel: c.Name}
}
