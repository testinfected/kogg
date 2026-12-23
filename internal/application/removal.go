package application

import (
	"fmt"

	"sigs.k8s.io/controller-runtime/pkg/client"
)

// removal is an attempt to remove a leftover, and why it failed, if it did.
type removal struct {
	resource client.Object
	failure  error
}

// Failed tells whether the resource couldn't be removed. One that is already
// gone, or left to the next reconcile as it changed, is no failure.
func (r removal) Failed() bool {
	return r.failure != nil
}

// Failure says which resource couldn't be removed and why, such as
// "Service "api": <cause>", when the removal has Failed.
func (r removal) Failure() string {
	return fmt.Sprintf("%s %q: %s", kindOf(r.resource), r.resource.GetName(), r.failure)
}

// Err returns the failure as an error that names the resource, or nil when
// the removal hasn't Failed.
func (r removal) Err() error {
	if !r.Failed() {
		return nil
	}
	return fmt.Errorf("failed to remove %s %q: %w", kindOf(r.resource), r.resource.GetName(), r.failure)
}
