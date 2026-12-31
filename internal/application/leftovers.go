package application

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"

	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component/builtin"
)

// removeLeftovers removes the resources that app controls and none of its
// components needs any more, of each kind Kogg creates (ADR-0017), and
// returns each removal. One that fails doesn't stop the others. The error is
// a failure to look for leftovers.
func (r *Reconciler) removeLeftovers(ctx context.Context, app *v1alpha1.Application) ([]removal, error) {
	deployments, deploymentsErr := r.removeLeftoversAmong(ctx, app, &apps.DeploymentList{})
	services, servicesErr := r.removeLeftoversAmong(ctx, app, &core.ServiceList{})
	return append(deployments, services...), errors.Join(deploymentsErr, servicesErr)
}

// removeLeftoversAmong removes the leftovers of app of the kind that list
// holds, and returns each removal.
func (r *Reconciler) removeLeftoversAmong(ctx context.Context, app *v1alpha1.Application, list client.ObjectList) ([]removal, error) {
	if err := r.List(ctx, list, client.InNamespace(app.Namespace)); err != nil {
		return nil, fmt.Errorf("failed to look for leftovers in a %T: %w", list, err)
	}
	var removals []removal
	err := apimeta.EachListItem(list, func(item runtime.Object) error {
		if resource, ok := item.(client.Object); ok && isLeftover(app, resource) {
			removals = append(removals, r.remove(ctx, resource))
		}
		return nil
	})
	return removals, err
}

// isLeftover tells whether app controls resource, none of its components
// needs it, and it is not being deleted already. Only the owner reference
// tells what app controls: anyone can edit a label (ADR-0015).
func isLeftover(app *v1alpha1.Application, resource client.Object) bool {
	return controlledBy(resource, app) &&
		!neededBy(resource, app) &&
		!beingDeleted(resource)
}

// neededBy tells whether a component of app needs resource.
func neededBy(resource client.Object, app *v1alpha1.Application) bool {
	return slices.ContainsFunc(app.Spec.Components, func(c v1alpha1.Component) bool { return renders(app, c, resource) })
}

// renders tells whether the type of component c of app renders resource, one
// of its kind and its name. A type Kogg doesn't know may render any resource:
// when Kogg can't tell, it keeps the resource.
func renders(app *v1alpha1.Application, c v1alpha1.Component, resource client.Object) bool {
	componentType, err := builtin.TypeOf(c)
	if err != nil {
		return true
	}
	for _, rendered := range componentType.Render(app.Name, app.Namespace, c).Resources() {
		if sameKindAndName(rendered.Object(), resource) {
			return true
		}
	}
	return false
}

// sameKindAndName tells whether a and b are of the same kind, and have the
// same name. Their Go types tell their kinds, as the type meta of a typed
// object read from the API server is empty.
func sameKindAndName(a, b client.Object) bool {
	return reflect.TypeOf(a) == reflect.TypeOf(b) && a.GetName() == b.GetName()
}

// remove deletes resource as it was read, so one that was replaced or
// handed over since is left alone. That is no failure: the newer resource is
// on its way to the cache, and its arrival reconciles the Application again.
// Neither is one that is already gone.
func (r *Reconciler) remove(ctx context.Context, resource client.Object) removal {
	kind := kindOf(resource)
	asRead := client.Preconditions{UID: new(resource.GetUID()), ResourceVersion: new(resource.GetResourceVersion())}
	err := r.Delete(ctx, resource, asRead, client.PropagationPolicy(meta.DeletePropagationBackground))
	if apierrors.IsConflict(err) {
		ctrl.LoggerFrom(ctx).V(1).Info("Left a "+kind+" that changed to the next reconcile", kind, klog.KObj(resource))
		return removal{resource: resource}
	}
	if err == nil {
		ctrl.LoggerFrom(ctx).Info("Removed "+kind, kind, klog.KObj(resource))
	}
	return removal{resource: resource, failure: client.IgnoreNotFound(err)}
}
