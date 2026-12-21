package application

import (
	"slices"
	"strings"

	apimeta "k8s.io/apimachinery/pkg/api/meta"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component/stateless"
)

// component is what reconciling a component tells about it: its status,
// how far its rollout has gone, and why its resources failed to apply, if
// they did.
type component struct {
	status  v1alpha1.ComponentStatus
	rollout stateless.Rollout
	err     error
}

// status returns the status of app once its components report theirs: the
// generation it describes, its conditions and its components. A condition
// keeps its lastTransitionTime unless its status changes (ADR-0016).
func status(app *v1alpha1.Application, components []component) v1alpha1.ApplicationStatus {
	statuses := statusesOf(components)
	s := v1alpha1.ApplicationStatus{
		ObservedGeneration: app.Generation,
		Conditions:         slices.Clone(app.Status.Conditions),
		Components:         statuses,
	}
	apimeta.SetStatusCondition(&s.Conditions, ready(app.Generation, statuses))
	if condition, ok := reconciling(app.Generation, components); ok {
		apimeta.SetStatusCondition(&s.Conditions, condition)
	} else {
		apimeta.RemoveStatusCondition(&s.Conditions, v1alpha1.ReconcilingCondition)
	}
	return s
}

// statusesOf returns the statuses of components, in their order.
func statusesOf(components []component) []v1alpha1.ComponentStatus {
	statuses := make([]v1alpha1.ComponentStatus, 0, len(components))
	for _, c := range components {
		statuses = append(statuses, c.status)
	}
	return statuses
}

// reconciling returns the Reconciling condition of an Application at
// generation, and whether it has one: while the resources of some
// components fail to apply, or else while some components roll out.
func reconciling(generation int64, components []component) (meta.Condition, bool) {
	condition := meta.Condition{
		Type:               v1alpha1.ReconcilingCondition,
		Status:             meta.ConditionTrue,
		ObservedGeneration: generation,
	}
	if failures := failedToApply(components); len(failures) > 0 {
		condition.Reason = v1alpha1.ApplyFailedReason
		condition.Message = "Failed to apply " + strings.Join(failures, ", ")
		return condition, true
	}
	if rollouts := rollingOut(components); len(rollouts) > 0 {
		condition.Reason = v1alpha1.ProgressingReason
		condition.Message = "Rolling out " + strings.Join(rollouts, ", ")
		return condition, true
	}
	return meta.Condition{}, false
}

// failedToApply returns each component whose resources failed to apply with
// the error, such as "mailer: <error>", in their order.
func failedToApply(components []component) []string {
	var failures []string
	for _, c := range components {
		if c.err != nil {
			failures = append(failures, c.status.Name+": "+c.err.Error())
		}
	}
	return failures
}

// rollingOut returns each component that rolls out with its rollout, such
// as "web (1 of 2 replicas updated)", in their order.
func rollingOut(components []component) []string {
	var rollouts []string
	for _, c := range components {
		if !c.rollout.Done() {
			rollouts = append(rollouts, c.status.Name+" ("+c.rollout.String()+")")
		}
	}
	return rollouts
}

// ready returns the Ready condition of an Application at generation, true
// when all its components are ready.
func ready(generation int64, components []v1alpha1.ComponentStatus) meta.Condition {
	condition := meta.Condition{
		Type:               v1alpha1.ReadyCondition,
		Status:             meta.ConditionTrue,
		ObservedGeneration: generation,
		Reason:             v1alpha1.ComponentsReadyReason,
		Message:            "All components are ready",
	}
	if notReady := notReady(components); len(notReady) > 0 {
		condition.Status = meta.ConditionFalse
		condition.Reason = v1alpha1.ComponentsNotReadyReason
		condition.Message = "Components not ready: " + strings.Join(notReady, ", ")
	}
	return condition
}

// notReady returns the names of the components that are not ready, in
// their order.
func notReady(components []v1alpha1.ComponentStatus) []string {
	var names []string
	for _, c := range components {
		if !c.Ready {
			names = append(names, c.Name)
		}
	}
	return names
}
