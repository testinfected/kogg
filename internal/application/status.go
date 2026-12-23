package application

import (
	"slices"
	"strings"

	apimeta "k8s.io/apimachinery/pkg/api/meta"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/testinfected/kogg/api/v1alpha1"
)

// status returns the status of app from what reconciling it found: the
// generation it describes, its conditions and its components. A condition
// keeps its lastTransitionTime unless its status changes (ADR-0016).
func status(app *v1alpha1.Application, found reconciliation) v1alpha1.ApplicationStatus {
	s := v1alpha1.ApplicationStatus{
		ObservedGeneration: app.Generation,
		Conditions:         slices.Clone(app.Status.Conditions),
		Components:         statusesOf(found.components),
	}
	apimeta.SetStatusCondition(&s.Conditions, ready(app.Generation, found))
	setOrRemove(&s.Conditions, v1alpha1.ReconcilingCondition, reconciling(app.Generation, found))
	setOrRemove(&s.Conditions, v1alpha1.StalledCondition, stalled(app.Generation, found.components))
	return s
}

// setOrRemove sets condition, or removes the one of its type when there is
// none: tools built on kstatus expect some conditions only while they are
// true (ADR-0016).
func setOrRemove(conditions *[]meta.Condition, conditionType string, condition *meta.Condition) {
	if condition == nil {
		apimeta.RemoveStatusCondition(conditions, conditionType)
		return
	}
	apimeta.SetStatusCondition(conditions, *condition)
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
// generation while the resources of some components fail to apply, or else
// while some leftovers can't be removed, or else while some components roll
// out, and nil otherwise. An Application with a conflict is stalled, and
// never both.
func reconciling(generation int64, found reconciliation) *meta.Condition {
	if len(conflictsOf(found.components)) > 0 {
		return nil
	}
	condition := &meta.Condition{
		Type:               v1alpha1.ReconcilingCondition,
		Status:             meta.ConditionTrue,
		ObservedGeneration: generation,
	}
	if failures := failedToApply(found.components); len(failures) > 0 {
		condition.Reason = v1alpha1.ApplyFailedReason
		condition.Message = "Failed to apply " + strings.Join(failures, ", ")
		return condition
	}
	if failures := failedToRemove(found.removals); len(failures) > 0 {
		condition.Reason = v1alpha1.RemoveFailedReason
		condition.Message = "Failed to remove " + strings.Join(failures, ", ")
		return condition
	}
	if rollouts := rollingOut(found.components); len(rollouts) > 0 {
		condition.Reason = v1alpha1.ProgressingReason
		condition.Message = "Rolling out " + strings.Join(rollouts, ", ")
		return condition
	}
	return nil
}

// failedToApply returns each component whose resources failed to apply with
// the failure, such as "mailer: Deployment: <cause>", in their order.
func failedToApply(components []component) []string {
	return describe(components, component.Failed, func(c component) string { return c.Name() + ": " + c.Failure() })
}

// failedToRemove returns each resource that couldn't be removed with the
// cause, such as "Service "api": <cause>", in their order.
func failedToRemove(removals []removal) []string {
	return describe(removals, removal.Failed, removal.Failure)
}

// rollingOut returns each component that rolls out with its rollout, such
// as "web (1 of 2 replicas updated)", in their order.
func rollingOut(components []component) []string {
	return describe(components, component.RollingOut, func(c component) string { return c.Name() + " (" + c.Rollout() + ")" })
}

// stalled returns the Stalled condition of an Application at generation
// while a component has a conflict, and nil otherwise.
func stalled(generation int64, components []component) *meta.Condition {
	conflicts := conflictsOf(components)
	if len(conflicts) == 0 {
		return nil
	}
	return &meta.Condition{
		Type:               v1alpha1.StalledCondition,
		Status:             meta.ConditionTrue,
		ObservedGeneration: generation,
		Reason:             v1alpha1.ResourceConflictReason,
		Message:            strings.Join(conflicts, ", "),
	}
}

// conflictsOf returns the conflicts of components, in their order.
func conflictsOf(components []component) []string {
	return describe(components, component.Conflicting, component.Conflict)
}

// ready returns the Ready condition of an Application at generation, true
// when all its components are ready and no leftover remains that couldn't be
// removed. Components that are not ready come first: they keep the
// application from running.
func ready(generation int64, found reconciliation) meta.Condition {
	condition := meta.Condition{
		Type:               v1alpha1.ReadyCondition,
		Status:             meta.ConditionTrue,
		ObservedGeneration: generation,
		Reason:             v1alpha1.ComponentsReadyReason,
		Message:            "All components are ready",
	}
	if notReady := notReady(found.components); len(notReady) > 0 {
		condition.Status = meta.ConditionFalse
		condition.Reason = v1alpha1.ComponentsNotReadyReason
		condition.Message = "Components not ready: " + strings.Join(notReady, ", ")
	} else if failures := failedToRemove(found.removals); len(failures) > 0 {
		condition.Status = meta.ConditionFalse
		condition.Reason = v1alpha1.RemoveFailedReason
		condition.Message = "All components are ready, but failed to remove " + strings.Join(failures, ", ")
	}
	if len(conflictsOf(found.components)) > 0 {
		condition.Reason = v1alpha1.ResourceConflictReason
	}
	return condition
}

// notReady returns the names of the components that are not ready, in
// their order.
func notReady(components []component) []string {
	return describe(components, func(c component) bool { return !c.Ready() }, component.Name)
}

// describe returns what each of the items that match says, in their order.
func describe[T any](items []T, matches func(T) bool, says func(T) string) []string {
	var descriptions []string
	for _, item := range items {
		if matches(item) {
			descriptions = append(descriptions, says(item))
		}
	}
	return descriptions
}
