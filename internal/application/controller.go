// Package application reconciles Applications: it writes the resources of
// their components with server-side apply, owned by the Application
// (ADR-0007), and reports whether they are ready in its status (ADR-0016).
package application

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	meta "k8s.io/client-go/applyconfigurations/meta/v1"
	"k8s.io/client-go/tools/events"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component/stateless"
	"github.com/testinfected/kogg/internal/inspect"
)

// Reconciler reconciles Applications.
type Reconciler struct {
	client.Client
	// Recorder records the events of Applications.
	Recorder events.EventRecorder
}

// NewReconciler returns a reconciler that reads and writes through mgr, and
// records events as the application controller.
func NewReconciler(mgr ctrl.Manager) *Reconciler {
	return &Reconciler{
		Client:   mgr.GetClient(),
		Recorder: mgr.GetEventRecorder(v1alpha1.Group + "/application"),
	}
}

// +kubebuilder:rbac:groups=kogg.io,resources=applications,verbs=get;list;watch
// +kubebuilder:rbac:groups=kogg.io,resources=applications/status,verbs=get;patch
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;patch;delete
// +kubebuilder:rbac:groups="",resources=pods,verbs=get;list;watch
// +kubebuilder:rbac:groups=apps,resources=replicasets,verbs=get;list;watch
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create;patch

// Reconcile applies the resources of each component of the Application,
// removes those no component needs any more, and reports whether the
// components are ready in its status.
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var app v1alpha1.Application
	if err := r.Get(ctx, req.NamespacedName, &app); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	// The garbage collector deletes or orphans its resources: creating them
	// again would keep the Application from ever going (ADR-0017)
	if beingDeleted(&app) {
		ctrl.LoggerFrom(ctx).V(1).Info("Left alone an Application that is being deleted")
		return ctrl.Result{}, nil
	}
	found := r.reconcileComponents(ctx, &app)
	if namespaceTerminating(found.Err()) {
		ctrl.LoggerFrom(ctx).V(1).Info("Left alone an Application whose namespace is being deleted")
		return ctrl.Result{}, nil
	}
	// What a blocked change was to replace keeps running (ADR-0017)
	var err error
	if !found.Blocked() {
		found.removals, err = r.removeLeftovers(ctx, &app)
	}
	// The status says what failed, and the error, returned after it, is
	// retried with backoff
	return ctrl.Result{}, errors.Join(found.Err(), err, r.reportStatus(ctx, &app, found))
}

// namespaceTerminating tells whether err is the refusal to create a resource
// in a namespace being deleted. Its resources may go before their
// Application, which then can't create them again. That is no error: the
// Application goes too.
func namespaceTerminating(err error) bool {
	return apierrors.HasStatusCause(err, core.NamespaceTerminatingCause)
}

// reconcileComponents applies the resources of each component of app, and
// returns what each tells about itself, in their order. A component whose
// resources fail to apply doesn't stop the others: its failure is kept with
// it.
func (r *Reconciler) reconcileComponents(ctx context.Context, app *v1alpha1.Application) reconciliation {
	components := make([]component, 0, len(app.Spec.Components))
	for _, c := range app.Spec.Components {
		components = append(components, r.reconcileComponent(ctx, app, c))
	}
	return reconciliation{components: components}
}

// reportStatus writes the status of app, unless it is the one stored, so a
// status write doesn't start another one (ADR-0016). The optimistic lock
// fails the write if app, read from the cache, is stale. That is no error:
// the newer Application is on its way to the cache, and its arrival
// reconciles it again. Neither is an Application deleted since it was read:
// it has no status to write any more.
func (r *Reconciler) reportStatus(ctx context.Context, app *v1alpha1.Application, found reconciliation) error {
	stored := app.DeepCopy()
	app.Status = status(app, found)
	if equality.Semantic.DeepEqual(stored.Status, app.Status) {
		return nil
	}
	err := r.Status().Patch(ctx, app, client.MergeFromWithOptions(stored, client.MergeFromWithOptimisticLock{}))
	if apierrors.IsConflict(err) {
		ctrl.LoggerFrom(ctx).V(1).Info("Left the status of a stale Application to the next reconcile")
		return nil
	}
	if apierrors.IsNotFound(err) {
		ctrl.LoggerFrom(ctx).V(1).Info("Left the status of an Application that is gone")
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to write the status: %w", err)
	}
	ctrl.LoggerFrom(ctx).V(1).Info("Updated the status of Application")
	return nil
}

// reconcileComponent applies the resources of component c, and returns what
// it tells about itself: its status and its rollout, or what kept it from
// being deployed, a conflict or a failure.
func (r *Reconciler) reconcileComponent(ctx context.Context, app *v1alpha1.Application, c v1alpha1.Component) component {
	deployment := deploymentOf(app, c)
	service := serviceOf(app, c)
	conflicting, failed := r.applyResources(ctx, app, c, deployment, service)
	if conflicting != nil && !reported(app, c, conflicting) {
		r.recordConflict(ctx, app, conflicting)
	}
	if conflicting != nil || failed != nil {
		return notDeployed(c, conflicting, failed)
	}
	replicaSets, err := r.replicaSetsOf(ctx, app, c)
	if err != nil {
		return unreadable(c, &apps.ReplicaSet{}, err)
	}
	pods, err := r.podsOf(ctx, app, c)
	if err != nil {
		return unreadable(c, &core.Pod{}, err)
	}
	return reconciled(c, deployment, service, replicaSets, pods)
}

// replicaSetsOf returns the ReplicaSets of component c, read from the cache
// by the labels of the component, which they get from its pod template.
func (r *Reconciler) replicaSetsOf(ctx context.Context, app *v1alpha1.Application, c v1alpha1.Component) ([]apps.ReplicaSet, error) {
	var replicaSets apps.ReplicaSetList
	if err := r.List(ctx, &replicaSets, client.InNamespace(app.Namespace), componentLabels(app, c)); err != nil {
		return nil, fmt.Errorf("failed to list them: %w", err)
	}
	return replicaSets.Items, nil
}

// podsOf returns the pods of component c, read from the cache by the labels
// of the component.
func (r *Reconciler) podsOf(ctx context.Context, app *v1alpha1.Application, c v1alpha1.Component) ([]core.Pod, error) {
	var pods core.PodList
	if err := r.List(ctx, &pods, client.InNamespace(app.Namespace), componentLabels(app, c)); err != nil {
		return nil, fmt.Errorf("failed to list them: %w", err)
	}
	return pods.Items, nil
}

// componentLabels selects the resources of component c of app by their
// labels.
func componentLabels(app *v1alpha1.Application, c v1alpha1.Component) client.MatchingLabels {
	return client.MatchingLabels{v1alpha1.ApplicationLabel: app.Name, v1alpha1.ComponentLabel: c.Name}
}

// deploymentOf returns the Deployment of component c, owned by app.
func deploymentOf(app *v1alpha1.Application, c v1alpha1.Component) runtime.ApplyConfiguration {
	return stateless.Deployment(app.Name, app.Namespace, c).WithOwnerReferences(ownerReference(app))
}

// serviceOf returns the Service of component c, owned by app, or nil when
// the component isn't exposed.
func serviceOf(app *v1alpha1.Application, c v1alpha1.Component) runtime.ApplyConfiguration {
	if !stateless.Exposed(c) {
		return nil
	}
	return stateless.Service(app.Name, app.Namespace, c).WithOwnerReferences(ownerReference(app))
}

// reported tells whether the stored status of app already says that
// component c has this conflict.
func reported(app *v1alpha1.Application, c v1alpha1.Component, conflicting *conflict) bool {
	return slices.ContainsFunc(app.Status.Components, func(s v1alpha1.ComponentStatus) bool {
		return s.Name == c.Name && s.Message == conflicting.String()
	})
}

// notDeployed returns what component c tells when a conflict or a failure
// kept it from being deployed: it is not ready, because of the conflict if
// there is one.
func notDeployed(c v1alpha1.Component, conflicting *conflict, failed *failure) component {
	status := v1alpha1.ComponentStatus{Name: c.Name}
	if conflicting != nil {
		status.Message = conflicting.String()
	}
	return component{status: status, conflict: conflicting, failure: failed}
}

// applyResources applies deployment and service, the resources of component
// c; service is nil when the component isn't exposed. It returns the first
// conflict, if a foreign resource has the name of either, and the failure to
// apply either, if any.
func (r *Reconciler) applyResources(ctx context.Context, app *v1alpha1.Application, c v1alpha1.Component, deployment, service runtime.ApplyConfiguration) (*conflict, *failure) {
	conflicting, failed := r.apply(ctx, app, &apps.Deployment{Name: c.Name, Namespace: app.Namespace}, deployment)
	if failed != nil || service == nil {
		return conflicting, failed
	}
	conflictingService, failed := r.apply(ctx, app, &core.Service{Name: c.Name, Namespace: app.Namespace}, service)
	return cmp.Or(conflicting, conflictingService), failed
}

// reconciled returns the status and the rollout of component c from its
// Deployment and its Service, if any, as the apply returned them: the cache
// may not have their latest generation yet. The pods of the latest change
// of its Deployment, found through its ReplicaSets, tell why it isn't ready,
// if it isn't.
func reconciled(c v1alpha1.Component, deployment, service runtime.ApplyConfiguration, replicaSets []apps.ReplicaSet, pods []core.Pod) component {
	appliedDeployment := &apps.Deployment{}
	if err := decode(deployment, appliedDeployment); err != nil {
		return unreadable(c, appliedDeployment, err)
	}
	var appliedService *core.Service
	if service != nil {
		appliedService = &core.Service{}
		if err := decode(service, appliedService); err != nil {
			return unreadable(c, appliedService, err)
		}
	}
	return component{
		status:  stateless.Status(c, appliedDeployment, appliedService, inspect.PodsOfLatestChange(appliedDeployment, replicaSets, pods)...),
		rollout: inspect.RolloutOf(appliedDeployment),
	}
}

// unreadable returns what component c tells when the response of applying
// one of its resources can't be read: it is not ready, and failed.
func unreadable(c v1alpha1.Component, resource client.Object, err error) component {
	return component{
		status:  v1alpha1.ComponentStatus{Name: c.Name},
		failure: &failure{kind: kindOf(resource), cause: fmt.Errorf("failed to read it as applied: %w", err)},
	}
}

// decode reads the response of an apply, which the client stored in the
// apply configuration, into a typed object: the resource as the API server
// stored it, with its generation and status. The cache may not have it yet.
func decode(applied runtime.ApplyConfiguration, into client.Object) error {
	data, err := json.Marshal(applied)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, into)
}

// apply applies a resource of a component with server-side apply, as
// Kogg, taking over the fields others changed. A resource of that name the
// Application doesn't control is left alone, and returned as a conflict.
// The client stores the applied resource in resource.
func (r *Reconciler) apply(ctx context.Context, app *v1alpha1.Application, existing client.Object, resource runtime.ApplyConfiguration) (*conflict, *failure) {
	kind := kindOf(existing)
	foreign, err := r.isForeign(ctx, app, existing)
	if err != nil {
		return nil, &failure{kind: kind, cause: err}
	}
	if foreign {
		return &conflict{resource: existing}, nil
	}
	if err := r.Apply(ctx, resource, client.FieldOwner(v1alpha1.Manager), client.ForceOwnership); err != nil {
		return nil, &failure{kind: kind, cause: err}
	}
	ctrl.LoggerFrom(ctx).V(1).Info("Applied "+kind, kind, klog.KObj(existing))
	return nil, nil
}

// isForeign reads the resource into existing and tells whether it exists
// without app as its controller.
func (r *Reconciler) isForeign(ctx context.Context, app *v1alpha1.Application, existing client.Object) (bool, error) {
	err := r.Get(ctx, client.ObjectKeyFromObject(existing), existing)
	if apierrors.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return !controlledBy(existing, app), nil
}

// recordConflict records that app's component would take over a resource it
// doesn't control, which was left alone: in the log, and as a Warning event
// on app.
func (r *Reconciler) recordConflict(ctx context.Context, app *v1alpha1.Application, conflicting *conflict) {
	resource := conflicting.resource
	kind := kindOf(resource)
	ctrl.LoggerFrom(ctx).Info("Left alone a "+kind+" the Application doesn't control", kind, klog.KObj(resource))
	r.Recorder.Eventf(app, resource, core.EventTypeWarning, v1alpha1.ResourceConflictReason, "Apply",
		"Left the %s %q unchanged, as this Application doesn't control it", kind, resource.GetName())
}

// controlledBy tells whether app is the controller of the resource.
func controlledBy(resource client.Object, app *v1alpha1.Application) bool {
	for _, ref := range resource.GetOwnerReferences() {
		if ref.Controller != nil && *ref.Controller {
			return ref.UID == app.UID
		}
	}
	return false
}

// beingDeleted tells whether resource is marked for deletion: it is still
// there, until its finalizers are done.
func beingDeleted(resource client.Object) bool {
	return !resource.GetDeletionTimestamp().IsZero()
}

// kindOf returns the kind of Deployment or Service, whose type meta a
// typed object read from the API server lacks.
func kindOf(resource client.Object) string {
	switch resource.(type) {
	case *apps.Deployment:
		return "Deployment"
	case *core.Service:
		return "Service"
	default:
		return fmt.Sprintf("%T", resource)
	}
}

// ownerReference makes app the controller of a resource, so the resource is
// deleted with it and reconciles it when it changes.
func ownerReference(app *v1alpha1.Application) *meta.OwnerReferenceApplyConfiguration {
	return meta.OwnerReference().
		WithAPIVersion(v1alpha1.GroupVersion.String()).
		WithKind("Application").
		WithName(app.Name).
		WithUID(app.UID).
		WithController(true).
		WithBlockOwnerDeletion(true)
}

// SetupWithManager registers the reconciler with mgr, watching Applications,
// the Deployments and Services they own, those in the way of their
// components, and the pods of their components.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		Named("application").
		For(&v1alpha1.Application{}).
		Owns(&apps.Deployment{}).
		Owns(&core.Service{}).
		Watches(&apps.Deployment{}, handler.EnqueueRequestsFromMapFunc(r.applicationsNeeding)).
		Watches(&core.Service{}, handler.EnqueueRequestsFromMapFunc(r.applicationsNeeding)).
		Watches(&core.Pod{}, handler.EnqueueRequestsFromMapFunc(applicationOf)).
		Complete(r)
}
