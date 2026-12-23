package application

import (
	"fmt"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component/stateless"
)

// component is what reconciling a component tells about it: its status,
// how far its rollout has gone, which foreign resource is in its way, if
// any, and why its resources failed to apply, if they did.
type component struct {
	status   v1alpha1.ComponentStatus
	rollout  stateless.Rollout
	conflict *conflict
	failure  *failure
}

// Name returns the name of the component.
func (c component) Name() string {
	return c.status.Name
}

// Ready tells whether the component is ready.
func (c component) Ready() bool {
	return c.status.Ready
}

// RollingOut tells whether the rollout of the component is under way.
func (c component) RollingOut() bool {
	return !c.rollout.Done()
}

// Rollout says how far the rollout of the component has gone.
func (c component) Rollout() string {
	return c.rollout.String()
}

// Conflicting tells whether a foreign resource is in the way of the
// component.
func (c component) Conflicting() bool {
	return c.conflict != nil
}

// Conflict says which foreign resource is in the way of the component, when
// it is Conflicting.
func (c component) Conflict() string {
	return c.conflict.String()
}

// Failed tells whether a resource of the component failed to apply.
func (c component) Failed() bool {
	return c.failure != nil
}

// Failure says which resource of the component failed to apply and why, when
// it has Failed.
func (c component) Failure() string {
	return c.failure.Error()
}

// Err returns the failure of the component as an error that names it, or nil
// when it hasn't Failed.
func (c component) Err() error {
	if !c.Failed() {
		return nil
	}
	return fmt.Errorf("failed to apply component %q: %w", c.Name(), c.failure)
}

// Blocked tells whether a conflict or a failure kept the component from
// being applied.
func (c component) Blocked() bool {
	return c.Conflicting() || c.Failed()
}
