package application

import (
	"fmt"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component"
)

// outcome is what came of reconciling a component: what it reports, which
// foreign resource is in its way, if any, and why it failed, if it did.
type outcome struct {
	report   component.Report
	conflict *conflict
	failure  error
}

// conflicted returns the outcome of component c when a foreign resource is in
// its way: it is not ready, because of the conflict. Another of its resources
// may have failed to apply too, with err.
func conflicted(c v1alpha1.Component, conflicting *conflict, err error) outcome {
	status := v1alpha1.ComponentStatus{Name: c.Name, Message: conflicting.String()}
	return outcome{report: component.Report{Status: status}, conflict: conflicting, failure: err}
}

// failed returns the outcome of component c when err kept it from being
// deployed, or from being reported on: it is not ready.
func failed(c v1alpha1.Component, err error) outcome {
	return outcome{report: component.Report{Status: v1alpha1.ComponentStatus{Name: c.Name}}, failure: err}
}

// Name returns the name of the component.
func (o outcome) Name() string {
	return o.report.Status.Name
}

// Ready tells whether the component is ready.
func (o outcome) Ready() bool {
	return o.report.Status.Ready
}

// RollingOut tells whether the rollout of the component is under way.
func (o outcome) RollingOut() bool {
	return !o.report.Rollout.Done()
}

// Rollout says how far the rollout of the component has gone.
func (o outcome) Rollout() string {
	return o.report.Rollout.String()
}

// Conflicting tells whether a foreign resource is in the way of the
// component.
func (o outcome) Conflicting() bool {
	return o.conflict != nil
}

// Conflict says which foreign resource is in the way of the component, when
// it is Conflicting.
func (o outcome) Conflict() string {
	return o.conflict.String()
}

// Failed tells whether the component failed, such as when one of its
// resources failed to apply.
func (o outcome) Failed() bool {
	return o.failure != nil
}

// Failure says why the component failed, naming the resource that failed to
// apply if one did, when it has Failed.
func (o outcome) Failure() string {
	return o.failure.Error()
}

// Err returns the failure of the component as an error that names it, or nil
// when it hasn't Failed.
func (o outcome) Err() error {
	if !o.Failed() {
		return nil
	}
	return fmt.Errorf("failed to apply component %q: %w", o.Name(), o.failure)
}

// Blocked tells whether a conflict or a failure kept the component from
// being applied.
func (o outcome) Blocked() bool {
	return o.Conflicting() || o.Failed()
}
