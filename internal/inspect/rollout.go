package inspect

import (
	"fmt"

	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Rollout is how far a Deployment or a StatefulSet has gone towards its
// latest template. Its zero value is a rollout that is done.
type Rollout struct {
	// Updated is the number of pods that run the latest template.
	Updated int32
	// Desired is the number of replicas it asks for.
	Desired int32
	// Old is the number of pods left of an older template, but for those of
	// a StatefulSet that count as desired replicas not updated yet.
	Old int32
	// Unseen tells whether its controller has yet to see the latest
	// generation: the counts then describe an older one.
	Unseen bool
}

// unseen tells whether the controller of o has yet to see its latest
// generation, from the one it observed: the status and the revision of o
// then describe an older one.
func unseen(o meta.Object, observed int64) bool {
	return observed < o.GetGeneration()
}

// Done tells whether the rollout is over: the controller has seen the latest
// generation, every desired replica runs its template, and no pod is left of
// an older one.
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
