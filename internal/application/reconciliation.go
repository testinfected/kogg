package application

import (
	"errors"
	"slices"
)

// reconciliation is what reconciling an Application found: what each of its
// components tells about itself, in their order, and the removal of each
// leftover.
type reconciliation struct {
	components []component
	removals   []removal
}

// Blocked tells whether a conflict or a failure kept a component from being
// applied.
func (r reconciliation) Blocked() bool {
	return slices.ContainsFunc(r.components, component.Blocked)
}

// Err returns the failures of the components and of the removals, for the
// logs and the retry, or nil when there are none. A conflict is not one:
// retrying doesn't resolve it.
func (r reconciliation) Err() error {
	var errs []error
	for _, c := range r.components {
		errs = append(errs, c.Err())
	}
	for _, removal := range r.removals {
		errs = append(errs, removal.Err())
	}
	return errors.Join(errs...)
}
