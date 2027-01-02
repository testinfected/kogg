package inspect

import (
	apps "k8s.io/api/apps/v1"
)

// StatefulSet inspects the StatefulSet as the API server stored it. It is
// ready when it runs what was last applied: every desired replica is updated
// and ready, zero included. Its observations are its replicas.
func StatefulSet(s *apps.StatefulSet) Inspection {
	ready, desired := readyReplicasOfStatefulSet(s), desiredReplicasOfStatefulSet(s)
	inspection := Inspection{
		Ready:        runsLatestChange(s),
		Observations: map[string]string{"replicas": replicas(ready, desired)},
	}
	if !inspection.Ready {
		inspection.Message = replicasReady(ready, desired)
	}
	return inspection
}

// runsLatestChange tells whether the StatefulSet runs what was last applied:
// its rollout is done, and every desired replica is ready.
func runsLatestChange(s *apps.StatefulSet) bool {
	r := RolloutOfStatefulSet(s)
	return r.Done() && desiredReplicasOfStatefulSet(s) == readyReplicasOfStatefulSet(s)
}

// RolloutOfStatefulSet returns the rollout of the StatefulSet, as its status
// tells.
func RolloutOfStatefulSet(s *apps.StatefulSet) Rollout {
	return Rollout{
		Updated: updatedReplicasOfStatefulSet(s),
		Desired: desiredReplicasOfStatefulSet(s),
		Old:     oldReplicasLeft(s),
		Unseen:  unseenStatefulSet(s),
	}
}

// updatedReplicasOfStatefulSet counts the pods of the StatefulSet that run
// its latest template.
func updatedReplicasOfStatefulSet(s *apps.StatefulSet) int32 {
	return s.Status.UpdatedReplicas
}

// desiredReplicasOfStatefulSet returns the replicas the StatefulSet asks for.
func desiredReplicasOfStatefulSet(s *apps.StatefulSet) int32 {
	return desiredReplicas(s.Spec.Replicas)
}

// unseenStatefulSet tells whether the StatefulSet controller has yet to see
// the latest generation of the StatefulSet.
func unseenStatefulSet(s *apps.StatefulSet) bool {
	return unseen(s, s.Status.ObservedGeneration)
}

// oldReplicasLeft counts the pods of the StatefulSet left of an older
// template, beyond those whose replacement is still to come. It replaces its
// pods in place, so an old one is usually a desired replica not updated yet,
// which the count of those updated tells already. It isn't once the
// StatefulSet is scaled down in the middle of a rollout.
func oldReplicasLeft(s *apps.StatefulSet) int32 {
	return max(totalReplicasOfStatefulSet(s)-max(updatedReplicasOfStatefulSet(s), desiredReplicasOfStatefulSet(s)), 0)
}

// readyReplicasOfStatefulSet counts the ready replicas of the StatefulSet
// that run its latest template. Its status counts the ready pods of every
// template, so those of an older one are taken off, never below zero.
func readyReplicasOfStatefulSet(s *apps.StatefulSet) int32 {
	old := totalReplicasOfStatefulSet(s) - updatedReplicasOfStatefulSet(s)
	return max(s.Status.ReadyReplicas-old, 0)
}

// totalReplicasOfStatefulSet counts the pods of the StatefulSet, of any
// template, ready or not.
func totalReplicasOfStatefulSet(s *apps.StatefulSet) int32 {
	return s.Status.Replicas
}
