package inspect

import (
	"fmt"

	apps "k8s.io/api/apps/v1"
)

// Rollout is how far a Deployment has gone towards its latest template. Its
// zero value is a rollout that is done.
type Rollout struct {
	// Updated is the number of pods that run the latest template.
	Updated int32
	// Desired is the number of replicas the Deployment asks for.
	Desired int32
	// Old is the number of pods left of an older template.
	Old int32
	// Unseen tells whether the Deployment controller has yet to see the
	// latest generation: the counts then describe an older one.
	Unseen bool
}

// RolloutOf returns the rollout of the Deployment, as its status tells.
func RolloutOf(d *apps.Deployment) Rollout {
	return Rollout{
		Updated: d.Status.UpdatedReplicas,
		Desired: desiredReplicas(d),
		Old:     oldReplicas(d),
		Unseen:  unseen(d),
	}
}

// unseen tells whether the Deployment controller has yet to see the latest
// generation of d: its status and its revision then describe an older one.
func unseen(d *apps.Deployment) bool {
	return d.Status.ObservedGeneration < d.Generation
}

// Done tells whether the rollout is over: the Deployment controller has
// seen the latest generation, every desired replica runs its template, and
// no pod is left of an older one.
func (r Rollout) Done() bool {
	return !r.Unseen && r.Updated == r.Desired && r.Old == 0
}

// String says how far the rollout has gone, and how many pods of an older
// template are left, if any.
func (r Rollout) String() string {
	progress := fmt.Sprintf("%d of %d replicas updated", r.Updated, r.Desired)
	if r.Old > 0 {
		progress += fmt.Sprintf(", %d old %s left", r.Old, replicasWord(r.Old))
	}
	return progress
}

// replicasWord returns "replica" for one, "replicas" otherwise.
func replicasWord(n int32) string {
	if n == 1 {
		return "replica"
	}
	return "replicas"
}
