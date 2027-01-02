package application

import (
	"context"
	"errors"
	"fmt"
	"slices"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component"
	"github.com/testinfected/kogg/internal/component/builtin"
)

// removeLeftovers removes the resources that app controls and none of its
// components renders any more, of each kind Kogg creates (ADR-0017), and
// returns each removal. One that fails doesn't stop the others. It removes
// nothing when app is outdated: a component may be back since, and the newer
// Application is reconciled in its turn. The error is a failure to look for
// leftovers, or to tell whether app is outdated.
func (r *Reconciler) removeLeftovers(ctx context.Context, app *v1alpha1.Application) ([]removal, error) {
	leftovers, err := r.leftoversOf(ctx, app)
	if len(leftovers) == 0 {
		return nil, err
	}
	outdated, outdatedErr := r.isOutdated(ctx, app)
	if outdatedErr != nil {
		return nil, errors.Join(err, outdatedErr)
	}
	if outdated {
		ctrl.LoggerFrom(ctx).V(1).Info("Left the leftovers of an outdated Application to the next reconcile")
		return nil, err
	}
	var removals []removal
	for _, leftover := range leftovers {
		removals = append(removals, r.remove(ctx, leftover))
	}
	return removals, err
}

// isOutdated tells whether app changed since it was read, was replaced by
// another of its name, or is gone. It asks the API server, as app comes from
// the cache, which may be late. Only a change to the spec counts: that is
// what the generation follows.
func (r *Reconciler) isOutdated(ctx context.Context, app *v1alpha1.Application) (bool, error) {
	var current v1alpha1.Application
	err := r.APIReader.Get(ctx, client.ObjectKeyFromObject(app), &current)
	if apierrors.IsNotFound(err) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to read the Application again before removing leftovers: %w", err)
	}
	return current.UID != app.UID || current.Generation != app.Generation, nil
}

// leftoversOf returns the leftovers of app, of each kind a component may be
// made of: those of its own components don't tell what one it lost was made
// of. The failure to look among one kind doesn't hide those of the others.
func (r *Reconciler) leftoversOf(ctx context.Context, app *v1alpha1.Application) ([]client.Object, error) {
	var leftovers []client.Object
	var errs []error
	for _, kind := range builtin.Kinds() {
		found, err := r.leftoversAmong(ctx, app, kind)
		leftovers = append(leftovers, found...)
		errs = append(errs, err)
	}
	return leftovers, errors.Join(errs...)
}

// leftoversAmong returns the leftovers of app of the same kind as kind.
func (r *Reconciler) leftoversAmong(ctx context.Context, app *v1alpha1.Application, kind client.Object) ([]client.Object, error) {
	list, err := r.listOf(kind)
	if err != nil {
		return nil, err
	}
	if err := r.List(ctx, list, client.InNamespace(app.Namespace)); err != nil {
		return nil, fmt.Errorf("failed to look for leftovers of kind %s: %w", kindOf(kind), err)
	}
	var leftovers []client.Object
	err = apimeta.EachListItem(list, func(item runtime.Object) error {
		if resource, ok := item.(client.Object); ok && isLeftover(app, resource) {
			leftovers = append(leftovers, resource)
		}
		return nil
	})
	return leftovers, err
}

// listOf returns an empty list of objects of the same kind as kind, such as a
// DeploymentList for a Deployment.
func (r *Reconciler) listOf(kind client.Object) (client.ObjectList, error) {
	gvk, err := r.GroupVersionKindFor(kind)
	if err != nil {
		return nil, fmt.Errorf("failed to list a kind Kogg doesn't know: %w", err)
	}
	list, err := r.Scheme().New(gvk.GroupVersion().WithKind(gvk.Kind + "List"))
	if err != nil {
		return nil, fmt.Errorf("failed to list a kind Kogg doesn't know: %w", err)
	}
	return list.(client.ObjectList), nil
}

// isLeftover tells whether app controls resource, none of its components
// renders it, and it is not being deleted already. Only the owner reference
// tells what app controls: anyone can edit a label (ADR-0015).
func isLeftover(app *v1alpha1.Application, resource client.Object) bool {
	return controlledBy(resource, app) &&
		!renderedBy(resource, app) &&
		!beingDeleted(resource)
}

// renderedBy tells whether a component of app renders resource.
func renderedBy(resource client.Object, app *v1alpha1.Application) bool {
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
		if component.SameKind(rendered.Object(), resource) && component.SameName(rendered.Object(), resource) {
			return true
		}
	}
	return false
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
