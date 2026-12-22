package application

import (
	"context"
	"errors"
	"fmt"

	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/api/v1alpha1"
)

// removeLeftovers removes the resources that app controls and none of its
// components needs any more, of each kind Kogg creates (ADR-0017). One that
// can't be removed doesn't stop the others.
func (r *Reconciler) removeLeftovers(ctx context.Context, app *v1alpha1.Application) error {
	return errors.Join(
		r.removeLeftoversAmong(ctx, app, &apps.DeploymentList{}),
		r.removeLeftoversAmong(ctx, app, &core.ServiceList{}),
	)
}

// removeLeftoversAmong removes the leftovers of app of the kind that list
// holds.
func (r *Reconciler) removeLeftoversAmong(ctx context.Context, app *v1alpha1.Application, list client.ObjectList) error {
	if err := r.List(ctx, list, client.InNamespace(app.Namespace)); err != nil {
		return fmt.Errorf("failed to look for leftovers in a %T: %w", list, err)
	}
	var errs []error
	err := apimeta.EachListItem(list, func(item runtime.Object) error {
		if resource, ok := item.(client.Object); ok && isLeftover(app, resource) {
			errs = append(errs, r.remove(ctx, resource))
		}
		return nil
	})
	return errors.Join(append(errs, err)...)
}

// isLeftover tells whether app controls resource and none of its components
// needs it. Only the owner reference tells what app controls: anyone can
// edit a label (ADR-0015).
func isLeftover(app *v1alpha1.Application, resource client.Object) bool {
	return controlledBy(resource, app) && !hasComponent(*app, resource.GetName())
}

// remove deletes resource as it was read, so one that was replaced or
// handed over since is left alone. One that is already gone is no error.
func (r *Reconciler) remove(ctx context.Context, resource client.Object) error {
	kind := kindOf(resource)
	asRead := client.Preconditions{UID: new(resource.GetUID()), ResourceVersion: new(resource.GetResourceVersion())}
	err := r.Delete(ctx, resource, asRead, client.PropagationPolicy(meta.DeletePropagationBackground))
	if client.IgnoreNotFound(err) != nil {
		return fmt.Errorf("failed to remove %s %q: %w", kind, resource.GetName(), err)
	}
	if err == nil {
		ctrl.LoggerFrom(ctx).Info("Removed "+kind, kind, klog.KObj(resource))
	}
	return nil
}
