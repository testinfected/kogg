package application

import (
	"context"
	"slices"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/testinfected/kogg/api/v1alpha1"
)

// applicationsNeeding returns the Applications that have a component of the
// name of resource, in its namespace. Whoever controls the resource, it is
// in the way of the others, which can deploy their component once it is
// gone.
func (r *Reconciler) applicationsNeeding(ctx context.Context, resource client.Object) []reconcile.Request {
	// Read from the cache. A field index would save going through them, but
	// needs the API server before the manager starts
	var apps v1alpha1.ApplicationList
	if err := r.List(ctx, &apps, client.InNamespace(resource.GetNamespace())); err != nil {
		ctrl.LoggerFrom(ctx).Error(err, "Failed to find the Applications that need a resource", "name", resource.GetName())
		return nil
	}
	var requests []reconcile.Request
	for _, app := range apps.Items {
		if hasComponent(app, resource.GetName()) {
			requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(&app)})
		}
	}
	return requests
}

// applicationOf returns the Application of the pod, named by its labels, in
// its namespace, so that a change to the pod, such as the state of its
// containers, reports in the status of its component.
func applicationOf(_ context.Context, pod client.Object) []reconcile.Request {
	name, labelled := pod.GetLabels()[v1alpha1.ApplicationLabel]
	if !labelled {
		return nil
	}
	return []reconcile.Request{{Name: name, Namespace: pod.GetNamespace()}}
}

// hasComponent tells whether app has a component of that name.
func hasComponent(app v1alpha1.Application, name string) bool {
	return slices.ContainsFunc(app.Spec.Components, func(c v1alpha1.Component) bool { return c.Name == name })
}
